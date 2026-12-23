// Package filtername names what the filters of Minecraft's entity files are written with: their tests,
// the equipment slots a test's domain picks, and the weather words. It imports nothing.
package filtername

// The tests, by the word in a filter's "test" field. Each is about the filter's subject unless it
// says otherwise.
const (
	// ActorHealth compares its health.
	ActorHealth = "actor_health"
	// AllSlotsEmpty asks for nothing in the slots of the domain.
	AllSlotsEmpty = "all_slots_empty"
	// BoolProperty compares the bool property the domain names.
	BoolProperty = "bool_property"
	// DistanceToNearestPlayer compares how far the nearest player is, in blocks.
	DistanceToNearestPlayer = "distance_to_nearest_player"
	// EnumProperty compares the enum property the domain names.
	EnumProperty = "enum_property"
	// FloatProperty compares the float property the domain names.
	FloatProperty = "float_property"
	// HasAbility asks for a player ability.
	HasAbility = "has_ability"
	// HasBiomeTag asks for a tag on the biome it is in.
	HasBiomeTag = "has_biome_tag"
	// HasComponent asks for a component.
	HasComponent = "has_component"
	// HasContainerOpen asks for a player with a container open.
	HasContainerOpen = "has_container_open"
	// HasDamagedEquipment asks for a damaged item in the slots of the domain.
	HasDamagedEquipment = "has_damaged_equipment"
	// HasEquipment asks for an item in the slots of the domain.
	HasEquipment = "has_equipment"
	// HasEquipmentTag asks for an item with a tag in the slots of the domain.
	HasEquipmentTag = "has_equipment_tag"
	// HasMobEffect asks for an effect, or for any with no value.
	HasMobEffect = "has_mob_effect"
	// HasNametag asks for a name tag.
	HasNametag = "has_nametag"
	// HasRangedWeapon asks for a bow or crossbow in the main hand.
	HasRangedWeapon = "has_ranged_weapon"
	// HasSameEquipmentInSlotAs asks for the same item in a slot as another actor.
	HasSameEquipmentInSlotAs = "has_same_equipment_in_slot_as"
	// HasTarget asks for an attack target.
	HasTarget = "has_target"
	// HasTradeSupply asks for trades that are not sold out.
	HasTradeSupply = "has_trade_supply"
	// HourlyClockTime compares the time of day in ticks.
	HourlyClockTime = "hourly_clock_time"
	// InBlock asks for a block its box is in.
	InBlock = "in_block"
	// InCaravan asks for a caravan it walks in.
	InCaravan = "in_caravan"
	// InContactWithWater asks for water, rain or a splash on it.
	InContactWithWater = "in_contact_with_water"
	// InLava asks whether it is in lava.
	InLava = "in_lava"
	// InNether asks whether it is in the Nether.
	InNether = "in_nether"
	// InWater asks whether it is in water.
	InWater = "in_water"
	// InWaterOrRain asks whether it is in water or rain.
	InWaterOrRain = "in_water_or_rain"
	// InactivityTimer compares how long it was idle, in seconds.
	InactivityTimer = "inactivity_timer"
	// IntProperty compares the int property the domain names.
	IntProperty = "int_property"
	// IsAvoidingMobs asks whether it runs from a mob.
	IsAvoidingMobs = "is_avoiding_mobs"
	// IsBaby asks for a baby.
	IsBaby = "is_baby"
	// IsBiome asks for the biome it is in.
	IsBiome = "is_biome"
	// IsBlock asks for the type of the block subject.
	IsBlock = "is_block"
	// IsBoundToCreakingHeart asks for a creaking of a creaking heart.
	IsBoundToCreakingHeart = "is_bound_to_creaking_heart"
	// IsBrightness compares the light where it is, 0 to 1.
	IsBrightness = "is_brightness"
	// IsColor compares its colour.
	IsColor = "is_color"
	// IsControllingPassengerFamily asks for a family of the rider that steers it.
	IsControllingPassengerFamily = "is_controlling_passenger_family"
	// IsDaytime asks for daylight.
	IsDaytime = "is_daytime"
	// IsDifficulty compares the world's difficulty.
	IsDifficulty = "is_difficulty"
	// IsFamily asks for a type family.
	IsFamily = "is_family"
	// IsGameRule compares the game rule the domain names.
	IsGameRule = "is_game_rule"
	// IsLeashed asks for a lead on it.
	IsLeashed = "is_leashed"
	// IsLeashedTo asks whether it is on a lead held by the other actor.
	IsLeashedTo = "is_leashed_to"
	// IsMarkVariant compares its mark variant.
	IsMarkVariant = "is_mark_variant"
	// IsMissingHealth asks for less than full health.
	IsMissingHealth = "is_missing_health"
	// IsMoving asks whether it moves.
	IsMoving = "is_moving"
	// IsNavigating asks whether it follows a path.
	IsNavigating = "is_navigating"
	// IsOwner asks for the owner of the mob that asks.
	IsOwner = "is_owner"
	// IsPanicking asks whether it panics.
	IsPanicking = "is_panicking"
	// IsPersistent asks whether it never despawns.
	IsPersistent = "is_persistent"
	// IsRiding asks whether it rides.
	IsRiding = "is_riding"
	// IsRidingSelf asks whether it rides the mob that asks.
	IsRidingSelf = "is_riding_self"
	// IsSitting asks whether it sits.
	IsSitting = "is_sitting"
	// IsSkinID compares its skin.
	IsSkinID = "is_skin_id"
	// IsSleeping asks whether it sleeps.
	IsSleeping = "is_sleeping"
	// IsSneakHeld asks for a player holding the sneak key.
	IsSneakHeld = "is_sneak_held"
	// IsSneaking asks whether it sneaks.
	IsSneaking = "is_sneaking"
	// IsSnowCovered asks for snow in the biome it is in.
	IsSnowCovered = "is_snow_covered"
	// IsSprinting asks whether it sprints.
	IsSprinting = "is_sprinting"
	// IsTamed asks for a tamed mob.
	IsTamed = "is_tamed"
	// IsTemperatureValue compares the temperature of the biome it is in.
	IsTemperatureValue = "is_temperature_value"
	// IsUnderground asks whether it cannot see the sky.
	IsUnderground = "is_underground"
	// IsUnderwater asks whether its head is under water.
	IsUnderwater = "is_underwater"
	// IsVariant compares its variant.
	IsVariant = "is_variant"
	// IsVehicleFamily asks for a family of what it rides.
	IsVehicleFamily = "is_vehicle_family"
	// IsWaterlogged asks for water in the block subject.
	IsWaterlogged = "is_waterlogged"
	// OnFire asks whether it burns.
	OnFire = "on_fire"
	// OnGround asks whether it stands on the ground.
	OnGround = "on_ground"
	// RandomChance passes one time in the value.
	RandomChance = "random_chance"
	// RiderCount compares how many ride it.
	RiderCount = "rider_count"
	// TargetDistance compares how far its target is, in blocks.
	TargetDistance = "target_distance"
	// Trusts asks whether the mob that asks trusts it.
	Trusts = "trusts"
	// WasLastHurtBy asks whether the other actor hurt it last.
	WasLastHurtBy = "was_last_hurt_by"
	// Weather asks for the weather of the world.
	Weather = "weather"
	// WeatherAtPosition asks for the weather where it is.
	WeatherAtPosition = "weather_at_position"
	// YRotation compares the yaw of its body in degrees.
	YRotation = "y_rotation"
)

