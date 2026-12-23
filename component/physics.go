package component

import (
	"fmt"
	"slices"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/state"
)

// The physics-style component names. The marker components that only set
// a flag are listed by state.PhysicsFlagComponents.
const (
	PhysicsName              = componentname.Physics
	CollisionBoxName         = componentname.CollisionBox
	CustomHitTestName        = componentname.CustomHitTest
	PushableName             = componentname.Pushable
	PushableByEntityName     = componentname.PushableByEntity
	PushableByBlockName      = componentname.PushableByBlock
	BuoyantName              = componentname.Buoyant
	RailMovementName         = componentname.RailMovement
	RailSensorName           = componentname.RailSensor
	FrictionModifierName     = componentname.FrictionModifier
	AirDragModifierName      = componentname.AirDragModifier
	BouncinessName           = componentname.Bounciness
	MovementSoundOffsetName  = componentname.MovementSoundDistanceOffset
	WaterMovementName        = componentname.WaterMovement
	VariableMaxAutoStepName  = componentname.VariableMaxAutoStep
	JumpStaticName           = componentname.JumpStatic
	JumpDynamicName          = componentname.JumpDynamic
	SlowdownImmunityName     = componentname.BlockMovementSlowdownImmunity
	BlockClimberName         = componentname.BlockClimber
	CanStandOnPowderSnowName = componentname.CanStandOnPowderSnow
	CanStandOnBrittleIceName = componentname.CanStandOnBrittleIce
	InputGroundControlName   = componentname.InputGroundControlled
)

// PhysicsConfig reads minecraft:physics.
func (c *Context) PhysicsConfig(j Object) state.PhysicsConfig {
	p := state.DefaultPhysics()
	p.HasGravity = c.Bool(j, jsonkey.HasGravity, p.HasGravity)
	p.HasCollision = c.Bool(j, jsonkey.HasCollision, p.HasCollision)
	p.PushTowardsClosestSpace = c.Bool(j, jsonkey.PushTowardsClosestSpace, p.PushTowardsClosestSpace)
	return p
}

// CollisionBoxConfig reads minecraft:collision_box.
func (c *Context) CollisionBoxConfig(j Object) state.CollisionBoxConfig {
	b := state.DefaultCollisionBox()
	b.Width = c.Float(j, jsonkey.Width, b.Width)
	b.Height = c.Float(j, jsonkey.Height, b.Height)
	return b
}

// CustomHitTestConfig reads minecraft:custom_hit_test.
func (c *Context) CustomHitTestConfig(j Object) state.CustomHitTestConfig {
	var h state.CustomHitTestConfig
	for _, o := range objects(j[jsonkey.Hitboxes]) {
		h.HitBoxes = append(h.HitBoxes, state.HitBox{
			Width: c.Float(o, jsonkey.Width, 1), Height: c.Float(o, jsonkey.Height, 1),
			Pivot: c.Vec3(o, jsonkey.Pivot, behavior.Vec3{}),
		})
	}
	return h
}

// PushableByEntityConfig reads minecraft:pushable_by_entity.
func (c *Context) PushableByEntityConfig(j Object) state.PushableByEntityConfig {
	p := state.DefaultPushableByEntity()
	for _, o := range objects(j[jsonkey.Presets]) {
		p.Presets = append(p.Presets, c.pushPreset(o))
	}
	return p
}

func (c *Context) pushPreset(o Object) state.PushPreset {
	p := state.DefaultPushPreset()
	p.Filter = c.filter(o, jsonkey.Filters)
	p.Mode = state.PushMode(c.enum(o, jsonkey.PushMode, state.PushModeNames(), int(p.Mode)))
	p.Strength = c.Float(o, jsonkey.StrengthMultiplier, p.Strength)
	p.MinDistance = c.Float(o, jsonkey.MinDistance, p.MinDistance)
	p.MaxDistance = c.Float(o, jsonkey.MaxDistance, p.MaxDistance)
	p.RequireCollisionOverlap = c.Bool(o, jsonkey.RequireCollisionOverlap, p.RequireCollisionOverlap)
	p.ScaleSelf = c.Float(o, jsonkey.PushScaleSelf, p.ScaleSelf)
	p.ScaleOther = c.Float(o, jsonkey.PushScaleOther, p.ScaleOther)
	p.KickSpeedScale = c.Float(o, jsonkey.KickSpeedScale, p.KickSpeedScale)
	p.MinKickSpeed = c.Float(o, jsonkey.MinKickSpeed, p.MinKickSpeed)
	p.MaxKickSpeed = c.Float(o, jsonkey.MaxKickSpeed, p.MaxKickSpeed)
	p.VerticalKickMultiplier = c.Float(o, jsonkey.VerticalKickMultiplier, p.VerticalKickMultiplier)
	p.PlaySound = c.Bool(o, jsonkey.PlaySound, p.PlaySound)
	// BDS keeps the cooldown in ticks; seconds times 20, truncated, is
	// assumed.
	p.PlaySoundCooldown = int64(c.Float(o, jsonkey.PlaySoundCooldownInSeconds, float32(p.PlaySoundCooldown)/20) * 20)
	p.PlaySoundImpulseThreshold = c.Float(o, jsonkey.PlaySoundImpulseThreshold, p.PlaySoundImpulseThreshold)
	return p
}

