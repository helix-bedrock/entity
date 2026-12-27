package physics

import (
	"math"
	"slices"

	"github.com/helix-bedrock/entity/path"
)

// The collision epsilons: BDS keeps a separation under clipEps as touching.
const (
	clipEps = 1e-06
	// depenEps is the per-axis depenetration limit of a mob whose
	// depenetration state allows it (ConfigureDepenetration).
	depenEps = 1
)

// clipResult is the result of clip: the push-out depth when the
// boxes overlap, the movement with the shape ignored (free) and with it
// applied (clipped).
type clipResult struct {
	depth         float32
	free, clipped Vec3
	// axis is the push-out axis; 0 unless the boxes overlap.
	axis int
}

func get(v Vec3, axis int) float32 {
	switch axis {
	case 0:
		return v.X
	case 1:
		return v.Y
	}
	return v.Z
}

func set(v *Vec3, axis int, f float32) {
	switch axis {
	case 0:
		v.X = f
	case 1:
		v.Y = f
	default:
		v.Z = f
	}
}

// gap is one axis of clip: the distances that would push mov out of shape
// toward + (up) and - (down), each zeroed below clipEps.
func gap(sMin, sMax, mMin, mMax float32) (up, down float32) {
	up, down = sMax-mMin, mMax-sMin
	if abs32(up) <= clipEps {
		up = 0
	}
	if abs32(down) <= clipEps {
		down = 0
	}
	return up, down
}

// clip is BDS's swept box test of the moving box mov against the static
// box s for the movement v. When the boxes are apart on exactly one axis
// the movement along it stops at contact; when they overlap the movement is
// pushed out along the shallowest axis.
func clip(s, mov Box, v Vec3) clipResult {
	r := clipResult{free: v, clipped: v}
	if s.Min.X >= s.Max.X || s.Min.Y >= s.Max.Y || s.Min.Z >= s.Max.Z {
		return r
	}
	var pen, dir [3]float32
	var gapLen, gapDir float32
	axes := [3][4]float32{
		{s.Min.X, s.Max.X, mov.Min.X, mov.Max.X},
		{s.Min.Y, s.Max.Y, mov.Min.Y, mov.Max.Y},
		{s.Min.Z, s.Max.Z, mov.Min.Z, mov.Max.Z},
	}
	apart := -1
	for a, ax := range axes {
		up, down := gap(ax[0], ax[1], ax[2], ax[3])
		up, down = max(up, 0), max(down, 0)
		switch {
		case down == 0:
			// mov is wholly below s on this axis (or touching).
			gapLen, gapDir = ax[3]-ax[0], -1
			if apart >= 0 {
				return r
			}
			apart = a
		case up == 0:
			gapLen, gapDir = ax[1]-ax[2], 1
			if apart >= 0 {
				return r
			}
			apart = a
		default:
			pen[a] = min(down, up)
			dir[a] = 1
			if up > down {
				dir[a] = -1
			}
		}
	}
	if apart >= 0 {
		g, d := gapLen, gapDir
		if abs32(g) <= clipEps {
			g = 0
		}
		if g-get(v, apart)*d > 0 {
			set(&r.free, apart, d*g)
			set(&r.clipped, apart, d*g)
		}
		return r
	}
	r.depth = min(pen[2], min(pen[1], min(pen[0], math.MaxFloat32)))
	axis := 2
	i := 0
	if pen[0] > pen[1] {
		i = 1
	}
	if pen[i] <= pen[2] {
		axis = i
	}
	push := pen[axis] * dir[axis]
	cur := get(v, axis)
	if push <= 0 {
		push = min(push, cur)
	} else {
		push = max(push, cur)
	}
	set(&r.clipped, axis, push)
	r.axis = axis
	return r
}

