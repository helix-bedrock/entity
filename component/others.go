package component

import (
	"encoding/json"
	"fmt"

	"github.com/helix-bedrock/entity/difficulty"
	"github.com/helix-bedrock/protocol/packet"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/state"
)

// The names of the remaining state components.
const (
	TypeFamilyName                = componentname.TypeFamily
	SittableName                  = componentname.Sittable
	DamageOverTimeName            = componentname.DamageOverTime
	DryingOutTimerName            = componentname.DryingOutTimer
	InstantDespawnName            = componentname.InstantDespawn
	PeekName                      = componentname.Peek
	AmbientSoundIntervalName      = componentname.AmbientSoundInterval
	HeartbeatName                 = componentname.Heartbeat
	BribeableName                 = componentname.Bribeable
	CelebrateHuntName             = componentname.CelebrateHunt
	AdmireItemName                = componentname.AdmireItem
	BarterName                    = componentname.Barter
	ExplodeName                   = componentname.Explode
	TeleportName                  = componentname.Teleport
	TrailName                     = componentname.Trail
	GroupSizeName                 = componentname.GroupSize
	HomeName                      = componentname.Home
	InsideBlockNotifierName       = componentname.InsideBlockNotifier
	AreaAttackName                = componentname.AreaAttack
	MobEffectName                 = componentname.MobEffect
	SpawnEntityName               = componentname.SpawnEntity
	BlockSensorName               = componentname.BlockSensor
	CombatRegenerationName        = componentname.CombatRegeneration
	TrustingName                  = componentname.Trusting
	GeneticsName                  = componentname.Genetics
	AngerLevelName                = componentname.AngerLevel
	RavagerBlockedName            = componentname.RavagerBlocked
	SpellEffectsName              = componentname.SpellEffects
	PreferredPathName             = componentname.PreferredPath
	BreakDoorName                 = componentname.AnnotationBreakDoor
	ShareablesName                = componentname.Shareables
	LootName                      = componentname.Loot
	InventoryName                 = componentname.Inventory
	EquipItemName                 = componentname.EquipItem
	TradeTableName                = componentname.TradeTable
	EconomyTradeTableName         = componentname.EconomyTradeTable
	BossName                      = componentname.Boss
	ShooterName                   = componentname.Shooter
	BalloonableName               = componentname.Balloonable
	BoostableName                 = componentname.Boostable
	ItemControllableName          = componentname.ItemControllable
	DyeableName                   = componentname.IsDyeable
	BreakBlocksName               = componentname.BreakBlocks
	DashActionName                = componentname.DashAction
	VerticalMovementActionName    = componentname.VerticalMovementAction
	FreeCameraControlledName      = componentname.FreeCameraControlled
	ReflectProjectilesName        = componentname.ReflectProjectiles
	KnockbackRulesName            = componentname.ApplyKnockbackRules
	RaidTriggerName               = componentname.RaidTrigger
	MobEffectImmunityName         = componentname.MobEffectImmunity
	InsomniaName                  = componentname.Insomnia
	GrowsCropName                 = componentname.GrowsCrop
	DwellerName                   = componentname.Dweller
	FlockingName                  = componentname.Flocking
	GameEventMovementTrackingName = componentname.GameEventMovementTracking
	LookedAtName                  = componentname.LookedAt
)

// readOthers reads the components of state's markers.go, timers.go,
// world.go, social.go and engine.go into s. The running ones keep their
// state from prev while their JSON is unchanged.
func (c *Context) readOthers(env *state.Env, s, prev *state.Set, comps definition.Group, read func(string) (Object, bool), same func(...string) bool) {
	var r behavior.Random
	if env.World != nil {
		r = env.World.Random()
	}
	for name, key := range state.IntDataComponents() {
		if j, ok := read(name); ok {
			s.IntData = append(s.IntData, state.IntDataConfig{Key: key, Value: c.Int(j, jsonkey.Value, 0)})
		}
	}
	if j, ok := read(TypeFamilyName); ok {
		s.TypeFamily = &state.TypeFamilyConfig{Families: c.Descriptors(j, jsonkey.Family)}
	}
	for _, name := range state.MarkerComponents() {
		if _, ok := comps[name]; ok {
			if s.Markers == nil {
				s.Markers = map[string]bool{}
			}
			s.Markers[name] = true
		}
	}
	if j, ok := read(SittableName); ok {
		s.Sittable = &state.SittableConfig{SitEvent: c.Trigger(j, jsonkey.SitEvent), StandEvent: c.Trigger(j, jsonkey.StandEvent)}
	}
	c.readTimers(env, s, prev, read, same, r)
	c.readWorld(s, prev, read, same)
	c.readSocial(s, prev, read, same, r)
	c.readEngine(s, read)
	for _, name := range state.Passthrough() {
		if raw, ok := comps[name]; ok {
			if s.Raw == nil {
				s.Raw = state.RawComponents{}
			}
			s.Raw[name] = raw
		}
	}
}

