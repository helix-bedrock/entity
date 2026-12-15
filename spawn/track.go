package spawn

import "github.com/helix-bedrock/entity/path"

// Tracking: a host that wants to see what the spawner does (a debug view, statistics) sets
// State.Tracker, and every spawn attempt reports where it was, what it tried and how it
// ended. With no Tracker set the spawner pays one nil check per outcome and nothing else;
// a set Tracker is called with no allocations (identifiers are the rules' own strings).
// Tracking never changes what spawns: the reasons are the spawner's own checks, read in the
// order it makes them, with no extra random draws.

// Outcome is how one spawn attempt ended: Spawned, or the check that stopped it.
type Outcome uint8

// The outcomes. The Fail ones name the first check of BDS's spawner that refused the
// attempt.
const (
	// Spawned is a mob added to the world.
	Spawned Outcome = iota
	// FailBiome is a floor whose biome has no spawn rule at all.
	FailBiome
	// FailPosition is a floor of the wrong kind for every rule: surface or underground, in
	// water, lava or a bubble column.
	FailPosition
	// FailHeight is a floor outside the rules' height filters or the world.
	FailHeight
	// FailDifficulty is a difficulty outside the rules' difficulty filters.
	FailDifficulty
	// FailBright is too much light: a brightness filter, a monster's own darkness check
	// (any block light, or a raw brightness of 8 or more) or a guardian under open sky.
	FailBright
	// FailMoon is a moon brightness outside the rules' filter.
	FailMoon
	// FailWorldAge is a world too young or old for the rules, or a delay_filter still
	// waiting.
	FailWorldAge
	// FailMobEvent is a mob event (/mobevent) that is off.
	FailMobEvent
	// FailVillage is a player in a village the rule keeps away from.
	FailVillage
	// FailSlime is a slime rule's own test: not a slime chunk, or not a dim swamp night.
	FailSlime
	// FailRarity is the rule's rarity roll, or a delay_filter's spawn chance.
	FailRarity
	// FailTicking is a spot whose neighbouring chunks did not tick, or a tick range too
	// short to spawn.
	FailTicking
	// FailNoPlayer is no player within the rule's largest distance.
	FailNoPlayer
	// FailTooClose is a player nearer than the rule's smallest distance, or a silverfish or
	// endermite with a player within 5 blocks.
	FailTooClose
	// FailWrongBlock is a floor the rule may not stand on: its block filters, a block that
	// never has spawns on it (bedrock, barrier), mushroom cows off mycelium, magma or a
	// campfire under a mob that burns.
	FailWrongBlock
	// FailNoSpace is no room: a solid block where the mob would stand or above it, other
	// entities in its box, or a shulker's block taken.
	FailNoSpace
	// FailLiquid is a rule that wants water or lava where there is none, or the other way
	// round, or a water mob's own water check.
	FailLiquid
	// FailMobCap is the pool's mob cap reached in the 9 by 9 chunks around.
	FailMobCap
	// FailDensity is the rule's density limit (or a structure area's own cap) reached, or
	// the cluster's 200 mob limit.
	FailDensity
	// FailStructure is a floor inside a structure spawn area or an ancient city, where the
	// normal rules do not spawn.
	FailStructure
	// FailMobCheck is the mob's own spot check: a walk target score below 0, or a mob that
	// never spawns naturally (phantoms).
	FailMobCheck
	// FailNoMob is a mob the host could not make.
	FailNoMob
	// NumOutcomes is how many outcomes there are.
	NumOutcomes
)

// outcomeNames are the outcomes' short names, in their order.
var outcomeNames = [NumOutcomes]string{
	"spawned", "biome rule", "position", "height", "difficulty", "too bright", "moon",
	"world age", "mob event", "village", "slime rule", "rarity", "not ticking", "no player near",
	"too close to player", "wrong block", "no space", "liquid", "mob cap reached", "density",
	"structure rule", "mob check", "no mob",
}

// String is the outcome's short name, such as "too bright".
func (o Outcome) String() string {
	if o < NumOutcomes {
		return outcomeNames[o]
	}
	return "unknown"
}

// Tracker is told of every spawn attempt while it is set on a State. Track is called on
// the State's goroutine, in the middle of the spawner's work: it must be quick, must not
// allocate and must not change the world. x, y and z are the block the mob would stand
// in; identifier is the entity tried, empty when no rule was picked; pool is the pool it
// counts against.
type Tracker interface {
	Track(x, y, z int32, identifier string, pool Pool, o Outcome)
}

// NumPools is how many mob cap pools there are (PoolAnimal to PoolPillager).
const NumPools = int(numPools)

// poolNames are the pools' names as population_control spells them, in their order.
var poolNames = [numPools]string{"animal", "monster", "water_animal", "villager", "ambient", "cat", "pillager"}

// String is the pool's population_control name, such as "monster"; "none" for PoolNone.
func (p Pool) String() string {
	if p >= 0 && p < numPools {
		return poolNames[p]
	}
	return "none"
}

// Caps are the mob caps of dim, by pool, for mobs on the surface or underground: how many
// mobs of a pool may be in the 9 by 9 chunks around a chunk before it spawns no more.
func Caps(dim Dimension, surface bool) [NumPools]int32 {
	if int(dim) >= len(caps) {
		return [NumPools]int32{}
	}
	return caps[dim][surfaceIndex(surface)]
}

// Pool returns the pool an entity identifier counts against, PoolNone for one with no
// natural spawning.
func (s *Spawner) Pool(identifier string) Pool { return s.rules.Pool(identifier) }

// track reports one attempt to the Tracker, if one is set.
func (s *State) track(p path.Pos, identifier string, o Outcome) {
	if s.Tracker == nil {
		return
	}
	s.Tracker.Track(p.X, p.Y, p.Z, identifier, s.rules.Pool(identifier), o)
}

// trackUp reports an attempt at the block above floor.
func (s *State) trackUp(floor path.Pos, identifier string, o Outcome) {
	if s.Tracker == nil {
		return
	}
	s.Tracker.Track(floor.X, floor.Y+1, floor.Z, identifier, s.rules.Pool(identifier), o)
}

// tallyReset starts counting why the rules of one floor refused it.
func (s *State) tallyReset() {
	if s.Tracker != nil {
		s.tally = [NumOutcomes]int32{}
	}
}

// tallyAdd counts one rule's refusal.
func (s *State) tallyAdd(o Outcome) {
	if s.Tracker != nil && o < NumOutcomes {
		s.tally[o]++
	}
}

// tallyTop is the reason that refused the most rules of the floor, FailBiome if none was
// counted.
func (s *State) tallyTop() Outcome {
	best, n := FailBiome, int32(0)
	for o := FailPosition; o < NumOutcomes; o++ {
		if s.tally[o] > n {
			best, n = o, s.tally[o]
		}
	}
	return best
}
