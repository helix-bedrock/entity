package state

import (
	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/definition"
)

// FeedItem is one of minecraft:ageable's feed_items.
type FeedItem struct {
	Item
	// Growth is the share of the time as a baby that feeding the item
	// takes off.
	Growth float32
}

// AgeableConfig is minecraft:ageable.
type AgeableConfig struct {
	// Duration is the time as a baby in seconds; -1 never grows up.
	Duration  float32
	FeedItems []FeedItem
	// DropItems are dropped when the mob grows up.
	DropItems []string
	GrowUp    *definition.Trigger
	// InteractFilters must pass, with the player as other, for feeding.
	InteractFilters *definition.Filter
	// TransformToItem is what the fed item turns into; the engine hands it
	// back.
	TransformToItem string
	// PauseGrowthItems pause a growing baby and ResetGrowthItems resume a paused one; both
	// restart its time as a baby. An item in both lists toggles.
	PauseGrowthItems, ResetGrowthItems []string
	// OnPauseGrowth and OnResetGrowth fire on the mob when it is paused or resumed.
	OnPauseGrowth, OnResetGrowth *definition.Trigger
}

// GrowthUse is what using an item on an ageable mob did.
type GrowthUse int

// The uses of an item on an ageable mob.
const (
	// GrowthNone: the mob did not take the item.
	GrowthNone GrowthUse = iota
	// GrowthFed: a feed item moved the age on.
	GrowthFed
	// GrowthPause: a pause item paused growth.
	GrowthPause
	// GrowthReset: a reset item resumed growth.
	GrowthReset
)

// DefaultAgeable is BDS's ageable: 1200 seconds as a baby (BDS 1.21.3).
func DefaultAgeable() AgeableConfig { return AgeableConfig{Duration: 1200} }

// DefaultFeedGrowth is a feed item's growth when it gives none (BDS 1.21.3).
func DefaultFeedGrowth() float32 { return 0.1 }

// Ageable is minecraft:ageable: a baby's age counts up to 0, when the mob
// grows up (BDS 1.21.3).
type Ageable struct {
	cfg    AgeableConfig
	age    int32
	paused bool
}

// NewAgeable makes the component and sets the mob's baby flag, as BDS's
// initialize does: a mob that can grow up starts at minus its time as a
// baby.
func NewAgeable(c AgeableConfig, m Mob) *Ageable {
	a := &Ageable{cfg: c}
	if a.CanGrowUp() {
		a.age = min(-int32(abs32(c.Duration)*ticksPerSecond), 0)
	}
	if m != nil {
		m.SetFlag(behavior.FlagBaby, a.age < 0)
	}
	return a
}

// Config returns the settings.
func (a *Ageable) Config() AgeableConfig { return a.cfg }

// SetConfig changes the settings; the age is kept.
func (a *Ageable) SetConfig(c AgeableConfig) { a.cfg = c }

// Age is the age in ticks: below 0 for a baby.
func (a *Ageable) Age() int32 { return a.age }

// SetAge sets the age, as BDS: never above 0.
func (a *Ageable) SetAge(age int32) { a.age = min(age, 0) }

// Paused reports that growth is paused: the age does not tick (BDS's "GrowthPaused").
func (a *Ageable) Paused() bool { return a.paused }

// SetPaused pauses or resumes growth, as a saved "GrowthPaused" loads.
func (a *Ageable) SetPaused(on bool) { a.paused = on }

// CanGrowUp reports a duration other than -1.
func (a *Ageable) CanGrowUp() bool { return a.cfg.Duration != -1 }

// TicksAsBaby is the duration in ticks.
func (a *Ageable) TicksAsBaby() int32 { return int32(abs32(a.cfg.Duration) * ticksPerSecond) }

// Grower is the optional part of a Mob that is told it grew up: BDS runs the mob's own
// grow-up event (76) there, which gives a goat its horns.
type Grower interface{ GrewUp() }

// Tick ages a baby by one tick. On growing up it clears the baby flag,
// fires grow_up, tells a Grower, and drops drop_items, in BDS 1.26.60's order.
func (a *Ageable) Tick(env *Env) {
	m := env.Self
	if !a.CanGrowUp() || a.paused || a.age >= 0 && !m.Flag(behavior.FlagBaby) {
		return
	}
	next := a.age + 1
	a.SetAge(next)
	if next < 0 {
		return
	}
	m.SetFlag(behavior.FlagBaby, false)
	env.fire(a.cfg.GrowUp, env.tester(m, nil))
	if g, ok := m.(Grower); ok {
		g.GrewUp()
	}
	for _, it := range a.cfg.DropItems {
		m.DropItem(it)
	}
}

// Feed is a player using the item in hand on the mob, as BDS 1.26.60's ageable
// interaction: a growing baby tries pause_growth_items first, a paused one
// reset_growth_items, then feed_items. Pause and reset set the age back to the start of
// the time as a baby, set or clear the pause and fire on_pause_growth or on_reset_growth.
// A feed item moves the age on by its growth share of the time as a baby, also while
// paused. It returns what happened and, for GrowthFed, the feed item used; GrowthNone when
// the mob does not take it (angry, cannot grow up, interact_filters fail, no item matches).
// The engine uses up the item, hands back its result and plays the effects.
func (a *Ageable) Feed(env *Env, player behavior.Actor, h Hand) (GrowthUse, int) {
	m := env.Self
	if h == nil || m.Flag(behavior.FlagAngry) || !a.CanGrowUp() {
		return GrowthNone, -1
	}
	toggle, use, trig := a.cfg.PauseGrowthItems, GrowthPause, a.cfg.OnPauseGrowth
	if a.paused {
		toggle, use, trig = a.cfg.ResetGrowthItems, GrowthReset, a.cfg.OnResetGrowth
	}
	for _, it := range toggle {
		if h.Matches(it) {
			a.age = -a.TicksAsBaby()
			a.paused = use == GrowthPause
			env.fire(trig, env.tester(m, player))
			return use, -1
		}
	}
	if !a.cfg.InteractFilters.Eval(env.tester(m, player)) {
		return GrowthNone, -1
	}
	i := -1
	for j := range a.cfg.FeedItems {
		if h != nil && h.Matches(a.cfg.FeedItems[j].Item.Item) {
			i = j
			break
		}
	}
	if i < 0 {
		return GrowthNone, -1
	}
	a.SetAge(a.age + int32(a.cfg.FeedItems[i].Growth*float32(a.TicksAsBaby())))
	return GrowthFed, i
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