func (c *Context) readTimers(env *state.Env, s, prev *state.Set, read func(string) (Object, bool), same func(...string) bool, r behavior.Random) {
	if j, ok := read(DamageOverTimeName); ok {
		if s.DamageOverTime = prev.DamageOverTime; s.DamageOverTime == nil || !same(DamageOverTimeName) {
			s.DamageOverTime = state.NewDamageOverTime(c.DamageOverTimeConfig(j))
		}
	}
	if j, ok := read(DryingOutTimerName); ok {
		if s.DryingOutTimer = prev.DryingOutTimer; s.DryingOutTimer == nil || !same(DryingOutTimerName) {
			s.DryingOutTimer = state.NewDryingOutTimer(state.DryingOutTimerConfig{
				TotalTime:             c.Ticks(j, jsonkey.TotalTime, 0),
				WaterBottleRefillTime: c.Ticks(j, jsonkey.WaterBottleRefillTime, 0),
				DriedOut:              c.FullTrigger(j, jsonkey.DriedOutEvent),
				StoppedDryingOut:      c.FullTrigger(j, jsonkey.StoppedDryingOutEvent),
				RecoverAfterDriedOut:  c.FullTrigger(j, jsonkey.RecoverAfterDriedOutEvent),
			})
		}
	}
	if j, ok := read(InstantDespawnName); ok {
		s.InstantDespawn = &state.InstantDespawnConfig{RemoveChildEntities: c.Bool(j, jsonkey.RemoveChildEntities, false)}
	}
	if j, ok := read(PeekName); ok {
		if s.Peek = prev.Peek; s.Peek == nil || !same(PeekName) {
			p := state.DefaultPeek()
			p.OnOpen, p.OnClose, p.OnTargetOpen = c.FullTrigger(j, jsonkey.OnOpen), c.FullTrigger(j, jsonkey.OnClose), c.FullTrigger(j, jsonkey.OnTargetOpen)
			s.Peek = state.NewPeek(p)
		}
	}
	if j, ok := read(AmbientSoundIntervalName); ok {
		if s.AmbientSound = prev.AmbientSound; s.AmbientSound == nil || !same(AmbientSoundIntervalName) {
			s.AmbientSound = state.NewAmbientSoundInterval(c.AmbientSoundIntervalConfig(j), env.Self)
		}
	}
	if j, ok := read(HeartbeatName); ok {
		def := 0
		if c.Resolver != nil {
			def = c.Resolver.Sound(packet.SoundEventHeartbeat)
		}
		h := state.HeartbeatConfig{Interval: c.molang(j, jsonkey.Interval), Sound: c.Sound(j, jsonkey.SoundEvent, def)}
		s.Heartbeat = &h
	}
	if j, ok := read(BribeableName); ok {
		if s.Bribeable = prev.Bribeable; s.Bribeable == nil || !same(BribeableName) {
			b := state.DefaultBribeable()
			b.Cooldown = c.Ticks(j, jsonkey.BribeCooldown, b.Cooldown)
			b.Items = c.Descriptors(j, jsonkey.BribeItems)
			s.Bribeable = state.NewBribeable(b)
		}
	}
	if j, ok := read(CelebrateHuntName); ok {
		if s.CelebrateHunt = prev.CelebrateHunt; s.CelebrateHunt == nil || !same(CelebrateHuntName) {
			s.CelebrateHunt = state.NewCelebrateHunt(state.CelebrateHuntConfig{
				Broadcast:     c.Bool(j, jsonkey.Broadcast, false),
				Radius:        c.Float(j, jsonkey.Radius, 0),
				Duration:      c.Ticks(j, jsonkey.Duration, 0),
				Targets:       c.filter(j, jsonkey.CelebrationTargets),
				Sound:         c.Sound(j, jsonkey.CelebrateSound, 0),
				SoundInterval: c.Range(j, jsonkey.SoundInterval, behavior.Range[float32]{}),
				SpecialOdds:   state.DefaultCelebrateSpecialOdds(),
			})
		}
	}
	if j, ok := read(ExplodeName); ok {
		if s.Explode = prev.Explode; s.Explode == nil || !same(ExplodeName) {
			s.Explode = state.NewExplode(c.ExplodeConfig(j), r)
		}
	}
}

// DamageOverTimeConfig reads minecraft:damage_over_time.
func (c *Context) DamageOverTimeConfig(j Object) state.DamageOverTimeConfig {
	d := state.DefaultDamageOverTime()
	d.DamagePerHurt = c.Int(j, alias(j, jsonkey.DamagePerHurt, jsonkey.DamagePerHurtCamel), d.DamagePerHurt)
	d.TimeBetweenHurt = c.Ticks(j, alias(j, jsonkey.TimeBetweenHurt, jsonkey.TimeBetweenHurtCamel), d.TimeBetweenHurt)
	return d
}

// AmbientSoundIntervalConfig reads minecraft:ambient_sound_interval.
func (c *Context) AmbientSoundIntervalConfig(j Object) state.AmbientSoundIntervalConfig {
	a := state.DefaultAmbientSoundInterval()
	a.Value = c.Float(j, jsonkey.Value, a.Value)
	a.Range = c.Float(j, jsonkey.Range, a.Range)
	a.Event = c.String(j, jsonkey.EventName, a.Event)
	for _, o := range objects(j[jsonkey.EventNames]) {
		a.Events = append(a.Events, state.AmbientSound{Condition: c.molang(o, jsonkey.Condition), Event: c.String(o, jsonkey.EventName, "")})
	}
	return a
}

