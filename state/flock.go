package state

import (
	"math"
	"slices"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/path"
)

// The flocking numbers BDS has in its code.
const (
	// flockLeaveRange is how many influence_radius a follower may be away
	// from its leader before it leaves the flock by itself.
	flockLeaveRange = 2
	// flockDepth is how far below the highest block under it a leader still
	// counts as deep in the water, flockFloorGap how far over it at least.
	flockDepth    = 20
	flockFloorGap = 0.5
	// flockSurfaceGap is how far under the surface a leader stays.
	flockSurfaceGap = 1.5
	// flockAlone is the size of a flock that has only its leader left.
	flockAlone = 1
)

// FlockLook is what match_variants compares: two mobs of one type flock
// together only when all of it is the same.
type FlockLook struct{ Variant, MarkVariant, Color, Color2 int32 }

// FlockMember is a mob with minecraft:flocking as the others of its flock
// see and steer it. The engine must run Flock's methods one mob at a time:
// a leader changes the flocks of the mobs around it.
type FlockMember interface {
	behavior.Mob
	// Flock is the mob's flocking state, nil without the component.
	Flock() *Flock
	// FlockLook is the mob's variant and colours.
	FlockLook() FlockLook
	// PrevPos is where the mob was before this tick's move.
	PrevPos() behavior.Vec3
	// PathNode is the node the mob's navigation walks to; ok is false when
	// it has no path or the path is done.
	PathNode() (node behavior.Pos, ok bool)
}

// Flock is minecraft:flocking's state: which flock the mob is in and where
// that flock pulls it.
type Flock struct {
	cfg FlockingConfig
	// enabled is off for a loner, drawn once by loner_chance: it never
	// joins or leads a flock.
	enabled bool
	// limit is how many members the mob's own flock may have.
	limit int32
	// joined is on for every member of a flock, leading for its leader.
	joined, leading bool
	// leader is the mob whose flock this one follows.
	leader behavior.ID
	// members are the flock of a leader, itself among them.
	members []behavior.ID
	// goal is the leader's next path node while hasGoal is on, or a
	// direction while direction is on.
	goal               behavior.Vec3
	hasGoal, direction bool
	// moved is the leader's move of this tick.
	moved behavior.Vec3
	// pull is the way the flock pulls the mob, of length 1 or 0; far asks
	// it to swim faster, as it is far from the middle.
	pull behavior.Vec3
	far  bool

	// near and all are kept between ticks so that none allocates.
	near []behavior.Actor
	all  []FlockMember
}

// NewFlock makes the component. The draws are the loner roll, then the
// flock's size limit between the two limits.
func NewFlock(c FlockingConfig, r behavior.Random) *Flock {
	f := &Flock{cfg: c, enabled: true, limit: c.LowFlockLimit, leader: behavior.NoID}
	if r == nil {
		return f
	}
	f.enabled = r.NextFloat() >= min(max(c.LonerChance, 0), 1)
	if n := c.HighFlockLimit - c.LowFlockLimit; n > 0 {
		f.limit += r.NextInt(n)
	}
	return f
}

// Config returns the settings.
func (f *Flock) Config() FlockingConfig { return f.cfg }

// Following reports that the mob is in a flock it does not lead.
func (f *Flock) Following() bool { return f.joined && !f.leading }

// Leading reports that the mob leads a flock.
func (f *Flock) Leading() bool { return f.joined && f.leading }

// Pull is the way the flock pulls the mob, of length 1 or 0, and whether it
// must hurry; ok is false while the flock heads nowhere.
func (f *Flock) Pull() (dir behavior.Vec3, hurry, ok bool) {
	return f.pull, f.far, f.hasGoal && f.goal != behavior.Vec3{} || f.direction
}

// Joined reports that the mob is in a flock, leading it or not.
func (f *Flock) Joined() bool { return f.joined }

// Hurry reports that the mob was far from the middle of its flock when the
// leader last looked.
func (f *Flock) Hurry() bool { return f.far }

