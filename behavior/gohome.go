package behavior

import (
	"math"

	"github.com/helix-bedrock/entity/definition"
)

// GoHomeConfig is the JSON of minecraft:behavior.go_home.
type GoHomeConfig struct {
	SpeedMultiplier float32 `json:"speed_multiplier"`
	// Interval is the 1 in n chance per tick to start; 0 never starts.
	Interval   int32   `json:"interval"`
	GoalRadius float32 `json:"goal_radius"`
	// CalculateNewPathRadius is how near the end of a path the mob must be
	// before the goal checks where the path ends.
	CalculateNewPathRadius float32               `json:"calculate_new_path_radius"`
	OnHome                 []*definition.Trigger `json:"-"`
	OnFailed               []*definition.Trigger `json:"-"`
}

// DefaultGoHome returns the goal's BDS defaults (TypeSchema).
func DefaultGoHome() GoHomeConfig {
	return GoHomeConfig{SpeedMultiplier: 1, Interval: 120, GoalRadius: 0.5, CalculateNewPathRadius: 2}
}

// HomeHolder is an optional part of the mob for go_home: whether it has the
// minecraft:home component at all. Without it the goal never runs; with it
// but no home in the mob's dimension (none set, or in another dimension),
// the goal fires on_failed, as BDS's canUse does: a homeless bee looks for
// any hive. A mob that does not implement it is taken to have one.
type HomeHolder interface {
	HasHomeComponent() bool
}

// GoHome is GoHomeGoal: a mob with a home (a bee's hive) walks back to
// it.
type GoHome struct {
	base
	cfg     GoHomeConfig
	radius2 float32
	lastEnd Pos
}

// NewGoHome makes the goal.
func NewGoHome(w World, m Mob, c GoHomeConfig) *GoHome {
	return &GoHome{base: base{mob: m, world: w, flags: flagsMoveLook}, cfg: c, radius2: c.GoalRadius * c.GoalRadius}
}

// fire runs a trigger list with the home block as the block subject.
func (g *GoHome) fire(list []*definition.Trigger) {
	h, _, _ := g.mob.Home()
	fireTriggers(g.mob, list, h)
}

// homeDist2 is the squared distance from the mob to the home block's
// middle.
func (g *GoHome) homeDist2(h Pos) float32 {
	return dist2(Vec3{X: float32(h.X) + 0.5, Y: float32(h.Y) + 0.5, Z: float32(h.Z) + 0.5}, g.mob.Pos())
}

// hasHome reports that the mob has the minecraft:home component.
func (g *GoHome) hasHome() bool {
	h, ok := g.mob.(HomeHolder)
	return !ok || h.HasHomeComponent()
}

// CanUse implements goal.Goal, matching BDS 1.26.60's canUse: no home
// component, never; then the interval roll; then a home in the mob's
// dimension within its follow range runs the goal, and anything else
// (no home, another dimension, too far) fires on_failed.
func (g *GoHome) CanUse() bool {
	if !g.hasHome() || g.mob.Nav() == nil {
		return false
	}
	if g.cfg.Interval != 0 && g.world.Random().NextInt(g.cfg.Interval) != 0 {
		return false
	}
	fr := g.mob.FollowRange()
	if h, _, ok := g.mob.Home(); ok && g.homeDist2(h) <= fr*fr {
		return true
	}
	g.fire(g.cfg.OnFailed)
	return false
}

// CanContinueToUse implements goal.Goal.
func (g *GoHome) CanContinueToUse() bool {
	h, _, ok := g.mob.Home()
	if !ok || g.mob.Nav() == nil {
		return false
	}
	return g.radius2 < g.homeDist2(h)
}

func (g *GoHome) walk() {
	if h, _, ok := g.mob.Home(); ok {
		if n := g.mob.Nav(); n != nil {
			n.MoveTo(vecOf(h), g.cfg.SpeedMultiplier)
		}
	}
}

// Start implements goal.Goal.
func (g *GoHome) Start() {
	g.walk()
	g.lastEnd = Pos{X: math.MinInt32, Y: math.MinInt32, Z: math.MinInt32}
}

// Stop implements goal.Goal.
func (g *GoHome) Stop() {
	if h, _, ok := g.mob.Home(); ok && g.radius2 >= g.homeDist2(h) {
		g.fire(g.cfg.OnHome)
	}
}

// Tick implements goal.Goal: within
// calculate_new_path_radius of the end of a path that does not reach home,
// a new path to a new end is tried; the same end twice fails.
func (g *GoHome) Tick() {
	n := g.mob.Nav()
	if n == nil {
		return
	}
	end, ok := n.PathEnd()
	if !ok {
		g.walk()
		return
	}
	if !n.Done() && !pathNear(g.mob, g.cfg.CalculateNewPathRadius) {
		return
	}
	h, _, _ := g.mob.Home()
	switch end {
	case h:
	case g.lastEnd:
		g.fire(g.cfg.OnFailed)
	default:
		g.lastEnd = end
		g.walk()
	}
}
