package behavior

import (
	"math"

	"github.com/helix-bedrock/entity/path"
)

// The river_following numbers.
const (
	riverSideRay  = 1.5  // the rays 15 degrees to each side are this much shorter
	riverPush     = 1.2  // how hard a wall beside the mob pushes it away
	riverLift     = 0.5  // how hard the floor close below lifts it
	riverSink     = 0.25 // how much air above its head sends it down
	riverMaxTurn  = 45   // degrees of yaw per tick
	riverTurnBack = 2    // a chosen way out counts twice
)

// RiverFollowingConfig is the settings of minecraft:river_following, which BDS
// gives salmon in code.
type RiverFollowingConfig struct {
	// Speed is how far the mob swims in a tick, LookAhead how far it looks
	// for walls.
	Speed     float32 `json:"speed_multiplier"`
	LookAhead float32 `json:"look_ahead"`
}

// DefaultRiverFollowing returns the salmon's settings.
func DefaultRiverFollowing() RiverFollowingConfig {
	return RiverFollowingConfig{Speed: 0.14, LookAhead: 2}
}

// RiverFollower is the part of the mob river_following needs on top of Mob:
// its rotation and its minecraft:flocking state.
type RiverFollower interface {
	SwimWanderer
	// SetVelocity replaces the mob's velocity.
	SetVelocity(v Vec3)
	// InOcean reports the mob in an ocean biome.
	InOcean() bool
	// Flocks reports a mob with minecraft:flocking, InFlock one that is in a
	// flock, FollowsFlock one in a flock it does not lead.
	Flocks() bool
	InFlock() bool
	FollowsFlock() bool
	// LeadFlock makes the flock the mob leads head along dir; nothing when
	// it leads none.
	LeadFlock(dir Vec3)
	// FlockHurry reports that the mob must swim twice as fast to keep up
	// with its flock.
	FlockHurry() bool
}

// RiverFollowing is BDS's river following goal: outside of oceans a mob swims
// straight on, turns by eighths at the banks and leads its flock along.
// Without minecraft:flocking it stays where it is.
type RiverFollowing struct {
	base
	m   RiverFollower
	cfg RiverFollowingConfig
}

// NewRiverFollowing makes the goal.
func NewRiverFollowing(w World, m RiverFollower, c RiverFollowingConfig) *RiverFollowing {
	return &RiverFollowing{base: base{mob: m, world: w, flags: flagsMoveLook}, m: m, cfg: c}
}

// CanUse implements goal.Goal.
func (g *RiverFollowing) CanUse() bool {
	return g.m.Nav() != nil && !g.m.InOcean() && swimming(g.m)
}

// CanContinueToUse implements goal.Goal. BDS asks for the ocean here, so the
// goal ends each tick and starts again when no other goal takes its place.
func (g *RiverFollowing) CanContinueToUse() bool { return g.m.InOcean() }

// Start implements goal.Goal.
func (g *RiverFollowing) Start() {
	if n := g.m.Nav(); n != nil {
		n.SetFlags(n.Flags() | navHeld)
		n.Stop()
	}
}

// Stop implements goal.Goal.
func (g *RiverFollowing) Stop() {
	if n := g.m.Nav(); n != nil {
		n.SetFlags(n.Flags() &^ navHeld)
	}
}

// Tick implements goal.Goal.
func (g *RiverFollowing) Tick() {
	m := g.m
	if !m.Flocks() {
		return
	}
	d := g.steer()
	m.LeadFlock(d)
	if m.FollowsFlock() {
		return
	}
	s := g.cfg.Speed
	if m.FlockHurry() {
		s *= flockHurry
	}
	want := float32(math.Atan2(float64(d.X), float64(d.Z))) * -degPerRad
	m.SetYaw(approachDegrees(m.Yaw(), want, riverMaxTurn))
	m.SetVelocity(scale(normalize(d), s))
}

// steer is where the mob heads: along its view or the clearest way out when a
// block is ahead, away from walls beside and a floor below it.
func (g *RiverFollowing) steer() Vec3 {
	m := g.m
	p := m.Pos()
	pitch, _ := m.HeadRotation()
	view := viewAlong(pitch, m.Yaw())
	d, l := view, g.cfg.LookAhead
	left, right := turned(view, swimSideCos, swimSideSin), turned(view, swimSideCos, -swimSideSin)
	if !g.open(p, d, l) || !g.open(p, left, l-riverSideRay) || !g.open(p, right, l-riverSideRay) {
		d = g.wayOut(p, view)
	}
	for _, side := range [...]Vec3{turned(view, 0, 1), turned(view, 0, -1)} {
		if _, hit := g.world.Clip(p, add(p, scale(side, l))); hit {
			d = sub(d, scale(normalize(side), riverPush))
		}
	}
	if _, hit := g.world.Clip(p, Vec3{X: p.X, Y: p.Y - l, Z: p.Z}); hit {
		d.Y += riverLift
	}
	above := blockOf(p)
	above.Y++
	if !m.InFlock() && g.world.Block(above).Material == path.MaterialAir {
		d.Y -= riverSink
	}
	return d
}

// open reports no block within l along dir, and water at its end.
func (g *RiverFollowing) open(p, dir Vec3, l float32) bool {
	end := add(p, scale(dir, l))
	_, hit := g.world.Clip(p, end)
	return !hit && g.world.LiquidMaterial(blockOf(end)) == path.MaterialWater
}

// wayOut is the open one of the eight flat directions closest to the view, or
// the way back when all are blocked.
func (g *RiverFollowing) wayOut(p, view Vec3) Vec3 {
	best := Vec3{}
	angle := float32(math.MaxFloat32)
	for x := float32(-1); x <= 1; x++ {
		for z := float32(-1); z <= 1; z++ {
			if x == 0 && z == 0 {
				continue
			}
			dir := normalize(Vec3{X: x, Z: z})
			if !g.open(p, dir, g.cfg.LookAhead) {
				continue
			}
			if a := float32(math.Acos(float64(dir.X*view.X + dir.Z*view.Z))); a < angle {
				best, angle = dir, a
			}
		}
	}
	if best == (Vec3{}) {
		return scale(view, -1)
	}
	return scale(best, riverTurnBack)
}

// turned is v turned around the vertical by the angle with this cosine and
// sine, flat.
func turned(v Vec3, cos, sin float32) Vec3 {
	return Vec3{X: cos*v.X + sin*v.Z, Z: cos*v.Z - sin*v.X}
}
