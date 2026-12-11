// Package jsonkey names the JSON fields of behaviour-pack entity files that
// more than one component, event or filter reads: "filters", "duration",
// "entity_types", "speed_multiplier" and the like.
//
// Fields a struct decodes through its json tags are named there; these are
// the ones read by name. The package imports nothing, so the engine, its
// plugin API and the script API can use the same names.
package jsonkey
