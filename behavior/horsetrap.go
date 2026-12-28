package behavior

import "math"

// HorseTrapper is the part of the mob skeleton_horse_trap needs on top of
// Mob.
type HorseTrapper interface {
	Mob
	// Remove takes the mob out of the world.
	Remove()
	// SpringTrap strikes the mob with lightning that hurts nothing, and has
	// the horses and riders of the trap appear around the player.
	SpringTrap(player ID)
}

// SkeletonHorseTrapConfig is the JSON of
// minecraft:behavior.skeleton_horse_trap.
type SkeletonHorseTrapConfig struct {
	// Duration is in seconds.
	Duration     float32 `json:"duration"`
	WithinRadius float32 `json:"within_radius"`
}

// DefaultSkeletonHorseTrap returns the goal's BDS defaults (TypeSchema).
func DefaultSkeletonHorseTrap() SkeletonHorseTrapConfig {
	return SkeletonHorseTrapConfig{Duration: 1}
}

// SkeletonHorseTrap is SkeletonHorseTrapGoal: the trap horse waits for a
// player, calls down lightning and turns into armed skeleton riders.
type SkeletonHorseTrap struct {
	base
	m       HorseTrapper
	cfg     SkeletonHorseTrapConfig
	timer   int32
	players []Actor
}

// NewSkeletonHorseTrap makes the goal. It has no control
// flags.
func NewSkeletonHorseTrap(w World, m HorseTrapper, c SkeletonHorseTrapConfig) *SkeletonHorseTrap {
	return &SkeletonHorseTrap{base: base{mob: m, world: w}, m: m, cfg: c, timer: int32(c.Duration * ticksPerSecond)}
}

// nearest is the nearest living player closer than within_radius (any
// distance when it is negative).
func (g *SkeletonHorseTrap) nearest() Actor {
	r2 := float32(math.MaxFloat32)
	if r := g.cfg.WithinRadius; r >= 0 {
		r2 = r * r
	}
	best := float32(math.MaxFloat32)
	var near Actor
	g.players = g.world.Players(g.players[:0])
	defer clear(g.players) // drop the entities so removed ones are not kept alive
	p := g.m.Pos()
	for _, a := range g.players {
		if !a.Alive() {
			continue
		}
		if d := dist2(a.Pos(), p); r2 > d && best > d {
			best, near = d, a
		}
	}
	return near
}

// CanUse implements goal.Goal: each call counts the trap down;
// once it runs out the trap horse is removed.
func (g *SkeletonHorseTrap) CanUse() bool {
	t := g.timer
	g.timer--
	if t <= 0 {
		g.m.Remove()
		return false
	}
	return g.nearest() != nil
}

// CanContinueToUse implements goal.Goal: BDS asks canUse again.
func (g *SkeletonHorseTrap) CanContinueToUse() bool { return g.CanUse() }

// Tick implements goal.Goal: the trap springs, and its horse is gone.
func (g *SkeletonHorseTrap) Tick() {
	player := NoID
	if p := g.nearest(); p != nil {
		player = p.ID()
	}
	g.m.SpringTrap(player)
	g.m.Remove()
}

// The base Goal methods SkeletonHorseTrap keeps (start and stop are no-ops).

// Start implements goal.Goal.
func (g *SkeletonHorseTrap) Start() {}

// Stop implements goal.Goal.
func (g *SkeletonHorseTrap) Stop() {}
