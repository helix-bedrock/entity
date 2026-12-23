package component

import (
	"encoding/json"
	"fmt"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/state"
)

// The interaction and condition component names.
const (
	InteractName        = componentname.Interact
	GiveableName        = componentname.Giveable
	NameableName        = componentname.Nameable
	RideableName        = componentname.Rideable
	AddRiderName        = componentname.AddRider
	TransformationName  = componentname.Transformation
	HurtOnConditionName = componentname.HurtOnCondition
	BreathableName      = componentname.Breathable
	BurnsInDaylightName = componentname.BurnsInDaylight
)

// InteractConfig reads minecraft:interact: interactions is one object or
// a list. Cooldowns are read as seconds; BDS's unit was not read.
func (c *Context) InteractConfig(j Object) state.InteractConfig {
	cfg := state.DefaultInteract()
	for _, raw := range rawList(j[jsonkey.Interactions]) {
		o, err := ParseObject(raw)
		if err != nil {
			c.Warn(fmt.Errorf("interactions: %w", err))
			continue
		}
		cfg.Interactions = append(cfg.Interactions, state.Interaction{
			Cooldown:              int32(c.Float(o, jsonkey.Cooldown, 0) * ticksPerSecond),
			CooldownAfterAttacked: int32(c.Float(o, jsonkey.CooldownAfterBeingAttacked, 0) * ticksPerSecond),
			OnInteract:            c.FullTrigger(o, jsonkey.OnInteract),
			GiveItem:              c.Bool(o, jsonkey.GiveItem, false),
			TakeItem:              c.Bool(o, jsonkey.TakeItem, false),
			InteractText:          c.String(o, jsonkey.InteractText, ""),
			Raw:                   raw,
		})
	}
	return cfg
}

// GiveableConfig reads minecraft:giveable: triggers is one object or a
// list.
func (c *Context) GiveableConfig(j Object) state.GiveableConfig {
	var cfg state.GiveableConfig
	for _, o := range objects(j[jsonkey.Triggers]) {
		cfg.Triggers = append(cfg.Triggers, state.GiveTrigger{
			Items: c.Descriptors(o, jsonkey.Items), Cooldown: c.Float(o, jsonkey.Cooldown, 0), OnGive: c.FullTrigger(o, jsonkey.OnGive),
		})
	}
	return cfg
}

// NameableConfig reads minecraft:nameable.
func (c *Context) NameableConfig(j Object) state.NameableConfig {
	n := state.DefaultNameable()
	n.AllowNameTagRenaming = c.Bool(j, alias(j, jsonkey.AllowNameTagRenaming, jsonkey.AllowNameTagRenamingCamel), n.AllowNameTagRenaming)
	n.AlwaysShow = c.Bool(j, alias(j, jsonkey.AlwaysShow, jsonkey.AlwaysShowCamel), n.AlwaysShow)
	n.DefaultTrigger = c.FullTrigger(j, jsonkey.DefaultTrigger)
	for _, o := range objects(j[jsonkey.NameActions]) {
		n.NameActions = append(n.NameActions, state.NameAction{
			NameFilter: c.Descriptors(o, jsonkey.NameFilter), OnNamed: c.FullTrigger(o, jsonkey.OnNamed),
		})
	}
	return n
}

// RideableConfig reads minecraft:rideable.
func (c *Context) RideableConfig(j Object) state.RideableConfig {
	r := state.DefaultRideable()
	r.SeatCount = c.Int(j, jsonkey.SeatCount, r.SeatCount)
	r.ControllingSeat = c.Int(j, jsonkey.ControllingSeat, r.ControllingSeat)
	r.CrouchingSkipInteract = c.Bool(j, jsonkey.CrouchingSkipInteract, r.CrouchingSkipInteract)
	r.PullInEntities = c.Bool(j, jsonkey.PullInEntities, r.PullInEntities)
	r.RiderCanInteract = c.Bool(j, jsonkey.RiderCanInteract, r.RiderCanInteract)
	r.FamilyTypes = c.Descriptors(j, jsonkey.FamilyTypes)
	r.PassengerMaxWidth = c.Float(j, jsonkey.PassengerMaxWidth, r.PassengerMaxWidth)
	r.InteractText = c.String(j, jsonkey.InteractText, "")
	r.OnRiderEnter = c.FullTrigger(j, jsonkey.OnRiderEnterEvent)
	r.OnRiderExit = c.FullTrigger(j, jsonkey.OnRiderExitEvent)
	r.DismountMode = c.String(j, jsonkey.DismountMode, "")
	for _, o := range objects(j[jsonkey.Seats]) {
		r.Seats = append(r.Seats, state.Seat{
			MinRiderCount:     c.Int(o, jsonkey.MinRiderCount, 0),
			MaxRiderCount:     c.Int(o, jsonkey.MaxRiderCount, 0),
			Position:          c.Vec3(o, jsonkey.Position, behavior.Vec3{}),
			LockRiderRotation: c.Float(o, jsonkey.LockRiderRotation, state.NoRotationLock),
			RotateRiderBy:     o[jsonkey.RotateRiderBy],
		})
	}
	return r
}

// AddRiderConfig reads minecraft:addrider: a riders list, or the older
// entity_type and spawn_event members.
func (c *Context) AddRiderConfig(j Object) state.AddRiderConfig {
	var a state.AddRiderConfig
	if !j.Has(jsonkey.Riders) && j.Has(jsonkey.EntityType) {
		return state.AddRiderConfig{Riders: []state.Rider{{EntityType: c.String(j, jsonkey.EntityType, ""), SpawnEvent: c.String(j, jsonkey.SpawnEvent, "")}}}
	}
	for _, o := range objects(j[jsonkey.Riders]) {
		a.Riders = append(a.Riders, state.Rider{EntityType: c.String(o, jsonkey.EntityType, ""), SpawnEvent: c.String(o, jsonkey.SpawnEvent, "")})
	}
	return a
}

