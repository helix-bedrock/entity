// Package eventname names the entity events that the game itself fires, the ones an entity file
// answers in its events object. It imports nothing.
package eventname

// The events the game fires, by their identifier.
const (
	// AsBaby is fired on a mob a trial spawner makes as a baby.
	AsBaby = "minecraft:as_baby"
	// BeSheared is fired on a bogged a dispenser shears.
	BeSheared = "be_sheared"
	// BecomeCow is fired on a mooshroom a dispenser shears.
	BecomeCow = "become_cow"
	// EntityBorn is fired on a mob that was bred or hatched.
	EntityBorn = "minecraft:entity_born"
	// EntityInteract is fired on a leashed mob a player interacts with.
	EntityInteract = "minecraft:entity_interact"
	// EntitySpawned is fired on a mob that spawned by itself, by a spawner or by an egg.
	EntitySpawned = "minecraft:entity_spawned"
	// EntityTransformed is fired on the mob another one turned into.
	EntityTransformed = "minecraft:entity_transformed"
	// FromPlayerDefault is fired on a copper golem built from a copper block.
	FromPlayerDefault = "minecraft:from_player_default"
	// FromPlayerExposed is fired on a copper golem built from an exposed copper block.
	FromPlayerExposed = "minecraft:from_player_exposed"
	// FromPlayerOxidized is fired on a copper golem built from an oxidized copper block.
	FromPlayerOxidized = "minecraft:from_player_oxidized"
	// FromPlayerWeathered is fired on a copper golem built from a weathered copper block.
	FromPlayerWeathered = "minecraft:from_player_weathered"
	// OnSheared is fired on a sheep, a snow golem or a sulfur cube a dispenser shears.
	OnSheared = "minecraft:on_sheared"
	// SetTrap is fired on a skeleton horse that waits for a player to spring its trap.
	SetTrap = "minecraft:set_trap"
	// SpawnAsIllagerCaptain is fired on a pillager that spawns as the captain of its patrol or outpost.
	SpawnAsIllagerCaptain = "minecraft:spawn_as_illager_captain"
	// SpawnMedium is fired on a sulfur cube poured from a bucket that keeps nothing of one.
	SpawnMedium = "minecraft:spawn_medium"
	// SpringTrap is fired on the horse of a skeleton trap when a player comes close.
	SpringTrap = "minecraft:spring_trap"
	// StartCharge is fired on a mob that begins a charge.
	StartCharge = "minecraft:start_charge"
	// StartSitting is fired on a camel that sat down.
	StartSitting = "minecraft:start_sitting"
	// StopCharge is fired on a mob that ends a charge.
	StopCharge = "minecraft:stop_charge"
	// StopSitting is fired on a camel that got up.
	StopSitting = "minecraft:stop_sitting"
	// TransportStartPlaceFail is fired on a mob carrying items that opens a full container.
	TransportStartPlaceFail = "minecraft:transport_items.start_place_fail"
	// TransportStartPlaceSucceed is fired on a mob that begins to put items into a container.
	TransportStartPlaceSucceed = "minecraft:transport_items.start_place_succeed"
	// TransportStartTakeFail is fired on a mob that opens a container with nothing to take.
	TransportStartTakeFail = "minecraft:transport_items.start_take_fail"
	// TransportStartTakeSucceed is fired on a mob that begins to take items out of a container.
	TransportStartTakeSucceed = "minecraft:transport_items.start_take_succeed"
	// TransportStopInteraction is fired on a mob that is done with a container.
	TransportStopInteraction = "minecraft:transport_items.stop_interaction"
)
