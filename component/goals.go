package component

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/helix-bedrock/helix-data/identifier"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/componentname"
	"github.com/helix-bedrock/entity/goal"
	"github.com/helix-bedrock/entity/jsonkey"
	"github.com/helix-bedrock/entity/path"
)

// Vanilla returns a Registry with every goal component of BDS 1.26.60.
// Each factory starts from the goal's Default config and reads the JSON
// over it; members whose units differ from the config (seconds read as
// ticks, sound and damage names, filters, triggers, descriptors) are read
// one by one.
func Vanilla() *Registry {
	r := NewRegistry()
	for name, f := range vanillaGoals() {
		r.Set(name, f)
	}
	return r
}

// simple wraps a goal that only needs the mob.
func simple[M any, G goal.Goal](mk func(behavior.World, M) G) GoalFactory {
	return func(c *Context, _ Object) (goal.Goal, error) {
		m, err := need[M](c)
		if err != nil {
			return nil, err
		}
		return mk(c.World, m), nil
	}
}

// configured wraps a goal whose config the JSON fills through its json
// tags, then read finishes the members that need more.
func configured[M any, C any, G goal.Goal](def func() C, read func(c *Context, j Object, cfg *C), mk func(behavior.World, M, C) G) GoalFactory {
	return func(c *Context, j Object) (goal.Goal, error) {
		cfg := def()
		c.Into(j, &cfg)
		if read != nil {
			read(c, j, &cfg)
		}
		m, err := need[M](c)
		if err != nil {
			return nil, err
		}
		return mk(c.World, m, cfg), nil
	}
}

// speedOnly wraps a goal made with just speed_multiplier.
func speedOnly[M any, G goal.Goal](def float32, mk func(behavior.World, M, float32) G) GoalFactory {
	return func(c *Context, j Object) (goal.Goal, error) {
		m, err := need[M](c)
		if err != nil {
			return nil, err
		}
		return mk(c.World, m, c.Float(j, jsonkey.SpeedMultiplier, def)), nil
	}
}

// soundInterval reads sound_interval in seconds.
func soundInterval(c *Context, j Object, r *behavior.Range[float32]) {
	*r = c.Range(j, jsonkey.SoundInterval, *r)
}

// particleColor reads a "#RRGGBB" or "#AARRGGBB" colour as ARGB; six digits
// are opaque.
func particleColor(c *Context, j Object, k string, def int32) int32 {
	s := strings.TrimPrefix(c.String(j, k, ""), "#")
	if s == "" {
		return def
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		c.Warn(err)
		return def
	}
	if len(s) <= 6 {
		v |= 0xFF000000
	}
	return int32(uint32(v))
}

func readMelee(c *Context, j Object, cfg *behavior.MeleeConfig) {
	cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
	cfg.AttackTypes = behavior.ActorCategories(c.String(j, jsonkey.AttackTypes, ""))
	cfg.CanSpreadOnFire = c.Bool(j, jsonkey.CanSpreadOnFire, cfg.CanSpreadOnFire)
	cfg.OnAttack = c.Trigger(j, jsonkey.OnAttack)
	cfg.OnKill = c.Trigger(j, jsonkey.OnKill)
	cfg.PathTime = c.RangeInt(j, jsonkey.MinPathTime, cfg.PathTime)
	cfg.InnerIncrease = c.Int(j, jsonkey.InnerBoundaryTimeIncrease, cfg.InnerIncrease)
	cfg.OuterIncrease = c.Int(j, jsonkey.OuterBoundaryTimeIncrease, cfg.OuterIncrease)
	cfg.FailIncrease = c.Int(j, jsonkey.PathFailTimeIncrease, cfg.FailIncrease)
}

func readNearest(c *Context, j Object, cfg *behavior.NearestAttackableConfig) {
	cfg.EntityTypes = c.EntityTypes(j, jsonkey.EntityTypes)
	cfg.ScanInterval = c.Int(j, jsonkey.ScanInterval, cfg.ScanInterval)
	if lo, hi, ok := rangeOf(j[jsonkey.AttackInterval]); ok && j.Has(jsonkey.AttackInterval) {
		// A number or a {"min", "max"} range in seconds; BDS keeps it in
		// ticks (x20, truncated) and its scan uses the larger end.
		cfg.RandomInterval = int32(float32(max(lo, hi)) * ticksPerSecond)
	}
	cfg.Probability = c.Float(j, jsonkey.TargetAcquisitionProbability, cfg.Probability)
	cfg.PersistTime = c.Ticks(j, jsonkey.PersistTime, cfg.PersistTime)
	cfg.MustSeeForget = c.Ticks(j, jsonkey.MustSeeForgetDuration, cfg.MustSeeForget)
	cfg.SneakMultiplier = c.Float(j, jsonkey.TargetSneakVisibilityMultiplier, cfg.SneakMultiplier)
	cfg.InvisibleMultiplier = c.Float(j, jsonkey.TargetInvisibleMultiplier, cfg.InvisibleMultiplier)
}

func readLookAt(c *Context, j Object, cfg *behavior.LookAtConfig) {
	cfg.AngleVertical = c.Int(j, jsonkey.AngleOfViewVertical, cfg.AngleVertical)
	cfg.AngleHorizontal = c.Int(j, jsonkey.AngleOfViewHorizontal, cfg.AngleHorizontal)
	cfg.LookTime = c.RangeTicks(j, jsonkey.LookTime, cfg.LookTime)
	if f := c.Filter(j, jsonkey.Filters); f != nil {
		cfg.Filters = f
	}
}

func readRandomLook(c *Context, j Object, cfg *behavior.RandomLookConfig) {
	cfg.LookTime = behavior.Range[int32]{
		Min: c.Int(j, jsonkey.MinLookTime, cfg.LookTime.Min),
		Max: c.Int(j, jsonkey.MaxLookTime, cfg.LookTime.Max),
	}
	cfg.LookTime = c.RangeTicks(j, jsonkey.LookTime, cfg.LookTime)
	cfg.Angle = behavior.Range[float32]{
		Min: c.Float(j, jsonkey.MinAngleOfViewHorizontal, cfg.Angle.Min),
		Max: c.Float(j, jsonkey.MaxAngleOfViewHorizontal, cfg.Angle.Max),
	}
}

func readMoveToBlock(c *Context, j Object, cfg *behavior.MoveToBlockConfig) {
	if j.Has(jsonkey.TargetSelectionMethod) {
		m, ok := behavior.ParseSelection(c.String(j, jsonkey.TargetSelectionMethod, ""))
		if !ok {
			c.Warn(errUnknown(jsonkey.TargetSelectionMethod))
		}
		cfg.Method = m
	}
	cfg.TargetOffset = c.Vec3(j, jsonkey.TargetOffset, cfg.TargetOffset)
	cfg.OnReach = c.TriggerList(j, jsonkey.OnReach)
	cfg.OnStayCompleted = c.TriggerList(j, jsonkey.OnStayCompleted)
	cfg.TargetBlocks = c.BlockDescriptors(j, jsonkey.TargetBlocks)
	cfg.BlockFilters = c.BlockFilter(j, jsonkey.TargetBlockFilters)
}

func readTempt(c *Context, j Object, cfg *behavior.TemptConfig) {
	items := c.ItemDescriptors(j, jsonkey.Items)
	r := c.Resolver
	cfg.Tempts = func(p behavior.Actor) bool { return r.HoldsItem(p, items) }
	cfg.Sound = c.Sound(j, jsonkey.TemptSound, cfg.Sound)
	soundInterval(c, j, &cfg.SoundInterval)
	cfg.OnTemptStart = c.Trigger(j, jsonkey.OnTemptStart)
	cfg.OnTemptEnd = c.Trigger(j, jsonkey.OnTemptEnd)
}

func readMoveToLiquid(c *Context, j Object, cfg *behavior.MoveToLiquidConfig) {
	cfg.Material = c.Material(j, jsonkey.MaterialType, cfg.Material)
}

func readGiveItems(c *Context, j Object, cfg *behavior.GiveItemsConfig) {
	cfg.RunSpeed = c.Float(j, jsonkey.RunSpeed, cfg.RunSpeed)
	cfg.ThrowForce = c.Float(j, jsonkey.ThrowForce, cfg.ThrowForce)
	cfg.VerticalThrowMul = c.Float(j, jsonkey.VerticalThrowMul, cfg.VerticalThrowMul)
	cfg.ThrowSound = c.Sound(j, jsonkey.ThrowSound, cfg.ThrowSound)
	if t := c.Triggers(j, jsonkey.OnItemThrow); t != nil {
		cfg.OnItemThrow = t
	}
}