// TransformationConfig reads minecraft:transformation, as BDS does: delay
// is seconds or an object of value, range_min, range_max and the block assist
// members.
func (c *Context) TransformationConfig(j Object) state.TransformationConfig {
	t := state.TransformationConfig{
		Into:                c.String(j, jsonkey.Into, ""),
		DropEquipment:       c.Bool(j, jsonkey.DropEquipment, false),
		DropInventory:       c.Bool(j, jsonkey.DropInventory, false),
		PreserveEquipment:   c.Bool(j, jsonkey.PreserveEquipment, false),
		KeepOwner:           c.Bool(j, jsonkey.KeepOwner, false),
		KeepLevel:           c.Bool(j, jsonkey.KeepLevel, false),
		BeginTransformSound: c.Descriptors(j, jsonkey.BeginTransformSound),
		TransformationSound: c.Descriptors(j, jsonkey.TransformationSound),
	}
	if add, err := ParseObject(j[jsonkey.Add]); err == nil {
		t.Add = c.Descriptors(add, jsonkey.ComponentGroups)
	}
	if !j.Has(jsonkey.Delay) {
		return t
	}
	var secs float32
	if json.Unmarshal(j[jsonkey.Delay], &secs) == nil {
		t.Delay = int32(secs * ticksPerSecond)
		return t
	}
	d, err := ParseObject(j[jsonkey.Delay])
	if err != nil {
		c.Warn(fmt.Errorf("delay: %w", err))
		return t
	}
	t.Delay = int32(c.Float(d, jsonkey.Value, 0) * ticksPerSecond)
	t.RangeMin = int32(c.Float(d, jsonkey.RangeMin, 0) * ticksPerSecond)
	t.RangeMax = int32(c.Float(d, jsonkey.RangeMax, 0) * ticksPerSecond)
	t.BlockAssistChance = c.Float(d, jsonkey.BlockAssistChance, 0)
	t.BlockRadius = c.Int(d, jsonkey.BlockRadius, 0)
	t.BlockMax = c.Int(d, jsonkey.BlockMax, 0)
	t.BlockChance = c.Float(d, jsonkey.BlockChance, 0)
	t.BlockTypes = c.Descriptors(d, jsonkey.BlockTypes)
	return t
}

// HurtOnConditionConfig reads minecraft:hurt_on_condition.
func (c *Context) HurtOnConditionConfig(j Object) state.HurtOnConditionConfig {
	h := state.DefaultHurtOnCondition()
	for _, o := range objects(j[jsonkey.DamageConditions]) {
		d := state.DefaultDamageCondition()
		d.Filters = c.filter(o, jsonkey.Filters)
		d.DamagePerTick = c.Int(o, jsonkey.DamagePerTick, d.DamagePerTick)
		if cause := c.String(o, jsonkey.Cause, ""); cause != "" {
			if n, ok := c.Resolver.DamageCause(cause); ok {
				d.Cause = n
			} else {
				c.Warn(fmt.Errorf("cause: unknown damage cause %q", cause))
			}
		}
		h.Conditions = append(h.Conditions, d)
	}
	return h
}

// BreathableConfig reads minecraft:breathable; BDS reads most members
// under two names.
func (c *Context) BreathableConfig(j Object) state.BreathableConfig {
	b := state.DefaultBreathable()
	b.TotalSupply = c.Int(j, alias(j, jsonkey.TotalSupply, jsonkey.TotalSupplyCamel), b.TotalSupply)
	b.SuffocateTime = c.Int(j, alias(j, jsonkey.SuffocateTime, jsonkey.SuffocateTimeCamel), b.SuffocateTime)
	b.InhaleTime = c.Float(j, alias(j, jsonkey.InhaleTime, jsonkey.InhaleTimeCamel), b.InhaleTime)
	b.BreathesAir = c.Bool(j, alias(j, jsonkey.BreathesAir, jsonkey.BreathesAirCamel), b.BreathesAir)
	b.BreathesWater = c.Bool(j, alias(j, jsonkey.BreathesWater, jsonkey.BreathesWaterCamel), b.BreathesWater)
	b.BreathesLava = c.Bool(j, alias(j, jsonkey.BreathesLava, jsonkey.BreathesLavaCamel), b.BreathesLava)
	b.BreathesSolids = c.Bool(j, alias(j, jsonkey.BreathesSolids, jsonkey.BreathesSolidsCamel), b.BreathesSolids)
	b.GeneratesBubbles = c.Bool(j, alias(j, jsonkey.GeneratesBubbles, jsonkey.GeneratesBubblesCamel), b.GeneratesBubbles)
	b.BreatheBlocks = c.Descriptors(j, alias(j, jsonkey.BreatheBlocks, jsonkey.BreatheBlocksCamel))
	b.NonBreatheBlocks = c.Descriptors(j, alias(j, jsonkey.NonBreatheBlocks, jsonkey.NonBreatheBlocksCamel))
	return b
}

// BurnsInDaylightConfig reads minecraft:burns_in_daylight.
func (c *Context) BurnsInDaylightConfig(j Object) state.BurnsInDaylightConfig {
	b := state.DefaultBurnsInDaylight()
	b.ProtectionSlot = c.String(j, jsonkey.ProtectionSlot, b.ProtectionSlot)
	return b
}
