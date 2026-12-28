package behavior

// AvoidType is one entry of avoid_mob_type's entity_types.
type AvoidType struct {
	Filters     Filter
	WalkSpeed   float32 `json:"walk_speed_multiplier"`
	SprintSpeed float32 `json:"sprint_speed_multiplier"`
	// CheckOutnumbered skips entities whose group is no larger than the mob's
	// (check_if_outnumbered).
	CheckOutnumbered bool `json:"check_if_outnumbered"`
}

// AvoidConfig is the JSON of minecraft:behavior.avoid_mob_type.
type AvoidConfig struct {
	Types            []AvoidType
	IgnoreVisibility bool    `json:"ignore_visibility"`
	RemoveTarget     bool    `json:"remove_target"`
	H                int32   `json:"avoid_target_xz"`
	V                int32   `json:"avoid_target_y"`
	MaxDist          float32 `json:"max_dist"`
	MaxFlee          float32 `json:"max_flee"`
	// ProbabilityPerStrength is the flee chance per point of strength.
	ProbabilityPerStrength float32 `json:"probability_per_strength"`
	SprintDistance         float32 `json:"sprint_distance"`
	Sound                  int
	SoundInterval          Range[float32]
	OnEscape               string
}

// DefaultAvoid returns the goal's BDS defaults (the avoid_mob_type schema).
func DefaultAvoid() AvoidConfig {
	return AvoidConfig{H: 16, V: 7, MaxDist: 3, MaxFlee: 10, ProbabilityPerStrength: 1, SprintDistance: 7, Sound: NoSound}
}

// DefaultAvoidType returns an entry's BDS defaults.
func DefaultAvoidType() AvoidType {
	return AvoidType{WalkSpeed: 1, SprintSpeed: 1}
}

// Avoider is optional on mobs and entities: the strength and group size
// the avoid goal reads. The strength is the threat's (a llama's for a
// wolf); an entity without it has no strength and is a group of 1.
type Avoider interface {
	// Strength is the strength component's value, ok false without one.
	Strength() (v int32, ok bool)
	// GroupSize is the last count of minecraft:group_size, 1 without it.
	GroupSize() int32
}

// CanSeer is optional on the mob: the line of sight test.
type CanSeer interface {
	CanSee(a Actor) bool
}

// Avoid is AvoidMobTypeGoal (BDS 1.26.60 canUse, canContinueToUse,
// start, stop, tick, the search,
// the flee): the mob runs from the nearest entity that
// matches its first matching entry.
type Avoid struct {
	base
	cfg         AvoidConfig
	sprint2     float32
	walk        float32
	sprintSpeed float32
	threat      ID
	pos         Vec3
	nextSound   uint64
	buf         []Actor
	sorted      []near
}

// NewAvoid makes the goal.
func NewAvoid(w World, m Mob, c AvoidConfig) *Avoid {
	return &Avoid{base: base{mob: m, world: w, flags: flagsMove}, cfg: c, sprint2: c.SprintDistance * c.SprintDistance, walk: 1, sprintSpeed: 1, threat: NoID}
}

// groupSize is the size of an entity's group.
func groupSize(a any) int32 {
	if v, ok := a.(Avoider); ok {
		return v.GroupSize()
	}
	return 1
}

// find is the entity search: entries in order, and in each the nearest
// entity that passes.
func (g *Avoid) find(r float32) Actor {
	b := g.mob.Box()
	b.Min = Vec3{X: b.Min.X - r, Y: b.Min.Y - r, Z: b.Min.Z - r}
	b.Max = Vec3{X: b.Max.X + r, Y: b.Max.Y + r, Z: b.Max.Z + r}
	g.buf = g.world.Entities(g.buf[:0], g.mob.ID(), b)
	p := g.mob.Pos()
	g.sorted = g.sorted[:0]
	for _, e := range g.buf {
		g.sorted = append(g.sorted, near{a: e, d2: dist2(p, e.Pos())})
	}
	clear(g.buf)
	sortNear(g.sorted)
	defer clear(g.sorted)
	for i := range g.cfg.Types {
		t := &g.cfg.Types[i]
		for _, c := range g.sorted {
			if g.avoids(t, c.a) {
				g.walk, g.sprintSpeed = t.WalkSpeed, t.SprintSpeed
				return c.a
			}
		}
	}
	return nil
}

