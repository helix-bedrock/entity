package state

import (
	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/sensor"
)

// Set is a mob's state components; a nil member is a component the mob
// does not have.
type Set struct {
	Ageable         *Ageable
	Breedable       *Breedable
	Tameable        *Tameable
	Tamemount       *Tamemount
	Angry           *Angry
	Healable        *Healable
	Despawn         *Despawn
	Interact        *Interact
	Giveable        *Giveable
	Nameable        *Nameable
	Rideable        *Rideable
	AddRider        *AddRiderConfig
	Transformation  *Transformation
	HurtOnCondition *HurtOnCondition
	Breathable      *Breathable
	BurnsInDaylight *BurnsInDaylight
	Leashable       *Leashable
	LeashableTo     *LeashableToConfig
	// Attributes are the attribute components the mob lists, by name.
	Attributes       map[string]AttributeConfig
	Attack           *AttackConfig
	Equipment        *EquipmentConfig
	Equippable       *Equippable
	EquipmentChanged *EquipmentChanged
	ExperienceReward *ExperienceRewardConfig
	Scale            *ScaleConfig
	AttackCooldown   *AttackCooldown

	// The physics-style components. The marker components that only set
	// a flag are in PhysicsFlagComponents, not here.
	Physics              *PhysicsConfig
	CollisionBox         *CollisionBoxConfig
	CustomHitTest        *CustomHitTestConfig
	PushableByEntity     *PushableByEntity
	PushableByBlock      bool
	Buoyant              *Buoyant
	RailMovement         *RailMovementConfig
	RailSensor           *RailSensor
	FrictionModifier     *ValueConfig
	AirDragModifier      *ValueConfig
	Bounciness           *ValueConfig
	MovementSoundOffset  *ValueConfig
	WaterMovement        *WaterMovementConfig
	VariableMaxAutoStep  *VariableMaxAutoStepConfig
	JumpStatic           *JumpStaticConfig
	JumpDynamic          *JumpDynamicConfig
	SlowdownImmunity     *SlowdownImmunityConfig
	BlockClimber         bool
	CanStandOnPowderSnow bool
	// CanStandOnBrittleIce is minecraft:can_stand_on_brittle_ice: the mob
	// does not crack brittle ice it stands on (frostbite, stray).
	CanStandOnBrittleIce bool
	InputGroundControl   bool

	// The data, family and marker components. Marker flag components are
	// in MarkerFlagComponents; Markers holds the others the mob lists.
	IntData    []IntDataConfig
	TypeFamily *TypeFamilyConfig
	Markers    map[string]bool
	Sittable   *SittableConfig

	// The timers and the components that act on the mob or around it.
	DamageOverTime      *DamageOverTime
	DryingOutTimer      *DryingOutTimer
	InstantDespawn      *InstantDespawnConfig
	Peek                *Peek
	AmbientSound        *AmbientSoundInterval
	Heartbeat           *HeartbeatConfig
	Bribeable           *Bribeable
	CelebrateHunt       *CelebrateHunt
	Explode             *Explode
	Teleport            *Teleport
	LookedAt            *LookedAt
	Trail               *TrailConfig
	GroupSize           *GroupSize
	Home                *Home
	InsideBlockNotifier *InsideBlockNotifier
	AreaAttack          *AreaAttack
	MobEffect           *MobEffect
	SpawnEntity         *SpawnEntity
	BlockSensor         *BlockSensorConfig
	CombatRegeneration  *CombatRegeneration
	Trusting            *TrustingConfig
	Genetics            *Genetics
	AngerLevel          *AngerLevel
	RavagerBlocked      *RavagerBlockedConfig
	SpellEffects        *SpellEffects
	PreferredPath       *PreferredPathConfig
	BreakDoor           *BreakDoorConfig
	Shareables          *behavior.ShareablesConfig
	// Admire and Barter are minecraft:admire_item and minecraft:barter; the
	// mob's behavior.Items runs them.
	Admire *behavior.AdmireConfig
	Barter *behavior.BarterConfig

	// The components whose work is the engine's (engine.go).
	Loot                      *LootConfig
	Inventory                 *InventoryConfig
	EquipItem                 *EquipItemConfig
	TradeTable                *TradeTableConfig
	EconomyTradeTable         *EconomyTradeTableConfig
	Boss                      *BossConfig
	Shooter                   *ShooterConfig
	Balloonable               *BalloonableConfig
	Boostable                 *BoostableConfig
	ItemControllable          *ItemControllableConfig
	Dyeable                   *DyeableConfig
	BreakBlocks               *BreakBlocksConfig
	DashAction                *DashActionConfig
	VerticalMovementAction    *VerticalMovementActionConfig
	FreeCameraControlled      *FreeCameraControlledConfig
	ReflectProjectiles        *ReflectProjectilesConfig
	KnockbackRules            *KnockbackRulesConfig
	RaidTrigger               *RaidTriggerConfig
	MobEffectImmunity         *MobEffectImmunityConfig
	Insomnia                  *InsomniaConfig
	GrowsCrop                 *GrowsCrop
	Dweller                   *DwellerConfig
	Flocking                  *Flock
	GameEventMovementTracking *GameEventMovementTrackingConfig
	// Raw are the Passthrough components, as written.
	Raw RawComponents
}