// ExplodeConfig reads minecraft:explode; several members have an old
// camelCase name too.
func (c *Context) ExplodeConfig(j Object) state.ExplodeConfig {
	e := state.DefaultExplode()
	e.FuseLength = c.RangeTicks(j, alias(j, jsonkey.FuseLength, jsonkey.FuseLengthCamel), e.FuseLength)
	e.FuseLit = c.Bool(j, alias(j, jsonkey.FuseLit, jsonkey.FuseLitCamel), e.FuseLit)
	e.Power = c.Float(j, jsonkey.Power, e.Power)
	e.MaxResistance = c.Float(j, alias(j, jsonkey.MaxResistance, jsonkey.MaxResistanceCamel), e.MaxResistance)
	e.CausesFire = c.Bool(j, alias(j, jsonkey.CausesFire, jsonkey.CausesFireCamel), e.CausesFire)
	e.BreaksBlocks = c.Bool(j, jsonkey.BreaksBlocks, e.BreaksBlocks)
	e.FireAffectedByGriefing = c.Bool(j, alias(j, jsonkey.FireAffectedByGriefing, jsonkey.FireAffectedByGriefingCamel), e.FireAffectedByGriefing)
	e.DestroyByGriefing = c.Bool(j, alias(j, jsonkey.DestroyAffectedByGriefing, jsonkey.DestroyAffectedByGriefingCamel), e.DestroyByGriefing)
	e.AllowUnderwater = c.Bool(j, jsonkey.AllowUnderwater, e.AllowUnderwater)
	e.DamageScaling = c.Float(j, jsonkey.DamageScaling, e.DamageScaling)
	e.KnockbackScaling = c.Float(j, jsonkey.KnockbackScaling, e.KnockbackScaling)
	e.NegatesFallDamage = c.Bool(j, jsonkey.NegatesFallDamage, e.NegatesFallDamage)
	e.TogglesBlocks = c.Bool(j, jsonkey.TogglesBlocks, e.TogglesBlocks)
	e.ParticleEffect = c.String(j, jsonkey.ParticleEffect, e.ParticleEffect)
	e.SoundEffect = c.String(j, jsonkey.SoundEffect, e.SoundEffect)
	return e
}

func (c *Context) readWorld(s, prev *state.Set, read func(string) (Object, bool), same func(...string) bool) {
	if j, ok := read(GrowsCropName); ok {
		if s.GrowsCrop = prev.GrowsCrop; s.GrowsCrop == nil || !same(GrowsCropName) {
			var g state.GrowsCropConfig
			c.Into(j, &g)
			s.GrowsCrop = state.NewGrowsCrop(g)
		}
	}
	if j, ok := read(TeleportName); ok {
		if s.Teleport = prev.Teleport; s.Teleport == nil || !same(TeleportName) {
			s.Teleport = state.NewTeleport(c.TeleportConfig(j))
		}
	}
	if j, ok := read(LookedAtName); ok {
		if s.LookedAt = prev.LookedAt; s.LookedAt == nil || !same(LookedAtName) {
			s.LookedAt = state.NewLookedAt(c.LookedAtConfig(j))
		}
	}
	if j, ok := read(TrailName); ok {
		t := state.DefaultTrail()
		t.Block = c.String(j, jsonkey.BlockType, t.Block)
		t.Filter = c.filter(j, jsonkey.SpawnFilter)
		t.Offset = state.ClampOffset(c.Vec3(j, jsonkey.SpawnOffset, t.Offset))
		s.Trail = &t
	}
	if j, ok := read(GroupSizeName); ok {
		if s.GroupSize = prev.GroupSize; s.GroupSize == nil || !same(GroupSizeName) {
			g := state.DefaultGroupSize()
			g.Radius = c.Float(j, jsonkey.Radius, g.Radius)
			g.Filter = c.filter(j, jsonkey.Filters)
			s.GroupSize = state.NewGroupSize(g)
		}
	}
	if j, ok := read(HomeName); ok {
		h := state.DefaultHome()
		h.RestrictionRadius = c.Int(j, jsonkey.RestrictionRadius, h.RestrictionRadius)
		h.RestrictionType = c.String(j, jsonkey.RestrictionType, h.RestrictionType)
		h.Blocks = c.Descriptors(j, jsonkey.HomeBlockList)
		if s.Home = prev.Home; s.Home == nil {
			s.Home = state.NewHome(h)
		} else {
			s.Home.SetConfig(h)
		}
	}
	if j, ok := read(InsideBlockNotifierName); ok {
		if s.InsideBlockNotifier = prev.InsideBlockNotifier; s.InsideBlockNotifier == nil || !same(InsideBlockNotifierName) {
			var n state.InsideBlockNotifierConfig
			for _, o := range objects(j[jsonkey.BlockList]) {
				n.Blocks = append(n.Blocks, state.InsideBlock{
					Block:   c.Descriptors(o, jsonkey.Block),
					Entered: c.FullTrigger(o, jsonkey.EnteredBlockEvent),
					Exited:  c.FullTrigger(o, jsonkey.ExitedBlockEvent),
				})
			}
			s.InsideBlockNotifier = state.NewInsideBlockNotifier(n)
		}
	}
	if j, ok := read(AreaAttackName); ok {
		if s.AreaAttack = prev.AreaAttack; s.AreaAttack == nil || !same(AreaAttackName) {
			s.AreaAttack = state.NewAreaAttack(c.AreaAttackConfig(j))
		}
	}
	if j, ok := read(MobEffectName); ok {
		if s.MobEffect = prev.MobEffect; s.MobEffect == nil || !same(MobEffectName) {
			s.MobEffect = state.NewMobEffect(state.MobEffectConfig{
				Range:    c.Float(j, jsonkey.EffectRange, 0),
				Effect:   c.String(j, jsonkey.MobEffect, ""),
				Duration: c.Ticks(j, jsonkey.EffectTime, 0),
				Cooldown: c.Ticks(j, jsonkey.CooldownTime, 0),
				Ambient:  c.Bool(j, jsonkey.Ambient, false),
				Filter:   c.filter(j, jsonkey.EntityFilter),
			})
		}
	}
	if j, ok := read(SpawnEntityName); ok {
		if s.SpawnEntity = prev.SpawnEntity; s.SpawnEntity == nil || !same(SpawnEntityName) {
			s.SpawnEntity = state.NewSpawnEntity(c.SpawnEntityConfig(j))
		}
	}
	if j, ok := read(BlockSensorName); ok {
		b := state.BlockSensorConfig{Radius: c.Float(j, jsonkey.SensorRadius, 0), Sources: c.filterList(j, jsonkey.Sources)}
		for _, o := range objects(j[jsonkey.OnBreak]) {
			b.OnBreak = append(b.OnBreak, state.BlockBreakEntry{Blocks: c.Descriptors(o, jsonkey.BlockList), Event: c.Trigger(o, jsonkey.OnBlockBroken)})
		}
		s.BlockSensor = &b
	}
	if j, ok := read(CombatRegenerationName); ok {
		if s.CombatRegeneration = prev.CombatRegeneration; s.CombatRegeneration == nil || !same(CombatRegenerationName) {
			r := state.DefaultCombatRegeneration()
			r.Duration = c.Ticks(j, jsonkey.RegenerationDuration, r.Duration)
			r.ApplyToSelf = c.Bool(j, jsonkey.ApplyToSelf, r.ApplyToSelf)
			r.ApplyToFamily = c.Bool(j, jsonkey.ApplyToFamily, r.ApplyToFamily)
			s.CombatRegeneration = state.NewCombatRegeneration(r)
		}
	}
	if j, ok := read(PreferredPathName); ok {
		p := state.DefaultPreferredPath()
		p.DefaultBlockCost = c.Float(j, jsonkey.DefaultBlockCost, p.DefaultBlockCost)
		p.JumpCost = c.Float(j, jsonkey.JumpCost, p.JumpCost)
		p.MaxFallBlocks = c.Int(j, jsonkey.MaxFallBlocks, p.MaxFallBlocks)
		for _, o := range objects(j[jsonkey.PreferredPathBlocks]) {
			p.Costs = append(p.Costs, state.PathCost{Cost: c.Float(o, jsonkey.Cost, 0), Blocks: c.Descriptors(o, jsonkey.Blocks)})
		}
		s.PreferredPath = &p
	}
	if j, ok := read(BreakDoorName); ok {
		s.BreakDoor = c.breakDoor(j)
	}
}