// The slots an equipment test's domain picks.
const (
	// DomainAny is every slot, what a test without a domain means.
	DomainAny = "any"
	// DomainArmor is the armour slots, a wolf's or horse's body slot too.
	DomainArmor = "armor"
	// DomainBody is the body slot.
	DomainBody = "body"
	// DomainFeet is the boots.
	DomainFeet = "feet"
	// DomainHand is the main hand.
	DomainHand = "hand"
	// DomainHead is the helmet.
	DomainHead = "head"
	// DomainInventory is the inventory.
	DomainInventory = "inventory"
	// DomainLeg is the leggings.
	DomainLeg = "leg"
	// DomainMainHand is the main hand too.
	DomainMainHand = "main_hand"
	// DomainOffhand is the off hand.
	DomainOffhand = "offhand"
	// DomainTorso is the chestplate.
	DomainTorso = "torso"
)

// The values of the weather tests.
const (
	// WeatherClear is no rain.
	WeatherClear = "clear"
	// WeatherPrecipitation is rain or snow.
	WeatherPrecipitation = "precipitation"
	// WeatherRain is rain.
	WeatherRain = "rain"
	// WeatherSnow is snow.
	WeatherSnow = "snow"
	// WeatherThunderstorm is a thunderstorm.
	WeatherThunderstorm = "thunderstorm"
)
