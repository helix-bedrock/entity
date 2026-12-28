package component

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/definition"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/sensor"
)

// The sensor component names.
const (
	TimerName             = componentname.Timer
	SchedulerName         = componentname.Scheduler
	EnvironmentSensorName = componentname.EnvironmentSensor
	EntitySensorName      = componentname.EntitySensor
	TargetNearbyName      = componentname.TargetNearbySensor
	DamageSensorName      = componentname.DamageSensor
)

// EventComponents are the components that hold only a trigger, fired by
// the engine or a goal at their moment (sensor.Set.Fire).
func EventComponents() []string {
	return []string{
		componentname.OnDeath, componentname.OnEquipmentChanged, componentname.OnFriendlyAnger,
		componentname.OnHurt, componentname.OnHurtByPlayer, componentname.OnIgnite,
		componentname.OnStartLanding, componentname.OnStartTakeoff, componentname.OnTargetAcquired,
		componentname.OnTargetEscape, componentname.OnWakeWithOwner,
	}
}

// Sensors makes a mob's sensors from its components. A sensor whose JSON
// is the same in prevComps keeps its state from prev, so a timer is not
// restarted by an unrelated group change, unless c.Readded reports that an
// event added its group again: that starts it afresh, as in States. env is used to start new timers.
func Sensors(c Context, env *sensor.Env, prev *sensor.Set, prevComps, comps definition.Group) (*sensor.Set, []error) {
	var errs []error
	c.warn = func(e error) { errs = append(errs, e) }
	if prev == nil {
		prev = &sensor.Set{}
	}
	same := func(name string) bool {
		old, ok := prevComps[name]
		return ok && bytes.Equal(old, comps[name]) && (c.Readded == nil || !c.Readded(name))
	}
	read := func(name string) (Object, bool) {
		raw, ok := comps[name]
		if !ok {
			return nil, false
		}
		c.Name = name
		j, err := ParseObject(raw)
		if err != nil {
			c.Warn(err)
		}
		return j, true
	}
	s := &sensor.Set{}
	if j, ok := read(TimerName); ok {
		if s.Timer = prev.Timer; s.Timer == nil || !same(TimerName) {
			s.Timer = sensor.NewTimer(c.TimerConfig(j), env)
		}
	}
	if j, ok := read(SchedulerName); ok {
		if s.Scheduler = prev.Scheduler; s.Scheduler == nil || !same(SchedulerName) {
			s.Scheduler = sensor.NewScheduler(c.SchedulerConfig(j))
		}
	}
	if j, ok := read(EnvironmentSensorName); ok {
		s.Environment = sensor.NewEnvironmentSensor(sensor.EnvironmentSensorConfig{Triggers: c.FullTriggers(j, jsonkey.Triggers)})
	}
	if j, ok := read(EntitySensorName); ok {
		if s.Entity = prev.Entity; s.Entity == nil || !same(EntitySensorName) {
			s.Entity = sensor.NewEntitySensor(c.EntitySensorConfig(j))
		}
	}
	if j, ok := read(TargetNearbyName); ok {
		if s.Target = prev.Target; s.Target == nil || !same(TargetNearbyName) {
			s.Target = sensor.NewTargetNearby(c.TargetNearbyConfig(j))
		}
	}
	if j, ok := read(DamageSensorName); ok {
		s.Damage = sensor.NewDamageSensor(c.DamageSensorConfig(j))
	}
	for _, name := range EventComponents() {
		raw, ok := comps[name]
		if !ok {
			continue
		}
		c.Name = name
		if t := c.parser().ParseTrigger(raw, c.Warn); t != nil {
			if s.Triggers == nil {
				s.Triggers = map[string]*definition.Trigger{}
			}
			s.Triggers[name] = t
		} else {
			c.Warn(fmt.Errorf("not a trigger"))
		}
	}
	return s, errs
}