// Lead makes the flock the mob leads head along dir.
func (f *Flock) Lead(env *Env, dir behavior.Vec3) {
	if f.leading && f.enabled {
		f.goal, f.hasGoal, f.direction = dir, true, true
		f.tell(env)
	}
}

// free reports a mob that may start a flock.
func (f *Flock) free() bool { return f.enabled && !f.joined && !f.leading }

// has reports room for n more in the leader's flock.
func (f *Flock) has(n int) bool { return int64(len(f.members)+n) <= int64(f.limit) }

// clear takes the mob out of its flock.
func (f *Flock) clear() {
	f.joined, f.leading, f.leader, f.members = false, false, behavior.NoID, f.members[:0]
}

// mate is the flock member with the ID, nil when it is gone or does not flock.
func (e *Env) mate(id behavior.ID) (FlockMember, *Flock) {
	if e.Flockmate == nil {
		return nil, nil
	}
	m := e.Flockmate(id)
	if m == nil || m.Flock() == nil {
		return nil, nil
	}
	return m, m.Flock()
}

// flockBox is m's box grown by r on every side.
func flockBox(m behavior.Actor, r float32) behavior.Box {
	b := m.Box()
	b.Min = behavior.Vec3{X: b.Min.X - r, Y: b.Min.Y - r, Z: b.Min.Z - r}
	b.Max = behavior.Vec3{X: b.Max.X + r, Y: b.Max.Y + r, Z: b.Max.Z + r}
	return b
}

// each calls do with every flock mate around self until it returns true:
// the mobs of its type and, with match_variants, of its look.
func (f *Flock) each(env *Env, self FlockMember, do func(m FlockMember, o *Flock) bool) {
	f.near = env.World.Entities(f.near[:0], self.ID(), flockBox(self, f.cfg.InfluenceRadius))
	defer func() { clear(f.near) }()
	for _, a := range f.near {
		if a.Type() != self.Type() {
			continue
		}
		m, o := env.mate(a.ID())
		if m == nil || f.cfg.MatchVariants && m.FlockLook() != self.FlockLook() {
			continue
		}
		if do(m, o) {
			return
		}
	}
}

// joinable reports a grown mob whose flock has room or that may start one.
func joinable(m FlockMember, o *Flock) bool {
	return !m.Flag(behavior.FlagBaby) && (o.free() || o.Leading() && o.has(0))
}

// CanJoin reports that the mob is in no flock and one it could join, or a
// mob it could start one with, is around.
func (f *Flock) CanJoin(env *Env, self FlockMember) bool {
	if f.joined || f.leading {
		return false
	}
	found := false
	f.each(env, self, func(m FlockMember, o *Flock) bool {
		found = joinable(m, o)
		return found
	})
	return found
}

// Join puts the mob into the first flock around with room. Without one the
// first free mob around becomes its leader, with this mob's limit.
func (f *Flock) Join(env *Env, self FlockMember) {
	if f.joined || f.leading {
		return
	}
	var lead FlockMember
	f.each(env, self, func(m FlockMember, o *Flock) bool {
		switch {
		case !joinable(m, o):
		case o.Leading():
			lead = m
			return true
		case lead == nil:
			lead = m
		}
		return false
	})
	if lead == nil {
		return
	}
	o := lead.Flock()
	if !o.Leading() {
		o.joined, o.leading, o.limit = true, true, f.limit
		o.leader, o.members = lead.ID(), append(o.members[:0], self.ID(), lead.ID())
	} else {
		o.members = append(o.members, self.ID())
	}
	f.joined, f.leader = true, lead.ID()
	o.tell(env)
}

// Leave takes the mob out of its flock.
func (f *Flock) Leave() { f.clear() }

// Idle makes the flock head nowhere, as a mob that starts swim_idle does:
// its members only keep together until it has a path again.
func (f *Flock) Idle(env *Env) {
	f.goal, f.hasGoal, f.direction = behavior.Vec3{}, false, true
	f.tell(env)
}