// TickInput is the engine's answers a state tick needs beyond Env.
type TickInput struct {
	// Chunks may be nil, which turns off the despawn rules that need it.
	Chunks Chunks
	// Invulnerable is a player in creative or with the invulnerable
	// ability, who always breathes.
	Invulnerable bool
	// LeashChunks may be nil: a leashed mob whose holder is missing then
	// waits and never drops the leash.
	LeashChunks LeashChunks
	// Rails may be nil, which turns off rail_sensor.
	Rails Rails
	// Actions may be nil, which turns off the components that hurt, give
	// effects, place blocks, teleport, explode or spawn.
	Actions Actions
	// Splashed reports a water bottle splash on the mob this tick,
	// for drying_out_timer.
	Splashed bool
	// CelebrationSound reports that the mob plays celebrate_hunt's sound
	// (BDS 1.26.60: actor type bit 256, every Mob).
	CelebrationSound bool
	// Sensors are the mob's sensors, which tick between the components, and SensorEnv what they
	// run with. Nil turns them off.
	Sensors   *sensor.Set
	SensorEnv *sensor.Env
}

// Tick runs the ticking components and the sensors once, in the order of BDS's systems (read in
// 1.21.3, checked for explode, timer and target_nearby_sensor in 1.26.70; rail_sensor and
// spell_effects were not found in it). BDS runs them after the mob's own tick, its goals, its
// navigation and its controls: a target the goals pick reaches target_nearby_sensor in the same
// tick, and one that angry rejects is dropped before the clients hear of it. What a sensor adds
// ticks from the next tick on. It reports that the mob's transformation is due; the engine then
// transforms it.
func (s *Set) Tick(env *Env, in TickInput) (transform bool) {
	if s == nil || env.Self == nil || env.World == nil {
		return false
	}
	in.Sensors.TickEnvironment(in.SensorEnv)
	s.tickBody(env, in)
	in.Sensors.TickTimer(in.SensorEnv)
	transform = s.tickChange(env, in)
	in.Sensors.TickTarget(in.SensorEnv)
	s.tickAround(env, in)
	in.Sensors.TickScheduler(in.SensorEnv)
	s.tickLeave(env, in)
	in.Sensors.TickEntity(in.SensorEnv)
	s.tickOthers(env, in)
	return transform
}

