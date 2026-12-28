package state

import (
	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
)

// FlagComponents maps each flag component to the actor flag it raises
// while the mob has it. The numbers are BDS's actor flags as the protocol
// repo lists them; which flag each component sets was not read from BDS's
// component code (is_charged is taken as the powered flag a charged
// creeper shows).
func FlagComponents() map[string]int {
	return map[string]int{
		componentname.IsBaby:           behavior.FlagBaby,
		componentname.IsTamed:          behavior.FlagTamed,
		componentname.IsSaddled:        FlagSaddled,
		componentname.IsChested:        FlagChested,
		componentname.IsSheared:        FlagSheared,
		componentname.IsStunned:        behavior.FlagStunned,
		componentname.IsPregnant:       FlagPregnant,
		componentname.IsIllagerCaptain: FlagCaptain,
		componentname.IsShaking:        FlagShaking,
		componentname.IsIgnited:        behavior.FlagIgnited,
		componentname.IsCharged:        FlagPowered,
		componentname.IsStackable:      FlagStackable,
	}
}

// SetFlags raises the flag of each flag component the mob gained and
// lowers the flag of each one it lost, as adding and removing a flag
// component does. Flags of components it kept are left alone, so a flag
// another component changed (ageable's baby flag) stays.
func SetFlags(m behavior.Mob, flags map[string]int, had, has func(name string) bool) {
	for name, f := range flags {
		if h := has(name); h != had(name) {
			m.SetFlag(f, h)
		}
	}
}
