package attribute

// The attributes, by the name they are sent and saved with. Those without a player. prefix are
// also the names of the components that set them in an entity's file.
const (
	// Absorption is the extra health a golden apple or the effect gives.
	Absorption = "minecraft:absorption"
	// AirDragModifier scales the drag of a body in the air.
	AirDragModifier = "minecraft:air_drag_modifier"
	// AttackDamage is the damage of a melee hit.
	AttackDamage = "minecraft:attack_damage"
	// Bounciness is how much of a fall a body bounces back with.
	Bounciness = "minecraft:bounciness"
	// Exhaustion is a player's exhaustion, which uses up saturation, then hunger.
	Exhaustion = "minecraft:player.exhaustion"
	// Experience is how far a player is to the next level, 0 to 1.
	Experience = "minecraft:player.experience"
	// FlyingSpeed is the speed in the air of a mob that flies.
	FlyingSpeed = "minecraft:flying_speed"
	// FollowRange is how far away a mob keeps after its target, in blocks.
	FollowRange = "minecraft:follow_range"
	// FrictionModifier scales the friction of the ground under a body.
	FrictionModifier = "minecraft:friction_modifier"
	// Health is how much health is left; its maximum is the most a body can have.
	Health = "minecraft:health"
	// Hunger is a player's food level.
	Hunger = "minecraft:player.hunger"
	// JumpStrength is how high a horse or its kin jumps.
	JumpStrength = "minecraft:horse.jump_strength"
	// KnockbackResistance is the share of knockback a body does not take.
	KnockbackResistance = "minecraft:knockback_resistance"
	// LavaMovement is the speed in lava.
	LavaMovement = "minecraft:lava_movement"
	// Level is a player's experience level.
	Level = "minecraft:player.level"
	// Luck is what loot and fishing take into account.
	Luck = "minecraft:luck"
	// Movement is the speed on the ground.
	Movement = "minecraft:movement"
	// Saturation is a player's saturation, used up before hunger.
	Saturation = "minecraft:player.saturation"
	// Strength is how strong a llama is: how much it carries.
	Strength = "minecraft:strength"
	// UnderwaterMovement is the speed in water.
	UnderwaterMovement = "minecraft:underwater_movement"
)