// breakDoor reads minecraft:annotation.break_door as BDS: 12 seconds on
// hard by default, a negative break time is 0 with a warning, and an unknown
// difficulty keeps hard.
func (c *Context) breakDoor(j Object) *state.BreakDoorConfig {
	d := state.DefaultBreakDoor()
	d.BreakTime = c.Ticks(j, jsonkey.BreakTime, d.BreakTime)
	if d.BreakTime < 0 {
		c.Warn(fmt.Errorf("break_time: negative, using 0"))
		d.BreakTime = 0
	}
	d.MinDifficulty = int32(c.enum(j, jsonkey.MinDifficulty, difficulty.Names(), int(d.MinDifficulty))) //nolint:gosec // 0 to 3
	return &d
}

// lookedAtModes are the modes set_target names.
var lookedAtModes = map[string]int{
	"never":                  state.LookedAtNever,
	"once_and_stop_scanning": state.LookedAtOnceAndStop,
	"once_and_keep_scanning": state.LookedAtOnceAndKeepScanning,
}

// sightObstructions are the block shapes line_of_sight_obstruction_type names.
var sightObstructions = map[string]int{
	"outline":              state.LineOfSightOutline,
	"collision":            state.LineOfSightCollision,
	"collision_for_camera": state.LineOfSightCollisionForCamera,
}

// LookedAtConfig reads minecraft:looked_at as BDS's parser:
// an unknown set_target or line_of_sight_obstruction_type keeps the
// default, as BDS logs it and keeps its own.
func (c *Context) LookedAtConfig(j Object) state.LookedAtConfig {
	l := state.DefaultLookedAt()
	l.SearchRadius = c.Float(j, jsonkey.SearchRadius, l.SearchRadius)
	if m, ok := lookedAtModes[c.String(j, jsonkey.SetTarget, "")]; ok {
		l.SetTarget = m
	}
	if s, ok := sightObstructions[c.String(j, jsonkey.LineOfSightObstructionType, "")]; ok {
		l.LineOfSight = s
	}
	l.FindPlayersOnly = c.Bool(j, jsonkey.FindPlayersOnly, l.FindPlayersOnly)
	l.Cooldown = c.Range(j, jsonkey.LookedAtCooldown, l.Cooldown)
	l.FieldOfView = c.Float(j, jsonkey.FieldOfView, l.FieldOfView)
	l.ScaleFOVByDistance = c.Bool(j, jsonkey.ScaleFovByDistance, l.ScaleFOVByDistance)
	l.MinLookedAtDuration = c.Float(j, jsonkey.MinLookedAtDuration, l.MinLookedAtDuration)
	l.Filters = c.filter(j, jsonkey.Filters)
	l.LookedAt = c.FullTrigger(j, jsonkey.LookedAtEvent)
	l.NotLookedAt = c.FullTrigger(j, jsonkey.NotLookedAtEvent)
	if j.Has(jsonkey.LookAtLocations) {
		l.LookAtLocations = nil
		for _, o := range objects(j[jsonkey.LookAtLocations]) {
			loc := state.LookAtLocation{Location: actorLocation(c.String(o, jsonkey.Location, ""))}
			loc.VerticalOffset = c.Float(o, jsonkey.VerticalOffset, 0)
			l.LookAtLocations = append(l.LookAtLocations, loc)
		}
	}
	return l
}