// sweep is the multi-step mover: each step is clipped against
// every shape, last to first, and a shape the box sinks into deeper than
// the axis epsilon is ignored. It returns the total movement, the summed
// push-out depth and the moved box.
func sweep(box Box, steps []Vec3, shapes []Box, epsv Vec3) (Vec3, float32, Box) {
	var total Vec3
	var depth float32
	for _, v := range steps {
		for i := len(shapes) - 1; i >= 0; i-- {
			r := clip(shapes[i], box, v)
			if get(epsv, r.axis) < r.depth {
				v = r.free
			} else {
				v = r.clipped
			}
			depth += r.depth
		}
		total.X += v.X
		total.Y += v.Y
		total.Z += v.Z
		box = offset(box, v)
	}
	return total, depth, box
}

func offset(b Box, v Vec3) Box {
	return Box{
		Min: Vec3{X: b.Min.X + v.X, Y: b.Min.Y + v.Y, Z: b.Min.Z + v.Z},
		Max: Vec3{X: b.Max.X + v.X, Y: b.Max.Y + v.Y, Z: b.Max.Z + v.Z},
	}
}

// expand grows b toward v on each axis.
func expand(b Box, v Vec3) Box {
	if v.X < 0 {
		b.Min.X += v.X
	} else {
		b.Max.X += v.X
	}
	if v.Y < 0 {
		b.Min.Y += v.Y
	} else {
		b.Max.Y += v.Y
	}
	if v.Z < 0 {
		b.Min.Z += v.Z
	} else {
		b.Max.Z += v.Z
	}
	return b
}

func union(a, b Box) Box {
	return Box{
		Min: Vec3{X: min(a.Min.X, b.Min.X), Y: min(a.Min.Y, b.Min.Y), Z: min(a.Min.Z, b.Min.Z)},
		Max: Vec3{X: max(a.Max.X, b.Max.X), Y: max(a.Max.Y, b.Max.Y), Z: max(a.Max.Z, b.Max.Z)},
	}
}

// within reports whether a lies wholly in b.
func within(a, b Box) bool {
	return a.Min.X >= b.Min.X && a.Max.X <= b.Max.X &&
		a.Min.Y >= b.Min.Y && a.Max.Y <= b.Max.Y &&
		a.Min.Z >= b.Min.Z && a.Max.Z <= b.Max.Z
}

func overlaps(a, b Box) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X &&
		a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y &&
		a.Min.Z < b.Max.Z && b.Min.Z < a.Max.Z
}

// fetchBox is the region MoveCollisionSystem gathers shapes
// for: the swept box, the step-up and step-down regions, and the box with
// 0.2 below (plus the fall) and 0.08 above.
func (b *Body) fetchBox() Box {
	d, step := b.delta, b.MaxAutoStep
	f := expand(b.Box, d)
	f = union(f, expand(expand(b.Box, Vec3{Y: step}), Vec3{X: d.X, Y: step + d.Y, Z: d.Z}))
	down := b.Box
	down.Min.Y -= step * 1.01
	down.Max.Y -= step * 1.01
	f = union(f, expand(down, d))
	tall := b.Box
	tall.Min.Y += -0.2 - abs32(d.Y)
	tall.Max.Y += 0.08
	return union(f, tall)
}

// The depenetration state bits (DepenetrationComponent +0).
const (
	depenHeld   = 1    // kept from being pushed out
	depenAlways = 8    // pushed out whatever the state
	depenOnce   = 2    // pushed out last tick
	depenTwice  = 4    // pushed out two ticks running
	depenToward = 0x10 // the mob moves toward the closest free space
	depenKeep   = depenHeld | depenAlways | depenToward
)

// Depenetration is an actor's depenetration state, as BDS keeps it for every actor that moves through blocks: a mob's
// body and things that are no mob, such as lit TNT and falling blocks. While it allows it, a move pushes the actor out
// of a block box it is less than a block deep in, the shortest way out (x before y before z on a tie); after it was
// pushed out two ticks running it is no longer pushed until a move ends free of every box. Nor is it pushed out while
// it is inside a one-way block (a door or trapdoor), or ever if its kind has always one-way collision. The zero value
// is a new actor's. Runs: the actor's owner.
type Depenetration struct {
	// bits are the state bits above.
	bits uint8
	// oneWay are the boxes of the one-way blocks the actor was found inside (DepenetrationComponent's one-way list).
	oneWay []Box
}