// pushable reads the old minecraft:pushable as the 1.26.60 data upgrade
// does: a missing or true is_pushable means
// pushable_by_entity, a missing or true is_pushable_by_piston means
// pushable_by_block.
func (c *Context) pushable(j Object) (byEntity, byBlock bool) {
	return c.Bool(j, jsonkey.IsPushable, true), c.Bool(j, jsonkey.IsPushableByPiston, true)
}

// BuoyantConfig reads minecraft:buoyant. The 1.21.3 simulate_waves member
// is read as movement_type waves or none.
func (c *Context) BuoyantConfig(j Object) state.BuoyantConfig {
	b := state.DefaultBuoyant()
	b.BaseBuoyancy = c.Float(j, jsonkey.BaseBuoyancy, b.BaseBuoyancy)
	if b.BaseBuoyancy < 0 || b.BaseBuoyancy > 1 {
		c.Warn(fmt.Errorf("base_buoyancy %v outside 0..1, clamped", b.BaseBuoyancy))
		b.BaseBuoyancy = min(max(b.BaseBuoyancy, 0), 1)
	}
	b.ApplyGravity = c.Bool(j, jsonkey.ApplyGravity, b.ApplyGravity)
	if j.Has(jsonkey.SimulateWaves) && !j.Has(jsonkey.MovementType) {
		b.Movement = state.BuoyancyNone
		if c.Bool(j, jsonkey.SimulateWaves, true) {
			b.Movement = state.BuoyancyWaves
		}
	}
	b.Movement = state.BuoyancyMovement(c.enum(j, jsonkey.MovementType, state.BuoyancyMovementNames(), int(b.Movement)))
	b.BigWaveProbability = c.Float(j, jsonkey.BigWaveProbability, b.BigWaveProbability)
	if b.BigWaveProbability < 0 || b.BigWaveProbability > 1 {
		c.Warn(fmt.Errorf("big_wave_probability %v outside 0..1, clamped", b.BigWaveProbability))
		b.BigWaveProbability = min(max(b.BigWaveProbability, 0), 1)
	}
	b.BigWaveSpeed = c.Float(j, jsonkey.BigWaveSpeed, b.BigWaveSpeed)
	b.DragDownOnRemoved = c.Float(j, jsonkey.DragDownOnBuoyancyRemoved, b.DragDownOnRemoved)
	if b.DragDownOnRemoved < 0 {
		c.Warn(fmt.Errorf("drag_down_on_buoyancy_removed %v below 0, set to 0", b.DragDownOnRemoved))
		b.DragDownOnRemoved = 0
	}
	b.CanAutoStepFromLiquid = c.Bool(j, jsonkey.CanAutoStepFromLiquid, b.CanAutoStepFromLiquid)
	b.LiquidBlocks = c.Descriptors(j, jsonkey.LiquidBlocks)
	return b
}

// RailMovementConfig reads minecraft:rail_movement.
func (c *Context) RailMovementConfig(j Object) state.RailMovementConfig {
	r := state.DefaultRailMovement()
	r.MaxSpeed = c.Float(j, jsonkey.MaxSpeed, r.MaxSpeed)
	return r
}

