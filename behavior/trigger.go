package behavior

import "github.com/helix-bedrock/entity/definition"

// TriggerRunner is an optional part of the Mob: it runs one of a goal's triggers as BDS does,
// testing its filters and sending its event to its target, with the block at p as the block
// subject (a bee's on_home runs minecraft:bee_returned_to_hive on the hive block).
type TriggerRunner interface {
	RunGoalTrigger(t *definition.Trigger, p Pos)
}

// Triggers returns trigger list entries that fire each event on the mob, with no filters: for
// code and tests that build a goal's config by hand.
func Triggers(events ...string) []*definition.Trigger {
	out := make([]*definition.Trigger, len(events))
	for i, e := range events {
		out[i] = &definition.Trigger{Event: e, Target: definition.SubjectSelf}
	}
	return out
}

// fireTriggers runs each trigger of a goal's list with the block at p. A mob that cannot run
// triggers gets the events aimed at itself, without their filters.
func fireTriggers(m Mob, list []*definition.Trigger, p Pos) {
	r, ok := m.(TriggerRunner)
	for _, t := range list {
		switch {
		case t == nil:
		case ok:
			r.RunGoalTrigger(t, p)
		case t.Target == definition.SubjectSelf:
			m.Event(t.Event, m.ID())
		}
	}
}