// AlwaysOneWay gives the actor always one-way collision, as BDS gives minecarts, end crystals and armour stands: no
// move pushes it out of a block it is in.
func (d *Depenetration) AlwaysOneWay() { d.bits |= depenHeld }

// InOneWay records that the actor is inside the one-way block whose box, in world space, is b (BDS's entity inside
// step): until it no longer overlaps it (see DropOneWay), no move pushes it out of a block. A box held already is not
// added again.
func (d *Depenetration) InOneWay(b Box) {
	if !slices.Contains(d.oneWay, b) {
		d.oneWay = append(d.oneWay, b)
	}
}

// DropOneWay is UpdateOnewayCollisionsSystem: a one-way block box no longer strictly overlaps (touching drops it)
// stops counting. BDS runs it only for actors that move; one that does not, such as a stuck arrow, keeps them.
func (d *Depenetration) DropOneWay(box Box) {
	d.oneWay = slices.DeleteFunc(d.oneWay, func(s Box) bool { return !overlaps(s, box) })
}

// limit is ConfigureDepenetration's per-axis depth past which a box is ignored: depenEps, or 0 while the state, or
// a one-way block the actor is inside, keeps it from being pushed out, unless the always bit is set.
func (d Depenetration) limit() float32 {
	if d.bits&depenAlways == 0 && (len(d.oneWay) > 0 || d.bits&(depenHeld|depenTwice|depenToward) != 0) {
		return 0
	}
	return depenEps
}

// settle records a move whose push-out depths add up to depth.
func (d *Depenetration) settle(depth float32) {
	switch {
	case depth < clipEps:
		d.bits &= depenKeep
	case d.bits&depenOnce == 0:
		d.bits |= depenOnce
	default:
		d.bits |= depenTwice
	}
}

// Move moves box by delta through the block boxes shapes the way BDS moves an actor that is no mob: y, then x, then z,
// each axis against every box from the last to the first, pushing it out of the boxes it is in as the state allows.
// It returns how far the box went and where it is then; an axis it went less far on than delta hit something.
func (d *Depenetration) Move(box Box, delta Vec3, shapes []Box) (Vec3, Box) {
	e := d.limit()
	steps := [3]Vec3{{Y: delta.Y}, {X: delta.X}, {Z: delta.Z}}
	done, depth, box := sweep(box, steps[:], shapes, Vec3{X: e, Y: e, Z: e})
	d.settle(depth)
	return done, box
}

// FlagPushTowardsClosestSpace is the actor flag that marks mobs pushed out
// of blocks toward the nearest space.
const FlagPushTowardsClosestSpace = 109