// FullTrigger reads a trigger member with its target and filters; in a
// list, the first. It returns nil when the member is missing.
func (c *Context) FullTrigger(j Object, k string) *definition.Trigger {
	if !j.Has(k) {
		return nil
	}
	raw := j[k]
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) == nil {
		if len(list) == 0 {
			return nil
		}
		raw = list[0]
	}
	t := c.parser().ParseTrigger(raw, c.Warn)
	if t == nil {
		c.Warn(fmt.Errorf("%s: not a trigger", k))
	}
	return t
}

// FullTriggers reads a member that is one trigger or a list of them.
func (c *Context) FullTriggers(j Object, k string) []*definition.Trigger {
	if !j.Has(k) {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(j[k], &list) != nil {
		if t := c.FullTrigger(j, k); t != nil {
			return []*definition.Trigger{t}
		}
		return nil
	}
	out := make([]*definition.Trigger, 0, len(list))
	for _, raw := range list {
		if t := c.parser().ParseTrigger(raw, c.Warn); t != nil {
			out = append(out, t)
		} else {
			c.Warn(fmt.Errorf("%s: not a trigger", k))
		}
	}
	return out
}

// TimerConfig reads minecraft:timer.
func (c *Context) TimerConfig(j Object) sensor.TimerConfig {
	t := sensor.DefaultTimer()
	t.Looping = c.Bool(j, jsonkey.Looping, t.Looping)
	t.RandomInterval = c.Bool(j, jsonkey.RandomInterval, t.RandomInterval)
	t.Time = c.Range(j, jsonkey.Time, t.Time)
	for _, o := range objects(j[jsonkey.RandomTimeChoices]) {
		t.Choices = append(t.Choices, sensor.TimeChoice{Weight: c.Int(o, jsonkey.Weight, 0), Value: c.Float(o, jsonkey.Value, 0)})
	}
	t.Event = c.FullTrigger(j, jsonkey.TimeDownEvent)
	return t
}

// SchedulerConfig reads minecraft:scheduler.
func (c *Context) SchedulerConfig(j Object) sensor.SchedulerConfig {
	s := sensor.DefaultScheduler()
	s.MinDelay = c.Float(j, jsonkey.MinDelaySecs, s.MinDelay)
	s.MaxDelay = c.Float(j, jsonkey.MaxDelaySecs, s.MaxDelay)
	s.Events = c.FullTriggers(j, jsonkey.ScheduledEvents)
	return s
}

// EntitySensorConfig reads minecraft:entity_sensor. Without subsensors,
// the old top-level members make one subsensor, as BDS upgrades them
func (c *Context) EntitySensorConfig(j Object) sensor.EntitySensorConfig {
	e := sensor.DefaultEntitySensor()
	e.RelativeRange = c.Bool(j, jsonkey.RelativeRange, e.RelativeRange)
	e.FindPlayersOnly = c.Bool(j, jsonkey.FindPlayersOnly, e.FindPlayersOnly)
	if !j.Has(jsonkey.Subsensors) {
		legacy := Object{}
		for _, k := range []string{jsonkey.Event, jsonkey.RequireAll, jsonkey.MinimumCount, jsonkey.MaximumCount, jsonkey.EventFilters} {
			if j.Has(k) {
				legacy[k] = j[k]
			}
		}
		if j.Has(jsonkey.SensorRange) {
			legacy[jsonkey.Range] = j[jsonkey.SensorRange]
		}
		e.Subsensors = []sensor.SubsensorConfig{c.subsensor(legacy)}
		return e
	}
	for _, o := range objects(j[jsonkey.Subsensors]) {
		e.Subsensors = append(e.Subsensors, c.subsensor(o))
	}
	return e
}

func (c *Context) subsensor(j Object) sensor.SubsensorConfig {
	s := sensor.DefaultSubsensor()
	r := c.Range(j, jsonkey.Range, behavior.Range[float32]{Min: s.Range[0], Max: s.Range[1]})
	s.Range = [2]float32{r.Min, r.Max}
	s.YOffset = c.Float(j, jsonkey.YOffset, s.YOffset)
	s.RequireAll = c.Bool(j, jsonkey.RequireAll, s.RequireAll)
	s.MinCount = c.Int(j, jsonkey.MinimumCount, s.MinCount)
	s.MaxCount = c.Int(j, jsonkey.MaximumCount, s.MaxCount)
	s.Cooldown = c.Float(j, jsonkey.Cooldown, s.Cooldown)
	s.Event = c.String(j, jsonkey.Event, s.Event)
	if j.Has(jsonkey.EventFilters) {
		f, err := c.parser().ParseFilter(j[jsonkey.EventFilters])
		if err != nil {
			c.Warn(fmt.Errorf("event_filters: %w", err))
		}
		s.Filters = f
	}
	return s
}

// TargetNearbyConfig reads minecraft:target_nearby_sensor.
func (c *Context) TargetNearbyConfig(j Object) sensor.TargetNearbyConfig {
	t := sensor.DefaultTargetNearby()
	t.InsideRange = c.Float(j, jsonkey.InsideRange, t.InsideRange)
	t.OutsideRange = c.Float(j, jsonkey.OutsideRange, t.OutsideRange)
	t.MustSee = c.Bool(j, jsonkey.MustSee, t.MustSee)
	t.OnInside = c.FullTrigger(j, jsonkey.OnInsideRange)
	t.OnOutside = c.FullTrigger(j, jsonkey.OnOutsideRange)
	t.OnVisionLost = c.FullTrigger(j, jsonkey.OnVisionLostInsideRange)
	return t
}

// DamageSensorConfig reads minecraft:damage_sensor: triggers is one
// trigger or a list.
func (c *Context) DamageSensorConfig(j Object) sensor.DamageSensorConfig {
	d := sensor.DefaultDamageSensor()
	list := objects(j[jsonkey.Triggers])
	if len(list) == 0 && j.Has(jsonkey.Triggers) {
		if o, err := ParseObject(j[jsonkey.Triggers]); err == nil {
			list = []Object{o}
		}
	}
	for _, o := range list {
		d.Triggers = append(d.Triggers, c.damageTrigger(o))
	}
	return d
}

func (c *Context) damageTrigger(j Object) sensor.DamageTrigger {
	t := sensor.DefaultDamageTrigger()
	if cause := c.String(j, jsonkey.Cause, ""); cause == causeAll {
		t.Cause = behavior.DamageAll
	} else if cause != "" {
		if n, ok := c.Resolver.DamageCause(cause); ok {
			t.Cause = n
		} else {
			c.Warn(fmt.Errorf("cause: unknown damage cause %q", cause))
		}
	}
	t.DealsDamage = c.dealsDamage(j)
	t.Multiplier = c.Float(j, jsonkey.DamageMultiplier, t.Multiplier)
	t.Modifier = c.Float(j, jsonkey.DamageModifier, t.Modifier)
	t.OnDamage = c.FullTrigger(j, jsonkey.OnDamage)
	t.Sound = c.Sound(j, jsonkey.OnDamageSoundEvent, t.Sound)
	return t
}

// dealsNames are the words deals_damage takes.
var dealsNames = map[string]sensor.DealsDamage{
	"yes":                         sensor.DealsYes,
	"no":                          sensor.DealsNo,
	"no_but_side_effects_apply":   sensor.DealsNoSideEffects,
	"no_but_entity_effects_apply": sensor.DealsNoEntityEffects,
}

// dealsDamage reads deals_damage: "yes", "no",
// "no_but_side_effects_apply" or "no_but_entity_effects_apply"; true and false from older files are read
// as yes and no.
func (c *Context) dealsDamage(j Object) sensor.DealsDamage {
	if !j.Has(jsonkey.DealsDamage) {
		return sensor.DealsYes
	}
	var b bool
	if json.Unmarshal(j[jsonkey.DealsDamage], &b) == nil {
		if b {
			return sensor.DealsYes
		}
		return sensor.DealsNo
	}
	v := c.String(j, jsonkey.DealsDamage, "")
	d, ok := dealsNames[v]
	if !ok && v != "" {
		c.Warn(fmt.Errorf("deals_damage: unknown value %q", v))
	}
	if !ok {
		return sensor.DealsYes
	}
	return d
}
