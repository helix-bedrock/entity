package sensor

import (
	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/definition"
)

// TimeChoice is one entry of random_time_choices.
type TimeChoice struct {
	Weight int32
	// Value is in seconds.
	Value float32
}

// TimerConfig is minecraft:timer.
type TimerConfig struct {
	// Looping restarts the timer each time it fires; otherwise it fires
	// once.
	Looping bool
	// RandomInterval draws a new time each restart; otherwise the time
	// drawn when the timer was made is kept.
	RandomInterval bool
	// Time is the range a time is drawn from, in seconds.
	Time behavior.Range[float32]
	// Choices, when not empty, are drawn from by weight instead of Time.
	Choices []TimeChoice
	// Event is time_down_event.
	Event *definition.Trigger
}

// DefaultTimer is BDS's timer: looping, random interval, time 0 (BDS 1.21.3;
// the 1.26.60 schema reads the same members).
func DefaultTimer() TimerConfig { return TimerConfig{Looping: true, RandomInterval: true} }

// Timer fires an event after a time (BDS 1.21.3).
type Timer struct {
	cfg TimerConfig
	// min and max are Time in ticks.
	min, max int32
	// time is the current interval in ticks; stamp is the tick it ends.
	time  int32
	stamp uint64
	fired bool
}

// NewTimer starts a timer for env.Self.
func NewTimer(c TimerConfig, env *Env) *Timer {
	t := &Timer{}
	t.SetConfig(c)
	// BDS draws one time, then draws again when the interval is random.
	t.time = t.randomTime(env.World)
	t.restart(env.World)
	return t
}

// Config returns the timer's settings.
func (t *Timer) Config() TimerConfig { return t.cfg }

// SetConfig changes the settings; the running interval is kept.
func (t *Timer) SetConfig(c TimerConfig) {
	t.cfg = c
	t.min, t.max = ticks(c.Time.Min), ticks(c.Time.Max)
}

// Remaining is the number of ticks until the timer fires, 0 when due.
func (t *Timer) Remaining(now uint64) uint64 {
	if now >= t.stamp {
		return 0
	}
	return t.stamp - now
}

// TimerProgress is how far a timer got, which a mob saves.
type TimerProgress struct {
	// Due is the tick of the world the timer fires at.
	Due uint64
	// Fired is set once it fired, which ends a timer that does not loop.
	Fired bool
}

// Progress is how far the timer got.
func (t *Timer) Progress() TimerProgress { return TimerProgress{Due: t.stamp, Fired: t.fired} }

// SetProgress puts back how far the timer had got when its mob was saved.
func (t *Timer) SetProgress(p TimerProgress) { t.stamp, t.fired = p.Due, p.Fired }

func (t *Timer) randomTime(w behavior.World) int32 {
	if len(t.cfg.Choices) == 0 {
		return t.min + w.Random().NextInt(max(t.max-t.min, 1))
	}
	var total int32
	for _, c := range t.cfg.Choices {
		total += c.Weight
	}
	var r int32
	if total > 0 {
		r = w.IRandom().NextInt(total)
	}
	for _, c := range t.cfg.Choices {
		r -= c.Weight
		if r < 0 {
			return ticks(c.Value)
		}
	}
	// BDS reads through a null entry here (all weights 0); 0 keeps going.
	return 0
}

func (t *Timer) restart(w behavior.World) {
	if t.cfg.RandomInterval {
		t.time = t.randomTime(w)
	}
	t.stamp = uint64(max(int64(w.CurrentTick())+int64(t.time), 0))
}

// Tick fires time_down_event once the time is up, with self's target as
// the target subject. A looping timer starts again; a dead actor's timer
// waits.
func (t *Timer) Tick(env *Env) {
	if !env.Self.Alive() || t.fired && !t.cfg.Looping {
		return
	}
	if t.stamp > env.World.CurrentTick() {
		return
	}
	t.fired = true
	t.restart(env.World)
	env.fire(t.cfg.Event, env.tester(nil))
}
