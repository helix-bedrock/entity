// Package state runs the components that hold a mob's own state rather than
// a goal or a sensor: minecraft:ageable, minecraft:breedable,
// minecraft:tameable, minecraft:tamemount, minecraft:angry,
// minecraft:healable, minecraft:despawn and the flag components
// (minecraft:is_baby, minecraft:is_tamed and the rest), the leash
// components (minecraft:leashable, leashable_to), the attributes,
// attack, equipment, equippable, experience_reward, scale and
// attack_cooldown, the physics-style components (minecraft:physics,
// collision_box, pushable_by_entity, buoyant, rail_sensor and the rest,
// which ApplyBody hands to a physics.Body), the interaction
// components (minecraft:interact, giveable, nameable, rideable, addrider)
// and the condition components (minecraft:transformation,
// hurt_on_condition, breathable, burns_in_daylight), and the rest of
// the vanilla components: timers (timers.go), the components that act
// around the mob (world.go), trusting, genetics and anger (social.go),
// actor data and markers (markers.go), and the settings of the components
// the engine runs (engine.go), which act through Actions. It decides what
// happens; the engine owns the items, the player's hand, spawning, health
// and the packets, and answers through Mob.
//
// The defaults are read from the BDS 1.26.60 parsers where they decompile
// (breedable, angry, tamemount, healable,
// despawn, nameable, rideable). The logic is from 1.21.3
// (AgeableSystem, BreedableComponent, TameableComponent,
// MountTamingComponent, AngrySystem, HealableComponent, DespawnComponent),
// whose 1.26.60 versions were not found by name; the addresses are on each
// type.
package state

import (
	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/sensor"
	"github.com/helix-bedrock/entity/trace"
)

// The actor flags the state components set, by BDS's actor flag number,
// beyond the ones behavior names.
const (
	FlagSaddled   = 8
	FlagPowered   = 9
	FlagSheared   = 31
	FlagChested   = 36
	FlagStackable = 37
	FlagShaking   = 40
	FlagPregnant  = 59
	FlagCaptain   = 82
)

// The attach points of an actor's body, by number: where an item, a sound or a particle goes.
const (
	// AttachFeet is where the actor stands.
	AttachFeet = 0
	// AttachBody is the middle of the body.
	AttachBody = 1
	// AttachWeapon is where a held weapon is.
	AttachWeapon = 2
	// AttachHead is the head, where most sounds play.
	AttachHead = 3
	// AttachDrop is where dropped items come out.
	AttachDrop = 4
	// AttachExplosion is the middle of an explosion the actor makes.
	AttachExplosion = 5
	// AttachEyes is the eyes.
	AttachEyes = 6
	// AttachBreathing is where breath bubbles come out.
	AttachBreathing = 7
	// AttachMouth is the mouth.
	AttachMouth = 8
)

// ParticleHeart is the particle type BDS spreads over a mob in love or
// newly tamed (type 7).
const ParticleHeart = 7

// The actor events (ActorEvent) the components broadcast, by BDS number.
const (
	EventTameFail      = 6
	EventTameSuccess   = 7
	EventLoveParticles = 21
)

// Mob is the mob a state component belongs to, with the engine's answers
// the components need on top of behavior.Mob. Its methods are called on
// the mob's own tick or interaction.
type Mob interface {
	behavior.Mob
	// Health is the current and maximum health, as BDS's integer health
	// and maximum.
	Health() (health, maxHealth int32)
	// Heal adds health.
	Heal(amount int32)
	// SetOwner makes the entity the mob's owner.
	SetOwner(id behavior.ID)
	// Persistent reports whether the mob never despawns.
	Persistent() bool
	// ResetNoActionTime zeroes the inactivity timer.
	ResetNoActionTime()
	// ActorEvent broadcasts an actor event (EventTameFail and the rest).
	ActorEvent(id int)
	// DropItem spawns one of the item a descriptor names at the mob, as
	// BDS does; false when the descriptor names no item.
	DropItem(item string) bool
	// AddEffect gives the mob a mob effect by name.
	AddEffect(name string, duration, amplifier int32)
	// CanAttack is the mob's can-attack test (target, forced), as BDS's.
	CanAttack(target behavior.Actor, forced bool) bool
	// Particles spreads count particles of a type over the mob's box, as
	// BDS does.
	Particles(kind, count int)
	// MakeMad is the mount's refusal (call 496 on a failed
	// taming ride; its name was not read): the engine's rear-up and sound.
	MakeMad()
	// Despawn removes the mob as BDS does.
	Despawn()
	// Hurt deals damage of an actor damage cause, as BDS.
	Hurt(cause int, amount float32)
	// SetOnFire sets the mob on fire for a number of seconds.
	SetOnFire(seconds int32)
	// CanSeeDaylight matches BDS.
	CanSeeDaylight() bool
	// InWaterOrRain matches BDS.
	InWaterOrRain() bool
	// InPowderSnow reports powder snow in the mob's box shrunk by 0.001.
	InPowderSnow() bool
	// SlotEmpty reports nothing in an equipment slot ("slot.armor.head").
	SlotEmpty(slot string) bool
	// Breath classifies the block at the mob's breathing point (attach
	// position 7) against the breathable component's block lists.
	Breath(breathe, nonBreathe []string) Medium
	// Respiration is the highest respiration level of the worn armour.
	Respiration() int32
	// SetAirSupply sets the air supply and the maximum (actor data 7 and
	// 42).
	SetAirSupply(air, maxAir int16)
	// LevelEventData broadcasts a level event at p with data (the breathable
	// component's bubbles).
	LevelEventData(id int32, p behavior.Vec3, data int32)
	// LeashHolder is the entity holding the mob's leash, behavior.NoID
	// when it is not leashed; SetLeashHolder ties the leash to one.
	LeashHolder() behavior.ID
	SetLeashHolder(id behavior.ID)
	// DropLeash breaks the leash as BDS, dropping the lead
	// item and sending the change when asked.
	DropLeash(dropItem, send bool)
	// StopRiding takes the mob off its vehicle.
	StopRiding()
	// GameEvent posts a game event by name, caused by an entity, at p.
	GameEvent(name string, by behavior.ID, p behavior.Vec3)
}

