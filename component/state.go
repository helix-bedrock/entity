package component

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/state"
)

// The state component names.
const (
	AgeableName   = componentname.Ageable
	BreedableName = componentname.Breedable
	OffspringName = componentname.Offspring
	TameableName  = componentname.Tameable
	TamemountName = componentname.Tamemount
	AngryName     = componentname.Angry
	HealableName  = componentname.Healable
	DespawnName   = componentname.Despawn
)

// States makes a mob's state components from its components. A component
// whose JSON is the same in prevComps keeps its state from prev, so an
// unrelated group change does not reset a baby's age or a mount's temper,
// unless c.Readded reports that an event added its group again: BDS sets
// every component of an added group up afresh. It also sets the flags of the flag
// components the mob gained or lost. env.Self gets the baby flag of a new
// ageable component and env.World draws the starting tempers and timers.
func States(c Context, env *state.Env, prev *state.Set, prevComps, comps definition.Group) (*state.Set, []error) {
	var errs []error
	c.warn = func(e error) { errs = append(errs, e) }
	if prev == nil {
		prev = &state.Set{}
	}
	unchanged := func(names ...string) bool {
		for _, n := range names {
			old, ok := prevComps[n]
			now, ok2 := comps[n]
			if ok != ok2 || string(old) != string(now) {
				return false
			}
		}
		return true
	}
	same := func(names ...string) bool {
		return !(c.Readded != nil && slices.ContainsFunc(names, c.Readded)) && unchanged(names...)
	}
	read := func(name string) (Object, bool) {
		raw, ok := comps[name]
		if !ok {
			return nil, false
		}
		c.Name = name
		j, err := ParseObject(raw)
		if err != nil {
			c.Warn(err)
		}
		return j, true
	}
	var r behavior.Random
	if env.World != nil {
		r = env.World.Random()
	}
	s := &state.Set{}
	if j, ok := read(AgeableName); ok {
		if s.Ageable = prev.Ageable; s.Ageable == nil || !same(AgeableName) {
			s.Ageable = state.NewAgeable(c.AgeableConfig(j), env.Self)
		}
	}
	if j, ok := read(BreedableName); ok {
		cfg := c.BreedableConfig(j)
		if o, ok := read(OffspringName); ok {
			c.Offspring(o, &cfg)
		}
		if s.Breedable = prev.Breedable; s.Breedable == nil || !same(BreedableName, OffspringName) {
			s.Breedable = state.NewBreedable(cfg)
		}
	}
	if j, ok := read(TameableName); ok {
		s.Tameable = state.NewTameable(c.TameableConfig(j))
	}
	if j, ok := read(TamemountName); ok {
		if s.Tamemount = prev.Tamemount; s.Tamemount == nil || !same(TamemountName) {
			s.Tamemount = state.NewTamemount(c.TamemountConfig(j), r)
		}
	}
	if j, ok := read(AngryName); ok {
		if s.Angry = prev.Angry; s.Angry == nil || !same(AngryName) {
			s.Angry = state.NewAngry(c.AngryConfig(j), r)
		}
	}
	if j, ok := read(HealableName); ok {
		s.Healable = state.NewHealable(c.HealableConfig(j))
	}
	if j, ok := read(DespawnName); ok {
		s.Despawn = state.NewDespawn(c.DespawnConfig(j))
	}
	if j, ok := read(InteractName); ok {
		if s.Interact = prev.Interact; s.Interact == nil || !same(InteractName) {
			s.Interact = state.NewInteract(c.InteractConfig(j))
		}
	}
	if j, ok := read(GiveableName); ok {
		if s.Giveable = prev.Giveable; s.Giveable == nil || !same(GiveableName) {
			s.Giveable = state.NewGiveable(c.GiveableConfig(j))
		}
	}
	if j, ok := read(NameableName); ok {
		s.Nameable = state.NewNameable(c.NameableConfig(j))
	}
	if j, ok := read(RideableName); ok {
		s.Rideable = state.NewRideable(c.RideableConfig(j))
	}
	if j, ok := read(AddRiderName); ok {
		a := c.AddRiderConfig(j)
		s.AddRider = &a
	}
	if j, ok := read(TransformationName); ok {
		// BDS keeps a transformation that runs when its group is added again: a
		// zombie in powder snow is told to freeze again halfway through.
		if s.Transformation = prev.Transformation; s.Transformation == nil || !unchanged(TransformationName) {
			s.Transformation = state.NewTransformation(c.TransformationConfig(j), env.Self, r)
		}
	}
	if j, ok := read(HurtOnConditionName); ok {
		s.HurtOnCondition = state.NewHurtOnCondition(c.HurtOnConditionConfig(j))
	}
	if j, ok := read(BreathableName); ok {
		if s.Breathable = prev.Breathable; s.Breathable == nil || !same(BreathableName) {
			s.Breathable = state.NewBreathable(c.BreathableConfig(j), env.Self)
		}
	}
	if j, ok := read(BurnsInDaylightName); ok {
		s.BurnsInDaylight = state.NewBurnsInDaylight(c.BurnsInDaylightConfig(j))
	}
	if j, ok := read(LeashableName); ok {
		s.Leashable = state.NewLeashable(c.LeashableConfig(j))
	}
	if j, ok := read(LeashableToName); ok {
		l := c.LeashableToConfig(j)
		s.LeashableTo = &l
	}
	s.Attributes = c.readAttributes(comps)
	if j, ok := read(AttackName); ok {
		a := c.AttackConfig(j)
		s.Attack = &a
	}
	if j, ok := read(EquipmentName); ok {
		e := c.EquipmentConfig(j)
		s.Equipment = &e
	}
	if j, ok := read(EquippableName); ok {
		s.Equippable = state.NewEquippable(c.EquippableConfig(j))
	}
	if j, ok := read(EquipmentChangedName); ok {
		s.EquipmentChanged = state.NewEquipmentChanged(c.EquipmentChangedConfig(j))
	}
	if j, ok := read(ExperienceRewardName); ok {
		e := c.ExperienceRewardConfig(j)
		s.ExperienceReward = &e
	}
	if j, ok := read(ScaleName); ok {
		sc := c.ScaleConfig(j)
		s.Scale = &sc
	}
	if j, ok := read(AttackCooldownName); ok {
		if s.AttackCooldown = prev.AttackCooldown; s.AttackCooldown == nil || !same(AttackCooldownName) {
			s.AttackCooldown = state.NewAttackCooldown(c.AttackCooldownConfig(j), env.World)
		}
	}
	c.readPhysics(s, prev, read, same)
	c.readOthers(env, s, prev, comps, read, same)
	if env.Self != nil {
		state.SetFlags(env.Self, state.FlagComponents(), hasIn(prevComps), hasIn(comps))
		physicsChanged(env.Self, s, prev, prevComps, comps)
		othersChanged(env.Self, s, prev, prevComps, comps)
	}
	return s, errs
}