// Tick runs the component once: a mob too far from its flock leaves it, and
// a leader heads its flock, takes in the flocks around and works out where
// each member is pulled. BDS runs it for mobs out of water only without
// in_water.
func (f *Flock) Tick(env *Env, self FlockMember) {
	if !f.enabled || self.Removed() || !self.Alive() || f.cfg.InWater && !self.InWater() {
		return
	}
	switch {
	case f.Leading():
		f.release(env, self)
	case f.joined:
		if !f.led(env, self) {
			f.clear()
		}
	default:
		f.members = f.members[:0]
	}
	if !f.Leading() {
		return
	}
	f.head(self)
	f.merge(env, self)
	p, q := self.Pos(), self.PrevPos()
	f.moved = sub(p, q)
	f.tell(env)
	f.pullAll(env, self)
}

// release lets go of the members that are no longer around the leader; a
// leader alone leads no more.
func (f *Flock) release(env *Env, self FlockMember) {
	b := flockBox(self, f.cfg.InfluenceRadius)
	f.members = slices.DeleteFunc(f.members, func(id behavior.ID) bool {
		if id == self.ID() {
			return false
		}
		m, o := env.mate(id)
		if m != nil && intersects(b, m.Box()) {
			return false
		}
		if m != nil {
			o.clear()
		}
		return true
	})
	if len(f.members) <= flockAlone {
		f.clear()
	}
}

// led reports that the leader still leads the mob and is near enough.
func (f *Flock) led(env *Env, self FlockMember) bool {
	m, o := env.mate(f.leader)
	return m != nil && o.Leading() && slices.Contains(o.members, self.ID()) &&
		intersects(flockBox(self, f.cfg.InfluenceRadius*flockLeaveRange), m.Box())
}

// head points the flock at the leader's next path node. Without a path a
// direction is kept and a node forgotten.
func (f *Flock) head(self FlockMember) {
	if n, ok := self.PathNode(); ok {
		f.goal = behavior.Vec3{X: float32(n.X), Y: float32(n.Y), Z: float32(n.Z)}
		f.hasGoal, f.direction = true, false
	} else if !f.direction {
		f.goal, f.hasGoal = behavior.Vec3{}, false
	}
}

// merge takes in the flocks led by mobs around while they fit.
func (f *Flock) merge(env *Env, self FlockMember) {
	f.each(env, self, func(m FlockMember, o *Flock) bool {
		if !o.Leading() || !f.has(len(o.members)) {
			return false
		}
		for _, id := range o.members {
			if _, t := env.mate(id); t != nil {
				t.limit, t.leader = f.limit, self.ID()
				f.members = append(f.members, id)
			}
		}
		o.leading, o.members = false, o.members[:0]
		return false
	})
}

// tell gives the leader's heading and move to every member.
func (f *Flock) tell(env *Env) {
	for _, id := range f.members {
		if _, o := env.mate(id); o != nil && o != f {
			o.goal, o.hasGoal, o.direction, o.moved = f.goal, f.hasGoal, f.direction, f.moved
		}
	}
}

