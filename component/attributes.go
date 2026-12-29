package component

import (
	"fmt"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/state"
)

// The leash, attribute and equipment component names.
const (
	LeashableName        = componentname.Leashable
	LeashableToName      = componentname.LeashableTo
	AttackName           = componentname.Attack
	EquipmentName        = componentname.Equipment
	EquippableName       = componentname.Equippable
	EquipmentChangedName = componentname.OnEquipmentChanged
	ExperienceRewardName = componentname.ExperienceReward
	ScaleName            = componentname.Scale
	AttackCooldownName   = componentname.AttackCooldown
)

// LeashableConfig reads minecraft:leashable. 1.26.60 keeps the distances
// in presets; older files with soft_distance, hard_distance and
// max_distance at the top level are read as one preset.
func (c *Context) LeashableConfig(j Object) state.LeashableConfig {
	l := state.DefaultLeashable()
	l.CanBeCut = c.Bool(j, jsonkey.CanBeCut, l.CanBeCut)
	l.CanBeStolen = c.Bool(j, jsonkey.CanBeStolen, l.CanBeStolen)
	l.UnleashOnRemoval = c.Bool(j, jsonkey.UnleashOnRemoval, l.UnleashOnRemoval)
	l.OnUnleashInteractOnly = c.Bool(j, jsonkey.OnUnleashInteractOnly, l.OnUnleashInteractOnly)
	l.OnLeash = c.FullTrigger(j, jsonkey.OnLeash)
	l.OnUnleash = c.FullTrigger(j, jsonkey.OnUnleash)
	for _, o := range objects(j[jsonkey.Presets]) {
		l.Presets = append(l.Presets, c.leashPreset(o))
	}
	if j.Has(jsonkey.SoftDistance) || j.Has(jsonkey.HardDistance) || j.Has(jsonkey.MaxDistance) {
		l.Presets = append(l.Presets, c.leashPreset(j))
	}
	return l
}

func (c *Context) leashPreset(o Object) state.LeashPreset {
	p := state.DefaultLeashPreset()
	p.Filter = c.filter(o, jsonkey.Filter)
	p.SoftDistance = c.Float(o, jsonkey.SoftDistance, p.SoftDistance)
	p.HardDistance = c.Float(o, jsonkey.HardDistance, p.HardDistance)
	p.MaxDistance = c.Float(o, jsonkey.MaxDistance, p.MaxDistance)
	p.SpringType = c.String(o, jsonkey.SpringType, p.SpringType)
	p.RotationAdjustment = c.Float(o, jsonkey.RotationAdjustment, p.RotationAdjustment)
	return p
}

// LeashableToConfig reads minecraft:leashable_to.
func (c *Context) LeashableToConfig(j Object) state.LeashableToConfig {
	l := state.DefaultLeashableTo()
	l.CanRetrieveFrom = c.Bool(j, jsonkey.CanRetrieveFrom, l.CanRetrieveFrom)
	l.UnleashOnRemoval = c.Bool(j, jsonkey.UnleashOnRemoval, l.UnleashOnRemoval)
	return l
}

// AttributeConfig reads an attribute component: value (a number or a
// range) and max.
func (c *Context) AttributeConfig(j Object) state.AttributeConfig {
	return state.AttributeConfig{
		Value: c.Range(j, jsonkey.Value, behavior.Range[float32]{}),
		Max:   c.Float(j, jsonkey.Max, 0),
	}
}

// AttackConfig reads minecraft:attack: damage is a number or a range.
func (c *Context) AttackConfig(j Object) state.AttackConfig {
	a := state.DefaultAttack()
	a.Damage = c.Range(j, jsonkey.Damage, a.Damage)
	a.EffectName = c.String(j, jsonkey.EffectName, a.EffectName)
	a.EffectDuration = c.Int(j, jsonkey.EffectDuration, a.EffectDuration)
	a.EffectAmplifier = c.Int(j, jsonkey.EffectAmplifier, a.EffectAmplifier)
	return a
}