// RailSensorConfig reads minecraft:rail_sensor.
func (c *Context) RailSensorConfig(j Object) state.RailSensorConfig {
	r := state.DefaultRailSensor()
	r.CheckBlockTypes = c.Bool(j, jsonkey.CheckBlockTypes, r.CheckBlockTypes)
	r.TickCommandBlockOnActivate = c.Bool(j, jsonkey.TickCommandBlockOnActivate, r.TickCommandBlockOnActivate)
	r.TickCommandBlockOnDeactivate = c.Bool(j, jsonkey.TickCommandBlockOnDeactivate, r.TickCommandBlockOnDeactivate)
	r.EjectOnActivate = c.Bool(j, jsonkey.EjectOnActivate, r.EjectOnActivate)
	r.EjectOnDeactivate = c.Bool(j, jsonkey.EjectOnDeactivate, r.EjectOnDeactivate)
	r.OnActivate = c.FullTrigger(j, jsonkey.OnActivate)
	r.OnDeactivate = c.FullTrigger(j, jsonkey.OnDeactivate)
	return r
}

// ValueConfig reads a component whose one member is value.
func (c *Context) ValueConfig(j Object, def state.ValueConfig) state.ValueConfig {
	def.Value = c.Float(j, jsonkey.Value, def.Value)
	return def
}

// WaterMovementConfig reads minecraft:water_movement.
func (c *Context) WaterMovementConfig(j Object) state.WaterMovementConfig {
	w := state.DefaultWaterMovement()
	w.DragFactor = c.Float(j, jsonkey.DragFactor, w.DragFactor)
	return w
}

// VariableMaxAutoStepConfig reads minecraft:variable_max_auto_step.
func (c *Context) VariableMaxAutoStepConfig(j Object) state.VariableMaxAutoStepConfig {
	v := state.DefaultVariableMaxAutoStep()
	v.Base = c.Float(j, jsonkey.BaseValue, v.Base)
	v.Controlled = c.Float(j, jsonkey.ControlledValue, v.Controlled)
	v.JumpPrevented = c.Float(j, jsonkey.JumpPreventedValue, v.JumpPrevented)
	return v
}

// JumpStaticConfig reads minecraft:jump.static.
func (c *Context) JumpStaticConfig(j Object) state.JumpStaticConfig {
	s := state.DefaultJumpStatic()
	s.JumpPower = c.Float(j, jsonkey.JumpPower, s.JumpPower)
	return s
}

// JumpDynamicConfig reads minecraft:jump.dynamic.
func (c *Context) JumpDynamicConfig(j Object) state.JumpDynamicConfig {
	d := state.DefaultJumpDynamic()
	d.Regular = c.jumpInfo(j, jsonkey.RegularSkipData, d.Regular)
	d.Fast = c.jumpInfo(j, jsonkey.FastSkipData, d.Fast)
	return d
}

func (c *Context) jumpInfo(j Object, k string, def state.JumpInfo) state.JumpInfo {
	o, err := ParseObject(j[k])
	if err != nil {
		c.Warn(fmt.Errorf("%s: %w", k, err))
		return def
	}
	def.DistanceScale = c.Float(o, jsonkey.DistanceScale, def.DistanceScale)
	def.Height = c.Float(o, jsonkey.Height, def.Height)
	def.JumpDelay = c.Int(o, jsonkey.JumpDelay, def.JumpDelay)
	def.AnimationDuration = c.Int(o, jsonkey.AnimationDuration, def.AnimationDuration)
	return def
}

// SlowdownImmunityConfig reads minecraft:block_movement_slowdown_immunity.
func (c *Context) SlowdownImmunityConfig(j Object) state.SlowdownImmunityConfig {
	return state.SlowdownImmunityConfig{Blocks: c.Descriptors(j, jsonkey.Blocks)}
}

// enum reads a string member as its index in names, warning on a name not
// in the list.
func (c *Context) enum(j Object, k string, names []string, def int) int {
	if !j.Has(k) {
		return def
	}
	s := c.String(j, k, "")
	if i := slices.Index(names, s); i >= 0 {
		return i
	}
	c.Warn(fmt.Errorf("%s: unknown value %q", k, s))
	return def
}

