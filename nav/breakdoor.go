package nav

import "github.com/helix-bedrock/entity/path"

// The actor flags the break_door annotation reads and writes.
const (
	// ActorDoorBreaker is set while the mob has minecraft:annotation.break_door.
	ActorDoorBreaker = 79
	// ActorBreakingObstruction is set while the mob is breaking a door.
	ActorBreakingObstruction = 80
)

// crackFull is the crack progress the crack speed fills over the break time.
const crackFull = 65535

// DefaultBreakDoors returns BDS's settings for the component: 12 seconds on
// hard, knocking one tick in 20, a remembered door cracked again one tick in
// 7, and level events 3600, 3601 and 1010.
func DefaultBreakDoors() BreakDoors {
	return BreakDoors{
		MinDifficulty: 3, BreakTime: 240, KnockChance: 20, RetryChance: 7,
		CrackEvent: 3600, CrackStopEvent: 3601, KnockEvent: 1010,
	}
}

// DoorBreakHost is the engine side of the break_door annotation's system.
// Its calls happen from the mob's tick; the engine may apply them later in
// the tick.
type DoorBreakHost interface {
	// TargetID is the unique ID of the mob's target while it is alive and
	// not removed, or -1.
	TargetID() int64
	// Collided reports whether the mob's last move hit a block on any axis
	// (BDS's collision flag).
	Collided() bool
	// RandomInt returns a number in [0, n) from the level's random.
	RandomInt(n int32) int32
	// LevelEvent broadcasts a level event at p with data.
	LevelEvent(id int32, p path.Vec3, data int32)
	// MayBreakDoor is the before-break event plugins and scripts may refuse;
	// true lets the mob start breaking the door at p.
	MayBreakDoor(p path.Pos) bool
	// BreakDoor sets the door block at p to air as the mob, with no drops,
	// and broadcasts the door break (1012) and block destroy (2021) events
	// at centre, the destroy event with the broken block.
	BreakDoor(p path.Pos, centre path.Vec3)
}

// DoorBreaking is BDS's BreakDoorAnnotationComponent and its system: the
// minecraft:annotation.break_door component. It needs no goal slot: while the
// mob stays on one path node that is a closed door in its way, it starts
// cracking the door and, after BreakTime ticks of bumping into it, breaks it
// and moves its path on. Mobs with it have actor flag 79 (DoorBreaker) set,
// which the pathfinder (path.Settings.DoorBreaker) and path following
// (Mob.BreakDoors) read, and which keeps the door goals off.
//
// Runs: the mob's tick, like its navigation.
type DoorBreaking struct {
	cfg    BreakDoors
	target int64
	timer  int32
	door   path.Pos
	// hasDoor is set once a door to break was found.
	hasDoor bool
	// lastIndex is the path index of the last tick; -1 for none.
	lastIndex int
}

// NewDoorBreaking makes the component with c.
func NewDoorBreaking(c BreakDoors) *DoorBreaking {
	return &DoorBreaking{cfg: c, target: -1, lastIndex: -1}
}

// Config returns the component's numbers.
func (b *DoorBreaking) Config() BreakDoors { return b.cfg }

// SetConfig changes the component's numbers, from the mob's tick.
func (b *DoorBreaking) SetConfig(c BreakDoors) { b.cfg = c }

// Door returns the door being broken, if there is one.
func (b *DoorBreaking) Door() (path.Pos, bool) { return b.door, b.hasDoor }