// Medium is what a mob breathes in (BreathableComponent's state).
type Medium uint8

// The breathing media, by BDS number.
const (
	MediumAir Medium = iota
	MediumWater
	MediumLava
	MediumSolid
	// MediumBreathable is a block of breathe_blocks; MediumNotBreathable a
	// block of non_breathe_blocks.
	MediumBreathable
	MediumNotBreathable
)

// Env is what a state component ticks or interacts with. Every call
// happens on the tick of the mob that owns the component.
type Env struct {
	World  behavior.World
	Self   Mob
	Events sensor.Events
	// Tester returns the filter context with self and other as the self
	// and other subjects (other nil for none).
	Tester func(self, other behavior.Actor) definition.Tester
	// HasFamily reports that an entity has a type family.
	HasFamily func(a behavior.Actor, family string) bool
	// BlockMatches reports that the block at p matches one of the
	// descriptors.
	BlockMatches func(p behavior.Pos, blocks []string) bool
	// CanRide is the passenger's own test that it can ride the vehicle;
	// nil allows it.
	CanRide func(passenger, vehicle behavior.Actor) bool
	// CanTame is the engine's last word on a player taming Self once the
	// roll took (a plugin may refuse it); refused, the try fails as a
	// lost roll does, the item still used. Nil allows it.
	CanTame func(player behavior.Actor) bool
	// Alert, when set, angers a friend that minecraft:angry alerts: the engine
	// sets the friend's target and fires its minecraft:on_friendly_anger
	// (Alerted) with Self as the other subject, when it may change that mob.
	// An engine whose friends are read-only views while a mob ticks needs it.
	// Nil sets the target at once on friends that are behavior.Mob.
	Alert func(friend behavior.Actor, target behavior.ID)
	// Flockmate is the mob with the ID as its flock changes it, nil for none
	// here; nil turns flocking off.
	Flockmate func(id behavior.ID) FlockMember
	// Crops is the engine's crops, for minecraft:grows_crop; nil grows none.
	Crops CropGrower
	// Trace, when set, records the triggers the components fire and their decisions.
	Trace *trace.Log
}

func (e *Env) tester(self, other behavior.Actor) definition.Tester {
	if e.Tester == nil {
		return nil
	}
	return e.Tester(self, other)
}

// fire tests a trigger's filters and runs it on the mob, as BDS's
// executeTrigger does.
func (e *Env) fire(t *definition.Trigger, ctx definition.Tester) {
	if t == nil || e.Events == nil {
		return
	}
	pass := t.Filters.Eval(ctx)
	if e.Trace.Wants(trace.KindState) {
		what := traceTrigger
		if !pass {
			what = "trigger filtered out"
		}
		e.Trace.Add(trace.Record{Kind: trace.KindState, What: what, Name: t.Event, Who: trace.Caller(1)})
	}
	if pass {
		e.Events.RunTrigger(t, ctx)
	}
}

// note records a state component's decision with its reason.
func (e *Env) note(what, why string) {
	if e.Trace.Wants(trace.KindState) {
		e.Trace.Add(trace.Record{Kind: trace.KindState, What: what, Why: why, Who: trace.Caller(1)})
	}
}

// Item is one entry of an item list: the item descriptor the engine
// matches and the item handed back for it (result_item), "" for none.
// Descriptors stay as written (a name or a JSON object); the engine reads
// them.
type Item struct {
	Item, Result string
}

// Hand is the item a player interacts with, answered by the engine.
type Hand interface {
	// Matches reports that the held item matches a descriptor, as
	// BDS checks it.
	Matches(item string) bool
}

// match returns the index of the first item the hand matches, or -1. An
// empty hand matches nothing (BDS's null and zero-count stack checks).
func match(h Hand, items []Item) int {
	if h == nil {
		return -1
	}
	for i := range items {
		if h.Matches(items[i].Item) {
			return i
		}
	}
	return -1
}

// emptyFilter matches BDS: no tests and no subgroups.
func emptyFilter(f *definition.Filter) bool {
	return f == nil || len(f.Groups) == 0 && len(f.Tests) == 0
}

// ticksPerSecond turns the seconds in component JSON into ticks.
const ticksPerSecond = 20

// randRange is BDS's min + nextInt(max - min) draw when min < max, else
// min (the tamemount temper and angry duration draws).
func randRange(r behavior.Random, lo, hi int32) int32 {
	if lo >= hi {
		return lo
	}
	return lo + r.NextInt(hi-lo)
}

// traceTrigger is the trace text of a trigger that was reached.
const traceTrigger = "trigger"