// readPhysics reads the physics-style components into s. Buoyant keeps
// its wave timer from prev while its JSON is unchanged.
func (c *Context) readPhysics(s, prev *state.Set, read func(string) (Object, bool), same func(...string) bool) {
	if j, ok := read(PhysicsName); ok {
		p := c.PhysicsConfig(j)
		s.Physics = &p
	}
	if j, ok := read(CollisionBoxName); ok {
		b := c.CollisionBoxConfig(j)
		s.CollisionBox = &b
	}
	if j, ok := read(CustomHitTestName); ok {
		h := c.CustomHitTestConfig(j)
		s.CustomHitTest = &h
	}
	if j, ok := read(PushableName); ok {
		byEntity, byBlock := c.pushable(j)
		if byEntity {
			s.PushableByEntity = state.NewPushableByEntity(state.DefaultPushableByEntity())
		}
		s.PushableByBlock = byBlock
	}
	if j, ok := read(PushableByEntityName); ok {
		s.PushableByEntity = state.NewPushableByEntity(c.PushableByEntityConfig(j))
	}
	if _, ok := read(PushableByBlockName); ok {
		s.PushableByBlock = true
	}
	if j, ok := read(BuoyantName); ok {
		if s.Buoyant = prev.Buoyant; s.Buoyant == nil || !same(BuoyantName) {
			s.Buoyant = state.NewBuoyant(c.BuoyantConfig(j))
		}
	}
	if j, ok := read(RailMovementName); ok {
		r := c.RailMovementConfig(j)
		s.RailMovement = &r
	}
	if j, ok := read(RailSensorName); ok {
		s.RailSensor = state.NewRailSensor(c.RailSensorConfig(j))
	}
	if j, ok := read(FrictionModifierName); ok {
		v := c.ValueConfig(j, state.DefaultFrictionModifier())
		s.FrictionModifier = &v
	}
	if j, ok := read(AirDragModifierName); ok {
		v := c.ValueConfig(j, state.DefaultAirDragModifier())
		s.AirDragModifier = &v
	}
	if j, ok := read(BouncinessName); ok {
		v := c.ValueConfig(j, state.DefaultBounciness())
		s.Bounciness = &v
	}
	if j, ok := read(MovementSoundOffsetName); ok {
		v := c.ValueConfig(j, state.ValueConfig{})
		s.MovementSoundOffset = &v
	}
	if j, ok := read(WaterMovementName); ok {
		w := c.WaterMovementConfig(j)
		s.WaterMovement = &w
	}
	if j, ok := read(VariableMaxAutoStepName); ok {
		v := c.VariableMaxAutoStepConfig(j)
		s.VariableMaxAutoStep = &v
	}
	if j, ok := read(JumpStaticName); ok {
		js := c.JumpStaticConfig(j)
		s.JumpStatic = &js
	}
	if j, ok := read(JumpDynamicName); ok {
		// BDS logs an error and keeps the static jump when a mob lists
		// both (1.21.3).
		if s.JumpStatic != nil {
			c.Warn(fmt.Errorf("both %s and %s: the dynamic jump is ignored", JumpStaticName, JumpDynamicName))
		} else {
			jd := c.JumpDynamicConfig(j)
			s.JumpDynamic = &jd
		}
	}
	if j, ok := read(SlowdownImmunityName); ok {
		si := c.SlowdownImmunityConfig(j)
		s.SlowdownImmunity = &si
	}
	_, s.BlockClimber = read(BlockClimberName)
	_, s.CanStandOnPowderSnow = read(CanStandOnPowderSnowName)
	_, s.CanStandOnBrittleIce = read(CanStandOnBrittleIceName)
	_, s.InputGroundControl = read(InputGroundControlName)
}

// physicsChanged applies minecraft:physics's three flags when the
// component is added or its JSON changes, as BDS
// does, drops a removed buoyant component's mob by its drag, and sets the
// marker components' flags as they come and go. What BDS does with the
// flags when minecraft:physics is removed was not read; they are left.
func physicsChanged(m behavior.Mob, s, prev *state.Set, prevComps, comps definition.Group) {
	old, had := prevComps[PhysicsName]
	now := comps[PhysicsName]
	if s.Physics != nil && (!had || string(old) != string(now)) {
		s.Physics.Apply(m)
	}
	if prev.Buoyant != nil && s.Buoyant == nil {
		prev.Buoyant.Removed(m)
	}
	state.SetFlags(m, state.PhysicsFlagComponents(), hasIn(prevComps), hasIn(comps))
}

// hasIn returns a test that a group lists a component.
func hasIn(g definition.Group) func(string) bool {
	return func(n string) bool { _, ok := g[n]; return ok }
}
