package behavior

// The follow_flock numbers.
const (
	// flockWait is how many tests follow_flock lets pass between two looks
	// for a flock.
	flockWait = 2
	// flockHurry is how much faster a mob far from its flock's middle swims,
	// and the most the flock's pull may speed it up.
	flockHurry = 2
	// flockBlend is how far the motion turns toward the flock each tick.
	flockBlend = 0.22
)

// FollowFlockConfig is the settings of minecraft:behavior.follow_flock, which
// BDS gives fish in code.
type FollowFlockConfig struct {
	// SpeedMultiplier is the length of the pull in blocks a tick.
	SpeedMultiplier float32 `json:"speed_multiplier"`
}

// DefaultFollowFlock returns the goal's defaults.
func DefaultFollowFlock() FollowFlockConfig { return FollowFlockConfig{SpeedMultiplier: 1} }

// FlockFollower is the part of the mob follow_flock needs on top of Mob: its
// minecraft:flocking state and its move control.
type FlockFollower interface {
	Mob
	// CanJoinFlock reports a flock around the mob could join or start; false
	// without minecraft:flocking.
	CanJoinFlock() bool
	// JoinFlock puts the mob into that flock, LeaveFlock takes it out.
	JoinFlock()
	LeaveFlock()
	// FollowsFlock reports that the mob is in a flock it does not lead.
	FollowsFlock() bool
	// FlockPull is the way the flock pulls the mob, of length 1 or 0, and
	// whether it must hurry; ok is false while the flock heads nowhere.
	FlockPull() (dir Vec3, hurry, ok bool)
	// SetMoveWanted gives the move control a wanted position and speed;
	// MoveSpeed is the speed it was last given.
	SetMoveWanted(p Vec3, speed float32)
	MoveSpeed() float32
}

// FollowFlock is BDS's follow flock goal: a fish joins a flock of its kind and
// swims where the flock pulls it.
type FollowFlock struct {
	base
	m     FlockFollower
	cfg   FollowFlockConfig
	waits int32
}

// NewFollowFlock makes the goal.
func NewFollowFlock(w World, m FlockFollower, c FollowFlockConfig) *FollowFlock {
	return &FollowFlock{base: base{mob: m, world: w, flags: flagsMoveLook}, m: m, cfg: c}
}

// CanUse implements goal.Goal.
func (g *FollowFlock) CanUse() bool {
	g.waits++
	if g.waits <= flockWait {
		return false
	}
	g.waits = 0
	return !g.m.OnGround() && g.m.CanJoinFlock()
}

// CanContinueToUse implements goal.Goal.
func (g *FollowFlock) CanContinueToUse() bool { return g.m.FollowsFlock() && !g.m.OnGround() }

// Start implements goal.Goal.
func (g *FollowFlock) Start() {
	g.m.JoinFlock()
	if n := g.m.Nav(); n != nil {
		n.Stop()
		n.SetSpeed(g.cfg.SpeedMultiplier)
	}
}

// Stop implements goal.Goal.
func (g *FollowFlock) Stop() { g.m.LeaveFlock() }

// Tick implements goal.Goal.
func (g *FollowFlock) Tick() {
	dir, hurry, ok := g.m.FlockPull()
	if !ok {
		return
	}
	most := g.cfg.SpeedMultiplier * flockHurry
	s := g.cfg.SpeedMultiplier * g.m.MoveSpeed()
	if hurry {
		s *= flockHurry
	}
	v := scale(dir, min(s, most))
	d := g.m.Velocity()
	g.m.SetMoveWanted(add(add(g.m.Pos(), d), scale(sub(v, d), flockBlend)), 1)
}