// avoids is the per-entity test of the search: alive in the world with
// health, not in creative, pickable, a mob, not invisible, the entry's
// filters, and check_if_outnumbered.
func (g *Avoid) avoids(t *AvoidType, e Actor) bool {
	if e.Removed() || !e.HasHealth() {
		return false
	}
	if m := e.GameMode(); m == GameModeCreative || m == GameModeDefault && g.world.DefaultGameMode() == GameModeCreative {
		return false
	}
	if !e.Pickable() || !e.IsMob() || e.Flag(flagInvisible) {
		return false
	}
	if t.Filters != nil && !t.Filters(g.mob, e) {
		return false
	}
	if t.CheckOutnumbered && groupSize(g.mob) >= groupSize(e) {
		return false
	}
	return true
}

// flee picks the flee position from e and makes the path to it, without
// following it: start does that.
func (g *Avoid) flee(e Actor) bool {
	if e == nil || e.Removed() {
		return g.no("nothing to avoid near")
	}
	g.threat = e.ID()
	if !g.cfg.IgnoreVisibility {
		if e.IsPlayer() && spectator(g.world, e) {
			return g.no("threat is a spectator")
		}
		if s, ok := g.mob.(CanSeer); ok && !s.CanSee(e) {
			return g.no("cannot see threat")
		}
	}
	n := g.mob.Nav()
	from := e.Pos()
	p, ok := awayPos(g.world, g.mob, g.cfg.H, g.cfg.V, from, true)
	if !ok {
		if n != nil {
			return g.no("no position away from threat")
		}
		// Without navigation BDS mirrors the threat through the mob.
		mp := g.mob.Pos()
		p = Vec3{X: (mp.X-from.X)*2 + mp.X, Y: (mp.Y-from.Y)*2 + mp.Y, Z: (mp.Z-from.Z)*2 + mp.Z}
	}
	g.pos = p
	if dist2(from, g.mob.Pos()) > dist2(from, p) {
		return g.no("flee position nearer the threat")
	}
	if !g.strongEnough(e) {
		return false
	}
	if n == nil {
		return true
	}
	_, ok = n.PathToPoint(p)
	return ok
}

// strongEnough is the strength roll: below probability_per_strength 1 a
// threat with strength scares the mob only when its strength reaches a
// roll of the level's Random below 1/probability.
func (g *Avoid) strongEnough(e Actor) bool {
	s, ok := e.(Avoider)
	if !ok || g.cfg.ProbabilityPerStrength >= 1 {
		return true
	}
	v, has := s.Strength()
	if !has || v <= 0 {
		return true
	}
	k := int32(0)
	if g.cfg.ProbabilityPerStrength > 0 {
		k = int32(1 / g.cfg.ProbabilityPerStrength)
	}
	return v >= g.world.Random().NextInt(k)
}

// CanUse implements goal.Goal.
func (g *Avoid) CanUse() bool { return g.flee(g.find(g.cfg.MaxDist)) }

// CanContinueToUse implements goal.Goal. With the path done BDS runs the
// flee again, which makes a new path but does not follow it, so the mob
// stays put while the threat is within max_flee and a flee is possible.
func (g *Avoid) CanContinueToUse() bool {
	e := g.find(g.cfg.MaxFlee)
	if e == nil {
		return false
	}
	n := g.mob.Nav()
	if n == nil || !n.Done() {
		return true
	}
	return g.flee(e)
}

// Start implements goal.Goal.
func (g *Avoid) Start() {
	if g.cfg.RemoveTarget {
		g.mob.SetTarget(NoID)
	}
	// Without navigation the move control flies or glides straight to the flee position.
	if n := g.mob.Nav(); n != nil {
		n.MoveTo(g.pos, g.walk)
	} else {
		g.mob.SetMoveWanted(g.pos, g.walk)
	}
	g.mob.SetFlag(FlagAvoidingMobs, true)
}

// Stop implements goal.Goal.
func (g *Avoid) Stop() {
	if n := g.mob.Nav(); n != nil {
		n.SetSpeed(g.walk)
	}
	if e := g.find(g.cfg.MaxDist); (e == nil || e.Removed()) && g.cfg.OnEscape != "" {
		g.mob.Event(g.cfg.OnEscape, g.mob.ID())
	}
	g.threat = NoID
	g.mob.SetFlag(FlagAvoidingMobs, false)
}

// Tick implements goal.Goal.
func (g *Avoid) Tick() {
	e := g.actor(g.threat)
	if e == nil || e.Removed() {
		return
	}
	s := g.sprintSpeed
	if g.sprint2 <= dist2(g.mob.Pos(), e.Pos()) {
		s = g.walk
	}
	if n := g.mob.Nav(); n != nil {
		n.SetSpeed(s)
	}
	playSoundFrom(g.world.ThreadRandom(), g.mob, g.cfg.Sound, g.cfg.SoundInterval, g.world.CurrentTick(), &g.nextSound)
}