// alias returns the member name present: BDS reads several members under
// two names (broadcast_anger|broadcastAnger).
func alias(j Object, names ...string) string {
	for _, n := range names {
		if j.Has(n) {
			return n
		}
	}
	return names[0]
}

// filter reads a filter member, nil when missing.
func (c *Context) filter(j Object, k string) *definition.Filter {
	if !j.Has(k) {
		return nil
	}
	f, err := c.parser().ParseFilter(j[k])
	if err != nil {
		c.Warn(fmt.Errorf("%s: %w", k, err))
	}
	return f
}

// Items reads an item list: one entry or a list, each a descriptor or an
// object with item and result_item. Descriptors stay as written.
func (c *Context) Items(j Object, k string) []state.Item {
	if !j.Has(k) {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(j[k], &list) != nil {
		list = []json.RawMessage{j[k]}
	}
	out := make([]state.Item, 0, len(list))
	for _, raw := range list {
		out = append(out, c.item(raw))
	}
	return out
}

func first(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

// rawList splits a member that is one value or a list of them.
func rawList(raw json.RawMessage) []json.RawMessage {
	if raw == nil {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		list = []json.RawMessage{raw}
	}
	return list
}

func (c *Context) item(raw json.RawMessage) state.Item {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return state.Item{Item: s}
	}
	o, err := ParseObject(raw)
	if err != nil || !o.Has(jsonkey.Item) {
		return state.Item{Item: strings.TrimSpace(string(raw))}
	}
	it := state.Item{Item: first(c.Descriptors(o, jsonkey.Item))}
	it.Result = first(c.Descriptors(o, jsonkey.ResultItem))
	return it
}

// AgeableConfig reads minecraft:ageable. A feed item is a descriptor or
// an object with item, growth and result_item.
func (c *Context) AgeableConfig(j Object) state.AgeableConfig {
	a := state.DefaultAgeable()
	a.Duration = c.Float(j, jsonkey.Duration, a.Duration)
	if j.Has(jsonkey.FeedItems) {
		for _, raw := range rawList(j[jsonkey.FeedItems]) {
			f := state.FeedItem{Item: c.item(raw), Growth: state.DefaultFeedGrowth()}
			if o, err := ParseObject(raw); err == nil {
				f.Growth = c.Float(o, jsonkey.Growth, f.Growth)
			}
			a.FeedItems = append(a.FeedItems, f)
		}
	}
	a.DropItems = c.Descriptors(j, jsonkey.DropItems)
	a.GrowUp = c.FullTrigger(j, jsonkey.GrowUp)
	a.InteractFilters = c.filter(j, jsonkey.InteractFilters)
	a.TransformToItem = c.String(j, jsonkey.TransformToItem, "")
	a.PauseGrowthItems = c.Descriptors(j, jsonkey.PauseGrowthItems)
	a.ResetGrowthItems = c.Descriptors(j, jsonkey.ResetGrowthItems)
	a.OnPauseGrowth = c.FullTrigger(j, jsonkey.OnPauseGrowth)
	a.OnResetGrowth = c.FullTrigger(j, jsonkey.OnResetGrowth)
	return a
}

// BreedableConfig reads minecraft:breedable. breeds_with is either the
// 1.26.60 object of mate type to breed event, or the older list (or one
// object) of mate_type, baby_type and breed_event.
func (c *Context) BreedableConfig(j Object) state.BreedableConfig {
	b := state.DefaultBreedable()
	b.RequireTame = c.Bool(j, alias(j, jsonkey.RequireTame, jsonkey.RequireTameCamel), b.RequireTame)
	b.AllowSitting = c.Bool(j, alias(j, jsonkey.AllowSitting, jsonkey.AllowSittingCamel), b.AllowSitting)
	b.CausesPregnancy = c.Bool(j, jsonkey.CausesPregnancy, b.CausesPregnancy)
	b.RequireFullHealth = c.Bool(j, jsonkey.RequireFullHealth, b.RequireFullHealth)
	b.ExtraBabyChance = c.Float(j, alias(j, jsonkey.ExtraBabyChance, jsonkey.ExtraBabyChanceCamel), b.ExtraBabyChance)
	b.Cooldown = c.Float(j, alias(j, jsonkey.BreedCooldown, jsonkey.BreedCooldownCamel), b.Cooldown)
	// Older files keep the offspring members here.
	b.InheritTamed = c.Bool(j, jsonkey.InheritTamed, b.InheritTamed)
	b.BlendAttributes = c.Bool(j, jsonkey.BlendAttributes, b.BlendAttributes)
	b.BreedItems = c.Items(j, jsonkey.BreedItems)
	b.LoveFilters = c.filter(j, jsonkey.LoveFilters)
	b.TransformToItem = c.String(j, jsonkey.TransformToItem, "")
	for _, o := range objects(j[jsonkey.EnvironmentRequirements]) {
		b.Environment = append(b.Environment, state.EnvironmentRequirement{
			Blocks: c.Descriptors(o, jsonkey.Blocks), Count: c.Int(o, jsonkey.Count, 0), Radius: c.Float(o, jsonkey.Radius, 0),
		})
	}
	if !j.Has(jsonkey.BreedsWith) {
		return b
	}
	var list []json.RawMessage
	if json.Unmarshal(j[jsonkey.BreedsWith], &list) == nil {
		for _, raw := range list {
			if o, err := ParseObject(raw); err == nil {
				b.BreedsWith = append(b.BreedsWith, c.legacyBreedType(o))
			}
		}
		return b
	}
	o, err := ParseObject(j[jsonkey.BreedsWith])
	if err != nil {
		c.Warn(fmt.Errorf("breeds_with: %w", err))
		return b
	}
	if o.Has(jsonkey.MateType) {
		b.BreedsWith = append(b.BreedsWith, c.legacyBreedType(o))
		return b
	}
	for _, mate := range sortedKeys(o) {
		t := state.BreedType{Mate: mate}
		if string(o[mate]) != "{}" {
			t.Event = c.parser().ParseTrigger(o[mate], c.Warn)
		}
		b.BreedsWith = append(b.BreedsWith, t)
	}
	return b
}

func (c *Context) legacyBreedType(o Object) state.BreedType {
	return state.BreedType{
		Mate: c.String(o, jsonkey.MateType, ""), Baby: c.String(o, jsonkey.BabyType, ""),
		Event: c.FullTrigger(o, jsonkey.BreedEvent),
	}
}

// Offspring reads minecraft:offspring into b: the baby of each mate
// (offspring_pairs), inherit_tamed and blend_attributes. The mutation,
// colour, property and parent-centric blending members are the engine's
// and are not read here.
func (c *Context) Offspring(j Object, b *state.BreedableConfig) {
	b.InheritTamed = c.Bool(j, jsonkey.InheritTamed, b.InheritTamed)
	b.BlendAttributes = c.Bool(j, jsonkey.BlendAttributes, b.BlendAttributes)
	if !j.Has(jsonkey.OffspringPairs) {
		return
	}
	pairs, err := ParseObject(j[jsonkey.OffspringPairs])
	if err != nil {
		c.Warn(fmt.Errorf("offspring_pairs: %w", err))
		return
	}
	for _, mate := range sortedKeys(pairs) {
		baby := c.String(pairs, mate, "")
		found := false
		for i := range b.BreedsWith {
			if b.BreedsWith[i].Mate == mate {
				b.BreedsWith[i].Baby = baby
				found = true
			}
		}
		if !found {
			c.Warn(fmt.Errorf("offspring_pairs: %q is not in breeds_with", mate))
		}
	}
}

func sortedKeys(o Object) []string {
	keys := make([]string, 0, len(o))
	for k := range o {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TameableConfig reads minecraft:tameable.
func (c *Context) TameableConfig(j Object) state.TameableConfig {
	t := state.DefaultTameable()
	t.Probability = c.Float(j, jsonkey.Probability, t.Probability)
	t.TameItems = c.Items(j, alias(j, jsonkey.TameItems, jsonkey.TameItemsCamel))
	t.TameEvent = c.FullTrigger(j, jsonkey.TameEvent)
	return t
}

// TamemountConfig reads minecraft:tamemount.
func (c *Context) TamemountConfig(j Object) state.TamemountConfig {
	t := state.DefaultTamemount()
	t.MinTemper = c.Int(j, alias(j, jsonkey.MinTemper, jsonkey.MinTemperCamel), t.MinTemper)
	t.MaxTemper = c.Int(j, alias(j, jsonkey.MaxTemper, jsonkey.MaxTemperCamel), t.MaxTemper)
	t.AttemptTemperMod = c.Int(j, alias(j, jsonkey.AttemptTemperMod, jsonkey.AttemptTemperModCamel), t.AttemptTemperMod)
	for _, raw := range rawList(j[jsonkey.FeedItems]) {
		f := state.TemperItem{Item: c.item(raw)}
		if o, err := ParseObject(raw); err == nil {
			f.TemperMod = c.Int(o, jsonkey.TemperMod, 0)
		}
		t.FeedItems = append(t.FeedItems, f)
	}
	for _, raw := range rawList(j[alias(j, jsonkey.AutoRejectItems, jsonkey.AutoRejectItemsCamel)]) {
		t.AutoRejectItems = append(t.AutoRejectItems, c.item(raw))
	}
	t.FeedText = c.String(j, jsonkey.FeedText, "")
	t.RideText = c.String(j, jsonkey.RideText, "")
	t.TameEvent = c.FullTrigger(j, jsonkey.TameEvent)
	return t
}

// AngryConfig reads minecraft:angry.
func (c *Context) AngryConfig(j Object) state.AngryConfig {
	a := state.DefaultAngry()
	a.Duration = c.Int(j, jsonkey.Duration, a.Duration)
	a.DurationDelta = c.Int(j, alias(j, jsonkey.DurationDelta, jsonkey.DurationDeltaCamel), a.DurationDelta)
	a.BroadcastAnger = c.Bool(j, alias(j, jsonkey.BroadcastAnger, jsonkey.BroadcastAngerCamel), a.BroadcastAnger)
	a.OnAttack = c.Bool(j, jsonkey.BroadcastAngerOnAttack, a.OnAttack)
	a.OnBeingAttacked = c.Bool(j, jsonkey.BroadcastAngerOnBeingAttacked, a.OnBeingAttacked)
	a.WhenDying = c.Bool(j, alias(j, jsonkey.BroadcastAngerWhenDying, jsonkey.BroadcastAngerWhenDyingCamel), a.WhenDying)
	a.BroadcastRange = c.Int(j, alias(j, jsonkey.BroadcastRange, jsonkey.BroadcastRangeCamel), a.BroadcastRange)
	a.BroadcastTargets = c.Descriptors(j, alias(j, jsonkey.BroadcastTargets, jsonkey.BroadcastTargetsCamel))
	a.BroadcastFilters = c.filter(j, alias(j, jsonkey.BroadcastFilters, jsonkey.BroadcastFiltersCamel))
	a.Filters = c.filter(j, jsonkey.Filters)
	a.CalmEvent = c.FullTrigger(j, jsonkey.CalmEvent)
	a.Sound = c.Sound(j, jsonkey.AngrySound, a.Sound)
	a.SoundInterval = c.Range(j, alias(j, jsonkey.SoundInterval, jsonkey.SoundIntervalCamel), a.SoundInterval)
	return a
}

// HealableConfig reads minecraft:healable.
func (c *Context) HealableConfig(j Object) state.HealableConfig {
	h := state.DefaultHealable()
	h.ForceUse = c.Bool(j, jsonkey.ForceUse, h.ForceUse)
	h.Filters = c.filter(j, jsonkey.Filters)
	for _, raw := range rawList(j[jsonkey.Items]) {
		o, err := ParseObject(raw)
		if err != nil {
			c.Warn(fmt.Errorf("items: %w", err))
			continue
		}
		it := state.HealItem{Item: c.item(raw), HealAmount: c.Int(o, jsonkey.HealAmount, 0)}
		for _, e := range objects(o[jsonkey.Effects]) {
			eff := state.DefaultHealEffect()
			eff.Name = c.String(e, jsonkey.Name, "")
			eff.Duration = c.Int(e, jsonkey.Duration, eff.Duration)
			eff.Amplifier = c.Int(e, jsonkey.Amplifier, eff.Amplifier)
			eff.Chance = c.Float(e, jsonkey.Chance, eff.Chance)
			it.Effects = append(it.Effects, eff)
		}
		h.Items = append(h.Items, it)
	}
	return h
}

// DespawnConfig reads minecraft:despawn.
func (c *Context) DespawnConfig(j Object) state.DespawnConfig {
	d := state.DefaultDespawn()
	d.Filters = c.filter(j, jsonkey.Filters)
	d.RemoveChildEntities = c.Bool(j, jsonkey.RemoveChildEntities, d.RemoveChildEntities)
	if j.Has(jsonkey.DespawnFromDistance) {
		d.FromDistance = true
		if o, err := ParseObject(j[jsonkey.DespawnFromDistance]); err == nil {
			d.MinDistance = c.Float(o, jsonkey.MinDistance, d.MinDistance)
			d.MaxDistance = c.Float(o, jsonkey.MaxDistance, d.MaxDistance)
		}
	}
	d.FromInactivity = c.Bool(j, jsonkey.DespawnFromInactivity, d.FromInactivity)
	d.InactivityTimer = c.Int(j, jsonkey.MinRangeInactivityTimer, d.InactivityTimer)
	d.FromChance = c.Bool(j, jsonkey.DespawnFromChance, d.FromChance)
	d.RandomChance = c.Int(j, jsonkey.MinRangeRandomChance, d.RandomChance)
	d.FromSimulationEdge = c.Bool(j, jsonkey.DespawnFromSimulationEdge, d.FromSimulationEdge)
	return d
}

// filterList reads a member that is a list of filters, each tested on its own; a lone
// filter is a list of one.
func (c *Context) filterList(j Object, k string) []*definition.Filter {
	if !j.Has(k) {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(j[k], &list) != nil {
		list = []json.RawMessage{j[k]}
	}
	out := make([]*definition.Filter, 0, len(list))
	for _, raw := range list {
		f, err := c.parser().ParseFilter(raw)
		if err != nil {
			c.Warn(fmt.Errorf("%s: %w", k, err))
		}
		if f != nil {
			out = append(out, f)
		}
	}
	return out
}