// actorLocations are the attach points by the names look_at_locations uses.
var actorLocations = map[string]int{
	"feet": state.AttachFeet, "body": state.AttachBody, "weapon": state.AttachWeapon,
	"head": state.AttachHead, "drop_attach": state.AttachDrop, "explosion": state.AttachExplosion,
	"eyes": state.AttachEyes, "breathing": state.AttachBreathing, "mouth": state.AttachMouth,
}

// actorLocation is a BDS ActorLocation by its JSON name; unknown names are
// the head.
func actorLocation(name string) int {
	if a, ok := actorLocations[name]; ok {
		return a
	}
	return state.AttachHead
}

// TeleportConfig reads minecraft:teleport.
func (c *Context) TeleportConfig(j Object) state.TeleportConfig {
	t := state.DefaultTeleport()
	t.RandomTeleports = c.Bool(j, alias(j, jsonkey.RandomTeleports, jsonkey.RandomTeleportsCamel), t.RandomTeleports)
	t.MinRandomTime = c.Ticks(j, alias(j, jsonkey.MinRandomTeleportTime, jsonkey.MinRandomTeleportTimeCamel), t.MinRandomTime)
	t.MaxRandomTime = c.Ticks(j, alias(j, jsonkey.MaxRandomTeleportTime, jsonkey.MaxRandomTeleportTimeCamel), t.MaxRandomTime)
	t.Cube = c.Vec3(j, alias(j, jsonkey.RandomTeleportCube, jsonkey.RandomTeleportCubeCamel), t.Cube)
	t.TargetDistance = c.Float(j, alias(j, jsonkey.TargetDistance, jsonkey.TargetDistanceCamel), t.TargetDistance)
	t.TargetChance = c.Float(j, alias(j, jsonkey.TargetTeleportChance, jsonkey.TargetTpChance), t.TargetChance)
	t.LightChance = c.Float(j, alias(j, jsonkey.LightTeleportChance, jsonkey.LightTeleportChanceCamel), t.LightChance)
	t.DarkChance = c.Float(j, alias(j, jsonkey.DarkTeleportChance, jsonkey.DarkTeleportChanceCamel), t.DarkChance)
	t.TeleportsOnProjectileHit = c.Bool(j, jsonkey.TeleportsOnProjectileHit, t.TeleportsOnProjectileHit)
	return t
}

// AreaAttackConfig reads minecraft:area_attack.
func (c *Context) AreaAttackConfig(j Object) state.AreaAttackConfig {
	a := state.DefaultAreaAttack()
	a.DamageRange = c.Float(j, jsonkey.DamageRange, a.DamageRange)
	a.DamagePerTick = c.Int(j, jsonkey.DamagePerTick, a.DamagePerTick)
	if name := c.String(j, jsonkey.Cause, ""); name != "" && c.Resolver != nil {
		if cause, ok := c.Resolver.DamageCause(name); ok {
			a.Cause = cause
		} else {
			c.Warn(fmt.Errorf("cause: unknown damage cause %q", name))
		}
	}
	a.Cooldown = c.Ticks(j, jsonkey.DamageCooldown, a.Cooldown)
	a.Filter = c.filter(j, jsonkey.EntityFilter)
	a.PlaySound = c.Bool(j, jsonkey.PlayAttackSound, a.PlaySound)
	a.SelfAsSource = c.Bool(j, jsonkey.UseSelfAsDamageSource, a.SelfAsSource)
	a.DeathMessageOverride = c.String(j, jsonkey.DeathMessageOverride, a.DeathMessageOverride)
	return a
}

// SpawnEntityConfig reads minecraft:spawn_entity: one entry or a list,
// under entities or (the old form) the component itself.
func (c *Context) SpawnEntityConfig(j Object) state.SpawnEntityConfig {
	list := []Object{j}
	if j.Has(jsonkey.Entities) {
		list = objects(j[jsonkey.Entities])
	}
	var s state.SpawnEntityConfig
	for _, o := range list {
		e := state.DefaultSpawnEntry()
		e.MinWait = c.Ticks(o, jsonkey.MinWaitTime, e.MinWait)
		e.MaxWait = c.Ticks(o, jsonkey.MaxWaitTime, e.MaxWait)
		e.Sound = c.String(o, jsonkey.SpawnSound, e.Sound)
		if o.Has(jsonkey.SpawnItem) {
			e.Item = first(c.Descriptors(o, jsonkey.SpawnItem))
		}
		e.ItemEvent = c.FullTrigger(o, jsonkey.SpawnItemEvent)
		e.Entity = c.String(o, jsonkey.SpawnEntity, e.Entity)
		e.Event = c.String(o, jsonkey.SpawnEvent, e.Event)
		e.Method = c.String(o, jsonkey.SpawnMethod, e.Method)
		e.SingleUse = c.Bool(o, jsonkey.SingleUse, e.SingleUse)
		e.ShouldLeash = c.Bool(o, jsonkey.ShouldLeash, e.ShouldLeash)
		e.Count = c.Int(o, jsonkey.NumToSpawn, e.Count)
		e.Filters = c.filter(o, jsonkey.Filters)
		s.Entries = append(s.Entries, e)
	}
	return s
}