// timer reads a timer_flag goal.
func timer(flag int) GoalFactory {
	return func(c *Context, j Object) (goal.Goal, error) {
		cfg := behavior.TimerFlagConfig{}
		cfg.Cooldown = c.RangeTicks(j, jsonkey.CooldownRange, cfg.Cooldown)
		cfg.Duration = c.RangeTicks(j, jsonkey.DurationRange, cfg.Duration)
		cfg.OnStart = c.Trigger(j, jsonkey.OnStart)
		cfg.OnEnd = c.Trigger(j, jsonkey.OnEnd)
		return behavior.NewTimerFlag(c.World, c.Mob, flag, cfg), nil
	}
}

type errUnknown string

func (e errUnknown) Error() string { return string(e) + ": unknown value" }

// eventChoices reads send_event's event_choices; times are in seconds.
func eventChoices(c *Context, j Object) []behavior.SendEventChoice {
	list := objects(j[jsonkey.EventChoices])
	out := make([]behavior.SendEventChoice, 0, len(list))
	for _, e := range list {
		ch := behavior.DefaultSendEventChoice()
		ch.MinActivationRange = c.Float(e, jsonkey.MinActivationRange, ch.MinActivationRange)
		ch.MaxActivationRange = c.Float(e, jsonkey.MaxActivationRange, ch.MaxActivationRange)
		ch.CooldownTime = c.Ticks(e, jsonkey.CooldownTime, ch.CooldownTime)
		ch.Weight = c.Float(e, jsonkey.Weight, ch.Weight)
		ch.LookAtTarget = c.Bool(e, jsonkey.LookAtTarget, ch.LookAtTarget)
		ch.DoCasting = c.Bool(e, jsonkey.DoCasting, ch.DoCasting)
		ch.ParticleColor = particleColor(c, e, jsonkey.ParticleColor, ch.ParticleColor)
		ch.StartSoundEvent = c.Sound(e, jsonkey.StartSoundEvent, ch.StartSoundEvent)
		ch.Filters = c.Filter(e, jsonkey.Filters)
		for _, s := range objects(e[jsonkey.Sequence]) {
			ch.Sequence = append(ch.Sequence, behavior.SendEventStage{
				BaseDelay:  c.Ticks(s, jsonkey.BaseDelay, 0),
				Event:      c.String(s, jsonkey.Event, ""),
				SoundEvent: c.Sound(s, jsonkey.SoundEvent, behavior.NoSound),
			})
		}
		ch.CastDuration = c.Ticks(e, jsonkey.CastDuration, 0)
		if ch.CastDuration <= 0 {
			ch.CastDuration = ch.TotalDelay()
		}
		out = append(out, ch)
	}
	return out
}

// The words of a summon_entity sequence.
const (
	// shapeCircle is the shape that summons in a circle; any other word is a line.
	shapeCircle = "circle"
	// atTarget puts the shape at the target; any other word at the mob itself.
	atTarget = "target"
)

// summonChoices reads summon_entity's summon_choices; times are in seconds.
func summonChoices(c *Context, j Object) []behavior.SummonChoice {
	list := objects(j[jsonkey.SummonChoices])
	out := make([]behavior.SummonChoice, 0, len(list))
	for _, e := range list {
		ch := behavior.DefaultSummonChoice()
		ch.MinActivationRange = c.Float(e, jsonkey.MinActivationRange, ch.MinActivationRange)
		ch.MaxActivationRange = c.Float(e, jsonkey.MaxActivationRange, ch.MaxActivationRange)
		ch.CooldownTime = c.Ticks(e, jsonkey.CooldownTime, ch.CooldownTime)
		ch.Weight = c.Float(e, jsonkey.Weight, ch.Weight)
		ch.DoCasting = c.Bool(e, jsonkey.DoCasting, ch.DoCasting)
		ch.ParticleColor = particleColor(c, e, jsonkey.ParticleColor, ch.ParticleColor)
		ch.StartSoundEvent = c.Sound(e, jsonkey.StartSoundEvent, ch.StartSoundEvent)
		ch.Filters = c.Filter(e, jsonkey.Filters)
		for _, s := range objects(e[jsonkey.Sequence]) {
			q := behavior.DefaultSummonSequence()
			if c.String(s, jsonkey.Shape, "") == shapeCircle {
				q.Shape = behavior.SummonCircle
			}
			if c.String(s, jsonkey.Target, "") == atTarget {
				q.Target = behavior.SummonAtTarget
			}
			q.Size = c.Float(s, jsonkey.Size, q.Size)
			q.BaseDelay = c.Ticks(s, jsonkey.BaseDelay, q.BaseDelay)
			q.DelayPerSummon = c.Ticks(s, jsonkey.DelayPerSummon, q.DelayPerSummon)
			q.SummonCap = c.Int(s, jsonkey.SummonCap, q.SummonCap)
			q.SummonCapRadius = c.Float(s, jsonkey.SummonCapRadius, q.SummonCapRadius)
			q.EntityType = c.String(s, jsonkey.EntityType, q.EntityType)
			if s.Has(jsonkey.EntityLifespan) {
				if l := c.Float(s, jsonkey.EntityLifespan, -1); l >= 0 {
					q.EntityLifespan = int32(l * ticksPerSecond)
				}
			}
			q.NumEntitiesSpawned = c.Int(s, jsonkey.NumEntitiesSpawned, q.NumEntitiesSpawned)
			q.SoundEvent = c.Sound(s, jsonkey.SoundEvent, q.SoundEvent)
			q.SummonEvent = c.String(s, jsonkey.SummonEvent, q.SummonEvent)
			ch.Sequence = append(ch.Sequence, q)
		}
		ch.CastDuration = c.Ticks(e, jsonkey.CastDuration, -1)
		if ch.CastDuration <= 0 {
			ch.CastDuration = ch.TotalDelay()
		}
		out = append(out, ch)
	}
	return out
}

// materials reads lay_egg's target_materials_above_block. Only the
// material names the vanilla files use are known; others are reported.
func materials(c *Context, j Object, k string, def []path.Material) []path.Material {
	if !j.Has(k) {
		return def
	}
	known := map[string]path.Material{
		"air": path.MaterialAir, "water": path.MaterialWater, "lava": path.MaterialLava, "any": behavior.MaterialAny,
	}
	var out []path.Material
	for _, n := range c.Descriptors(j, k) {
		m, ok := known[strings.ToLower(n)]
		if !ok {
			c.Warn(errUnknown(k + " " + n))
			continue
		}
		out = append(out, m)
	}
	return out
}

