package jsonkey

// Field names of behaviour-pack entity files: components, events and filters.
const (
	// Add is the "add" field: the component groups an event or interaction adds
	// ({component_groups: [...]}). Read by packages component and definition.
	Add = "add"
	// Block is the "block" field: a name or descriptor, or a list of them. Read
	// by packages component, definition and trace.
	Block = "block"
	// Blocks is the "blocks" field: a block descriptor or a list of them. Read
	// by package component.
	Blocks = "blocks"
	// BreedsWith is the "breeds_with" field: the mates a breedable mob takes and
	// the baby each gives: one {mate_type, baby_type, breed_event} or a list of
	// them. Read by package component.
	BreedsWith = "breeds_with"
	// Cause is the "cause" field: a string. Read by package component.
	Cause = "cause"
	// Chance is the "chance" field: a number. Read by package component.
	Chance = "chance"
	// ComponentGroups is the "component_groups" field: a name or descriptor, or
	// a list of them. Read by packages component and definition.
	ComponentGroups = "component_groups"
	// Cooldown is the "cooldown" field: seconds, read as ticks. Read by package
	// component.
	Cooldown = "cooldown"
	// CooldownRange is the "cooldown_range" field: seconds, or a [min, max]
	// range of seconds, read as ticks. Read by package component.
	CooldownRange = "cooldown_range"
	// CooldownTime is the "cooldown_time" field: seconds, read as ticks. Read by
	// package component.
	CooldownTime = "cooldown_time"
	// DamageSources is the "damage_sources" field: damage cause names. Read by
	// package component.
	DamageSources = "damage_sources"
	// DealsDamage is the "deals_damage" field: a string. Read by package
	// component.
	DealsDamage = "deals_damage"
	// Delay is the "delay" field: how long a delayed action waits: seconds, or
	// an object with a range. Read by package component.
	Delay = "delay"
	// Duration is the "duration" field: seconds, read as ticks. Read by package
	// component.
	Duration = "duration"
	// EntityType is the "entity_type" field: a string. Read by package
	// component.
	EntityType = "entity_type"
	// EntityTypes is the "entity_types" field: a list of entity type entries,
	// each with filters and distances. Read by package component.
	EntityTypes = "entity_types"
	// Event is the "event" field: a string. Read by packages component,
	// definition and trace.
	Event = "event"
	// EventFilters is the "event_filters" field: a filter object an entity
	// sensor tests. Read by package component.
	EventFilters = "event_filters"
	// FeedItems is the "feed_items" field: the items that feed a mob: names or
	// {item, growth} objects. Read by package component.
	FeedItems = "feed_items"
	// Filter is the "filter" field: a block filter. Read by package component.
	Filter = "filter"
	// Filters is the "filters" field: a filter object: one test, or all_of,
	// any_of and none_of lists. Read by packages component and definition.
	Filters = "filters"
	// Height is the "height" field: a number. Read by package component.
	Height = "height"
	// InteractText is the "interact_text" field: a string. Read by package
	// component.
	InteractText = "interact_text"
	// Interval is the "interval" field: a number or a [min, max] range. Read by
	// package component.
	Interval = "interval"
	// Item is the "item" field: a name or descriptor, or a list of them. Read by
	// packages component and definition.
	Item = "item"
	// Items is the "items" field: a name or descriptor, or a list of them. Read
	// by package component.
	Items = "items"
	// LookTime is the "look_time" field: seconds, or a [min, max] range of
	// seconds, read as ticks. Read by package component.
	LookTime = "look_time"
	// Max is the "max" field: a number. Read by packages behavior and component.
	Max = "max"
	// MaxDistance is the "max_distance" field: a number. Read by package
	// component.
	MaxDistance = "max_distance"
	// MustSee is the "must_see" field: a bool. Read by package component.
	MustSee = "must_see"
	// MustSeeForgetDuration is the "must_see_forget_duration" field: seconds,
	// read as ticks. Read by package component.
	MustSeeForgetDuration = "must_see_forget_duration"
	// Name is the "name" field: a string. Read by package component.
	Name = "name"
	// OnStart is the "on_start" field: an event trigger ({event, target,
	// filters}). Read by package component.
	OnStart = "on_start"
	// Presets is the "presets" field: a list of preset objects, one per setting
	// group of the component. Read by package component.
	Presets = "presets"
	// Radius is the "radius" field: a number. Read by package component.
	Radius = "radius"
	// Range is the "range" field: a number or a [min, max] range. Read by
	// package component.
	Range = "range"
	// RangeMax is the "range_max" field: a number. Read by packages behavior and
	// component.
	RangeMax = "range_max"
	// Sequence is the "sequence" field: a list of event steps, each with its own
	// filters and actions. Read by packages component and definition.
	Sequence = "sequence"
	// SoftDistance is the "soft_distance" field: a number. Read by package
	// component.
	SoftDistance = "soft_distance"
	// Sound is the "sound" field: a sound event name. Read by packages component
	// and trace.
	Sound = "sound"
	// SoundEvent is the "sound_event" field: a sound event name. Read by package
	// component.
	SoundEvent = "sound_event"
	// SoundInterval is the "sound_interval" field: a number or a [min, max]
	// range. Read by package component.
	SoundInterval = "sound_interval"
	// SpawnEvent is the "spawn_event" field: a string. Read by package
	// component.
	SpawnEvent = "spawn_event"
	// SpeedMultiplier is the "speed_multiplier" field: a number. Read by package
	// component.
	SpeedMultiplier = "speed_multiplier"
	// SuccessChance is the "success_chance" field: a string. Read by package
	// component.
	SuccessChance = "success_chance"
	// Target is the "target" field: a string. Read by packages component,
	// definition and trace.
	Target = "target"
	// TargetBlocks is the "target_blocks" field: a block descriptor or a list of
	// them. Read by package component.
	TargetBlocks = "target_blocks"
	// TargetSelectionMethod is the "target_selection_method" field: a string.
	// Read by package component.
	TargetSelectionMethod = "target_selection_method"
	// Triggers is the "triggers" field: an event trigger ({event, target,
	// filters}) or a list of them. Read by package component.
	Triggers = "triggers"
	// Weight is the "weight" field: a number. Read by packages component and
	// definition.
	Weight = "weight"
)