func (c *Context) readSocial(s, prev *state.Set, read func(string) (Object, bool), same func(...string) bool, r behavior.Random) {
	if j, ok := read(FlockingName); ok {
		if s.Flocking = prev.Flocking; s.Flocking == nil || !same(FlockingName) {
			var f state.FlockingConfig
			c.Into(j, &f)
			s.Flocking = state.NewFlock(f, r)
		}
	}
	if j, ok := read(TrustingName); ok {
		t := state.DefaultTrusting()
		t.Probability = c.Float(j, jsonkey.Probability, t.Probability)
		t.Items = c.Descriptors(j, jsonkey.TrustItems)
		t.OnTrust = c.FullTrigger(j, jsonkey.TrustEvent)
		s.Trusting = &t
	}
	if j, ok := read(GeneticsName); ok {
		if s.Genetics = prev.Genetics; s.Genetics == nil || !same(GeneticsName) {
			s.Genetics = state.NewGenetics(c.GeneticsConfig(j), r)
		}
	}
	if j, ok := read(AngerLevelName); ok {
		if s.AngerLevel = prev.AngerLevel; s.AngerLevel == nil || !same(AngerLevelName) {
			s.AngerLevel = state.NewAngerLevel(c.AngerLevelConfig(j))
		}
	}
	if j, ok := read(RavagerBlockedName); ok {
		b := state.RavagerBlockedConfig{KnockbackStrength: c.Float(j, jsonkey.KnockbackStrength, 3)}
		for _, o := range objects(j[jsonkey.ReactionChoices]) {
			b.Reactions = append(b.Reactions, state.WeightedTrigger{Weight: c.Int(o, jsonkey.Weight, 0), Trigger: c.FullTrigger(o, jsonkey.Value)})
		}
		s.RavagerBlocked = &b
	}
	if j, ok := read(SpellEffectsName); ok {
		if s.SpellEffects = prev.SpellEffects; s.SpellEffects == nil || !same(SpellEffectsName) {
			var e state.SpellEffectsConfig
			for _, o := range objects(j[jsonkey.AddEffects]) {
				e.Add = append(e.Add, state.SpellEffect{
					Effect: c.String(o, jsonkey.Effect, ""), Duration: c.Ticks(o, jsonkey.Duration, 0), Amplifier: c.Int(o, jsonkey.Amplifier, 0),
					Ambient: c.Bool(o, jsonkey.Ambient, false), Visible: c.Bool(o, jsonkey.Visible, true),
					ScreenAnimation: c.Bool(o, jsonkey.DisplayOnScreenAnimation, false),
				})
			}
			e.Remove = c.Descriptors(j, jsonkey.RemoveEffects)
			s.SpellEffects = state.NewSpellEffects(e)
		}
	}
	if j, ok := read(ShareablesName); ok {
		sh := behavior.DefaultShareables()
		c.Into(j, &sh)
		sh.Items = nil
		for _, o := range objects(j[jsonkey.Items]) {
			it := behavior.DefaultShareableItem()
			c.Into(o, &it)
			sh.Items = append(sh.Items, it)
		}
		s.Shareables = &sh
	}
	if j, ok := read(AdmireItemName); ok {
		a := behavior.DefaultAdmire()
		c.Into(j, &a)
		s.Admire = &a
	}
	if j, ok := read(BarterName); ok {
		b := behavior.DefaultBarter()
		c.Into(j, &b)
		s.Barter = &b
	}
}

// GeneticsConfig reads minecraft:genetics. An allele is a number or a
// range_min/range_max object.
func (c *Context) GeneticsConfig(j Object) state.GeneticsConfig {
	g := state.GeneticsConfig{MutationRate: c.Float(j, jsonkey.MutationRate, 0)}
	unset := state.AlleleRange{Min: -1, Max: -1}
	for _, o := range objects(j[jsonkey.Genes]) {
		gene := state.Gene{
			Name:         c.String(o, jsonkey.Name, ""),
			Alleles:      c.allele(o, jsonkey.AlleleRange, state.AlleleRange{}),
			Simplified:   c.Bool(o, jsonkey.UseSimplifiedBreeding, false),
			MutationRate: c.Float(o, jsonkey.MutationRate, -1),
		}
		for _, v := range objects(o[jsonkey.GeneticVariants]) {
			gene.Variants = append(gene.Variants, state.GeneticVariant{
				Main: c.allele(v, jsonkey.MainAllele, unset), Hidden: c.allele(v, jsonkey.HiddenAllele, unset),
				Either: c.allele(v, jsonkey.EitherAllele, unset), Both: c.allele(v, jsonkey.BothAllele, unset),
				Birth: c.FullTrigger(v, jsonkey.BirthEvent),
			})
		}
		g.Genes = append(g.Genes, gene)
	}
	return g
}

func (c *Context) allele(j Object, k string, def state.AlleleRange) state.AlleleRange {
	if !j.Has(k) {
		return def
	}
	r := c.RangeInt(j, k, behavior.Range[int32]{Min: def.Min, Max: def.Max})
	return state.AlleleRange{Min: r.Min, Max: r.Max}
}