// moveCollide is the move pipeline from the block slowdown to the
// velocity reset.
func (b *Body) moveCollide(w World) {
	if b.Slowdown != (Vec3{}) {
		b.delta.X *= b.Slowdown.X
		b.delta.Y *= b.Slowdown.Y
		b.delta.Z *= b.Slowdown.Z
		b.Vel, b.Slowdown = Vec3{}, Vec3{}
	}
	if l2 := b.delta.Z*b.delta.Z + (b.delta.X*b.delta.X + b.delta.Y*b.delta.Y); l2 > maxMove*maxMove {
		// BDS divides by the length, then multiplies: v * (16/l) can round
		// differently.
		l := float32(math.Sqrt(float64(l2)))
		b.delta = Vec3{X: b.delta.X / l * maxMove, Y: b.delta.Y / l * maxMove, Z: b.delta.Z / l * maxMove}
	}
	fetched := b.fetchBox()
	b.gather(w, fetched)
	b.nearUnloaded = false
	if u, ok := w.(UnloadedWorld); ok {
		b.nearUnloaded = u.NearUnloadedChunk()
	}

	b.AutoStepped = false
	b.depen.DropOneWay(b.Box)
	epsv := b.depenLimit()
	start := b.Box
	req := b.delta
	steps := [3]Vec3{{Y: req.Y}, {X: req.X}, {Z: req.Z}}
	done, depth, box := sweep(start, steps[:], b.shapes, epsv)
	if !b.NoBlockCollision && !within(box, fetched) {
		// A block the mob is in pushed it further than it asked to go, past where blocks were
		// looked for: a piston's arm in a narrow chamber pushed one through the wall. No mob got
		// out of 100 such chambers on BDS 1.26.70.
		b.gather(w, union(fetched, box))
		done, depth, box = sweep(start, steps[:], b.shapes, epsv)
	}
	b.Box = box
	b.moveSubBoxes(done)

	if b.Flags.Has(FlagPushTowardsClosestSpace) {
		b.depen.bits |= depenToward
	} else {
		b.depen.bits &^= depenToward
	}
	b.DepenOverride = nil
	b.depen.settle(depth)

	wanted := b.autoStepWanted(req, done)
	// The filter removes CanAlwaysAutoStepFlagComponent each tick; the
	// buoyancy float system adds it back while the mob floats.
	b.CanAlwaysAutoStep = false
	if wanted {
		done = b.autoStep(start, req, done, epsv)
	}
	b.finalize(w, req, done)
}

// gather takes the boxes of the blocks touching area for the sweep, none without block collision.
func (b *Body) gather(w World, area Box) {
	b.shapes = b.shapes[:0]
	if !b.NoBlockCollision {
		b.shapes = w.CollisionBoxes(b.shapes, area)
	}
}

// depenLimit is ConfigureDepenetration: the per-axis depth past which a
// shape is ignored. It is 1, or 0 while the mob is inside a one-way block
// or its state blocks it, unless the always bit is set; the component's
// minimum and the one-tick override raise it.
func (b *Body) depenLimit() Vec3 {
	e := b.depen.limit()
	v := Vec3{X: max(e, b.DepenMin.X), Y: max(e, b.DepenMin.Y), Z: max(e, b.DepenMin.Z)}
	if o := b.DepenOverride; o != nil {
		v = Vec3{X: max(v.X, o.X), Y: max(v.Y, o.Y), Z: max(v.Z, o.Z)}
	}
	return v
}

func (b *Body) moveSubBoxes(v Vec3) {
	for i := range b.SubBoxes {
		b.SubBoxes[i] = offset(b.SubBoxes[i], v)
	}
}

// autoStepWanted is AutoStepFilterSystem: a mob blocked
// sideways steps up when on the ground, landing, able to fly or always
// allowed.
func (b *Body) autoStepWanted(req, done Vec3) bool {
	if b.MaxAutoStep <= 0 || req.X == done.X && req.Z == done.Z {
		return false
	}
	return b.CanFlyAbility || done.Y != req.Y && req.Y < 0 || b.OnGround || b.CanAlwaysAutoStep
}

// autoStep is AutoStepSystem: sweep up by the step height and
// across, then back down, and keep it when it ends free and goes further
// sideways than the plain move.
func (b *Body) autoStep(start Box, req, done, epsv Vec3) Vec3 {
	low := b.low[:0]
	for _, s := range b.shapes {
		if s.Min.Y < start.Max.Y {
			low = append(low, s)
		}
	}
	b.low = low
	steps := [3]Vec3{{Y: b.MaxAutoStep}, {X: req.X}, {Z: req.Z}}
	up, _, box := sweep(start, steps[:], low, epsv)
	down, _, box := sweep(box, []Vec3{{Y: -up.Y}}, low, epsv)
	for _, s := range b.shapes {
		if overlaps(box, s) {
			return done
		}
	}
	t := Vec3{X: up.X + down.X, Y: up.Y + down.Y, Z: up.Z + down.Z}
	if t.X*t.X+t.Z*t.Z <= done.X*done.X+done.Z*done.Z {
		return done
	}
	b.Box = box
	b.moveSubBoxes(Vec3{X: t.X - done.X, Y: t.Y - done.Y, Z: t.Z - done.Z})
	b.AutoStepped = true
	return t
}