func vanillaGoals() map[string]GoalFactory {
	return map[string]GoalFactory{
		// Wandering and looking.
		componentname.BehaviorRandomStroll: configured(behavior.DefaultStroll, nil, behavior.NewStroll),
		componentname.BehaviorRandomSwim:   configured(behavior.DefaultRandomSwim, nil, behavior.NewRandomSwim),
		componentname.BehaviorRandomFly:    configured(behavior.DefaultRandomFly, nil, behavior.NewRandomFly),
		componentname.BehaviorRandomBreach: configured(behavior.DefaultRandomBreach, func(c *Context, j Object, cfg *behavior.RandomBreachConfig) {
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
		}, behavior.NewRandomBreach),
		componentname.BehaviorRandomHover: configured(behavior.DefaultRandomHover, func(c *Context, j Object, cfg *behavior.RandomHoverConfig) {
			cfg.HoverHeight = c.RangeInt(j, jsonkey.HoverHeight, cfg.HoverHeight)
		}, behavior.NewRandomHover),
		componentname.BehaviorHover: configured(behavior.DefaultHover, nil, behavior.NewHover),
		componentname.BehaviorFloatWander: configured(behavior.DefaultFloatWander, func(c *Context, j Object, cfg *behavior.FloatWanderConfig) {
			cfg.FloatDuration = c.Range(j, jsonkey.FloatDuration, cfg.FloatDuration)
		}, behavior.NewFloatWander),
		componentname.BehaviorSwimIdle: configured(behavior.DefaultSwimIdle, func(c *Context, j Object, cfg *behavior.SwimIdleConfig) {
			cfg.IdleTime = c.Ticks(j, jsonkey.IdleTime, cfg.IdleTime)
		}, behavior.NewSwimIdle),
		componentname.BehaviorSwimWander: configured(behavior.DefaultSwimWander, func(c *Context, j Object, cfg *behavior.SwimWanderConfig) {
			cfg.WanderTime = c.Ticks(j, jsonkey.WanderTime, cfg.WanderTime)
		}, behavior.NewSwimWander),
		componentname.BehaviorLookAtPlayer:        configured(behavior.DefaultLookAt, readLookAt, behavior.NewLookAtPlayer),
		componentname.BehaviorLookAtEntity:        configured(behavior.DefaultLookAt, readLookAt, behavior.NewLookAt),
		componentname.BehaviorLookAtTarget:        configured(behavior.DefaultLookAtTarget, readLookAt, behavior.NewLookAtTarget),
		componentname.BehaviorLookAtTradingPlayer: configured(behavior.DefaultLookAt, readLookAt, behavior.NewLookAtTrading),
		componentname.BehaviorRandomLookAround:    configured(behavior.DefaultRandomLook, readRandomLook, behavior.NewRandomLook),
		componentname.BehaviorRandomLookAroundAndSit: configured(behavior.DefaultRandomLookSit, func(c *Context, j Object, cfg *behavior.RandomLookSitConfig) {
			readRandomLook(c, j, &cfg.RandomLookConfig)
			cfg.Looks = behavior.Range[int32]{Min: c.Int(j, jsonkey.MinLookCount, cfg.Looks.Min), Max: c.Int(j, jsonkey.MaxLookCount, cfg.Looks.Max)}
			cfg.Cooldown = c.Int(j, jsonkey.RandomLookAroundCooldown, cfg.Cooldown)
		}, behavior.NewRandomLookSit),
		componentname.BehaviorFloat: configured(behavior.DefaultFloat, func(c *Context, j Object, cfg *behavior.FloatConfig) {
			if j.Has(jsonkey.TimeUnderWaterToDismountPassengers) {
				cfg.DismountTicks = int32(c.Float(j, jsonkey.TimeUnderWaterToDismountPassengers, 0)*ticksPerSecond + 0.5)
			}
		}, behavior.NewFloat),
		componentname.BehaviorRunAroundLikeCrazy:             speedOnly(1, behavior.NewRunAroundLikeCrazy),
		componentname.BehaviorMoveTowardsHomeRestriction:     speedOnly(1, behavior.NewTowardsHome),
		componentname.BehaviorMoveTowardsDwellingRestriction: speedOnly(1, behavior.NewTowardsDwelling),
		componentname.BehaviorMountPathing:                   configured(behavior.DefaultMountPathing, nil, behavior.NewMountPathing),
		componentname.BehaviorMoveTowardsTarget:              configured(behavior.DefaultMoveTowardsTarget, nil, behavior.NewMoveTowardsTarget),
		componentname.BehaviorMoveToRandomBlock:              configured(behavior.DefaultMoveToRandomBlock, nil, behavior.NewMoveToRandomBlock),
		componentname.BehaviorMoveToBlock:                    configured(behavior.DefaultMoveToBlock, readMoveToBlock, behavior.NewMoveToBlock),
		componentname.BehaviorMoveToWater:                    configured(func() behavior.MoveToLiquidConfig { return behavior.DefaultMoveToWater }, readMoveToLiquid, behavior.NewMoveToLiquid),
		componentname.BehaviorMoveToLava:                     configured(func() behavior.MoveToLiquidConfig { return behavior.DefaultMoveToLava }, readMoveToLiquid, behavior.NewMoveToLiquid),
		componentname.BehaviorMoveToLiquid:                   configured(func() behavior.MoveToLiquidConfig { return behavior.DefaultMoveToLiquid }, readMoveToLiquid, behavior.NewMoveToLiquid),
		componentname.BehaviorMoveToLand:                     configured(behavior.DefaultMoveTo, nil, behavior.NewMoveToLand),
		componentname.BehaviorSwimUpForBreath: configured(behavior.DefaultSwimUpForBreath, func(c *Context, j Object, cfg *behavior.SwimUpForBreathConfig) {
			cfg.Material = c.Material(j, jsonkey.MaterialType, cfg.Material)
		}, behavior.NewSwimUpForBreath),
		componentname.BehaviorRiseToLiquidLevel: configured(behavior.DefaultRiseToLiquidLevel, nil, behavior.NewRiseToLiquidLevel),
		componentname.BehaviorFleeSun:           configured(behavior.DefaultFleeSun, nil, behavior.NewFleeSun),
		componentname.BehaviorRestrictSun:       simple(behavior.NewRestrictSun),
		componentname.BehaviorFindCover: configured(behavior.DefaultFindCover, func(c *Context, j Object, cfg *behavior.FindCoverConfig) {
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
		}, behavior.NewFindCover),
		componentname.BehaviorMoveAroundTarget: configured(behavior.DefaultMoveAroundTarget, func(c *Context, j Object, cfg *behavior.MoveAroundTargetConfig) {
			cfg.Filters = c.Filter(j, jsonkey.Filters)
			cfg.Range = c.Range(j, jsonkey.DestinationPositionRange, cfg.Range)
		}, behavior.NewMoveAroundTarget),
		componentname.BehaviorAvoidBlock: configured(behavior.DefaultAvoidBlock, func(c *Context, j Object, cfg *behavior.AvoidBlockConfig) {
			if j.Has(jsonkey.TargetSelectionMethod) {
				cfg.Method, _ = behavior.ParseSelection(c.String(j, jsonkey.TargetSelectionMethod, ""))
			}
			cfg.TargetBlocks = c.BlockDescriptors(j, jsonkey.TargetBlocks)
			cfg.OnEscape = c.Triggers(j, jsonkey.OnEscape)
			cfg.Sound = c.Sound(j, jsonkey.AvoidBlockSound, cfg.Sound)
			soundInterval(c, j, &cfg.SoundInterval)
		}, behavior.NewAvoidBlock),
		componentname.BehaviorAvoidMobType: configured(behavior.DefaultAvoid, func(c *Context, j Object, cfg *behavior.AvoidConfig) {
			cfg.Types = nil
			if j.Has(jsonkey.EntityTypes) {
				for _, e := range objects(j[jsonkey.EntityTypes]) {
					t := behavior.DefaultAvoidType()
					c.Into(e, &t)
					t.Filters = c.Filter(e, jsonkey.Filters)
					cfg.Types = append(cfg.Types, t)
				}
			}
			cfg.Sound = c.Sound(j, jsonkey.AvoidMobSound, cfg.Sound)
			soundInterval(c, j, &cfg.SoundInterval)
			cfg.OnEscape = c.Trigger(j, jsonkey.OnEscapeEvent)
		}, behavior.NewAvoid),
		componentname.BehaviorPanic: configured(behavior.DefaultPanic, func(c *Context, j Object, cfg *behavior.PanicConfig) {
			if j.Has(jsonkey.DamageSources) {
				cfg.DamageSources = c.DamageSources(j, jsonkey.DamageSources)
			}
			cfg.Sound = c.Sound(j, jsonkey.PanicSound, cfg.Sound)
			soundInterval(c, j, &cfg.SoundInterval)
		}, behavior.NewPanic),
		componentname.BehaviorTempt:            configured(behavior.DefaultTempt, readTempt, behavior.NewTempt),
		componentname.BehaviorFloatTempt:       configured(behavior.DefaultTempt, readTempt, behavior.NewFloatTempt),
		componentname.BehaviorStompTurtleEgg:   configured(behavior.DefaultStompEgg, nil, behavior.NewStompEgg),
		componentname.BehaviorRandomSitting:    configured(behavior.DefaultRandomSit, nil, behavior.NewRandomSit),
		componentname.BehaviorStayWhileSitting: simple(behavior.NewSit),
		componentname.BehaviorLayDown: configured(behavior.DefaultLayDown, func(c *Context, j Object, cfg *behavior.LayDownConfig) {
			cfg.Interval = c.Int(j, jsonkey.Interval, cfg.Interval)
			cfg.RandomStopInterval = c.Int(j, jsonkey.RandomStopInterval, cfg.RandomStopInterval)
		}, behavior.NewLayDown),
		componentname.BehaviorScared: configured(behavior.DefaultScared, func(c *Context, j Object, cfg *behavior.ScaredConfig) {
			cfg.SoundInterval = c.Int(j, jsonkey.SoundInterval, cfg.SoundInterval)
		}, behavior.NewScared),
		componentname.BehaviorCroak: configured(behavior.DefaultCroak, func(c *Context, j Object, cfg *behavior.CroakConfig) {
			cfg.Interval = c.Range(j, jsonkey.Interval, cfg.Interval)
			cfg.Duration = c.Range(j, jsonkey.Duration, cfg.Duration)
			cfg.Filters = c.Filter(j, jsonkey.Filters)
		}, behavior.NewCroak),
		componentname.BehaviorNap: configured(behavior.DefaultNap, func(c *Context, j Object, cfg *behavior.NapConfig) {
			cfg.CooldownMin = c.Ticks(j, jsonkey.CooldownMin, cfg.CooldownMin)
			cfg.CooldownMax = c.Ticks(j, jsonkey.CooldownMax, cfg.CooldownMax)
			cfg.CanNapFilters = c.Filter(j, jsonkey.CanNapFilters)
			cfg.WakeMobExceptions = c.Filter(j, jsonkey.WakeMobExceptions)
		}, behavior.NewNap),
		componentname.BehaviorTimerFlag1: timer(behavior.FlagTimer1),
		componentname.BehaviorTimerFlag2: timer(behavior.FlagTimer2),
		componentname.BehaviorTimerFlag3: timer(behavior.FlagTimer3),

		// Family, owners and followers.
		componentname.BehaviorBreed:        speedOnly(1, behavior.NewBreed),
		componentname.BehaviorFollowParent: speedOnly(1, behavior.NewFollowParent),
		componentname.BehaviorMakeLove:     simple(behavior.NewMakeLove),
		componentname.BehaviorReceiveLove:  simple(behavior.NewReceiveLove),
		componentname.BehaviorFollowOwner:  configured(behavior.DefaultFollowOwner, nil, behavior.NewFollowOwner),
		componentname.BehaviorTeleportToOwner: configured(behavior.DefaultTeleportToOwner, func(c *Context, j Object, cfg *behavior.TeleportToOwnerConfig) {
			cfg.Filters = c.Filter(j, jsonkey.Filters)
			cfg.Cooldown = c.Ticks(j, jsonkey.Cooldown, cfg.Cooldown)
		}, behavior.NewTeleportToOwner),
		componentname.BehaviorFollowMob: configured(behavior.DefaultFollowMob, func(c *Context, j Object, cfg *behavior.FollowMobConfig) {
			if f := c.Filter(j, jsonkey.Filters); f != nil {
				cfg.Filters = f
			}
		}, behavior.NewFollowMob),
		componentname.BehaviorFollowCaravan: configured(behavior.DefaultFollowCaravan, func(c *Context, j Object, cfg *behavior.FollowCaravanConfig) {
			cfg.SpeedMultiplier = c.Float(j, jsonkey.SpeedMultiplier, cfg.SpeedMultiplier)
			cfg.EntityCount = c.Int(j, jsonkey.EntityCount, cfg.EntityCount)
			cfg.EntityTypes = c.FilterList(j, jsonkey.EntityTypes)
		}, behavior.NewFollowCaravan),
		componentname.BehaviorFollowTargetLeader: configured(behavior.DefaultFollowTargetLeader, func(c *Context, j Object, cfg *behavior.FollowTargetLeaderConfig) {
			cfg.SpeedMultiplier = c.Float(j, jsonkey.SpeedMultiplier, cfg.SpeedMultiplier)
			cfg.WithinRadius = c.Float(j, jsonkey.WithinRadius, cfg.WithinRadius)
			cfg.FollowDistance = c.Float(j, jsonkey.FollowDistance, cfg.FollowDistance)
			cfg.AlwaysLookForLeader = c.Bool(j, jsonkey.AlwaysLookForLeader, cfg.AlwaysLookForLeader)
			if f := c.Filter(j, jsonkey.LeaderFilters); f != nil {
				cfg.LeaderFilters = f
			}
			cfg.SearchCooldown = c.Int(j, jsonkey.SearchCooldown, cfg.SearchCooldown)
		}, behavior.NewFollowTargetLeader),
		componentname.BehaviorPlayerRideTamed:    simple(behavior.NewPlayerRideTamed),
		componentname.BehaviorControlledByPlayer: configured(behavior.DefaultControlledByPlayer, nil, behavior.NewControlledByPlayer),
		componentname.BehaviorFindMount:          configured(behavior.DefaultFindMount, nil, behavior.NewFindMount),
		componentname.BehaviorPetSleepWithOwner:  configured(behavior.DefaultPetSleepWithOwner, nil, behavior.NewPetSleepWithOwner),
		componentname.BehaviorBeg: configured(behavior.DefaultBeg, func(c *Context, j Object, cfg *behavior.BegConfig) {
			cfg.Items = c.ItemDescriptors(j, jsonkey.Items)
			cfg.LookTime = c.RangeTicks(j, jsonkey.LookTime, cfg.LookTime)
		}, behavior.NewBeg),
		componentname.BehaviorPlay: configured(behavior.DefaultPlay, func(c *Context, j Object, cfg *behavior.PlayConfig) {
			cfg.SpeedMultiplier = c.Float(j, jsonkey.SpeedMultiplier, cfg.SpeedMultiplier)
			cfg.MaxPlayDuration = c.Ticks(j, jsonkey.MaxPlayDurationSeconds, cfg.MaxPlayDuration)
			cfg.ChanceToStart = c.Float(j, jsonkey.ChanceToStart, cfg.ChanceToStart)
			cfg.FollowDistance = c.Int(j, jsonkey.FollowDistance, cfg.FollowDistance)
			if j.Has(jsonkey.FriendTypes) {
				cfg.FriendTypes = c.FilterList(j, jsonkey.FriendTypes)
			}
			cfg.FriendSearchArea = c.Vec3(j, jsonkey.FriendSearchArea, cfg.FriendSearchArea)
			cfg.RandomPosSearchRange = c.Int(j, jsonkey.RandomPosSearchRange, cfg.RandomPosSearchRange)
			cfg.RandomPosSearchHeight = c.Int(j, jsonkey.RandomPosSearchHeight, cfg.RandomPosSearchHeight)
		}, behavior.NewPlay),
		componentname.BehaviorPlayDead: configured(behavior.DefaultPlayDead, func(c *Context, j Object, cfg *behavior.PlayDeadConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.RandomDamageRange = c.RangeInt(j, jsonkey.RandomDamageRange, cfg.RandomDamageRange)
			if j.Has(jsonkey.DamageSources) {
				cfg.DamageSources = c.DamageSources(j, jsonkey.DamageSources)
			}
			cfg.Filters = c.Filter(j, jsonkey.Filters)
		}, behavior.NewPlayDead),
		componentname.BehaviorSwimWithEntity: configured(behavior.DefaultSwimWithEntity, func(c *Context, j Object, cfg *behavior.SwimWithEntityConfig) {
			cfg.EntityTypes = c.FilterList(j, jsonkey.EntityTypes)
		}, behavior.NewSwimWithEntity),

		// Targets.
		componentname.BehaviorHurtByTarget: configured(behavior.DefaultHurtBy, func(c *Context, j Object, cfg *behavior.HurtByConfig) {
			cfg.EntityTypes = c.EntityTypes(j, jsonkey.EntityTypes)
			cfg.MustReach = c.Bool(j, jsonkey.MustReach, cfg.MustReach)
			cfg.MustSee = c.Bool(j, jsonkey.MustSee, cfg.MustSee)
			cfg.MustSeeForget = c.Ticks(j, jsonkey.MustSeeForgetDuration, cfg.MustSeeForget)
			cfg.PersistTime = c.Ticks(j, jsonkey.PersistTime, cfg.PersistTime)
		}, behavior.NewHurtBy),
		componentname.BehaviorOwnerHurtByTarget:                  simple(behavior.NewOwnerHurtBy),
		componentname.BehaviorOwnerHurtTarget:                    simple(behavior.NewOwnerHurt),
		componentname.BehaviorNearestAttackableTarget:            configured(behavior.DefaultNearestAttackable, readNearest, behavior.NewNearestAttackable),
		componentname.BehaviorNearestPrioritizedAttackableTarget: configured(behavior.DefaultNearestAttackable, readNearest, behavior.NewNearestPrioritized),
		componentname.BehaviorDefendTrustedTarget: configured(behavior.DefaultDefendTrusted, func(c *Context, j Object, cfg *behavior.DefendTrustedConfig) {
			readNearest(c, j, &cfg.NearestAttackableConfig)
			cfg.OnDefendStart = c.Trigger(j, jsonkey.OnDefendStart)
		}, behavior.NewDefendTrusted),
		componentname.BehaviorDefendVillageTarget: configured(behavior.DefaultDefendVillage, func(c *Context, j Object, cfg *behavior.DefendVillageConfig) {
			readNearest(c, j, &cfg.NearestAttackableConfig)
		}, behavior.NewDefendVillage),
		componentname.BehaviorTargetWhenPushed: configured(func() behavior.TargetWhenPushedConfig { return behavior.TargetWhenPushedConfig{} }, func(c *Context, j Object, cfg *behavior.TargetWhenPushedConfig) {
			cfg.EntityTypes = c.EntityTypes(j, jsonkey.EntityTypes)
		}, behavior.NewTargetWhenPushed),
		componentname.BehaviorHoldGround: configured(behavior.DefaultHoldGround, func(c *Context, j Object, cfg *behavior.HoldGroundConfig) {
			cfg.WithinRadiusEvent = c.Trigger(j, jsonkey.WithinRadiusEvent)
		}, behavior.NewHoldGround),
		componentname.BehaviorWitherTargetHighestDamage: configured(behavior.DefaultWitherTargetHighestDamage, func(c *Context, j Object, cfg *behavior.WitherTargetHighestDamageConfig) {
			cfg.MustSeeForget = c.Ticks(j, jsonkey.MustSeeForgetDuration, cfg.MustSeeForget)
		}, behavior.NewWitherTargetHighestDamage),
		componentname.BehaviorVexCopyOwnerTarget: simple(behavior.NewVexCopyOwnerTarget),

		// Attacks.
		componentname.BehaviorMeleeAttack:    configured(behavior.DefaultMelee, readMelee, behavior.NewMelee),
		componentname.BehaviorMeleeBoxAttack: configured(behavior.DefaultMeleeBox, readMelee, behavior.NewMeleeBox),
		componentname.BehaviorDelayedAttack: configured(behavior.DefaultDelayedAttack, func(c *Context, j Object, cfg *behavior.DelayedAttackConfig) {
			readMelee(c, j, &cfg.MeleeConfig)
			cfg.AttackDuration = c.Ticks(j, jsonkey.AttackDuration, cfg.AttackDuration)
			if j.Has(jsonkey.AttackDuration) || j.Has(jsonkey.HitDelayPct) {
				cfg.HitDelay = int32(float32(cfg.AttackDuration) * c.Float(j, jsonkey.HitDelayPct, 0.5))
			}
			cfg.Sound = c.Sound(j, jsonkey.SoundEvent, cfg.Sound)
		}, behavior.NewDelayedAttack),
		componentname.BehaviorStompAttack: configured(behavior.DefaultStompAttack, func(c *Context, j Object, cfg *behavior.StompAttackConfig) {
			readMelee(c, j, &cfg.MeleeConfig)
		}, behavior.NewStompAttack),
		componentname.BehaviorUseKineticWeapon: configured(behavior.DefaultUseKineticWeapon, func(c *Context, j Object, cfg *behavior.UseKineticWeaponConfig) {
			readMelee(c, j, &cfg.MeleeConfig)
			cfg.RepositionDistance = c.Range(j, jsonkey.RepositionDistance, cfg.RepositionDistance)
			cfg.CooldownDistance = c.Range(j, jsonkey.CooldownDistance, cfg.CooldownDistance)
		}, behavior.NewUseKineticWeapon),
		componentname.BehaviorRangedAttack: configured(behavior.DefaultRangedAttack, nil, behavior.NewRangedAttack),
		componentname.BehaviorLeapAtTarget: configured(behavior.DefaultLeap, nil, behavior.NewLeap),
		componentname.BehaviorOcelotAttack: configured(behavior.DefaultOcelotAttack, func(c *Context, j Object, cfg *behavior.OcelotAttackConfig) {
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
		}, behavior.NewOcelotAttack),
		componentname.BehaviorSwell: configured(behavior.DefaultSwell, nil, behavior.NewSwell),
		componentname.BehaviorChargeAttack: configured(behavior.DefaultChargeAttack, func(c *Context, j Object, cfg *behavior.ChargeAttackConfig) {
			cfg.SoundEvent = c.Sound(j, jsonkey.SoundEvent, cfg.SoundEvent)
		}, behavior.NewChargeAttack),
		componentname.BehaviorSlimeAttack:          configured(behavior.DefaultSlimeAttack, nil, behavior.NewSlimeAttack),
		componentname.BehaviorSlimeFloat:           configured(behavior.DefaultSlimeFloat, nil, behavior.NewSlimeFloat),
		componentname.BehaviorSlimeKeepOnJumping:   configured(behavior.DefaultSlimeKeepOnJumping, nil, behavior.NewSlimeKeepOnJumping),
		componentname.BehaviorSlimeRandomDirection: configured(behavior.DefaultSlimeRandomDirection, nil, behavior.NewSlimeRandomDirection),
		componentname.BehaviorFireAtTarget: configured(behavior.DefaultFireAtTarget, func(c *Context, j Object, cfg *behavior.FireAtTargetConfig) {
			cfg.Filters = c.Filter(j, jsonkey.Filters)
			cfg.AttackRange = c.Range(j, jsonkey.AttackRange, cfg.AttackRange)
			cfg.AttackCooldown = c.Ticks(j, jsonkey.AttackCooldown, cfg.AttackCooldown)
			cfg.PreShootDelay = c.Ticks(j, jsonkey.PreShootDelay, cfg.PreShootDelay)
			cfg.PostShootDelay = c.Ticks(j, jsonkey.PostShootDelay, cfg.PostShootDelay)
			cfg.OwnerOffset = c.Vec3(j, jsonkey.OwnerOffset, cfg.OwnerOffset)
			cfg.TargetOffset = c.Vec3(j, jsonkey.TargetOffset, cfg.TargetOffset)
		}, behavior.NewFireAtTarget),
		componentname.BehaviorJumpAroundTarget: configured(behavior.DefaultJumpAroundTarget, func(c *Context, j Object, cfg *behavior.JumpAroundTargetConfig) {
			cfg.Filters = c.Filter(j, jsonkey.Filters)
			cfg.JumpCooldown = c.Ticks(j, jsonkey.JumpCooldownDuration, cfg.JumpCooldown)
			cfg.JumpCooldownHurt = c.Ticks(j, jsonkey.JumpCooldownWhenHurtDuration, cfg.JumpCooldownHurt)
			cfg.LastHurtDuration = c.Ticks(j, jsonkey.LastHurtDuration, cfg.LastHurtDuration)
			if j.Has(jsonkey.PrepareJumpDuration) {
				cfg.PrepareJump = uint64(c.Ticks(j, jsonkey.PrepareJumpDuration, 0))
			}
			cfg.ValidDistance = c.Range(j, jsonkey.ValidDistanceToTarget, cfg.ValidDistance)
			if j.Has(jsonkey.ValidDistanceToTarget) {
				cfg.ValidDistance.Min *= cfg.ValidDistance.Min
				cfg.ValidDistance.Max *= cfg.ValidDistance.Max
			}
			cfg.LandingDistance = c.Range(j, jsonkey.LandingDistanceFromTarget, cfg.LandingDistance)
		}, behavior.NewJumpAroundTarget),
		componentname.BehaviorAquaticChargeAttack: configured(behavior.DefaultAquaticChargeAttack, func(c *Context, j Object, cfg *behavior.AquaticChargeAttackConfig) {
			cfg.Cooldown = c.Range(j, jsonkey.ChargeCooldownTime, cfg.Cooldown)
			cfg.HasSpeedMultiplier = j.Has(jsonkey.ChargeSpeedMultiplier)
		}, behavior.NewAquaticChargeAttack),
		componentname.BehaviorRamAttack: configured(behavior.DefaultRamAttack, func(c *Context, j Object, cfg *behavior.RamAttackConfig) {
			cfg.PreRamSound = c.Sound(j, jsonkey.PreRamSound, cfg.PreRamSound)
			cfg.RamImpactSound = c.Sound(j, jsonkey.RamImpactSound, cfg.RamImpactSound)
			cfg.Cooldown = c.Range(j, jsonkey.CooldownRange, cfg.Cooldown)
			cfg.OnStart = c.Trigger(j, jsonkey.OnStart)
		}, behavior.NewRamAttack),
		componentname.BehaviorStalkAndPounceOnTarget: configured(behavior.DefaultStalkAndPounce, func(c *Context, j Object, cfg *behavior.StalkAndPounceConfig) {
			sq := func(k string, def float32) float32 {
				if !j.Has(k) {
					return def
				}
				v := c.Float(j, k, 0)
				return v * v
			}
			cfg.MaxStalkDist = sq(jsonkey.MaxStalkDist, cfg.MaxStalkDist)
			cfg.PounceMaxDist = sq(jsonkey.PounceMaxDist, cfg.PounceMaxDist)
			cfg.StrikeDist = sq(jsonkey.StrikeDist, cfg.StrikeDist)
			cfg.InterestTime = c.Ticks(j, jsonkey.InterestTime, cfg.InterestTime)
			cfg.StuckTime = c.Ticks(j, jsonkey.StuckTime, cfg.StuckTime)
			cfg.StuckBlocks = c.BlockFilter(j, jsonkey.StuckBlocks)
		}, behavior.NewStalkAndPounce),
		componentname.BehaviorKnockbackRoar: configured(behavior.DefaultKnockbackRoar, func(c *Context, j Object, cfg *behavior.KnockbackRoarConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.AttackTime = c.Ticks(j, jsonkey.AttackTime, cfg.AttackTime)
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
			if f := c.RoarFilter(j, jsonkey.KnockbackFilters); f != nil {
				cfg.KnockbackFilters = f
			}
			if f := c.RoarFilter(j, jsonkey.DamageFilters); f != nil {
				cfg.DamageFilters = f
			}
			cfg.OnRoarEnd = c.Trigger(j, jsonkey.OnRoarEnd)
		}, behavior.NewKnockbackRoar),
		componentname.BehaviorSwoopAttack: configured(behavior.DefaultSwoopAttack, func(c *Context, j Object, cfg *behavior.SwoopAttackConfig) {
			cfg.DelayRange = c.Range(j, jsonkey.DelayRange, cfg.DelayRange)
		}, behavior.NewSwoopAttack),
		componentname.BehaviorCircleAroundAnchor: configured(behavior.DefaultCircleAroundAnchor, func(c *Context, j Object, cfg *behavior.CircleAroundAnchorConfig) {
			if j.Has(jsonkey.GoalRadius) {
				r := c.Float(j, jsonkey.GoalRadius, 0)
				cfg.GoalRadius = r * r
			}
			cfg.RadiusRange = c.Range(j, jsonkey.RadiusRange, cfg.RadiusRange)
			cfg.HeightOffset = c.Range(j, jsonkey.HeightOffsetRange, cfg.HeightOffset)
			cfg.HeightAbove = c.Range(j, jsonkey.HeightAboveTargetRange, cfg.HeightAbove)
		}, behavior.NewCircleAroundAnchor),
		componentname.BehaviorGuardianAttack:            configured(behavior.DefaultGuardianAttack, nil, behavior.NewGuardianAttack),
		componentname.BehaviorWitherRandomAttackPosGoal: configured(behavior.DefaultWitherRandomAttackPos, nil, behavior.NewWitherRandomAttackPos),
		componentname.RiverFollowing:                    configured(behavior.DefaultRiverFollowing, nil, behavior.NewRiverFollowing),
		componentname.BehaviorFollowFlock:               configured(behavior.DefaultFollowFlock, nil, behavior.NewFollowFlock),
		componentname.BehaviorVexRandomMove:             configured(behavior.DefaultVexRandomMove, nil, behavior.NewVexRandomMove),
		componentname.BehaviorSendEvent: configured(behavior.DefaultSendEvent, func(c *Context, j Object, cfg *behavior.SendEventConfig) {
			cfg.EventChoices = eventChoices(c, j)
		}, behavior.NewSendEvent),
		componentname.BehaviorSummonEntity: configured(behavior.DefaultSummonEntity, func(c *Context, j Object, cfg *behavior.SummonEntityConfig) {
			cfg.SummonChoices = summonChoices(c, j)
		}, behavior.NewSummonEntity),

		// Warden.
		componentname.BehaviorEmerge: configured(behavior.DefaultEmerge, func(c *Context, j Object, cfg *behavior.EmergeConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
			cfg.OnDone = c.Trigger(j, jsonkey.OnDone)
		}, behavior.NewEmerge),
		componentname.BehaviorDig: configured(behavior.DefaultDig, func(c *Context, j Object, cfg *behavior.DigConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.IdleTime = c.Ticks(j, jsonkey.IdleTime, cfg.IdleTime)
			cfg.OnStart = c.Trigger(j, jsonkey.OnStart)
		}, behavior.NewDig),
		componentname.BehaviorRoar: configured(behavior.DefaultRoar, func(c *Context, j Object, cfg *behavior.RoarConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
		}, behavior.NewRoar),
		componentname.BehaviorSniff: configured(behavior.DefaultSniff, func(c *Context, j Object, cfg *behavior.SniffConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.Cooldown = c.Range(j, jsonkey.CooldownRange, cfg.Cooldown)
		}, behavior.NewSniff),
		componentname.BehaviorInvestigateSuspiciousLocation: configured(behavior.DefaultInvestigate, nil, behavior.NewInvestigate),
		componentname.BehaviorSonicBoom: configured(behavior.DefaultSonicBoom, func(c *Context, j Object, cfg *behavior.SonicBoomConfig) {
			cfg.Duration = c.Ticks(j, jsonkey.Duration, cfg.Duration)
			cfg.AttackCooldown = c.Ticks(j, jsonkey.AttackCooldown, cfg.AttackCooldown)
			cfg.DurationUntilAttackSound = c.Ticks(j, jsonkey.DurationUntilAttackSound, cfg.DurationUntilAttackSound)
			cfg.AttackSound = c.Sound(j, jsonkey.AttackSound, cfg.AttackSound)
			cfg.ChargeSound = c.Sound(j, jsonkey.ChargeSound, cfg.ChargeSound)
		}, behavior.NewSonicBoom),

		// Items.
		componentname.BehaviorAdmireItem: configured(behavior.DefaultAdmireItem, func(c *Context, j Object, cfg *behavior.AdmireItemConfig) {
			cfg.Sound = c.Sound(j, jsonkey.AdmireItemSound, cfg.Sound)
			soundInterval(c, j, &cfg.SoundInterval)
			cfg.OnStart = c.Trigger(j, jsonkey.OnAdmireItemStart)
			cfg.OnStop = c.Trigger(j, jsonkey.OnAdmireItemStop)
		}, behavior.NewAdmireItem),
		componentname.BehaviorBarter:    simple(behavior.NewBarter),
		componentname.BehaviorEquipItem: simple(behavior.NewEquipItem),
		componentname.BehaviorPickupItems: configured(behavior.DefaultPickupItems, func(c *Context, j Object, cfg *behavior.PickupItemsConfig) {
			cfg.ExcludedItems = c.Descriptors(j, jsonkey.ExcludedItems)
			cfg.OnStart = c.Trigger(j, jsonkey.OnPickupItemStart)
			cfg.OnEnd = c.Trigger(j, jsonkey.OnPickupItemEnd)
		}, behavior.NewPickupItems),
		componentname.BehaviorShareItems: configured(behavior.DefaultShareItems, func(c *Context, j Object, cfg *behavior.ShareItemsConfig) {
			cfg.EntityTypes = c.FilterList(j, jsonkey.EntityTypes)
		}, behavior.NewShareItems),
		componentname.BehaviorChargeHeldItem: configured(func() behavior.ChargeHeldItemConfig { return behavior.ChargeHeldItemConfig{} }, func(c *Context, j Object, cfg *behavior.ChargeHeldItemConfig) {
			cfg.Items = c.ItemDescriptors(j, jsonkey.Items)
		}, behavior.NewChargeHeldItem),
		componentname.BehaviorSnacking: configured(behavior.DefaultSnacking, func(c *Context, j Object, cfg *behavior.SnackingConfig) {
			cfg.Items = c.ItemDescriptors(j, jsonkey.Items)
		}, behavior.NewSnacking),
		componentname.BehaviorEatCarriedItem: configured(func() behavior.EatCarriedItemConfig { return behavior.EatCarriedItemConfig{} }, func(c *Context, j Object, cfg *behavior.EatCarriedItemConfig) {
			cfg.DelayBeforeEating = uint64(c.Float(j, jsonkey.DelayBeforeEating, 0))
		}, behavior.NewEatCarriedItem),
		componentname.BehaviorDrinkMilk: configured(func() behavior.DrinkMilkConfig { return behavior.DrinkMilkConfig{} }, func(c *Context, j Object, cfg *behavior.DrinkMilkConfig) {
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownSeconds, cfg.Cooldown)
			cfg.Filters = c.Filter(j, jsonkey.Filters)
		}, behavior.NewDrinkMilk),
		componentname.BehaviorDrinkPotion: configured(func() behavior.DrinkPotionConfig { return behavior.DrinkPotionConfig{} }, func(c *Context, j Object, cfg *behavior.DrinkPotionConfig) {
			cfg.Potions = nil
			for _, p := range objects(j[jsonkey.Potions]) {
				cfg.Potions = append(cfg.Potions, behavior.Potion{
					ID:      int16(c.Int(p, jsonkey.ID, -1)),
					Chance:  c.Float(p, jsonkey.Chance, 1),
					Filters: c.Filter(p, jsonkey.Filters),
				})
			}
		}, behavior.NewDrinkPotion),
		componentname.BehaviorDropItemFor: configured(behavior.DefaultDropItemFor, func(c *Context, j Object, cfg *behavior.DropItemForConfig) {
			cfg.TargetRange = c.Vec3(j, jsonkey.TargetRange, cfg.TargetRange)
			cfg.TeleportOffset = c.Vec3(j, jsonkey.TeleportOffset, cfg.TeleportOffset)
			cfg.TimeOfDayRange = c.Range(j, jsonkey.TimeOfDayRange, cfg.TimeOfDayRange)
			cfg.OnDropAttempt = c.Trigger(j, jsonkey.OnDropAttempt)
			cfg.EntityTypes = c.FilterList(j, jsonkey.EntityTypes)
		}, behavior.NewDropItemFor),
		componentname.BehaviorGoAndGiveItemsToOwner: configured(behavior.DefaultGiveToOwner, func(c *Context, j Object, cfg *behavior.GiveToOwnerConfig) {
			readGiveItems(c, j, &cfg.GiveItemsConfig)
			cfg.ReachDistance = c.Float(j, jsonkey.ReachMobDistance, cfg.ReachDistance)
		}, behavior.NewGiveToOwner),
		componentname.BehaviorGoAndGiveItemsToNoteblock: configured(behavior.DefaultGiveToNoteblock, func(c *Context, j Object, cfg *behavior.GiveToNoteblockConfig) {
			readGiveItems(c, j, &cfg.GiveItemsConfig)
			cfg.ReachDistance = c.Float(j, jsonkey.ReachBlockDistance, cfg.ReachDistance)
			cfg.ListenTime = c.Int(j, jsonkey.ListenTime, cfg.ListenTime)
		}, behavior.NewGiveToNoteblock),
		componentname.BehaviorStayNearNoteblock: configured(behavior.DefaultStayNearNoteblock, func(c *Context, j Object, cfg *behavior.StayNearNoteblockConfig) {
			cfg.Speed = c.Float(j, jsonkey.Speed, cfg.Speed)
			cfg.StartDistance = c.Float(j, jsonkey.StartDistance, cfg.StartDistance)
			cfg.StopDistance = c.Float(j, jsonkey.StopDistance, cfg.StopDistance)
			cfg.ListenTime = c.Int(j, jsonkey.ListenTime, cfg.ListenTime)
		}, behavior.NewStayNearNoteblock),
		componentname.BehaviorTransportItems: configured(behavior.DefaultTransportItems, func(c *Context, j Object, cfg *behavior.TransportItemsConfig) {
			if j.Has(jsonkey.SourceContainerTypes) {
				cfg.SourceContainerTypes = c.Descriptors(j, jsonkey.SourceContainerTypes)
			}
			if j.Has(jsonkey.DestinationContainerTypes) {
				cfg.DestinationContainerTypes = c.Descriptors(j, jsonkey.DestinationContainerTypes)
			}
			if j.Has(jsonkey.AllowedItems) {
				cfg.AllowedItems = c.Descriptors(j, jsonkey.AllowedItems)
			}
			if j.Has(jsonkey.DisallowedItems) {
				cfg.DisallowedItems = c.Descriptors(j, jsonkey.DisallowedItems)
			}
		}, behavior.NewTransportItems),

		// Blocks.
		componentname.BehaviorEatBlock: configured(behavior.DefaultEatBlock, func(c *Context, j Object, cfg *behavior.EatBlockConfig) {
			if j.Has(jsonkey.SuccessChance) {
				if f, ok := number(j[jsonkey.SuccessChance]); ok {
					cfg.SuccessChance, cfg.SuccessChanceValue = nil, float32(f)
				} else if eval, ok := c.Resolver.Molang(c.String(j, jsonkey.SuccessChance, "")); ok {
					cfg.SuccessChance = eval
				} else {
					c.Warn(errUnknown(jsonkey.SuccessChance))
				}
			}
			for i, p := range cfg.Pairs {
				cfg.Pairs[i] = behavior.EatAndReplace{Eat: blockNamed(p.Eat), Replace: blockNamed(p.Replace)}
			}
			cfg.OnEat = c.Triggers(j, jsonkey.OnEat)
		}, behavior.NewEatBlock),
		componentname.BehaviorEatMob: configured(behavior.DefaultEatMob, func(c *Context, j Object, cfg *behavior.EatMobConfig) {
			if j.Has(jsonkey.EatMobSound) {
				cfg.EatMobSound = int32(c.Sound(j, jsonkey.EatMobSound, 0))
			}
		}, behavior.NewEatMob),
		componentname.BehaviorLayEgg: configured(behavior.DefaultLayEgg, func(c *Context, j Object, cfg *behavior.LayEggConfig) {
			if j.Has(jsonkey.TargetBlocks) {
				cfg.TargetBlocks = c.BlockDescriptors(j, jsonkey.TargetBlocks)
			}
			cfg.MaterialsAbove = materials(c, j, jsonkey.TargetMaterialsAboveBlock, cfg.MaterialsAbove)
			if j.Has(jsonkey.LayEggSound) {
				cfg.LaySound = int32(c.Sound(j, jsonkey.LayEggSound, 0))
			}
			cfg.OnLay = c.Triggers(j, jsonkey.OnLay)
		}, behavior.NewLayEgg),
		componentname.BehaviorTakeBlock: configured(behavior.DefaultTakeBlock, func(c *Context, j Object, cfg *behavior.TakeBlockConfig) {
			cfg.Blocks = c.BlockDescriptors(j, jsonkey.Blocks)
			cfg.CanTake = c.Filter(j, jsonkey.CanTake)
			cfg.OnTake = c.Triggers(j, jsonkey.OnTake)
		}, behavior.NewTakeBlock),
		componentname.BehaviorPlaceBlock: configured(behavior.DefaultPlaceBlock, func(c *Context, j Object, cfg *behavior.PlaceBlockConfig) {
			cfg.PlaceableCarriedBlocks = c.BlockDescriptors(j, jsonkey.PlaceableCarriedBlocks)
			cfg.CanPlace = c.Filter(j, jsonkey.CanPlace)
			cfg.OnPlace = c.Triggers(j, jsonkey.OnPlace)
			cfg.RandomlyPlaceableBlocks = c.weightedBlocks(j[jsonkey.RandomlyPlaceableBlocks])
		}, behavior.NewPlaceBlock),
		componentname.BehaviorJumpToBlock: configured(behavior.DefaultJumpToBlock, func(c *Context, j Object, cfg *behavior.JumpToBlockConfig) {
			cfg.Cooldown = c.Range(j, jsonkey.CooldownRange, cfg.Cooldown)
			cfg.PreferredBlocks = c.Descriptors(j, jsonkey.PreferredBlocks)
			cfg.ForbiddenBlocks = c.Descriptors(j, jsonkey.ForbiddenBlocks)
		}, behavior.NewJumpToBlock),
		componentname.BehaviorRandomSearchAndDig: configured(behavior.DefaultRandomSearchAndDig, func(c *Context, j Object, cfg *behavior.RandomSearchAndDigConfig) {
			if j.Has(jsonkey.TargetBlocks) {
				cfg.TargetBlocks = c.BlockDescriptors(j, jsonkey.TargetBlocks)
			}
			cfg.OnSearchingStart = c.Triggers(j, jsonkey.OnSearchingStart)
			cfg.OnFailDuringSearching = c.Triggers(j, jsonkey.OnFailDuringSearching)
			cfg.OnDiggingStart = c.Triggers(j, jsonkey.OnDiggingStart)
			cfg.OnItemFound = c.Triggers(j, jsonkey.OnItemFound)
			cfg.OnFailDuringDigging = c.Triggers(j, jsonkey.OnFailDuringDigging)
			cfg.OnSuccess = c.Triggers(j, jsonkey.OnSuccess)
		}, behavior.NewRandomSearchAndDig),
		componentname.BehaviorSilverfishMergeWithStone: simple(behavior.NewSilverfishMerge),
		componentname.BehaviorSilverfishWakeUpFriends:  simple(behavior.NewSilverfishWake),
		componentname.BehaviorOcelotSitOnBlock:         configured(behavior.DefaultMoveTo, nil, behavior.NewOcelotSitOnBlock),
		componentname.BehaviorRoll:                     configured(behavior.DefaultRoll, nil, behavior.NewRoll),
		componentname.BehaviorSneeze: configured(behavior.DefaultSneeze, func(c *Context, j Object, cfg *behavior.SneezeConfig) {
			cfg.Cooldown = c.Ticks(j, jsonkey.CooldownTime, cfg.Cooldown)
			cfg.Sound = c.Sound(j, jsonkey.Sound, cfg.Sound)
			cfg.PrepareSound = c.Sound(j, jsonkey.PrepareSound, cfg.PrepareSound)
			cfg.EntityTypes = c.FilterList(j, jsonkey.EntityTypes)
		}, behavior.NewSneeze),
		componentname.BehaviorFindUnderwaterTreasure: configured(behavior.DefaultFindUnderwaterTreasure, nil, behavior.NewFindUnderwaterTreasure),

		// Doors.
		componentname.BehaviorDoorInteract:     simple(behavior.NewDoorInteract),
		componentname.BehaviorBreakDoor:        simple(behavior.NewBreakDoor),
		componentname.BehaviorOpenDoor:         configured(behavior.DefaultOpenDoor, nil, behavior.NewOpenDoor),
		componentname.BehaviorRestrictOpenDoor: simple(behavior.NewRestrictOpenDoor),

		// Squids and the ender dragon.
		componentname.BehaviorSquidIdle:               simple(behavior.NewSquidIdle),
		componentname.BehaviorSquidDive:               simple(behavior.NewSquidDive),
		componentname.BehaviorSquidFlee:               simple(behavior.NewSquidFlee),
		componentname.BehaviorSquidOutOfWater:         simple(behavior.NewSquidOutOfWater),
		componentname.BehaviorSquidMoveAwayFromGround: simple(behavior.NewSquidMoveAwayFromGround),
		componentname.BehaviorDragonHoldingPattern:    configured(behavior.DefaultDragonHoldingPattern, nil, behavior.NewDragonHoldingPattern),
		componentname.BehaviorDragonTakeoff:           configured(behavior.DefaultDragonTakeoff, nil, behavior.NewDragonTakeoff),
		componentname.BehaviorDragonLanding:           configured(behavior.DefaultDragonLanding, nil, behavior.NewDragonLanding),
		componentname.BehaviorDragonScanning:          configured(behavior.DefaultDragonScanning, nil, behavior.NewDragonScanning),
		componentname.BehaviorDragonFlaming:           configured(behavior.DefaultDragonFlaming, nil, behavior.NewDragonFlaming),
		componentname.BehaviorDragonChargePlayer:      configured(behavior.DefaultDragonChargePlayer, nil, behavior.NewDragonChargePlayer),
		componentname.BehaviorDragonStrafePlayer:      configured(behavior.DefaultDragonStrafePlayer, nil, behavior.NewDragonStrafePlayer),
		componentname.BehaviorDragondeath:             configured(behavior.DefaultDragonDeath, nil, behavior.NewDragonDeath),

		// Villages and raids.
		componentname.BehaviorMoveToPoi: configured(behavior.DefaultMoveToPOI, nil, behavior.NewMoveToPOI),
		componentname.BehaviorSleep:     configured(behavior.DefaultSleep, nil, behavior.NewSleep),
		componentname.BehaviorHide:      configured(behavior.DefaultHide, nil, behavior.NewHide),
		componentname.BehaviorMingle:    configured(behavior.DefaultMingle, nil, behavior.NewMingle),
		componentname.BehaviorGoHome: configured(behavior.DefaultGoHome, func(c *Context, j Object, cfg *behavior.GoHomeConfig) {
			cfg.OnHome = c.TriggerList(j, jsonkey.OnHome)
			cfg.OnFailed = c.TriggerList(j, jsonkey.OnFailed)
		}, behavior.NewGoHome),
		componentname.BehaviorMoveToVillage:        configured(behavior.DefaultMoveToVillage, nil, behavior.NewMoveToVillage),
		componentname.BehaviorStrollTowardsVillage: configured(behavior.DefaultStrollTowardsVillage, nil, behavior.NewStrollTowardsVillage),
		componentname.BehaviorMoveThroughVillage:   configured(behavior.DefaultMoveThroughVillage, nil, behavior.NewMoveThroughVillage),
		componentname.BehaviorExploreOutskirts:     configured(behavior.DefaultExploreOutskirts, nil, behavior.NewExploreOutskirts),
		componentname.BehaviorMoveIndoors:          configured(behavior.DefaultMoveIndoors, nil, behavior.NewMoveIndoors),
		componentname.BehaviorMoveOutdoors:         configured(behavior.DefaultMoveOutdoors, nil, behavior.NewMoveOutdoors),
		componentname.BehaviorHarvestFarmBlock:     configured(behavior.DefaultHarvestFarmBlock, nil, behavior.NewHarvestFarmBlock),
		componentname.BehaviorFertilizeFarmBlock:   configured(behavior.DefaultFertilizeFarmBlock, nil, behavior.NewFertilizeFarmBlock),
		componentname.BehaviorRaidGarden: configured(behavior.DefaultRaidGarden, func(c *Context, j Object, cfg *behavior.RaidGardenConfig) {
			if j.Has(jsonkey.Blocks) {
				cfg.Blocks = c.BlockDescriptors(j, jsonkey.Blocks)
			}
		}, behavior.NewRaidGarden),
		componentname.BehaviorInspectBookshelf: configured(behavior.DefaultInspectBookshelf, nil, behavior.NewInspectBookshelf),
		componentname.BehaviorWork: configured(behavior.DefaultWork, func(c *Context, j Object, cfg *behavior.WorkConfig) {
			cfg.OnArrival = c.Triggers(j, jsonkey.OnArrival)
		}, behavior.NewWork),
		componentname.BehaviorWorkComposter: configured(behavior.DefaultWorkComposter, func(c *Context, j Object, cfg *behavior.WorkComposterConfig) {
			cfg.OnArrival = c.Triggers(j, jsonkey.OnArrival)
		}, behavior.NewWorkComposter),
		componentname.BehaviorTradeInterest: configured(behavior.DefaultTradeInterest, nil, behavior.NewTradeInterest),
		componentname.BehaviorTradeWithPlayer: configured(behavior.DefaultTradeWithPlayer, func(c *Context, j Object, cfg *behavior.TradeWithPlayerConfig) {
			if f := c.Filter(j, jsonkey.Filters); f != nil {
				cfg.Filters = f
			}
		}, behavior.NewTradeWithPlayer),
		componentname.BehaviorCelebrate: configured(behavior.DefaultCelebrate, func(c *Context, j Object, cfg *behavior.CelebrateConfig) {
			cfg.CelebrationSound = c.Sound(j, jsonkey.CelebrationSound, cfg.CelebrationSound)
			cfg.OnCelebrationEndEvent = c.Triggers(j, jsonkey.OnCelebrationEndEvent)
		}, behavior.NewCelebrate),
		componentname.BehaviorCelebrateSurvive: configured(behavior.DefaultCelebrateSurvive, func(c *Context, j Object, cfg *behavior.CelebrateSurviveConfig) {
			cfg.OnCelebrationEndEvent = c.Triggers(j, jsonkey.OnCelebrationEndEvent)
		}, behavior.NewCelebrateSurvive),
		componentname.BehaviorOfferFlower: configured(behavior.DefaultOfferFlower, nil, behavior.NewOfferFlower),
		componentname.BehaviorTakeFlower: configured(behavior.DefaultTakeFlower, func(c *Context, j Object, cfg *behavior.TakeFlowerConfig) {
			if f := c.Filter(j, jsonkey.Filters); f != nil {
				cfg.Filters = f
			}
			cfg.OnTakeFlower = c.Triggers(j, jsonkey.OnTakeFlower)
		}, behavior.NewTakeFlower),
		componentname.BehaviorSkeletonHorseTrap: configured(behavior.DefaultSkeletonHorseTrap, nil, behavior.NewSkeletonHorseTrap),
	}
}

// weightedBlocks reads randomly_placeable_blocks: each entry has a block (a name, or a
// name with states), an optional filter and an optional weight.
func (c *Context) weightedBlocks(raw json.RawMessage) []behavior.WeightedBlock {
	var out []behavior.WeightedBlock
	for _, entry := range rawList(raw) {
		o, err := ParseObject(entry)
		if err != nil {
			c.Warn(fmt.Errorf("randomly_placeable_blocks: %w", err))
			continue
		}
		wb := behavior.WeightedBlock{Filter: c.BlockFilter(o, jsonkey.Filter), Weight: c.Int(o, jsonkey.Weight, behavior.DefaultWeightedBlockWeight)}
		var name string
		if json.Unmarshal(o[jsonkey.Block], &name) != nil {
			var b struct {
				Name   string
				States json.RawMessage
			}
			if err := json.Unmarshal(o[jsonkey.Block], &b); err != nil {
				c.Warn(fmt.Errorf("randomly_placeable_blocks: block: %w", err))
				continue
			}
			name, wb.Block.States = b.Name, string(b.States)
		}
		if name == "" {
			continue
		}
		wb.Block.Name = identifier.Full(name)
		out = append(out, wb)
	}
	return out
}
