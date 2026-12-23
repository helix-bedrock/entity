package jsonkey

// Field names of behaviour-pack entity files: components, events and filters.
const (
	// AcceptedItems is the "accepted_items" field: a name or descriptor, or a list of them.
	AcceptedItems = "accepted_items"
	// Add is the "add" field: the component groups an event or interaction adds
	// ({component_groups: [...]}). Read by packages component and definition.
	Add = "add"
	// AddEffects is the "add_effects" field.
	AddEffects = "add_effects"
	// AdmireItemSound is the "admire_item_sound" field: a sound event.
	AdmireItemSound = "admire_item_sound"
	// AllOf is the "all_of" field.
	AllOf = "all_of"
	// AlleleRange is the "allele_range" field: a gene's allele.
	AlleleRange = "allele_range"
	// AllowNameTagRenaming is the "allow_name_tag_renaming" field.
	AllowNameTagRenaming = "allow_name_tag_renaming"
	// AllowNameTagRenamingCamel is the other spelling of AllowNameTagRenaming, "allowNameTagRenaming".
	AllowNameTagRenamingCamel = "allowNameTagRenaming"
	// AllowSitting is the "allow_sitting" field.
	AllowSitting = "allow_sitting"
	// AllowSittingCamel is the other spelling of AllowSitting, "allowSitting".
	AllowSittingCamel = "allowSitting"
	// AllowUnderwater is the "allow_underwater" field: a bool.
	AllowUnderwater = "allow_underwater"
	// AllowedItems is the "allowed_items" field.
	AllowedItems = "allowed_items"
	// AlwaysLookForLeader is the "always_look_for_leader" field: a bool.
	AlwaysLookForLeader = "always_look_for_leader"
	// AlwaysShow is the "always_show" field.
	AlwaysShow = "always_show"
	// AlwaysShowCamel is the other spelling of AlwaysShow, "alwaysShow".
	AlwaysShowCamel = "alwaysShow"
	// Ambient is the "ambient" field: a bool.
	Ambient = "ambient"
	// Amplifier is the "amplifier" field: a whole number.
	Amplifier = "amplifier"
	// AngerDecrementInterval is the "anger_decrement_interval" field: seconds, read as ticks.
	AngerDecrementInterval = "anger_decrement_interval"
	// AngleOfViewHorizontal is the "angle_of_view_horizontal" field: a whole number.
	AngleOfViewHorizontal = "angle_of_view_horizontal"
	// AngleOfViewVertical is the "angle_of_view_vertical" field: a whole number.
	AngleOfViewVertical = "angle_of_view_vertical"
	// AngryBoost is the "angry_boost" field: a whole number.
	AngryBoost = "angry_boost"
	// AngrySound is the "angry_sound" field: a sound event.
	AngrySound = "angry_sound"
	// AngryThreshold is the "angry_threshold" field: a whole number.
	AngryThreshold = "angry_threshold"
	// AnimationDuration is the "animation_duration" field: a whole number.
	AnimationDuration = "animation_duration"
	// AnyOf is the "any_of" field.
	AnyOf = "any_of"
	// ApplyGravity is the "apply_gravity" field: a bool.
	ApplyGravity = "apply_gravity"
	// ApplyToFamily is the "apply_to_family" field: a bool.
	ApplyToFamily = "apply_to_family"
	// ApplyToSelf is the "apply_to_self" field: a bool.
	ApplyToSelf = "apply_to_self"
	// AttackCooldown is the "attack_cooldown" field: seconds, read as ticks.
	AttackCooldown = "attack_cooldown"
	// AttackCooldownCompleteEvent is the "attack_cooldown_complete_event" field: an event to fire.
	AttackCooldownCompleteEvent = "attack_cooldown_complete_event"
	// AttackCooldownTime is the "attack_cooldown_time" field: a number or a [min, max] range.
	AttackCooldownTime = "attack_cooldown_time"
	// AttackDuration is the "attack_duration" field: seconds, read as ticks.
	AttackDuration = "attack_duration"
	// AttackInterval is the "attack_interval" field.
	AttackInterval = "attack_interval"
	// AttackRange is the "attack_range" field: a number or a [min, max] range.
	AttackRange = "attack_range"
	// AttackSound is the "attack_sound" field: a sound event.
	AttackSound = "attack_sound"
	// AttackTime is the "attack_time" field: seconds, read as ticks.
	AttackTime = "attack_time"
	// AttackTypes is the "attack_types" field: a string.
	AttackTypes = "attack_types"
	// AttemptTemperMod is the "attempt_temper_mod" field.
	AttemptTemperMod = "attempt_temper_mod"
	// AttemptTemperModCamel is the other spelling of AttemptTemperMod, "attemptTemperMod".
	AttemptTemperModCamel = "attemptTemperMod"
	// AutoRejectItems is the "auto_reject_items" field.
	AutoRejectItems = "auto_reject_items"
	// AutoRejectItemsCamel is the other spelling of AutoRejectItems, "autoRejectItems".
	AutoRejectItemsCamel = "autoRejectItems"
	// AuxVal is the "aux_val" field.
	AuxVal = "aux_val"
	// AuxValCamel is the other spelling of AuxVal, "auxVal".
	AuxValCamel = "auxVal"
	// AvoidBlockSound is the "avoid_block_sound" field: a sound event.
	AvoidBlockSound = "avoid_block_sound"
	// AvoidMobSound is the "avoid_mob_sound" field: a sound event.
	AvoidMobSound = "avoid_mob_sound"
	// AzimuthAngle is the "azimuth_angle" field.
	AzimuthAngle = "azimuth_angle"
	// BabyType is the "baby_type" field: a string.
	BabyType = "baby_type"
	// BaseBuoyancy is the "base_buoyancy" field: a number.
	BaseBuoyancy = "base_buoyancy"
	// BaseDelay is the "base_delay" field: seconds, read as ticks.
	BaseDelay = "base_delay"
	// BaseValue is the "base_value" field: a number.
	BaseValue = "base_value"
	// BeginTransformSound is the "begin_transform_sound" field: a name or descriptor, or a list of
	// them.
	BeginTransformSound = "begin_transform_sound"
	// BigWaveProbability is the "big_wave_probability" field: a number.
	BigWaveProbability = "big_wave_probability"
	// BigWaveSpeed is the "big_wave_speed" field: a number.
	BigWaveSpeed = "big_wave_speed"
	// BirthEvent is the "birth_event" field: an event to fire.
	BirthEvent = "birth_event"
	// BlendAttributes is the "blend_attributes" field: a bool.
	BlendAttributes = "blend_attributes"
	// Block is the "block" field: a name or descriptor, or a list of them. Read
	// by packages component, definition and trace.
	Block = "block"
	// BlockAssistChance is the "block_assist_chance" field: a number.
	BlockAssistChance = "block_assist_chance"
	// BlockChance is the "block_chance" field: a number.
	BlockChance = "block_chance"
	// BlockList is the "block_list" field.
	BlockList = "block_list"
	// BlockMax is the "block_max" field: a whole number.
	BlockMax = "block_max"
	// BlockRadius is the "block_radius" field: a whole number.
	BlockRadius = "block_radius"
	// BlockType is the "block_type" field: a string.
	BlockType = "block_type"
	// BlockTypes is the "block_types" field: a name or descriptor, or a list of them.
	BlockTypes = "block_types"
	// Blocks is the "blocks" field: a block descriptor or a list of them. Read
	// by package component.
	Blocks = "blocks"
	// BoostItems is the "boost_items" field.
	BoostItems = "boost_items"
	// BothAllele is the "both_allele" field: a gene's allele.
	BothAllele = "both_allele"
	// BreakTime is the "break_time" field: seconds, read as ticks.
	BreakTime = "break_time"
	// BreakableBlocks is the "breakable_blocks" field: a name or descriptor, or a list of them.
	BreakableBlocks = "breakable_blocks"
	// BreaksBlocks is the "breaks_blocks" field: a bool.
	BreaksBlocks = "breaks_blocks"
	// BreatheBlocks is the "breathe_blocks" field.
	BreatheBlocks = "breathe_blocks"
	// BreatheBlocksCamel is the other spelling of BreatheBlocks, "breatheBlocks".
	BreatheBlocksCamel = "breatheBlocks"
	// BreathesAir is the "breathes_air" field.
	BreathesAir = "breathes_air"
	// BreathesAirCamel is the other spelling of BreathesAir, "breathesAir".
	BreathesAirCamel = "breathesAir"
	// BreathesLava is the "breathes_lava" field.
	BreathesLava = "breathes_lava"
	// BreathesLavaCamel is the other spelling of BreathesLava, "breathesLava".
	BreathesLavaCamel = "breathesLava"
	// BreathesSolids is the "breathes_solids" field.
	BreathesSolids = "breathes_solids"
	// BreathesSolidsCamel is the other spelling of BreathesSolids, "breathesSolids".
	BreathesSolidsCamel = "breathesSolids"
	// BreathesWater is the "breathes_water" field.
	BreathesWater = "breathes_water"
	// BreathesWaterCamel is the other spelling of BreathesWater, "breathesWater".
	BreathesWaterCamel = "breathesWater"
	// BreedCooldown is the "breed_cooldown" field.
	BreedCooldown = "breed_cooldown"
	// BreedCooldownCamel is the other spelling of BreedCooldown, "breedCooldown".
	BreedCooldownCamel = "breedCooldown"
	// BreedEvent is the "breed_event" field: an event to fire.
	BreedEvent = "breed_event"
	// BreedItems is the "breed_items" field.
	BreedItems = "breed_items"
	// BreedsWith is the "breeds_with" field: the mates a breedable mob takes and
	// the baby each gives: one {mate_type, baby_type, breed_event} or a list of
	// them. Read by package component.
	BreedsWith = "breeds_with"
	// BribeCooldown is the "bribe_cooldown" field: seconds, read as ticks.
	BribeCooldown = "bribe_cooldown"
	// BribeItems is the "bribe_items" field: a name or descriptor, or a list of them.
	BribeItems = "bribe_items"
	// Broadcast is the "broadcast" field: a bool.
	Broadcast = "broadcast"
	// BroadcastAnger is the "broadcast_anger" field.
	BroadcastAnger = "broadcast_anger"
	// BroadcastAngerCamel is the other spelling of BroadcastAnger, "broadcastAnger".
	BroadcastAngerCamel = "broadcastAnger"
	// BroadcastAngerOnAttack is the "broadcast_anger_on_attack" field: a bool.
	BroadcastAngerOnAttack = "broadcast_anger_on_attack"
	// BroadcastAngerOnBeingAttacked is the "broadcast_anger_on_being_attacked" field: a bool.
	BroadcastAngerOnBeingAttacked = "broadcast_anger_on_being_attacked"
	// BroadcastAngerWhenDying is the "broadcast_anger_when_dying" field.
	BroadcastAngerWhenDying = "broadcast_anger_when_dying"
	// BroadcastAngerWhenDyingCamel is the other spelling of BroadcastAngerWhenDying,
	// "broadcastAngerWhenDying".
	BroadcastAngerWhenDyingCamel = "broadcastAngerWhenDying"
	// BroadcastFilters is the "broadcast_filters" field.
	BroadcastFilters = "broadcast_filters"
	// BroadcastFiltersCamel is the other spelling of BroadcastFilters, "broadcastFilters".
	BroadcastFiltersCamel = "broadcastFilters"
	// BroadcastRange is the "broadcast_range" field.
	BroadcastRange = "broadcast_range"
	// BroadcastRangeCamel is the other spelling of BroadcastRange, "broadcastRange".
	BroadcastRangeCamel = "broadcastRange"
	// BroadcastTargets is the "broadcast_targets" field.
	BroadcastTargets = "broadcast_targets"
	// BroadcastTargetsCamel is the other spelling of BroadcastTargets, "broadcastTargets".
	BroadcastTargetsCamel = "broadcastTargets"
	// CalmEvent is the "calm_event" field: an event to fire.
	CalmEvent = "calm_event"
	// CanAutoStepFromLiquid is the "can_auto_step_from_liquid" field: a bool.
	CanAutoStepFromLiquid = "can_auto_step_from_liquid"
	// CanBeCut is the "can_be_cut" field: a bool.
	CanBeCut = "can_be_cut"
	// CanBeStolen is the "can_be_stolen" field: a bool.
	CanBeStolen = "can_be_stolen"
	// CanDashUnderwater is the "can_dash_underwater" field: a bool.
	CanDashUnderwater = "can_dash_underwater"
	// CanNapFilters is the "can_nap_filters" field: a filter object.
	CanNapFilters = "can_nap_filters"
	// CanPlace is the "can_place" field: a filter object.
	CanPlace = "can_place"
	// CanRetrieveFrom is the "can_retrieve_from" field: a bool.
	CanRetrieveFrom = "can_retrieve_from"
	// CanSpreadOnFire is the "can_spread_on_fire" field: a bool.
	CanSpreadOnFire = "can_spread_on_fire"
	// CanTake is the "can_take" field: a filter object.
	CanTake = "can_take"
	// CastDuration is the "cast_duration" field: seconds, read as ticks.
	CastDuration = "cast_duration"
	// Cause is the "cause" field: a string. Read by package component.
	Cause = "cause"
	// CausesFire is the "causes_fire" field.
	CausesFire = "causes_fire"
	// CausesFireCamel is the other spelling of CausesFire, "causesFire".
	CausesFireCamel = "causesFire"
	// CausesPregnancy is the "causes_pregnancy" field: a bool.
	CausesPregnancy = "causes_pregnancy"
	// CelebrateSound is the "celebrate_sound" field: a sound event.
	CelebrateSound = "celebrate_sound"
	// CelebrationSound is the "celebration_sound" field: a sound event.
	CelebrationSound = "celebration_sound"
	// CelebrationTargets is the "celebration_targets" field: a filter object.
	CelebrationTargets = "celebration_targets"
	// Chance is the "chance" field: a number. Read by package component.
	Chance = "chance"
	// ChanceToStart is the "chance_to_start" field: a number.
	ChanceToStart = "chance_to_start"
	// ChargeCooldownTime is the "charge_cooldown_time" field: a number or a [min, max] range.
	ChargeCooldownTime = "charge_cooldown_time"
	// ChargeSound is the "charge_sound" field: a sound event.
	ChargeSound = "charge_sound"
	// ChargeSpeedMultiplier is the "charge_speed_multiplier" field.
	ChargeSpeedMultiplier = "charge_speed_multiplier"
	// CheckBlockTypes is the "check_block_types" field: a bool.
	CheckBlockTypes = "check_block_types"
	// CheckIfTargetIsImmersedInWater is the "check_if_target_is_immersed_in_water" field: a bool.
	CheckIfTargetIsImmersedInWater = "check_if_target_is_immersed_in_water"
	// ComponentGroups is the "component_groups" field: a name or descriptor, or
	// a list of them. Read by packages component and definition.
	ComponentGroups = "component_groups"
	// Condition is the "condition" field.
	Condition = "condition"
	// ControlItems is the "control_items" field: a name or descriptor, or a list of them.
	ControlItems = "control_items"
	// ControlledValue is the "controlled_value" field: a number.
	ControlledValue = "controlled_value"
	// ControllingSeat is the "controlling_seat" field: a whole number.
	ControllingSeat = "controlling_seat"
	// Cooldown is the "cooldown" field: seconds, read as ticks. Read by package
	// component.
	Cooldown = "cooldown"
	// CooldownAfterBeingAttacked is the "cooldown_after_being_attacked" field: a number.
	CooldownAfterBeingAttacked = "cooldown_after_being_attacked"
	// CooldownDistance is the "cooldown_distance" field: a number or a [min, max] range.
	CooldownDistance = "cooldown_distance"
	// CooldownMax is the "cooldown_max" field: seconds, read as ticks.
	CooldownMax = "cooldown_max"
	// CooldownMin is the "cooldown_min" field: seconds, read as ticks.
	CooldownMin = "cooldown_min"
	// CooldownRange is the "cooldown_range" field: seconds, or a [min, max]
	// range of seconds, read as ticks. Read by package component.
	CooldownRange = "cooldown_range"
	// CooldownSeconds is the "cooldown_seconds" field: seconds, read as ticks.
	CooldownSeconds = "cooldown_seconds"
	// CooldownTime is the "cooldown_time" field: seconds, read as ticks. Read by
	// package component.
	CooldownTime = "cooldown_time"
	// Cost is the "cost" field: a number.
	Cost = "cost"
	// Count is the "count" field: a whole number.
	Count = "count"
	// CrouchingSkipInteract is the "crouching_skip_interact" field: a bool.
	CrouchingSkipInteract = "crouching_skip_interact"
	// CuredDiscount is the "cured_discount" field: a whole number or a [min, max] range.
	CuredDiscount = "cured_discount"
	// Damage is the "damage" field: a number or a [min, max] range.
	Damage = "damage"
	// DamageConditions is the "damage_conditions" field.
	DamageConditions = "damage_conditions"
	// DamageCooldown is the "damage_cooldown" field: seconds, read as ticks.
	DamageCooldown = "damage_cooldown"
	// DamageFilters is the "damage_filters" field.
	DamageFilters = "damage_filters"
	// DamageModifier is the "damage_modifier" field: a number.
	DamageModifier = "damage_modifier"
	// DamageMultiplier is the "damage_multiplier" field: a number.
	DamageMultiplier = "damage_multiplier"
	// DamagePerHurt is the "damage_per_hurt" field.
	DamagePerHurt = "damage_per_hurt"
	// DamagePerHurtCamel is the other spelling of DamagePerHurt, "damagePerHurt".
	DamagePerHurtCamel = "damagePerHurt"
	// DamagePerTick is the "damage_per_tick" field: a whole number.
	DamagePerTick = "damage_per_tick"
	// DamageRange is the "damage_range" field: a number.
	DamageRange = "damage_range"
	// DamageScaling is the "damage_scaling" field: a number.
	DamageScaling = "damage_scaling"
	// DamageSources is the "damage_sources" field: damage cause names. Read by
	// package component.
	DamageSources = "damage_sources"
	// DarkTeleportChance is the "dark_teleport_chance" field.
	DarkTeleportChance = "dark_teleport_chance"
	// DarkTeleportChanceCamel is the other spelling of DarkTeleportChance, "darkTeleportChance".
	DarkTeleportChanceCamel = "darkTeleportChance"
	// DealsDamage is the "deals_damage" field: a string. Read by package
	// component.
	DealsDamage = "deals_damage"
	// DeathMessageOverride is the "death_message_override" field: a string.
	DeathMessageOverride = "death_message_override"
	// Def is the "def" field: a string.
	Def = "def"
	// DefaultAnnoyingness is the "default_annoyingness" field: a whole number.
	DefaultAnnoyingness = "default_annoyingness"
	// DefaultBlockCost is the "default_block_cost" field: a number.
	DefaultBlockCost = "default_block_cost"
	// DefaultProjectileAnnoyingness is the "default_projectile_annoyingness" field: a whole number.
	DefaultProjectileAnnoyingness = "default_projectile_annoyingness"
	// DefaultTrigger is the "default_trigger" field: an event to fire.
	DefaultTrigger = "default_trigger"
	// Delay is the "delay" field: how long a delayed action waits: seconds, or
	// an object with a range. Read by package component.
	Delay = "delay"
	// DelayBeforeEating is the "delay_before_eating" field: a number.
	DelayBeforeEating = "delay_before_eating"
	// DelayPerSummon is the "delay_per_summon" field: seconds, read as ticks.
	DelayPerSummon = "delay_per_summon"
	// DelayRange is the "delay_range" field: a number or a [min, max] range.
	DelayRange = "delay_range"
	// DespawnFromChance is the "despawn_from_chance" field: a bool.
	DespawnFromChance = "despawn_from_chance"
	// DespawnFromDistance is the "despawn_from_distance" field.
	DespawnFromDistance = "despawn_from_distance"
	// DespawnFromInactivity is the "despawn_from_inactivity" field: a bool.
	DespawnFromInactivity = "despawn_from_inactivity"
	// DespawnFromSimulationEdge is the "despawn_from_simulation_edge" field: a bool.
	DespawnFromSimulationEdge = "despawn_from_simulation_edge"
	// DestinationContainerTypes is the "destination_container_types" field.
	DestinationContainerTypes = "destination_container_types"
	// DestinationPositionRange is the "destination_position_range" field: a number or a [min, max]
	// range.
	DestinationPositionRange = "destination_position_range"
	// DestroyAffectedByGriefing is the "destroy_affected_by_griefing" field.
	DestroyAffectedByGriefing = "destroy_affected_by_griefing"
	// DestroyAffectedByGriefingCamel is the other spelling of DestroyAffectedByGriefing,
	// "destroyAffectedByGriefing".
	DestroyAffectedByGriefingCamel = "destroyAffectedByGriefing"
	// Direction is the "direction" field: a string.
	Direction = "direction"
	// DisallowedItems is the "disallowed_items" field.
	DisallowedItems = "disallowed_items"
	// DismountMode is the "dismount_mode" field: a string.
	DismountMode = "dismount_mode"
	// DisplayOnScreenAnimation is the "display_on_screen_animation" field: a bool.
	DisplayOnScreenAnimation = "display_on_screen_animation"
	// DistanceScale is the "distance_scale" field: a number.
	DistanceScale = "distance_scale"
	// DoCasting is the "do_casting" field: a bool.
	DoCasting = "do_casting"
	// Domain is the "domain" field.
	Domain = "domain"
	// DragDownOnBuoyancyRemoved is the "drag_down_on_buoyancy_removed" field: a number.
	DragDownOnBuoyancyRemoved = "drag_down_on_buoyancy_removed"
	// DragFactor is the "drag_factor" field: a number.
	DragFactor = "drag_factor"
	// DriedOutEvent is the "dried_out_event" field: an event to fire.
	DriedOutEvent = "dried_out_event"
	// DropChance is the "drop_chance" field: a number.
	DropChance = "drop_chance"
	// DropEquipment is the "drop_equipment" field: a bool.
	DropEquipment = "drop_equipment"
	// DropInventory is the "drop_inventory" field: a bool.
	DropInventory = "drop_inventory"
	// DropItems is the "drop_items" field: a name or descriptor, or a list of them.
	DropItems = "drop_items"
	// Duration is the "duration" field: seconds, read as ticks. Read by package
	// component.
	Duration = "duration"
	// DurationDelta is the "duration_delta" field.
	DurationDelta = "duration_delta"
	// DurationDeltaCamel is the other spelling of DurationDelta, "durationDelta".
	DurationDeltaCamel = "durationDelta"
	// DurationRange is the "duration_range" field.
	DurationRange = "duration_range"
	// DurationUntilAttackSound is the "duration_until_attack_sound" field: seconds, read as ticks.
	DurationUntilAttackSound = "duration_until_attack_sound"
	// EatMobSound is the "eat_mob_sound" field.
	EatMobSound = "eat_mob_sound"
	// Effect is the "effect" field: a string.
	Effect = "effect"
	// EffectAmplifier is the "effect_amplifier" field: a whole number.
	EffectAmplifier = "effect_amplifier"
	// EffectDuration is the "effect_duration" field: a whole number.
	EffectDuration = "effect_duration"
	// EffectName is the "effect_name" field: a string.
	EffectName = "effect_name"
	// EffectRange is the "effect_range" field: a number.
	EffectRange = "effect_range"
	// EffectTime is the "effect_time" field: seconds, read as ticks.
	EffectTime = "effect_time"
	// Effects is the "effects" field.
	Effects = "effects"
	// EitherAllele is the "either_allele" field: a gene's allele.
	EitherAllele = "either_allele"
	// EjectOnActivate is the "eject_on_activate" field: a bool.
	EjectOnActivate = "eject_on_activate"
	// EjectOnDeactivate is the "eject_on_deactivate" field: a bool.
	EjectOnDeactivate = "eject_on_deactivate"
	// ElevationAngle is the "elevation_angle" field.
	ElevationAngle = "elevation_angle"
	// EnteredBlockEvent is the "entered_block_event" field: an event to fire.
	EnteredBlockEvent = "entered_block_event"
	// Entities is the "entities" field.
	Entities = "entities"
	// EntityCount is the "entity_count" field: a whole number.
	EntityCount = "entity_count"
	// EntityFilter is the "entity_filter" field: a filter object.
	EntityFilter = "entity_filter"
	// EntityLifespan is the "entity_lifespan" field: a number.
	EntityLifespan = "entity_lifespan"
	// EntityType is the "entity_type" field: a string. Read by package
	// component.
	EntityType = "entity_type"
	// EntityTypes is the "entity_types" field: a list of entity type entries,
	// each with filters and distances. Read by package component.
	EntityTypes = "entity_types"
	// EnvironmentRequirements is the "environment_requirements" field.
	EnvironmentRequirements = "environment_requirements"
	// Event is the "event" field: a string. Read by packages component,
	// definition and trace.
	Event = "event"
	// EventChoices is the "event_choices" field.
	EventChoices = "event_choices"
	// EventFilters is the "event_filters" field: a filter object an entity
	// sensor tests. Read by package component.
	EventFilters = "event_filters"
	// EventName is the "event_name" field: a string.
	EventName = "event_name"
	// EventNames is the "event_names" field.
	EventNames = "event_names"
	// ExcludedItems is the "excluded_items" field: a name or descriptor, or a list of them.
	ExcludedItems = "excluded_items"
	// ExitedBlockEvent is the "exited_block_event" field: an event to fire.
	ExitedBlockEvent = "exited_block_event"
	// ExtraBabyChance is the "extra_baby_chance" field.
	ExtraBabyChance = "extra_baby_chance"
	// ExtraBabyChanceCamel is the other spelling of ExtraBabyChance, "extraBabyChance".
	ExtraBabyChanceCamel = "extraBabyChance"
	// ExtraKnockbackApproach is the "extra_knockback_approach" field: a string.
	ExtraKnockbackApproach = "extra_knockback_approach"
	// Family is the "family" field: a name or descriptor, or a list of them.
	Family = "family"
	// FamilyTypes is the "family_types" field: a name or descriptor, or a list of them.
	FamilyTypes = "family_types"
	// FastSkipData is the "fast_skip_data" field.
	FastSkipData = "fast_skip_data"
	// FeedItems is the "feed_items" field: the items that feed a mob: names or
	// {item, growth} objects. Read by package component.
	FeedItems = "feed_items"
	// FeedText is the "feed_text" field: a string.
	FeedText = "feed_text"
	// FieldOfView is the "field_of_view" field: a number.
	FieldOfView = "field_of_view"
	// Filter is the "filter" field: a block filter. Read by package component.
	Filter = "filter"
	// Filters is the "filters" field: a filter object: one test, or all_of,
	// any_of and none_of lists. Read by packages component and definition.
	Filters = "filters"
	// FindPlayersOnly is the "find_players_only" field: a bool.
	FindPlayersOnly = "find_players_only"
	// FireAffectedByGriefing is the "fire_affected_by_griefing" field.
	FireAffectedByGriefing = "fire_affected_by_griefing"
	// FireAffectedByGriefingCamel is the other spelling of FireAffectedByGriefing,
	// "fireAffectedByGriefing".
	FireAffectedByGriefingCamel = "fireAffectedByGriefing"
	// FirstValid is the "first_valid" field.
	FirstValid = "first_valid"
	// FloatDuration is the "float_duration" field: a number or a [min, max] range.
	FloatDuration = "float_duration"
	// FollowDistance is the "follow_distance" field: a number.
	FollowDistance = "follow_distance"
	// ForbiddenBlocks is the "forbidden_blocks" field: a name or descriptor, or a list of them.
	ForbiddenBlocks = "forbidden_blocks"
	// ForceUse is the "force_use" field: a bool.
	ForceUse = "force_use"
	// FriendSearchArea is the "friend_search_area" field: three numbers.
	FriendSearchArea = "friend_search_area"
	// FriendTypes is the "friend_types" field.
	FriendTypes = "friend_types"
	// FuseLength is the "fuse_length" field.
	FuseLength = "fuse_length"
	// FuseLengthCamel is the other spelling of FuseLength, "fuseLength".
	FuseLengthCamel = "fuseLength"
	// FuseLit is the "fuse_lit" field.
	FuseLit = "fuse_lit"
	// FuseLitCamel is the other spelling of FuseLit, "fuseLit".
	FuseLitCamel = "fuseLit"
	// GeneratesBubbles is the "generates_bubbles" field.
	GeneratesBubbles = "generates_bubbles"
	// GeneratesBubblesCamel is the other spelling of GeneratesBubbles, "generatesBubbles".
	GeneratesBubblesCamel = "generatesBubbles"
	// Genes is the "genes" field.
	Genes = "genes"
	// GeneticVariants is the "genetic_variants" field.
	GeneticVariants = "genetic_variants"
	// GiveItem is the "give_item" field: a bool.
	GiveItem = "give_item"
	// GoalRadius is the "goal_radius" field.
	GoalRadius = "goal_radius"
	// GrowUp is the "grow_up" field: an event to fire.
	GrowUp = "grow_up"
	// Growth is the "growth" field: a number.
	Growth = "growth"
	// HardDistance is the "hard_distance" field.
	HardDistance = "hard_distance"
	// HasCollision is the "has_collision" field: a bool.
	HasCollision = "has_collision"
	// HasGravity is the "has_gravity" field: a bool.
	HasGravity = "has_gravity"
	// HealAmount is the "heal_amount" field: a whole number.
	HealAmount = "heal_amount"
	// Height is the "height" field: a number. Read by package component.
	Height = "height"
	// HeightAboveTargetRange is the "height_above_target_range" field: a number or a [min, max] range.
	HeightAboveTargetRange = "height_above_target_range"
	// HeightOffsetRange is the "height_offset_range" field: a number or a [min, max] range.
	HeightOffsetRange = "height_offset_range"
	// HiddenAllele is the "hidden_allele" field: a gene's allele.
	HiddenAllele = "hidden_allele"
	// HitDelayPct is the "hit_delay_pct" field.
	HitDelayPct = "hit_delay_pct"
	// Hitboxes is the "hitboxes" field.
	Hitboxes = "hitboxes"
	// HomeBlockList is the "home_block_list" field: a name or descriptor, or a list of them.
	HomeBlockList = "home_block_list"
	// HorizontalMomentum is the "horizontal_momentum" field: a number.
	HorizontalMomentum = "horizontal_momentum"
	// HorizontalPower is the "horizontal_power" field: a number.
	HorizontalPower = "horizontal_power"
	// HoverHeight is the "hover_height" field: a whole number or a [min, max] range.
	HoverHeight = "hover_height"
	// ID is the "id" field: a whole number.
	ID = "id"
	// IdleTime is the "idle_time" field: seconds, read as ticks.
	IdleTime = "idle_time"
	// InhaleTime is the "inhale_time" field.
	InhaleTime = "inhale_time"
	// InhaleTimeCamel is the other spelling of InhaleTime, "inhaleTime".
	InhaleTimeCamel = "inhaleTime"
	// InheritTamed is the "inherit_tamed" field: a bool.
	InheritTamed = "inherit_tamed"
	// InnerBoundaryTimeIncrease is the "inner_boundary_time_increase" field: a whole number.
	InnerBoundaryTimeIncrease = "inner_boundary_time_increase"
	// InsideRange is the "inside_range" field: a number.
	InsideRange = "inside_range"
	// InteractFilters is the "interact_filters" field: a filter object.
	InteractFilters = "interact_filters"
	// InteractText is the "interact_text" field: a string. Read by package
	// component.
	InteractText = "interact_text"
	// Interactions is the "interactions" field.
	Interactions = "interactions"
	// InterestTime is the "interest_time" field: seconds, read as ticks.
	InterestTime = "interest_time"
	// Interval is the "interval" field: a number or a [min, max] range. Read by
	// package component.
	Interval = "interval"
	// Into is the "into" field: a string.
	Into = "into"
	// IsPushable is the "is_pushable" field: a bool.
	IsPushable = "is_pushable"
	// IsPushableByPiston is the "is_pushable_by_piston" field: a bool.
	IsPushableByPiston = "is_pushable_by_piston"
	// Item is the "item" field: a name or descriptor, or a list of them. Read by
	// packages component and definition.
	Item = "item"
	// Items is the "items" field: a name or descriptor, or a list of them. Read
	// by package component.
	Items = "items"
	// JumpCooldownDuration is the "jump_cooldown_duration" field: seconds, read as ticks.
	JumpCooldownDuration = "jump_cooldown_duration"
	// JumpCooldownWhenHurtDuration is the "jump_cooldown_when_hurt_duration" field: seconds, read as
	// ticks.
	JumpCooldownWhenHurtDuration = "jump_cooldown_when_hurt_duration"
	// JumpCost is the "jump_cost" field: a number.
	JumpCost = "jump_cost"
	// JumpDelay is the "jump_delay" field: a number or a [min, max] range.
	JumpDelay = "jump_delay"
	// JumpPower is the "jump_power" field: a number.
	JumpPower = "jump_power"
	// JumpPreventedValue is the "jump_prevented_value" field: a number.
	JumpPreventedValue = "jump_prevented_value"
	// KeepLevel is the "keep_level" field: a bool.
	KeepLevel = "keep_level"
	// KeepOwner is the "keep_owner" field: a bool.
	KeepOwner = "keep_owner"
	// KickSpeedScale is the "kick_speed_scale" field: a number.
	KickSpeedScale = "kick_speed_scale"
	// KnockbackFilters is the "knockback_filters" field.
	KnockbackFilters = "knockback_filters"
	// KnockbackMode is the "knockback_mode" field: a string.
	KnockbackMode = "knockback_mode"
	// KnockbackScaling is the "knockback_scaling" field: a number.
	KnockbackScaling = "knockback_scaling"
	// KnockbackStrength is the "knockback_strength" field: a number.
	KnockbackStrength = "knockback_strength"
	// LandingDistanceFromTarget is the "landing_distance_from_target" field: a number or a [min, max]
	// range.
	LandingDistanceFromTarget = "landing_distance_from_target"
	// LastHurtDuration is the "last_hurt_duration" field: seconds, read as ticks.
	LastHurtDuration = "last_hurt_duration"
	// LayEggSound is the "lay_egg_sound" field.
	LayEggSound = "lay_egg_sound"
	// LeaderFilters is the "leader_filters" field: a filter object.
	LeaderFilters = "leader_filters"
	// LightTeleportChance is the "light_teleport_chance" field.
	LightTeleportChance = "light_teleport_chance"
	// LightTeleportChanceCamel is the other spelling of LightTeleportChance, "lightTeleportChance".
	LightTeleportChanceCamel = "lightTeleportChance"
	// LineOfSightObstructionType is the "line_of_sight_obstruction_type" field: a string.
	LineOfSightObstructionType = "line_of_sight_obstruction_type"
	// LiquidBlocks is the "liquid_blocks" field: a name or descriptor, or a list of them.
	LiquidBlocks = "liquid_blocks"
	// ListenTime is the "listen_time" field: a whole number.
	ListenTime = "listen_time"
	// Location is the "location" field: a string.
	Location = "location"
	// LockRiderRotation is the "lock_rider_rotation" field: a number.
	LockRiderRotation = "lock_rider_rotation"
	// LookAtLocations is the "look_at_locations" field.
	LookAtLocations = "look_at_locations"
	// LookAtTarget is the "look_at_target" field: a bool.
	LookAtTarget = "look_at_target"
	// LookTime is the "look_time" field: seconds, or a [min, max] range of
	// seconds, read as ticks. Read by package component.
	LookTime = "look_time"
	// LookedAtCooldown is the "looked_at_cooldown" field: a number or a [min, max] range.
	LookedAtCooldown = "looked_at_cooldown"
	// LookedAtEvent is the "looked_at_event" field: an event to fire.
	LookedAtEvent = "looked_at_event"
	// Looping is the "looping" field: a bool.
	Looping = "looping"
	// LoseTarget is the "lose_target" field: a bool.
	LoseTarget = "lose_target"
	// LoveFilters is the "love_filters" field: a filter object.
	LoveFilters = "love_filters"
	// Magic is the "magic" field: a bool.
	Magic = "magic"
	// MainAllele is the "main_allele" field: a gene's allele.
	MainAllele = "main_allele"
	// Mass is the "mass" field: a number.
	Mass = "mass"
	// MateType is the "mate_type" field.
	MateType = "mate_type"
	// MaterialType is the "material_type" field.
	MaterialType = "material_type"
	// Max is the "max" field: a number. Read by packages behavior and component.
	Max = "max"
	// MaxActivationRange is the "max_activation_range" field: a number.
	MaxActivationRange = "max_activation_range"
	// MaxAnger is the "max_anger" field: a whole number.
	MaxAnger = "max_anger"
	// MaxAngleOfViewHorizontal is the "max_angle_of_view_horizontal" field: a number.
	MaxAngleOfViewHorizontal = "max_angle_of_view_horizontal"
	// MaxCuredDiscount is the "max_cured_discount" field: a whole number or a [min, max] range.
	MaxCuredDiscount = "max_cured_discount"
	// MaxDelaySecs is the "max_delay_secs" field: a number.
	MaxDelaySecs = "max_delay_secs"
	// MaxDist is the "max_dist" field: a number.
	MaxDist = "max_dist"
	// MaxDistance is the "max_distance" field: a number. Read by package
	// component.
	MaxDistance = "max_distance"
	// MaxFallBlocks is the "max_fall_blocks" field: a whole number.
	MaxFallBlocks = "max_fall_blocks"
	// MaxHeight is the "max_height" field: a number.
	MaxHeight = "max_height"
	// MaxKickSpeed is the "max_kick_speed" field: a number.
	MaxKickSpeed = "max_kick_speed"
	// MaxLookCount is the "max_look_count" field: a whole number.
	MaxLookCount = "max_look_count"
	// MaxLookTime is the "max_look_time" field: a whole number.
	MaxLookTime = "max_look_time"
	// MaxPlayDurationSeconds is the "max_play_duration_seconds" field: seconds, read as ticks.
	MaxPlayDurationSeconds = "max_play_duration_seconds"
	// MaxRandomTeleportTime is the "max_random_teleport_time" field.
	MaxRandomTeleportTime = "max_random_teleport_time"
	// MaxRandomTeleportTimeCamel is the other spelling of MaxRandomTeleportTime,
	// "maxRandomTeleportTime".
	MaxRandomTeleportTimeCamel = "maxRandomTeleportTime"
	// MaxResistance is the "max_resistance" field.
	MaxResistance = "max_resistance"
	// MaxResistanceCamel is the other spelling of MaxResistance, "maxResistance".
	MaxResistanceCamel = "maxResistance"
	// MaxRiderCount is the "max_rider_count" field: a whole number.
	MaxRiderCount = "max_rider_count"
	// MaxSpeed is the "max_speed" field: a number.
	MaxSpeed = "max_speed"
	// MaxStalkDist is the "max_stalk_dist" field.
	MaxStalkDist = "max_stalk_dist"
	// MaxTemper is the "max_temper" field.
	MaxTemper = "max_temper"
	// MaxTemperCamel is the other spelling of MaxTemper, "maxTemper".
	MaxTemperCamel = "maxTemper"
	// MaxTurn is the "max_turn" field: a number.
	MaxTurn = "max_turn"
	// MaxWaitTime is the "max_wait_time" field: seconds, read as ticks.
	MaxWaitTime = "max_wait_time"
	// MaximumCount is the "maximum_count" field: a whole number.
	MaximumCount = "maximum_count"
	// Min is the "min" field.
	Min = "min"
	// MinActivationRange is the "min_activation_range" field: a number.
	MinActivationRange = "min_activation_range"
	// MinAngleOfViewHorizontal is the "min_angle_of_view_horizontal" field: a number.
	MinAngleOfViewHorizontal = "min_angle_of_view_horizontal"
	// MinDelaySecs is the "min_delay_secs" field: a number.
	MinDelaySecs = "min_delay_secs"
	// MinDifficulty is the "min_difficulty" field.
	MinDifficulty = "min_difficulty"
	// MinDistance is the "min_distance" field: a number.
	MinDistance = "min_distance"
	// MinKickSpeed is the "min_kick_speed" field: a number.
	MinKickSpeed = "min_kick_speed"
	// MinLookCount is the "min_look_count" field: a whole number.
	MinLookCount = "min_look_count"
	// MinLookTime is the "min_look_time" field: a whole number.
	MinLookTime = "min_look_time"
	// MinLookedAtDuration is the "min_looked_at_duration" field: a number.
	MinLookedAtDuration = "min_looked_at_duration"
	// MinPathTime is the "min_path_time" field: a whole number or a [min, max] range.
	MinPathTime = "min_path_time"
	// MinRandomTeleportTime is the "min_random_teleport_time" field.
	MinRandomTeleportTime = "min_random_teleport_time"
	// MinRandomTeleportTimeCamel is the other spelling of MinRandomTeleportTime,
	// "minRandomTeleportTime".
	MinRandomTeleportTimeCamel = "minRandomTeleportTime"
	// MinRangeInactivityTimer is the "min_range_inactivity_timer" field: a whole number.
	MinRangeInactivityTimer = "min_range_inactivity_timer"
	// MinRangeRandomChance is the "min_range_random_chance" field: a whole number.
	MinRangeRandomChance = "min_range_random_chance"
	// MinRiderCount is the "min_rider_count" field: a whole number.
	MinRiderCount = "min_rider_count"
	// MinTemper is the "min_temper" field.
	MinTemper = "min_temper"
	// MinTemperCamel is the other spelling of MinTemper, "minTemper".
	MinTemperCamel = "minTemper"
	// MinWaitTime is the "min_wait_time" field: seconds, read as ticks.
	MinWaitTime = "min_wait_time"
	// MinimumCount is the "minimum_count" field: a whole number.
	MinimumCount = "minimum_count"
	// MobEffect is the "mob_effect" field: a string.
	MobEffect = "mob_effect"
	// MobEffects is the "mob_effects" field: a name or descriptor, or a list of them.
	MobEffects = "mob_effects"
	// MovementType is the "movement_type" field.
	MovementType = "movement_type"
	// MustReach is the "must_reach" field: a bool.
	MustReach = "must_reach"
	// MustSee is the "must_see" field: a bool. Read by package component.
	MustSee = "must_see"
	// MustSeeForgetDuration is the "must_see_forget_duration" field: seconds,
	// read as ticks. Read by package component.
	MustSeeForgetDuration = "must_see_forget_duration"
	// MutationRate is the "mutation_rate" field: a number.
	MutationRate = "mutation_rate"
	// Name is the "name" field: a string. Read by package component.
	Name = "name"
	// NameActions is the "name_actions" field.
	NameActions = "name_actions"
	// NameFilter is the "name_filter" field: a name or descriptor, or a list of them.
	NameFilter = "name_filter"
	// NegatesFallDamage is the "negates_fall_damage" field: a bool.
	NegatesFallDamage = "negates_fall_damage"
	// NonBreatheBlocks is the "non_breathe_blocks" field.
	NonBreatheBlocks = "non_breathe_blocks"
	// NonBreatheBlocksCamel is the other spelling of NonBreatheBlocks, "nonBreatheBlocks".
	NonBreatheBlocksCamel = "nonBreatheBlocks"
	// NoneOf is the "none_of" field.
	NoneOf = "none_of"
	// NotLookedAtEvent is the "not_looked_at_event" field: an event to fire.
	NotLookedAtEvent = "not_looked_at_event"
	// NuisanceFilter is the "nuisance_filter" field: a filter object.
	NuisanceFilter = "nuisance_filter"
	// NumEntitiesSpawned is the "num_entities_spawned" field: a whole number.
	NumEntitiesSpawned = "num_entities_spawned"
	// NumToSpawn is the "num_to_spawn" field: a whole number.
	NumToSpawn = "num_to_spawn"
	// OffspringPairs is the "offspring_pairs" field.
	OffspringPairs = "offspring_pairs"
	// OnActivate is the "on_activate" field: an event to fire.
	OnActivate = "on_activate"
	// OnAdmireItemStart is the "on_admire_item_start" field: an event to fire.
	OnAdmireItemStart = "on_admire_item_start"
	// OnAdmireItemStop is the "on_admire_item_stop" field: an event to fire.
	OnAdmireItemStop = "on_admire_item_stop"
	// OnArrival is the "on_arrival" field: the events to fire.
	OnArrival = "on_arrival"
	// OnAttack is the "on_attack" field: an event to fire.
	OnAttack = "on_attack"
	// OnBalloon is the "on_balloon" field: an event to fire.
	OnBalloon = "on_balloon"
	// OnBlockBroken is the "on_block_broken" field: an event to fire.
	OnBlockBroken = "on_block_broken"
	// OnBreak is the "on_break" field.
	OnBreak = "on_break"
	// OnBred is the "on_bred" field: a name or descriptor, or a list of them.
	OnBred = "on_bred"
	// OnCelebrationEndEvent is the "on_celebration_end_event" field: the events to fire.
	OnCelebrationEndEvent = "on_celebration_end_event"
	// OnClose is the "on_close" field: an event to fire.
	OnClose = "on_close"
	// OnDamage is the "on_damage" field: an event to fire.
	OnDamage = "on_damage"
	// OnDamageSoundEvent is the "on_damage_sound_event" field: a sound event.
	OnDamageSoundEvent = "on_damage_sound_event"
	// OnDeactivate is the "on_deactivate" field: an event to fire.
	OnDeactivate = "on_deactivate"
	// OnDeath is the "on_death" field: a name or descriptor, or a list of them.
	OnDeath = "on_death"
	// OnDefendStart is the "on_defend_start" field: an event to fire.
	OnDefendStart = "on_defend_start"
	// OnDiggingStart is the "on_digging_start" field: the events to fire.
	OnDiggingStart = "on_digging_start"
	// OnDone is the "on_done" field: an event to fire.
	OnDone = "on_done"
	// OnDropAttempt is the "on_drop_attempt" field: an event to fire.
	OnDropAttempt = "on_drop_attempt"
	// OnEat is the "on_eat" field: the events to fire.
	OnEat = "on_eat"
	// OnEnd is the "on_end" field: an event to fire.
	OnEnd = "on_end"
	// OnEquip is the "on_equip" field: an event to fire.
	OnEquip = "on_equip"
	// OnEscape is the "on_escape" field: the events to fire.
	OnEscape = "on_escape"
	// OnEscapeEvent is the "on_escape_event" field: an event to fire.
	OnEscapeEvent = "on_escape_event"
	// OnFailDuringDigging is the "on_fail_during_digging" field: the events to fire.
	OnFailDuringDigging = "on_fail_during_digging"
	// OnFailDuringSearching is the "on_fail_during_searching" field: the events to fire.
	OnFailDuringSearching = "on_fail_during_searching"
	// OnFailed is the "on_failed" field: the events to fire.
	OnFailed = "on_failed"
	// OnGive is the "on_give" field: an event to fire.
	OnGive = "on_give"
	// OnHome is the "on_home" field: the events to fire.
	OnHome = "on_home"
	// OnIncreaseSounds is the "on_increase_sounds" field.
	OnIncreaseSounds = "on_increase_sounds"
	// OnInsideRange is the "on_inside_range" field: an event to fire.
	OnInsideRange = "on_inside_range"
	// OnInteract is the "on_interact" field: an event to fire.
	OnInteract = "on_interact"
	// OnItemFound is the "on_item_found" field: the events to fire.
	OnItemFound = "on_item_found"
	// OnItemThrow is the "on_item_throw" field: the events to fire.
	OnItemThrow = "on_item_throw"
	// OnKill is the "on_kill" field: an event to fire.
	OnKill = "on_kill"
	// OnLay is the "on_lay" field: the events to fire.
	OnLay = "on_lay"
	// OnLeash is the "on_leash" field: an event to fire.
	OnLeash = "on_leash"
	// OnNamed is the "on_named" field: an event to fire.
	OnNamed = "on_named"
	// OnOpen is the "on_open" field: an event to fire.
	OnOpen = "on_open"
	// OnOutsideRange is the "on_outside_range" field: an event to fire.
	OnOutsideRange = "on_outside_range"
	// OnPauseGrowth is the "on_pause_growth" field: an event to fire.
	OnPauseGrowth = "on_pause_growth"
	// OnPickupItemEnd is the "on_pickup_item_end" field: an event to fire.
	OnPickupItemEnd = "on_pickup_item_end"
	// OnPickupItemStart is the "on_pickup_item_start" field: an event to fire.
	OnPickupItemStart = "on_pickup_item_start"
	// OnPlace is the "on_place" field: the events to fire.
	OnPlace = "on_place"
	// OnReach is the "on_reach" field: the events to fire.
	OnReach = "on_reach"
	// OnResetGrowth is the "on_reset_growth" field: an event to fire.
	OnResetGrowth = "on_reset_growth"
	// OnRiderEnterEvent is the "on_rider_enter_event" field: an event to fire.
	OnRiderEnterEvent = "on_rider_enter_event"
	// OnRiderExitEvent is the "on_rider_exit_event" field: an event to fire.
	OnRiderExitEvent = "on_rider_exit_event"
	// OnRoarEnd is the "on_roar_end" field: an event to fire.
	OnRoarEnd = "on_roar_end"
	// OnSearchingStart is the "on_searching_start" field: the events to fire.
	OnSearchingStart = "on_searching_start"
	// OnStart is the "on_start" field: an event trigger ({event, target,
	// filters}). Read by package component.
	OnStart = "on_start"
	// OnStayCompleted is the "on_stay_completed" field: the events to fire.
	OnStayCompleted = "on_stay_completed"
	// OnSuccess is the "on_success" field: the events to fire.
	OnSuccess = "on_success"
	// OnTake is the "on_take" field: the events to fire.
	OnTake = "on_take"
	// OnTakeFlower is the "on_take_flower" field: the events to fire.
	OnTakeFlower = "on_take_flower"
	// OnTargetOpen is the "on_target_open" field: an event to fire.
	OnTargetOpen = "on_target_open"
	// OnTemptEnd is the "on_tempt_end" field: an event to fire.
	OnTemptEnd = "on_tempt_end"
	// OnTemptStart is the "on_tempt_start" field: an event to fire.
	OnTemptStart = "on_tempt_start"
	// OnUnballoon is the "on_unballoon" field: an event to fire.
	OnUnballoon = "on_unballoon"
	// OnUnequip is the "on_unequip" field: an event to fire.
	OnUnequip = "on_unequip"
	// OnUnleash is the "on_unleash" field: an event to fire.
	OnUnleash = "on_unleash"
	// OnUnleashInteractOnly is the "on_unleash_interact_only" field: a bool.
	OnUnleashInteractOnly = "on_unleash_interact_only"
	// OnVisionLostInsideRange is the "on_vision_lost_inside_range" field: an event to fire.
	OnVisionLostInsideRange = "on_vision_lost_inside_range"
	// Operator is the "operator" field.
	Operator = "operator"
	// OuterBoundaryTimeIncrease is the "outer_boundary_time_increase" field: a whole number.
	OuterBoundaryTimeIncrease = "outer_boundary_time_increase"
	// OutsideRange is the "outside_range" field: a number.
	OutsideRange = "outside_range"
	// OwnerOffset is the "owner_offset" field: three numbers.
	OwnerOffset = "owner_offset"
	// PanicSound is the "panic_sound" field: a sound event.
	PanicSound = "panic_sound"
	// ParticleColor is the "particle_color" field.
	ParticleColor = "particle_color"
	// ParticleEffect is the "particle_effect" field: a string.
	ParticleEffect = "particle_effect"
	// PassengerMaxWidth is the "passenger_max_width" field: a number.
	PassengerMaxWidth = "passenger_max_width"
	// PathFailTimeIncrease is the "path_fail_time_increase" field: a whole number.
	PathFailTimeIncrease = "path_fail_time_increase"
	// PauseGrowthItems is the "pause_growth_items" field: a name or descriptor, or a list of them.
	PauseGrowthItems = "pause_growth_items"
	// PersistTime is the "persist_time" field: seconds, read as ticks.
	PersistTime = "persist_time"
	// Pivot is the "pivot" field: three numbers.
	Pivot = "pivot"
	// PlaceableCarriedBlocks is the "placeable_carried_blocks" field.
	PlaceableCarriedBlocks = "placeable_carried_blocks"
	// PlayAttackSound is the "play_attack_sound" field: a bool.
	PlayAttackSound = "play_attack_sound"
	// PlaySound is the "play_sound" field: a bool.
	PlaySound = "play_sound"
	// PlaySoundCooldownInSeconds is the "play_sound_cooldown_in_seconds" field: a number.
	PlaySoundCooldownInSeconds = "play_sound_cooldown_in_seconds"
	// PlaySoundImpulseThreshold is the "play_sound_impulse_threshold" field: a number.
	PlaySoundImpulseThreshold = "play_sound_impulse_threshold"
	// Position is the "position" field: three numbers.
	Position = "position"
	// PostShootDelay is the "post_shoot_delay" field: seconds, read as ticks.
	PostShootDelay = "post_shoot_delay"
	// Potions is the "potions" field.
	Potions = "potions"
	// PounceMaxDist is the "pounce_max_dist" field.
	PounceMaxDist = "pounce_max_dist"
	// Power is the "power" field: a number.
	Power = "power"
	// PreRamSound is the "pre_ram_sound" field: a sound event.
	PreRamSound = "pre_ram_sound"
	// PreShootDelay is the "pre_shoot_delay" field: seconds, read as ticks.
	PreShootDelay = "pre_shoot_delay"
	// PreferredBlocks is the "preferred_blocks" field: a name or descriptor, or a list of them.
	PreferredBlocks = "preferred_blocks"
	// PreferredPathBlocks is the "preferred_path_blocks" field.
	PreferredPathBlocks = "preferred_path_blocks"
	// PrepareJumpDuration is the "prepare_jump_duration" field.
	PrepareJumpDuration = "prepare_jump_duration"
	// PrepareSound is the "prepare_sound" field: a sound event.
	PrepareSound = "prepare_sound"
	// PreserveEquipment is the "preserve_equipment" field: a bool.
	PreserveEquipment = "preserve_equipment"
	// Presets is the "presets" field: a list of preset objects, one per setting
	// group of the component. Read by package component.
	Presets = "presets"
	// Priority is the "priority" field: a whole number.
	Priority = "priority"
	// Probability is the "probability" field: a number.
	Probability = "probability"
	// Projectiles is the "projectiles" field.
	Projectiles = "projectiles"
	// ProtectionSlot is the "protection_slot" field: a string.
	ProtectionSlot = "protection_slot"
	// PullInEntities is the "pull_in_entities" field: a bool.
	PullInEntities = "pull_in_entities"
	// PushMode is the "push_mode" field.
	PushMode = "push_mode"
	// PushScaleOther is the "push_scale_other" field: a number.
	PushScaleOther = "push_scale_other"
	// PushScaleSelf is the "push_scale_self" field: a number.
	PushScaleSelf = "push_scale_self"
	// PushTowardsClosestSpace is the "push_towards_closest_space" field: a bool.
	PushTowardsClosestSpace = "push_towards_closest_space"
	// Radius is the "radius" field: a number. Read by package component.
	Radius = "radius"
	// RadiusRange is the "radius_range" field: a number or a [min, max] range.
	RadiusRange = "radius_range"
	// RamImpactSound is the "ram_impact_sound" field: a sound event.
	RamImpactSound = "ram_impact_sound"
	// RandomDamageRange is the "random_damage_range" field: a whole number or a [min, max] range.
	RandomDamageRange = "random_damage_range"
	// RandomInterval is the "randomInterval" field: a bool.
	RandomInterval = "randomInterval"
	// RandomLookAroundCooldown is the "random_look_around_cooldown" field: a whole number.
	RandomLookAroundCooldown = "random_look_around_cooldown"
	// RandomPosSearchHeight is the "random_pos_search_height" field: a whole number.
	RandomPosSearchHeight = "random_pos_search_height"
	// RandomPosSearchRange is the "random_pos_search_range" field: a whole number.
	RandomPosSearchRange = "random_pos_search_range"
	// RandomStopInterval is the "random_stop_interval" field: a whole number.
	RandomStopInterval = "random_stop_interval"
	// RandomTeleportCube is the "random_teleport_cube" field.
	RandomTeleportCube = "random_teleport_cube"
	// RandomTeleportCubeCamel is the other spelling of RandomTeleportCube, "randomTeleportCube".
	RandomTeleportCubeCamel = "randomTeleportCube"
	// RandomTeleports is the "random_teleports" field.
	RandomTeleports = "random_teleports"
	// RandomTeleportsCamel is the other spelling of RandomTeleports, "randomTeleports".
	RandomTeleportsCamel = "randomTeleports"
	// RandomTimeChoices is the "random_time_choices" field.
	RandomTimeChoices = "random_time_choices"
	// Randomize is the "randomize" field.
	Randomize = "randomize"
	// RandomlyPlaceableBlocks is the "randomly_placeable_blocks" field.
	RandomlyPlaceableBlocks = "randomly_placeable_blocks"
	// Range is the "range" field: a number or a [min, max] range. Read by
	// package component.
	Range = "range"
	// RangeMax is the "range_max" field: a number. Read by packages behavior and
	// component.
	RangeMax = "range_max"
	// RangeMin is the "range_min" field: a number.
	RangeMin = "range_min"
	// ReachBlockDistance is the "reach_block_distance" field: a number.
	ReachBlockDistance = "reach_block_distance"
	// ReachMobDistance is the "reach_mob_distance" field: a number.
	ReachMobDistance = "reach_mob_distance"
	// ReactionChoices is the "reaction_choices" field.
	ReactionChoices = "reaction_choices"
	// RecoverAfterDriedOutEvent is the "recover_after_dried_out_event" field: an event to fire.
	RecoverAfterDriedOutEvent = "recover_after_dried_out_event"
	// ReevaluateDescription is the "reevaluate_description" field: a bool.
	ReevaluateDescription = "reevaluate_description"
	// ReflectedProjectiles is the "reflected_projectiles" field: a name or descriptor, or a list of
	// them.
	ReflectedProjectiles = "reflected_projectiles"
	// ReflectionScale is the "reflection_scale" field.
	ReflectionScale = "reflection_scale"
	// ReflectionSound is the "reflection_sound" field: a sound event.
	ReflectionSound = "reflection_sound"
	// RegenerationDuration is the "regeneration_duration" field: seconds, read as ticks.
	RegenerationDuration = "regeneration_duration"
	// RegularSkipData is the "regular_skip_data" field.
	RegularSkipData = "regular_skip_data"
	// RelativeRange is the "relative_range" field: a bool.
	RelativeRange = "relative_range"
	// Remove is the "remove" field.
	Remove = "remove"
	// RemoveChildEntities is the "remove_child_entities" field: a bool.
	RemoveChildEntities = "remove_child_entities"
	// RemoveEffects is the "remove_effects" field: a name or descriptor, or a list of them.
	RemoveEffects = "remove_effects"
	// RemoveTargetsBelowAngryThreshold is the "remove_targets_below_angry_threshold" field: a bool.
	RemoveTargetsBelowAngryThreshold = "remove_targets_below_angry_threshold"
	// RepositionDistance is the "reposition_distance" field: a number or a [min, max] range.
	RepositionDistance = "reposition_distance"
	// RequireAll is the "require_all" field: a bool.
	RequireAll = "require_all"
	// RequireCollisionOverlap is the "require_collision_overlap" field: a bool.
	RequireCollisionOverlap = "require_collision_overlap"
	// RequireFullHealth is the "require_full_health" field: a bool.
	RequireFullHealth = "require_full_health"
	// RequireTame is the "require_tame" field.
	RequireTame = "require_tame"
	// RequireTameCamel is the other spelling of RequireTame, "requireTame".
	RequireTameCamel = "requireTame"
	// ResetGrowthItems is the "reset_growth_items" field: a name or descriptor, or a list of them.
	ResetGrowthItems = "reset_growth_items"
	// RestrictionRadius is the "restriction_radius" field: a whole number.
	RestrictionRadius = "restriction_radius"
	// RestrictionType is the "restriction_type" field: a string.
	RestrictionType = "restriction_type"
	// ResultItem is the "result_item" field: a name or descriptor, or a list of them.
	ResultItem = "result_item"
	// RideText is the "ride_text" field: a string.
	RideText = "ride_text"
	// RiderCanInteract is the "rider_can_interact" field: a bool.
	RiderCanInteract = "rider_can_interact"
	// Riders is the "riders" field.
	Riders = "riders"
	// RotateRiderBy is the "rotate_rider_by" field.
	RotateRiderBy = "rotate_rider_by"
	// RotationAdjustment is the "rotation_adjustment" field: a number.
	RotationAdjustment = "rotation_adjustment"
	// RunSpeed is the "run_speed" field: a number.
	RunSpeed = "run_speed"
	// ScaleFovByDistance is the "scale_fov_by_distance" field: a bool.
	ScaleFovByDistance = "scale_fov_by_distance"
	// ScaleWithDamage is the "scale_with_damage" field: a bool.
	ScaleWithDamage = "scale_with_damage"
	// ScanInterval is the "scan_interval" field: a whole number.
	ScanInterval = "scan_interval"
	// ScheduledEvents is the "scheduled_events" field.
	ScheduledEvents = "scheduled_events"
	// SearchCooldown is the "search_cooldown" field: a whole number.
	SearchCooldown = "search_cooldown"
	// SearchRadius is the "search_radius" field: a number.
	SearchRadius = "search_radius"
	// SeatCount is the "seat_count" field: a whole number.
	SeatCount = "seat_count"
	// Seats is the "seats" field.
	Seats = "seats"
	// SensorRadius is the "sensor_radius" field: a number.
	SensorRadius = "sensor_radius"
	// SensorRange is the "sensor_range" field.
	SensorRange = "sensor_range"
	// Sequence is the "sequence" field: a list of event steps, each with its own
	// filters and actions. Read by packages component and definition.
	Sequence = "sequence"
	// SetTarget is the "set_target" field: a string.
	SetTarget = "set_target"
	// Shape is the "shape" field: a string.
	Shape = "shape"
	// ShouldLeash is the "should_leash" field: a bool.
	ShouldLeash = "should_leash"
	// SimulateWaves is the "simulate_waves" field.
	SimulateWaves = "simulate_waves"
	// SingleUse is the "single_use" field: a bool.
	SingleUse = "single_use"
	// SitEvent is the "sit_event" field: an event to fire.
	SitEvent = "sit_event"
	// Size is the "size" field: a number.
	Size = "size"
	// Slot is the "slot" field: a string.
	Slot = "slot"
	// SlotDropChance is the "slot_drop_chance" field.
	SlotDropChance = "slot_drop_chance"
	// Slots is the "slots" field.
	Slots = "slots"
	// SlowdownScale is the "slowdown_scale" field: a number.
	SlowdownScale = "slowdown_scale"
	// SoftDistance is the "soft_distance" field: a number. Read by package
	// component.
	SoftDistance = "soft_distance"
	// Sound is the "sound" field: a sound event name. Read by packages component
	// and trace.
	Sound = "sound"
	// SoundEffect is the "sound_effect" field: a string.
	SoundEffect = "sound_effect"
	// SoundEvent is the "sound_event" field: a sound event name. Read by package
	// component.
	SoundEvent = "sound_event"
	// SoundInterval is the "sound_interval" field: a number or a [min, max]
	// range. Read by package component.
	SoundInterval = "sound_interval"
	// SoundIntervalCamel is the other spelling of SoundInterval, "soundInterval".
	SoundIntervalCamel = "soundInterval"
	// SourceContainerTypes is the "source_container_types" field.
	SourceContainerTypes = "source_container_types"
	// Sources is the "sources" field.
	Sources = "sources"
	// SpawnEntity is the "spawn_entity" field: a string.
	SpawnEntity = "spawn_entity"
	// SpawnEvent is the "spawn_event" field: a string. Read by package
	// component.
	SpawnEvent = "spawn_event"
	// SpawnFilter is the "spawn_filter" field: a filter object.
	SpawnFilter = "spawn_filter"
	// SpawnItem is the "spawn_item" field.
	SpawnItem = "spawn_item"
	// SpawnItemEvent is the "spawn_item_event" field: an event to fire.
	SpawnItemEvent = "spawn_item_event"
	// SpawnMethod is the "spawn_method" field: a string.
	SpawnMethod = "spawn_method"
	// SpawnOffset is the "spawn_offset" field: three numbers.
	SpawnOffset = "spawn_offset"
	// SpawnSound is the "spawn_sound" field: a string.
	SpawnSound = "spawn_sound"
	// Speed is the "speed" field: a number.
	Speed = "speed"
	// SpeedMultiplier is the "speed_multiplier" field: a number. Read by package
	// component.
	SpeedMultiplier = "speed_multiplier"
	// SpeedWhenTurning is the "speed_when_turning" field: a number.
	SpeedWhenTurning = "speed_when_turning"
	// SpringType is the "spring_type" field: a string.
	SpringType = "spring_type"
	// StandEvent is the "stand_event" field: an event to fire.
	StandEvent = "stand_event"
	// StartDistance is the "start_distance" field: a number.
	StartDistance = "start_distance"
	// StartSoundEvent is the "start_sound_event" field: a sound event.
	StartSoundEvent = "start_sound_event"
	// StartSpeed is the "start_speed" field: a number.
	StartSpeed = "start_speed"
	// StopDistance is the "stop_distance" field: a number.
	StopDistance = "stop_distance"
	// StoppedDryingOutEvent is the "stopped_drying_out_event" field: an event to fire.
	StoppedDryingOutEvent = "stopped_drying_out_event"
	// StrengthMultiplier is the "strength_multiplier" field: a number.
	StrengthMultiplier = "strength_multiplier"
	// StrikeDist is the "strike_dist" field.
	StrikeDist = "strike_dist"
	// StuckBlocks is the "stuck_blocks" field.
	StuckBlocks = "stuck_blocks"
	// StuckTime is the "stuck_time" field: seconds, read as ticks.
	StuckTime = "stuck_time"
	// Subject is the "subject" field.
	Subject = "subject"
	// Subsensors is the "subsensors" field.
	Subsensors = "subsensors"
	// SuccessChance is the "success_chance" field: a string. Read by package
	// component.
	SuccessChance = "success_chance"
	// SuffocateTime is the "suffocate_time" field.
	SuffocateTime = "suffocate_time"
	// SuffocateTimeCamel is the other spelling of SuffocateTime, "suffocateTime".
	SuffocateTimeCamel = "suffocateTime"
	// SummonCap is the "summon_cap" field: a whole number.
	SummonCap = "summon_cap"
	// SummonCapRadius is the "summon_cap_radius" field: a number.
	SummonCapRadius = "summon_cap_radius"
	// SummonChoices is the "summon_choices" field.
	SummonChoices = "summon_choices"
	// SummonEvent is the "summon_event" field: a string.
	SummonEvent = "summon_event"
	// Table is the "table" field: a string.
	Table = "table"
	// TakeItem is the "take_item" field: a bool.
	TakeItem = "take_item"
	// TameEvent is the "tame_event" field: an event to fire.
	TameEvent = "tame_event"
	// TameItems is the "tame_items" field.
	TameItems = "tame_items"
	// TameItemsCamel is the other spelling of TameItems, "tameItems".
	TameItemsCamel = "tameItems"
	// Target is the "target" field: a string. Read by packages component,
	// definition and trace.
	Target = "target"
	// TargetAcquisitionProbability is the "target_acquisition_probability" field: a number.
	TargetAcquisitionProbability = "target_acquisition_probability"
	// TargetBlockFilters is the "target_block_filters" field.
	TargetBlockFilters = "target_block_filters"
	// TargetBlocks is the "target_blocks" field: a block descriptor or a list of
	// them. Read by package component.
	TargetBlocks = "target_blocks"
	// TargetDistance is the "target_distance" field.
	TargetDistance = "target_distance"
	// TargetDistanceCamel is the other spelling of TargetDistance, "targetDistance".
	TargetDistanceCamel = "targetDistance"
	// TargetInvisibleMultiplier is the "target_invisible_multiplier" field: a number.
	TargetInvisibleMultiplier = "target_invisible_multiplier"
	// TargetMaterialsAboveBlock is the "target_materials_above_block" field.
	TargetMaterialsAboveBlock = "target_materials_above_block"
	// TargetOffset is the "target_offset" field: three numbers.
	TargetOffset = "target_offset"
	// TargetRange is the "target_range" field: three numbers.
	TargetRange = "target_range"
	// TargetSelectionMethod is the "target_selection_method" field: a string.
	// Read by package component.
	TargetSelectionMethod = "target_selection_method"
	// TargetSneakVisibilityMultiplier is the "target_sneak_visibility_multiplier" field: a number.
	TargetSneakVisibilityMultiplier = "target_sneak_visibility_multiplier"
	// TargetTeleportChance is the "target_teleport_chance" field.
	TargetTeleportChance = "target_teleport_chance"
	// TargetTpChance is the "target_tp_chance" field.
	TargetTpChance = "target_tp_chance"
	// TeleportOffset is the "teleport_offset" field: three numbers.
	TeleportOffset = "teleport_offset"
	// TeleportsOnProjectileHit is the "teleports_on_projectile_hit" field: a bool.
	TeleportsOnProjectileHit = "teleports_on_projectile_hit"
	// TemperMod is the "temper_mod" field: a whole number.
	TemperMod = "temper_mod"
	// TemptSound is the "tempt_sound" field: a sound event.
	TemptSound = "tempt_sound"
	// Test is the "test" field.
	Test = "test"
	// ThrowForce is the "throw_force" field: a number.
	ThrowForce = "throw_force"
	// ThrowSound is the "throw_sound" field: a sound event.
	ThrowSound = "throw_sound"
	// TickCommandBlockOnActivate is the "tick_command_block_on_activate" field: a bool.
	TickCommandBlockOnActivate = "tick_command_block_on_activate"
	// TickCommandBlockOnDeactivate is the "tick_command_block_on_deactivate" field: a bool.
	TickCommandBlockOnDeactivate = "tick_command_block_on_deactivate"
	// Time is the "time" field: a number or a [min, max] range.
	Time = "time"
	// TimeBetweenHurt is the "time_between_hurt" field.
	TimeBetweenHurt = "time_between_hurt"
	// TimeBetweenHurtCamel is the other spelling of TimeBetweenHurt, "timeBetweenHurt".
	TimeBetweenHurtCamel = "timeBetweenHurt"
	// TimeDownEvent is the "time_down_event" field: an event to fire.
	TimeDownEvent = "time_down_event"
	// TimeOfDayRange is the "time_of_day_range" field: a number or a [min, max] range.
	TimeOfDayRange = "time_of_day_range"
	// TimeUnderWaterToDismountPassengers is the "time_under_water_to_dismount_passengers" field.
	TimeUnderWaterToDismountPassengers = "time_under_water_to_dismount_passengers"
	// TogglesBlocks is the "toggles_blocks" field: a bool.
	TogglesBlocks = "toggles_blocks"
	// TotalSupply is the "total_supply" field.
	TotalSupply = "total_supply"
	// TotalSupplyCamel is the other spelling of TotalSupply, "totalSupply".
	TotalSupplyCamel = "totalSupply"
	// TotalTime is the "total_time" field: seconds, read as ticks.
	TotalTime = "total_time"
	// TransformToItem is the "transform_to_item" field: a string.
	TransformToItem = "transform_to_item"
	// TransformationSound is the "transformation_sound" field: a name or descriptor, or a list of them.
	TransformationSound = "transformation_sound"
	// Trigger is the "trigger" field.
	Trigger = "trigger"
	// TriggeredEvent is the "triggered_event" field: an event to fire.
	TriggeredEvent = "triggered_event"
	// Triggers is the "triggers" field: an event trigger ({event, target,
	// filters}) or a list of them. Read by package component.
	Triggers = "triggers"
	// TrustEvent is the "trust_event" field: an event to fire.
	TrustEvent = "trust_event"
	// TrustItems is the "trust_items" field: a name or descriptor, or a list of them.
	TrustItems = "trust_items"
	// UnleashOnRemoval is the "unleash_on_removal" field: a bool.
	UnleashOnRemoval = "unleash_on_removal"
	// UseSelfAsDamageSource is the "use_self_as_damage_source" field: a bool.
	UseSelfAsDamageSource = "use_self_as_damage_source"
	// UseSimplifiedBreeding is the "use_simplified_breeding" field: a bool.
	UseSimplifiedBreeding = "use_simplified_breeding"
	// ValidDistanceToTarget is the "valid_distance_to_target" field: a number or a [min, max] range.
	ValidDistanceToTarget = "valid_distance_to_target"
	// Value is the "value" field: a number or a [min, max] range.
	Value = "value"
	// VerticalKickMultiplier is the "vertical_kick_multiplier" field: a number.
	VerticalKickMultiplier = "vertical_kick_multiplier"
	// VerticalMomentum is the "vertical_momentum" field: a number.
	VerticalMomentum = "vertical_momentum"
	// VerticalOffset is the "vertical_offset" field: a number.
	VerticalOffset = "vertical_offset"
	// VerticalPower is the "vertical_power" field: a number.
	VerticalPower = "vertical_power"
	// VerticalThrowMul is the "vertical_throw_mul" field: a number.
	VerticalThrowMul = "vertical_throw_mul"
	// VerticalVelocityCap is the "vertical_velocity_cap" field: a number.
	VerticalVelocityCap = "vertical_velocity_cap"
	// Visible is the "visible" field: a bool.
	Visible = "visible"
	// WakeMobExceptions is the "wake_mob_exceptions" field: a filter object.
	WakeMobExceptions = "wake_mob_exceptions"
	// WanderTime is the "wander_time" field: seconds, read as ticks.
	WanderTime = "wander_time"
	// WaterBottleRefillTime is the "water_bottle_refill_time" field: seconds, read as ticks.
	WaterBottleRefillTime = "water_bottle_refill_time"
	// Weight is the "weight" field: a number. Read by packages component and
	// definition.
	Weight = "weight"
	// Width is the "width" field: a number.
	Width = "width"
	// WithinRadius is the "within_radius" field: a number.
	WithinRadius = "within_radius"
	// WithinRadiusEvent is the "within_radius_event" field: an event to fire.
	WithinRadiusEvent = "within_radius_event"
	// YOffset is the "y_offset" field: a number.
	YOffset = "y_offset"
)