// AngerLevelConfig reads minecraft:anger_level.
func (c *Context) AngerLevelConfig(j Object) state.AngerLevelConfig {
	a := state.AngerLevelConfig{
		AngryThreshold:              c.Int(j, jsonkey.AngryThreshold, 0),
		AngryBoost:                  c.Int(j, jsonkey.AngryBoost, 0),
		MaxAnger:                    c.Int(j, jsonkey.MaxAnger, 0),
		DecrementInterval:           c.Ticks(j, jsonkey.AngerDecrementInterval, 0),
		DefaultAnnoyingness:         c.Int(j, jsonkey.DefaultAnnoyingness, 0),
		ProjectileAnnoyance:         c.Int(j, jsonkey.DefaultProjectileAnnoyingness, 0),
		RemoveTargetsBelowThreshold: c.Bool(j, jsonkey.RemoveTargetsBelowAngryThreshold, false),
		Nuisance:                    c.filter(j, jsonkey.NuisanceFilter),
	}
	for _, o := range objects(j[jsonkey.OnIncreaseSounds]) {
		a.Sounds = append(a.Sounds, state.AngerSound{Condition: c.molang(o, jsonkey.Condition), Sound: c.Sound(o, jsonkey.Sound, 0)})
	}
	return a
}

// molang compiles a Molang member, nil when missing or not compilable.
func (c *Context) molang(j Object, k string) func(behavior.Mob) float32 {
	if !j.Has(k) || c.Resolver == nil {
		return nil
	}
	var src string
	if json.Unmarshal(j[k], &src) != nil {
		src = string(j[k])
	}
	eval, ok := c.Resolver.Molang(src)
	if !ok {
		c.Warn(fmt.Errorf("%s: not Molang: %q", k, src))
		return nil
	}
	return eval
}

func (c *Context) readEngine(s *state.Set, read func(string) (Object, bool)) {
	if j, ok := read(LootName); ok {
		var l state.LootConfig
		c.Into(j, &l)
		s.Loot = &l
	}
	if j, ok := read(InventoryName); ok {
		i := state.DefaultInventory()
		c.Into(j, &i)
		s.Inventory = &i
	}
	if j, ok := read(EquipItemName); ok {
		e := state.DefaultEquipItem()
		c.Into(j, &e)
		e.ExcludedItems = c.Descriptors(j, jsonkey.ExcludedItems)
		s.EquipItem = &e
	}
	if j, ok := read(TradeTableName); ok {
		var t state.TradeTableConfig
		c.Into(j, &t)
		s.TradeTable = &t
	}
	if j, ok := read(EconomyTradeTableName); ok {
		t := state.DefaultEconomyTradeTable()
		c.Into(j, &t)
		t.CuredDiscount = c.RangeInt(j, jsonkey.CuredDiscount, t.CuredDiscount)
		t.MaxCuredDiscount = c.RangeInt(j, jsonkey.MaxCuredDiscount, t.MaxCuredDiscount)
		s.EconomyTradeTable = &t
	}
	if j, ok := read(BossName); ok {
		var b state.BossConfig
		c.Into(j, &b)
		s.Boss = &b
	}
	if j, ok := read(ShooterName); ok {
		// sound defaults to the shoot level sound event, as BDS 1.26.60's shooter does: a
		// ghast's fireball is heard leaving it.
		sh := state.ShooterConfig{
			Def: c.String(j, jsonkey.Def, ""), AuxVal: c.Int(j, alias(j, jsonkey.AuxVal, jsonkey.AuxValCamel), -1),
			Power: c.Float(j, jsonkey.Power, 0), Magic: c.Bool(j, jsonkey.Magic, false), Sound: c.Sound(j, jsonkey.Sound, c.Resolver.Sound(packet.SoundEventShoot)),
		}
		for _, o := range objects(j[jsonkey.Projectiles]) {
			sh.Projectiles = append(sh.Projectiles, state.ShooterProjectile{
				Def: c.String(o, jsonkey.Def, ""), AuxVal: c.Int(o, alias(o, jsonkey.AuxVal, jsonkey.AuxValCamel), -1),
				Filters: c.filter(o, jsonkey.Filters), LoseTarget: c.Bool(o, jsonkey.LoseTarget, false),
				Chance: c.Float(o, jsonkey.Chance, 1),
			})
		}
		s.Shooter = &sh
	}
	if j, ok := read(BalloonableName); ok {
		b := state.DefaultBalloonable()
		b.SoftDistance = c.Float(j, jsonkey.SoftDistance, b.SoftDistance)
		b.MaxDistance = c.Float(j, jsonkey.MaxDistance, b.MaxDistance)
		b.Mass = c.Float(j, jsonkey.Mass, b.Mass)
		b.OnBalloon, b.OnUnballoon = c.FullTrigger(j, jsonkey.OnBalloon), c.FullTrigger(j, jsonkey.OnUnballoon)
		s.Balloonable = &b
	}
	if j, ok := read(BoostableName); ok {
		b := state.BoostableConfig{Duration: c.Ticks(j, jsonkey.Duration, 0), SpeedMultiplier: c.Float(j, jsonkey.SpeedMultiplier, 0)}
		for _, o := range objects(j[jsonkey.BoostItems]) {
			var it state.BoostItem
			c.Into(o, &it)
			b.Items = append(b.Items, it)
		}
		s.Boostable = &b
	}
	if j, ok := read(ItemControllableName); ok {
		s.ItemControllable = &state.ItemControllableConfig{ControlItems: c.Descriptors(j, jsonkey.ControlItems)}
	}
	if j, ok := read(DyeableName); ok {
		var d state.DyeableConfig
		c.Into(j, &d)
		s.Dyeable = &d
	}
	if j, ok := read(BreakBlocksName); ok {
		s.BreakBlocks = &state.BreakBlocksConfig{Blocks: c.Descriptors(j, jsonkey.BreakableBlocks)}
	}
	if j, ok := read(DashActionName); ok {
		s.DashAction = &state.DashActionConfig{
			Cooldown: c.Ticks(j, jsonkey.CooldownTime, 0), HorizontalMomentum: c.Float(j, jsonkey.HorizontalMomentum, 0),
			VerticalMomentum: c.Float(j, jsonkey.VerticalMomentum, 0), CanDashUnderwater: c.Bool(j, jsonkey.CanDashUnderwater, false),
			Direction: c.String(j, jsonkey.Direction, ""),
		}
	}
	if j, ok := read(VerticalMovementActionName); ok {
		var v state.VerticalMovementActionConfig
		c.Into(j, &v)
		s.VerticalMovementAction = &v
	}
	if j, ok := read(FreeCameraControlledName); ok {
		var f state.FreeCameraControlledConfig
		c.Into(j, &f)
		s.FreeCameraControlled = &f
	}
	if j, ok := read(ReflectProjectilesName); ok {
		s.ReflectProjectiles = &state.ReflectProjectilesConfig{
			AzimuthAngle: c.text(j, jsonkey.AzimuthAngle), ElevationAngle: c.text(j, jsonkey.ElevationAngle),
			ReflectionScale: c.text(j, jsonkey.ReflectionScale), Projectiles: c.Descriptors(j, jsonkey.ReflectedProjectiles),
			Sound: c.Sound(j, jsonkey.ReflectionSound, 0),
		}
	}
	if j, ok := read(KnockbackRulesName); ok {
		k := c.KnockbackRulesConfig(j)
		s.KnockbackRules = &k
	}
	if j, ok := read(RaidTriggerName); ok {
		s.RaidTrigger = &state.RaidTriggerConfig{Triggered: c.FullTrigger(j, jsonkey.TriggeredEvent)}
	}
	if j, ok := read(MobEffectImmunityName); ok {
		s.MobEffectImmunity = &state.MobEffectImmunityConfig{Effects: c.Descriptors(j, jsonkey.MobEffects)}
	}
	if j, ok := read(InsomniaName); ok {
		in := state.DefaultInsomnia()
		c.Into(j, &in)
		s.Insomnia = &in
	}
	if j, ok := read(DwellerName); ok {
		var d state.DwellerConfig
		c.Into(j, &d)
		s.Dweller = &d
	}
	if j, ok := read(GameEventMovementTrackingName); ok {
		g := state.DefaultGameEventMovementTracking()
		c.Into(j, &g)
		s.GameEventMovementTracking = &g
	}
}

