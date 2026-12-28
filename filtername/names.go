// Package filtername names what the filters of Minecraft's entity files are written with: their tests,
// the equipment slots a test's domain picks, and the weather words. It imports nothing.
package filtername

// The tests, by the word in a filter's "test" field. Each is about the filter's subject unless it
// says otherwise.
const (
	// ActorHasItemWithEnchantmentInSlot asks for an enchantment on an item in the slots of the domain.
	ActorHasItemWithEnchantmentInSlot = "actor_has_item_with_enchantment_in_slot"
	// ActorHealth compares its health.
	ActorHealth = "actor_health"
	// AllSlotsEmpty asks for nothing in the slots its value names, by the words of a domain.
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
	// HasDamage asks for the cause of the damage it takes now, or for [DamageFatal].
	HasDamage = "has_damage"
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
	// HasSilkTouch asks for silk touch on the item in the main hand.
	HasSilkTouch = "has_silk_touch"
	// HasTarget asks for an attack target.
	HasTarget = "has_target"
	// HasTradeSupply asks for trades that are not sold out.
	HasTradeSupply = "has_trade_supply"
	// HomeDistance compares how far its home is, in blocks.
	HomeDistance = "home_distance"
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
	// InOverworld asks whether it is in the overworld.
	InOverworld = "in_overworld"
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
	// IsInVillage asks for a village around it.
	IsInVillage = "is_in_village"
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
	// IsRaider asks for a mob that takes part in raids.
	IsRaider = "is_raider"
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
	// IsVisible asks for an entity that is not invisible.
	IsVisible = "is_visible"
	// IsWaterlogged asks for water in the block subject.
	IsWaterlogged = "is_waterlogged"
	// OnFire asks whether it burns.
	OnFire = "on_fire"
	// OnGround asks whether it stands on the ground.
	OnGround = "on_ground"
	// OnHotBlock asks whether it stands on a hot block, such as magma.
	OnHotBlock = "on_hot_block"
	// OwnerDistance compares how far its owner is, in blocks.
	OwnerDistance = "owner_distance"
	// RandomChance passes one time in the value.
	RandomChance = "random_chance"
	// RedstoneStrengthAtPosition compares the redstone power where it is, 0 to 15.
	RedstoneStrengthAtPosition = "redstone_strength_at_position"
	// RiderCount compares how many ride it.
	RiderCount = "rider_count"
	// TakingFireDamage asks whether the damage it took last was fire.
	TakingFireDamage = "taking_fire_damage"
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
	// DomainAny is both hands and the armour slots, what a test without a domain means.
	DomainAny = "any"
	// DomainArmor is the armour slots, a wolf's or horse's body slot too.
	DomainArmor = "armor"
	// DomainBody is the body slot.
	DomainBody = "body"
	// DomainFeet is the boots.
	DomainFeet = "feet"
	// DomainHand is both hands.
	DomainHand = "hand"
	// DomainHead is the helmet.
	DomainHead = "head"
	// DomainInventory is the inventory.
	DomainInventory = "inventory"
	// DomainInteractionHand is the hand an interaction is done with.
	DomainInteractionHand = "interaction_hand"
	// DomainLeg is the leggings.
	DomainLeg = "leg"
	// DomainMainHand is the main hand.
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

// domains are the slot words in the order a domain written as a number counts them.
var domains = [...]string{
	DomainAny, DomainHand, DomainMainHand, DomainInteractionHand, DomainArmor, DomainHead,
	DomainTorso, DomainLeg, DomainFeet, DomainBody, DomainInventory,
}

// DomainNumbered is the word of a domain written as a number: 7 is [DomainLeg]. False when no
// domain has the number.
func DomainNumbered(n int) (string, bool) {
	if n < 0 || n >= len(domains) {
		return "", false
	}
	return domains[n], true
}

// DamageFatal is the value of [HasDamage] that asks for damage that kills.
const DamageFatal = "fatal"
