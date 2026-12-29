package state

import (
	"testing"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/sensor"
)

// lighter adds a lit fuse to the set when a sensor fires, as start_exploding does to a creeper.
type lighter struct {
	set  *Set
	fuse ExplodeConfig
}

func (l lighter) Execute(string, definition.Tester) bool { return true }

func (l lighter) RunTrigger(*definition.Trigger, definition.Tester) {
	l.set.Explode = NewExplode(l.fuse, random{})
}

// TestSensorAddsFuse checks that a fuse the target sensor adds burns from the next tick on.
func TestSensorAddsFuse(t *testing.T) {
	const fuse = 30
	m, near := newOtherMob(1), newOtherMob(2)
	m.target = near.ID()
	w := &otherWorld{world: &world{}}
	env, _ := otherEnv(m, w)
	w.actors = append(w.actors, near)
	c := DefaultExplode()
	c.FuseLength, c.FuseLit = behavior.Range[int32]{Min: fuse, Max: fuse}, true
	set := &Set{}
	n := sensor.DefaultTargetNearby()
	n.OnInside = trig("start_exploding")
	in := TickInput{
		Sensors:   &sensor.Set{Target: sensor.NewTargetNearby(n)},
		SensorEnv: &sensor.Env{World: w, Self: m, Events: lighter{set, c}},
	}
	set.Tick(env, in)
	if set.Explode == nil || set.Explode.Fuse() != fuse || m.flags[FlagIgnited] {
		t.Fatalf("after the sensor's tick: fuse %+v, ignited %v", set.Explode, m.flags[FlagIgnited])
	}
	set.Tick(env, in)
	if set.Explode.Fuse() != fuse-1 || !m.flags[FlagIgnited] {
		t.Errorf("a tick later: fuse %d, ignited %v", set.Explode.Fuse(), m.flags[FlagIgnited])
	}
}