// KnockbackRulesConfig reads minecraft:apply_knockback_rules, which mobs and projectiles have; what a
// preset leaves out is as in state.DefaultKnockbackPreset.
func (c *Context) KnockbackRulesConfig(j Object) state.KnockbackRulesConfig {
	var k state.KnockbackRulesConfig
	for _, o := range objects(j[jsonkey.Presets]) {
		d := state.DefaultKnockbackPreset()
		k.Presets = append(k.Presets, state.KnockbackPreset{
			Filter: c.filter(o, jsonkey.Filter), HorizontalPower: c.Float(o, jsonkey.HorizontalPower, d.HorizontalPower),
			VerticalPower: c.Float(o, jsonkey.VerticalPower, d.VerticalPower), VerticalVelocityCap: c.Float(o, jsonkey.VerticalVelocityCap, d.VerticalVelocityCap),
			SlowdownScale:   c.Float(o, jsonkey.SlowdownScale, d.SlowdownScale),
			CheckImmersed:   c.Bool(o, jsonkey.CheckIfTargetIsImmersedInWater, false),
			ScaleWithDamage: c.Bool(o, jsonkey.ScaleWithDamage, false),
			Mode:            c.String(o, jsonkey.KnockbackMode, ""), ExtraApproach: c.String(o, jsonkey.ExtraKnockbackApproach, ""),
		})
	}
	return k
}

// text reads a member that is a string or a number as its text.
func (c *Context) text(j Object, k string) string {
	if !j.Has(k) {
		return ""
	}
	var s string
	if json.Unmarshal(j[k], &s) == nil {
		return s
	}
	return string(j[k])
}

// othersChanged writes the data and flags of the remaining components as
// they come and go, as their initialize and uninitialize do.
func othersChanged(m state.Mob, s, prev *state.Set, prevComps, comps definition.Group) {
	for name, key := range state.IntDataComponents() {
		old, had := prevComps[name]
		now, has := comps[name]
		if has && (!had || string(old) != string(now)) {
			for _, d := range s.IntData {
				if d.Key == key {
					d.Apply(m)
				}
			}
		}
	}
	state.SetFlags(m, state.MarkerFlagComponents(), hasIn(prevComps), hasIn(comps))
	if prev.Sittable != nil && s.Sittable == nil {
		state.SittableRemoved(m)
	}
	if prev.Explode != nil && s.Explode == nil {
		state.ExplodeRemoved(m)
	}
	if s.Heartbeat != nil && prev.Heartbeat == nil {
		s.Heartbeat.Apply(m)
	}
}