// Tick is the system's tick for one mob. BDS runs it only for a mob that is
// not removed; the caller checks that. m.Actor must be set.
//
// BDS quirks kept: the mob acts only on the second tick on the same path
// node; a remembered door restarts its crack one tick in RetryChance;
// the crack starts without the collision check, which only gates the timer;
// the timer counts to BreakTime and breaks on the tick after.
func (b *DoorBreaking) Tick(w World, m *Mob, n *Navigation, h DoorBreakHost) {
	if m.Actor == nil || !m.Actor.Flag(ActorDoorBreaker) {
		return
	}
	if n == nil || n.path == nil || n.index >= len(n.path.Points) || !b.mayBreak(w, m, n) {
		b.Reset(m, h)
		return
	}
	if t := h.TargetID(); t != b.target {
		b.stopCrack(m, h)
		b.target = t
	}
	if n.index < b.lastIndex || b.lastIndex >= len(n.path.Points) {
		b.Reset(m, h)
	}
	if n.index != b.lastIndex {
		b.lastIndex = n.index
		return
	}
	at := n.path.Points[min(n.index, len(n.path.Points)-1)].Pos
	if m.Actor.Flag(ActorBreakingObstruction) {
		b.breaking(m, n, h)
		return
	}
	if b.hasDoor {
		if h.RandomInt(b.cfg.RetryChance) != 0 {
			return
		}
	} else {
		if w.Info(w.Block(at)).Props&path.PropDoor == 0 {
			return
		}
		last := n.index+1 == len(n.path.Points)
		if !passDoor(w, m, n.path, n.index) && (!last || !clearOf(m, at)) {
			return
		}
		b.door, b.hasDoor = at, true
	}
	if !h.MayBreakDoor(b.door) {
		return
	}
	h.LevelEvent(b.cfg.CrackEvent, b.centre(), crackSpeed(b.cfg.BreakTime))
	m.Actor.SetFlag(ActorBreakingObstruction, true)
}

// breaking is a tick while the door cracks: bumping into it counts the timer
// up (knocking now and then) until the door breaks; not touching anything
// stops the crack.
func (b *DoorBreaking) breaking(m *Mob, n *Navigation, h DoorBreakHost) {
	if !h.Collided() {
		b.stopCrack(m, h)
		return
	}
	c := b.centre()
	if h.RandomInt(b.cfg.KnockChance) == 0 {
		h.LevelEvent(b.cfg.KnockEvent, c, 0)
	}
	if b.timer < b.cfg.BreakTime {
		b.timer++
		return
	}
	h.BreakDoor(b.door, c)
	b.timer = 0
	n.index++
	b.hasDoor = false
	m.Actor.SetFlag(ActorBreakingObstruction, false)
}

// mayBreak is BDS's precondition: the difficulty is high enough, mob
// griefing is on and the node's block is not an iron door.
func (b *DoorBreaking) mayBreak(w World, m *Mob, n *Navigation) bool {
	at := n.path.Points[min(n.index, len(n.path.Points)-1)].Pos
	return m.Difficulty >= b.cfg.MinDifficulty && m.MobGriefing && w.Info(w.Block(at)).Kind != path.KindIronDoor
}

// stopCrack ends a crack in progress and zeroes the timer.
func (b *DoorBreaking) stopCrack(m *Mob, h DoorBreakHost) {
	if m.Actor != nil && m.Actor.Flag(ActorBreakingObstruction) {
		h.LevelEvent(b.cfg.CrackStopEvent, b.centre(), 0)
		m.Actor.SetFlag(ActorBreakingObstruction, false)
	}
	b.timer = 0
}

// Reset forgets the door, stopping its crack, as BDS does when the mob has
// no path or may not break it.
func (b *DoorBreaking) Reset(m *Mob, h DoorBreakHost) {
	if b.hasDoor {
		b.stopCrack(m, h)
		b.hasDoor = false
	}
	b.timer, b.lastIndex, b.target = 0, -1, -1
}

// centre is the door block's centre, where BDS plays the door events.
func (b *DoorBreaking) centre() path.Vec3 {
	return path.Vec3{X: float32(b.door.X) + 0.5, Y: float32(b.door.Y) + 0.5, Z: float32(b.door.Z) + 0.5}
}

// crackSpeed is the crack event's data: floor(65535 / breakTime), 0 for no
// break time.
func crackSpeed(breakTime int32) int32 {
	if breakTime <= 0 {
		return 0
	}
	return crackFull / breakTime
}
