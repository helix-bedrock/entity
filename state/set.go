package state

import "github.com/helix-bedrock/entity/behavior"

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
	// AngryAfterGoals leaves angry out of Tick: the engine runs TickAngry
	// after the mob's goals, where BDS 1.26.60 runs its angry system. A
	// target the goals pick that angry rejects is then dropped in the same
	// tick and never reaches the clients.
	AngryAfterGoals bool
}

// TickAngry runs angry alone, for an engine that set TickInput's
// AngryAfterGoals and runs it after the goals.
func (s *Set) TickAngry(env *Env) {
	if s == nil || s.Angry == nil || env.Self == nil || env.World == nil {
		return
	}
	s.Angry.Tick(env)
}

// Tick runs the ticking components once: ageable, breedable, tamemount,
// angry, interact, transformation, hurt_on_condition, breathable,
// burns_in_daylight, leashable, attack_cooldown, rail_sensor, the timers
// and world components (damage_over_time to instant_despawn, see
// tickOthers) and despawn. BDS runs each from its own system; this
// order is not BDS's system order, which was not read. It reports that
// the mob's transformation is due; the engine then transforms it.
func (s *Set) Tick(env *Env, in TickInput) (transform bool) {
	if s == nil || env.Self == nil || env.World == nil {
		return false
	}
	if s.Ageable != nil {
		s.Ageable.Tick(env)
	}
	if s.Breedable != nil {
		s.Breedable.Tick(env)
	}
	if s.Tamemount != nil {
		s.Tamemount.Tick(env)
	}
	if s.Angry != nil && !in.AngryAfterGoals {
		s.Angry.Tick(env)
	}
	if s.Interact != nil {
		s.Interact.Tick()
	}
	if s.Transformation != nil {
		transform = s.Transformation.Tick(env)
	}
	if s.HurtOnCondition != nil {
		s.HurtOnCondition.Tick(env)
	}
	if s.Breathable != nil {
		s.Breathable.Tick(env, in.Invulnerable)
	}
	if s.BurnsInDaylight != nil {
		s.BurnsInDaylight.Tick(env)
	}
	if s.Leashable != nil {
		s.Leashable.Tick(env, in.LeashChunks)
	}
	if s.AttackCooldown != nil {
		s.AttackCooldown.Tick(env)
	}
	if s.RailSensor != nil {
		s.RailSensor.Tick(env, in.Rails)
	}
	s.tickOthers(env, in)
	if s.Despawn != nil {
		s.Despawn.Tick(env, in.Chunks)
	}
	return transform
}

// tickOthers runs the timers and the components that act around the mob.
func (s *Set) tickOthers(env *Env, in TickInput) {
	if s.DamageOverTime != nil {
		s.DamageOverTime.Tick(env)
	}
	if s.GrowsCrop != nil {
		s.GrowsCrop.Tick(env)
	}
	if s.DryingOutTimer != nil {
		s.DryingOutTimer.Tick(env, in.Splashed)
	}
	if s.Peek != nil {
		s.Peek.Tick(env)
	}
	if s.AmbientSound != nil {
		s.AmbientSound.Tick(env)
	}
	if s.Heartbeat != nil {
		s.Heartbeat.Tick(env.Self)
	}
	if s.Bribeable != nil {
		s.Bribeable.Tick()
	}
	if s.CelebrateHunt != nil {
		s.CelebrateHunt.Tick(env, in.CelebrationSound)
	}
	if s.Explode != nil {
		s.Explode.Tick(env, in.Actions)
	}
	if s.Teleport != nil {
		s.Teleport.Tick(env, in.Actions)
	}
	if s.LookedAt != nil {
		s.LookedAt.Tick(env)
	}
	if s.Trail != nil {
		Trail(env, s.Trail, in.Actions)
	}
	if s.GroupSize != nil {
		s.GroupSize.Tick(env)
	}
	if s.Home != nil {
		s.Home.Tick(env)
	}
	if s.InsideBlockNotifier != nil {
		s.InsideBlockNotifier.Tick(env)
	}
	if s.AreaAttack != nil {
		s.AreaAttack.Tick(env, in.Actions)
	}
	if s.MobEffect != nil {
		s.MobEffect.Tick(env, in.Actions)
	}
	if s.SpawnEntity != nil {
		s.SpawnEntity.Tick(env, in.Actions)
	}
	if s.CombatRegeneration != nil {
		s.CombatRegeneration.Tick(env)
	}
	if s.AngerLevel != nil {
		s.AngerLevel.Tick(env)
	}
	if s.SpellEffects != nil {
		s.SpellEffects.Tick(env.Self, in.Actions)
	}
	if s.InstantDespawn != nil {
		InstantDespawn(env, in.Chunks)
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