// finalize is FinalizeMoveSystem and the velocity resets
// that follow it.
func (b *Body) finalize(w World, req, done Vec3) {
	b.Pos = Vec3{
		X: (b.Box.Min.X + b.Box.Max.X) * 0.5,
		Y: b.Box.Min.Y + b.YOffset,
		Z: (b.Box.Min.Z + b.Box.Max.Z) * 0.5,
	}
	b.done = done
	if !b.NoClip {
		b.HorizontalCollision = [2]bool{abs32(done.X-req.X) > eps, abs32(req.Z-done.Z) > eps}
		b.VerticalCollision = abs32(req.Y-done.Y) > eps
		was := b.OnGround
		b.OnGround = b.VerticalCollision && req.Y < 0 || was && !b.VerticalCollision && req.Y == 0
	}
	fell := b.Vel.Y
	rest, bounce := b.entityRestitution()
	rest, bounce = b.blockRestitution(w, rest, bounce)
	// ResetHorizontalVelocitySystem skips a mob whose shapes came from
	// near an unloaded chunk.
	if b.HorizontalCollision[0] && !b.nearUnloaded {
		b.Vel.X = 0
	}
	if b.HorizontalCollision[1] && !b.nearUnloaded {
		b.Vel.Z = 0
	}
	if b.VerticalCollision {
		b.Vel.Y = 0
	}
	if bounce {
		if b.VerticalCollision && rest.Y != 0 {
			rest.Y += bounceCorrection(fell, done.Y)
		}
		// ApplyRestitutionSystem adds the bounce after the resets.
		b.Vel = Vec3{X: b.Vel.X + rest.X, Y: b.Vel.Y + rest.Y, Z: b.Vel.Z + rest.Z}
	}
}

// bounceGravity is the gravity a bounce is corrected with, whatever pulls the mob: slow
// falling does not change it.
const bounceGravity = 0.08

// bounceCorrection is what a bounce off a floor or ceiling gets on top of its share of the
// speed vy the mob came with: gravity went on while the mob moved the last bit, by moved,
// to what it hit, and a tick's speed does not have that yet. Off a floor it is the speed
// won over that bit, whole whatever the restitution, so a bounce off slime comes back as high
// as the fall began. Off a ceiling two ticks' gravity come with it, less that speed. Measured
// on BDS 1.26.70, to the last digit it shows.
func bounceCorrection(vy, moved float32) float32 {
	won := float32(math.Sqrt(float64(vy*vy+2*bounceGravity*abs32(moved)))) - abs32(vy)
	if vy > 0 {
		return 2*bounceGravity - won
	}
	return won
}

// minBounceFall is the slowest fall that bounces: BDS compares
// |vel.y| >= 0.08000012.
const minBounceFall = 0.08000012

// entityRestitution is ComputeEntityRestitutionSystem: a mob with its own
// restitution attribute bounces back off each side it hit, by that much,
// unless it sneaks or its shapes came from near an unloaded chunk.
func (b *Body) entityRestitution() (Vec3, bool) {
	var r float32
	if b.Attrs.Restitution != nil {
		r = *b.Attrs.Restitution
	}
	if abs32(r) <= eps || b.nearUnloaded {
		return Vec3{}, false
	}
	var v Vec3
	if b.HorizontalCollision[0] {
		v.X = -b.Vel.X * r
	}
	if b.HorizontalCollision[1] {
		v.Z = -b.Vel.Z * r
	}
	if b.VerticalCollision && (b.Vel.Y >= 0 || abs32(b.Vel.Y) >= minBounceFall) {
		v.Y = -b.Vel.Y * r
	}
	if abs32(v.X) < eps && abs32(v.Z) < eps && abs32(v.Y) < eps || b.Flags.Has(FlagSneaking) {
		return Vec3{}, false
	}
	return v, true
}