// tickBody runs what comes before the timer: age, fuse, anger, breath and the like.
func (s *Set) tickBody(env *Env, in TickInput) {
	if s.BurnsInDaylight != nil {
		s.BurnsInDaylight.Tick(env)
	}
	if s.Ageable != nil {
		s.Ageable.Tick(env)
	}
	if s.AttackCooldown != nil {
		s.AttackCooldown.Tick(env)
	}
	if s.Breedable != nil {
		s.Breedable.Tick(env)
	}
	if s.Bribeable != nil {
		s.Bribeable.Tick()
	}
	if s.Explode != nil {
		s.Explode.Tick(env, in.Actions)
	}
	if s.Angry != nil {
		s.Angry.Tick(env)
	}
	if s.Breathable != nil {
		s.Breathable.Tick(env, in.Invulnerable)
	}
	if s.DamageOverTime != nil {
		s.DamageOverTime.Tick(env)
	}
	if s.Teleport != nil {
		s.Teleport.Tick(env, in.Actions)
	}
	if s.Tamemount != nil {
		s.Tamemount.Tick(env)
	}
	if s.DryingOutTimer != nil {
		s.DryingOutTimer.Tick(env, in.Splashed)
	}
}

// tickChange runs what comes between the timer and the target sensor. It reports that the mob's
// transformation is due.
func (s *Set) tickChange(env *Env, in TickInput) (transform bool) {
	if s.Peek != nil {
		s.Peek.Tick(env)
	}
	if s.Leashable != nil {
		s.Leashable.Tick(env, in.LeashChunks)
	}
	if s.Transformation != nil {
		transform = s.Transformation.Tick(env)
	}
	if s.Trail != nil {
		Trail(env, s.Trail, in.Actions)
	}
	return transform
}

// tickAround runs what comes between the target sensor and the scheduler.
func (s *Set) tickAround(env *Env, in TickInput) {
	if s.LookedAt != nil {
		s.LookedAt.Tick(env)
	}
	if s.RailSensor != nil {
		s.RailSensor.Tick(env, in.Rails)
	}
	if s.SpawnEntity != nil {
		s.SpawnEntity.Tick(env, in.Actions)
	}
}

// tickLeave runs what comes between the scheduler and the entity sensor.
func (s *Set) tickLeave(env *Env, in TickInput) {
	if s.Despawn != nil {
		s.Despawn.Tick(env, in.Chunks)
	}
	if s.InstantDespawn != nil {
		InstantDespawn(env, in.Chunks)
	}
	if s.HurtOnCondition != nil {
		s.HurtOnCondition.Tick(env)
	}
	if s.Interact != nil {
		s.Interact.Tick()
	}
	if s.AreaAttack != nil {
		s.AreaAttack.Tick(env, in.Actions)
	}
	if s.MobEffect != nil {
		s.MobEffect.Tick(env, in.Actions)
	}
}

// tickOthers runs what comes after the entity sensor.
func (s *Set) tickOthers(env *Env, in TickInput) {
	if s.GroupSize != nil {
		s.GroupSize.Tick(env)
	}
	if s.CelebrateHunt != nil {
		s.CelebrateHunt.Tick(env, in.CelebrationSound)
	}
	if s.InsideBlockNotifier != nil {
		s.InsideBlockNotifier.Tick(env)
	}
	if s.Home != nil {
		s.Home.Tick(env)
	}
	if s.CombatRegeneration != nil {
		s.CombatRegeneration.Tick(env)
	}
	if s.SpellEffects != nil {
		s.SpellEffects.Tick(env.Self, in.Actions)
	}
	if s.AmbientSound != nil {
		s.AmbientSound.Tick(env)
	}
	if s.AngerLevel != nil {
		s.AngerLevel.Tick(env)
	}
	if s.Heartbeat != nil {
		s.Heartbeat.Tick(env.Self)
	}
	if s.GrowsCrop != nil {
		s.GrowsCrop.Tick(env)
	}
}

// BeforeMove runs the components BDS runs as movement systems before the
// mob moves: buoyant. l may be nil, which keeps the mob from floating.
func (s *Set) BeforeMove(env *Env, l Liquids) {
	if s != nil && s.Buoyant != nil {
		s.Buoyant.Tick(env, l)
	}
}

// AfterMove pushes the actors around the mob, as BDS does
// after the mob's travel. dst is scratch space for the actor query and is
// returned for reuse.
func (s *Set) AfterMove(env *Env, w PushWorld, dst []behavior.Actor) []behavior.Actor {
	if s == nil {
		return PushActors(env, nil, w, dst)
	}
	return PushActors(env, s.PushableByEntity, w, dst)
}