// pullAll works out the pull on every member.
func (f *Flock) pullAll(env *Env, self FlockMember) {
	f.all = f.all[:0]
	for _, id := range f.members {
		if m, _ := env.mate(id); m != nil {
			f.all = append(f.all, m)
		}
	}
	all := f.all
	defer clear(all)
	centre := self.Pos()
	if f.cfg.UseCenterOfMass {
		centre = behavior.Vec3{}
		for _, m := range all {
			centre = add(centre, m.Pos(), 1/float32(len(all)))
		}
	}
	deep := !f.cfg.InWater || f.deep(env.World, self)
	for _, m := range all {
		o, p := m.Flock(), m.Pos()
		v := f.separation(all, m)
		sum := add(behavior.Vec3{}, v, o.cfg.SeparationWeight)
		d := sub(centre, p)
		dist := size(d)
		o.far = dist > f.cfg.InnerCohesionThreshold && dist > f.cfg.CohesionThreshold
		if dist > f.cfg.InnerCohesionThreshold {
			sum = add(sum, normalized(d), o.cfg.CohesionWeight)
		}
		g := f.goal
		if f.hasGoal && !f.direction {
			// BDS writes the difference back, so each member heads for what
			// the ones before it left of the goal.
			f.goal = sub(f.goal, p)
			g = normalized(f.goal)
		}
		sum = add(sum, g, f.cfg.GoalWeight)
		if f.cfg.BlockWeight != 0 {
			sum = add(sum, f.avoid(env.World, m), f.cfg.BlockWeight)
		}
		if !deep {
			sum.Y -= f.cfg.BreachInfluence
		}
		o.pull = normalized(add(sum, sub(f.moved, sub(p, m.PrevPos())), 1))
	}
}

// separation is the way out from the members too close to m.
func (f *Flock) separation(all []FlockMember, m FlockMember) behavior.Vec3 {
	var sum behavior.Vec3
	p, r := m.Pos(), f.cfg.SeparationThreshold
	for _, o := range all {
		if o.ID() == m.ID() {
			continue
		}
		if d := sub(p, o.Pos()); dot(d, d) < r*r {
			sum = add(sum, d, 1)
		}
	}
	return normalized(sum)
}

// avoid is the sum of the ways out from the blocks around m, and from the
// air for a mob in water. It is not brought to length 1, as in BDS.
func (f *Flock) avoid(w behavior.World, m FlockMember) behavior.Vec3 {
	var sum behavior.Vec3
	p, n, wet := m.Pos(), int32(f.cfg.BlockDistance), m.InWater()
	at := behavior.Pos{X: floor(p.X), Y: floor(p.Y), Z: floor(p.Z)}
	for x := -n; x <= n; x++ {
		for y := -n; y <= n; y++ {
			for z := -n; z <= n; z++ {
				if x|y|z == 0 {
					continue
				}
				b := w.Block(behavior.Pos{X: at.X + x, Y: at.Y + y, Z: at.Z + z})
				if !b.Solid && (!wet || b.Material != path.MaterialAir) {
					continue
				}
				d := normalized(behavior.Vec3{X: float32(x), Y: float32(y), Z: float32(z)})
				if _, hit := w.Clip(p, add(p, d, f.cfg.BlockDistance)); hit {
					sum = sub(sum, d)
				}
			}
		}
	}
	return sum
}

// deep reports a leader that is under water and has room to go down: with
// max_height it stays far enough under the surface of the water below it.
func (f *Flock) deep(w behavior.World, self FlockMember) bool {
	p := self.Pos()
	at := behavior.Pos{X: floor(p.X), Y: floor(p.Y), Z: floor(p.Z)}
	ground := w.AboveTopSolidAt(at)
	low := max(p.Y-f.cfg.MaxHeight, float32(ground)-flockDepth)
	if low <= float32(ground) {
		low = float32(ground) + flockFloorGap
	}
	top := ground
	for top < w.MaxHeight() && w.LiquidMaterial(behavior.Pos{X: at.X, Y: top, Z: at.Z}) == path.MaterialWater {
		top++
	}
	at.Y++
	return low <= float32(top-1)-flockSurfaceGap && w.LiquidMaterial(at) == path.MaterialWater
}

func dot(a, b behavior.Vec3) float32 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func size(v behavior.Vec3) float32 { return float32(math.Sqrt(float64(dot(v, v)))) }

func sub(a, b behavior.Vec3) behavior.Vec3 {
	return behavior.Vec3{X: a.X - b.X, Y: a.Y - b.Y, Z: a.Z - b.Z}
}

// add is a plus b times s.
func add(a, b behavior.Vec3, s float32) behavior.Vec3 {
	return behavior.Vec3{X: a.X + b.X*s, Y: a.Y + b.Y*s, Z: a.Z + b.Z*s}
}