// blockRestitution is ComputeBlockRestitutionSystem: a mob that lands
// falling fast enough, not sneaking, bounces off the block it landed on.
// A restitution of -1 (no bounce) cancels an upward bounce.
func (b *Body) blockRestitution(w World, rest Vec3, has bool) (Vec3, bool) {
	b.Bounced = false
	if !b.VerticalCollision || b.Flags.Has(FlagSneaking) || b.Vel.Y >= 0 || abs32(b.Vel.Y) < minBounceFall {
		return rest, has
	}
	i, ok := b.landedShape()
	if !ok {
		return rest, has
	}
	s := b.shapes[i]
	p := path.Pos{X: floorInt(s.Min.X), Y: floorInt(s.Min.Y), Z: floorInt(s.Min.Z)}
	r := w.Block(p).Restitution
	if abs32(r) <= eps {
		return rest, has
	}
	if r == -1 && rest.Y > 0 {
		rest.Y = 0
		if abs32(rest.X) < eps && abs32(rest.Z) < eps {
			return Vec3{}, false
		}
		return rest, true
	}
	y := r * -b.Vel.Y
	if !has {
		rest = Vec3{}
	}
	rest.Y = max(y, rest.Y)
	if y > 0 {
		b.Bounced, b.BouncePos = true, p
	}
	return rest, true
}

// landedShape picks the shape the mob landed on, as BDS's collision shapes
// do: of the shapes whose centre is at or below the point 0.2 under the
// feet, the one whose centre is nearest below it, ties going to the one
// nearest the point. The shape must not be empty.
func (b *Body) landedShape() (int, bool) {
	p := Vec3{
		X: (b.Box.Max.X-b.Box.Min.X)*0.5 + b.Box.Min.X,
		Y: b.Box.Min.Y - 0.2,
		Z: (b.Box.Max.Z-b.Box.Min.Z)*0.5 + b.Box.Min.Z,
	}
	best, found := 0, false
	var bestD float32 = math.MaxFloat32
	for i, s := range b.shapes {
		d := p.Y - ((s.Max.Y-s.Min.Y)*0.5 + s.Min.Y)
		if d < 0 {
			continue
		}
		switch {
		case bestD > d:
			best, found, bestD = i, true, d
		case found && d == bestD && centreDist(b.shapes[best], p) > centreDist(s, p):
			best = i
		}
	}
	if !found {
		return 0, false
	}
	s := b.shapes[best]
	return best, s.Min.X < s.Max.X && s.Min.Y < s.Max.Y && s.Min.Z < s.Max.Z
}

// centreDist is the squared distance from p to the centre of s, summed as
// BDS sums it.
func centreDist(s Box, p Vec3) float32 {
	x := (s.Max.X-s.Min.X)*0.5 + s.Min.X - p.X
	y := (s.Max.Y-s.Min.Y)*0.5 + s.Min.Y - p.Y
	z := (s.Max.Z-s.Min.Z)*0.5 + s.Min.Z - p.Z
	return z*z + (x*x + y*y)
}

// fall is BDS's fall distance update.
func (b *Body) fall() {
	b.Landed = false
	switch {
	case b.WasInWater:
		b.FallDistance = 0
	case b.OnGround:
		if b.FallDistance > 0 {
			b.Landed, b.LandedFall = true, b.FallDistance
		}
		b.FallDistance = 0
	case b.done.Y < 0:
		b.FallDistance -= b.done.Y
	default:
		b.FallDistance = 0
	}
}