// EquipmentConfig reads minecraft:equipment.
func (c *Context) EquipmentConfig(j Object) state.EquipmentConfig {
	e := state.EquipmentConfig{Table: c.String(j, jsonkey.Table, "")}
	for _, o := range objects(j[jsonkey.SlotDropChance]) {
		e.SlotDropChance = append(e.SlotDropChance, state.SlotDropChance{
			Slot: c.String(o, jsonkey.Slot, ""), DropChance: c.Float(o, jsonkey.DropChance, 0),
		})
	}
	return e
}

// EquippableConfig reads minecraft:equippable.
func (c *Context) EquippableConfig(j Object) state.EquippableConfig {
	var e state.EquippableConfig
	for _, o := range objects(j[jsonkey.Slots]) {
		e.Slots = append(e.Slots, state.EquipSlot{
			Slot:          c.Int(o, jsonkey.Slot, 0),
			Item:          first(c.Descriptors(o, jsonkey.Item)),
			AcceptedItems: c.Descriptors(o, jsonkey.AcceptedItems),
			InteractText:  c.String(o, jsonkey.InteractText, ""),
			OnEquip:       c.FullTrigger(o, jsonkey.OnEquip),
			OnUnequip:     c.FullTrigger(o, jsonkey.OnUnequip),
		})
	}
	return e
}

// EquipmentChangedConfig reads minecraft:on_equipment_changed.
func (c *Context) EquipmentChangedConfig(j Object) state.EquipmentChangedConfig {
	var e state.EquipmentChangedConfig
	for _, o := range objects(j[jsonkey.Slots]) {
		e.Slots = append(e.Slots, state.EquipmentWatch{
			Slot:      c.String(o, jsonkey.Slot, ""),
			OnEquip:   c.FullTrigger(o, jsonkey.OnEquip),
			OnUnequip: c.FullTrigger(o, jsonkey.OnUnequip),
		})
	}
	return e
}

// ExperienceRewardConfig reads minecraft:experience_reward: on_bred and
// on_death are one Molang expression or a list (a number is kept as its
// text).
func (c *Context) ExperienceRewardConfig(j Object) state.ExperienceRewardConfig {
	return state.ExperienceRewardConfig{
		OnBred:  c.Descriptors(j, jsonkey.OnBred),
		OnDeath: c.Descriptors(j, jsonkey.OnDeath),
	}
}

// ScaleConfig reads minecraft:scale.
func (c *Context) ScaleConfig(j Object) state.ScaleConfig {
	s := state.DefaultScale()
	s.Value = c.Float(j, jsonkey.Value, s.Value)
	return s
}

// AttackCooldownConfig reads minecraft:attack_cooldown:
// attack_cooldown_time is seconds or a range of them.
func (c *Context) AttackCooldownConfig(j Object) state.AttackCooldownConfig {
	a := state.DefaultAttackCooldown()
	a.Time = c.Range(j, jsonkey.AttackCooldownTime, a.Time)
	if a.Time.Max < a.Time.Min {
		c.Warn(fmt.Errorf("attack_cooldown_time: max %v below min %v", a.Time.Max, a.Time.Min))
	}
	a.OnComplete = c.FullTrigger(j, jsonkey.AttackCooldownCompleteEvent)
	return a
}

// readAttributes reads the attribute components the mob lists, nil when
// it lists none. A component may also be a bare number, its value
// (Mojang's warden writes follow_range so).
func (c *Context) readAttributes(comps definition.Group) map[string]state.AttributeConfig {
	var out map[string]state.AttributeConfig
	for _, name := range state.AttributeComponents() {
		raw, ok := comps[name]
		if !ok {
			continue
		}
		if out == nil {
			out = map[string]state.AttributeConfig{}
		}
		c.Name = name
		if f, isNum := number(raw); isNum {
			out[name] = state.AttributeConfig{Value: behavior.Range[float32]{Min: float32(f), Max: float32(f)}}
			continue
		}
		j, err := ParseObject(raw)
		if err != nil {
			c.Warn(err)
		}
		out[name] = c.AttributeConfig(j)
	}
	return out
}
