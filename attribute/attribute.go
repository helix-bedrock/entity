// Package attribute is an actor attribute the way BDS keeps one: a base value, a range, the
// modifiers that change them, and the current value worked out from those. Mobs and players
// share it; the engine owns each instance and saves it (BDS's "Attributes" list).
//
// The model matches BDS (helix-memory research note attributes-modifiers-1.26.70): an
// instance holds a default minimum and maximum, a base, the live minimum and maximum and the
// current value. Each modifier targets the minimum, the maximum or the value (its Operand)
// with one of four operations. Working them out starts from the default minimum, the default
// maximum and the base; adds every addition, then every multiply base (each a share of the
// sum after the additions), then multiplies by one plus each multiply total in turn; the
// value is then held under the smallest of the maximum and every cap, else raised to the
// minimum. The work is done only when a modifier, the base or the range changes, never per
// read.
package attribute

import (
	"crypto/md5" //nolint:gosec // BDS's name UUID is MD5 based; not used for security
	"encoding/binary"
	"encoding/hex"
	"math"
)

// Operand is what a modifier changes: the attribute's minimum, maximum or value. The
// numbers are BDS's, as saved under "Operand".
type Operand uint8

// The operands BDS knows.
const (
	// OperandMin changes the attribute's minimum.
	OperandMin Operand = 0
	// OperandMax changes the attribute's maximum (Health Boost on health).
	OperandMax Operand = 1
	// OperandValue changes the attribute's current value (Speed on movement). A save with
	// no "Operand" means this one.
	OperandValue Operand = 2
)

// Operation is how a modifier's amount is applied. The numbers are BDS's, as saved under
// "Operation".
type Operation uint8

// The operations BDS knows, applied in this order.
const (
	// OperationAdd adds the amount.
	OperationAdd Operation = 0
	// OperationMultiplyBase adds the amount times the sum after every addition.
	OperationMultiplyBase Operation = 1
	// OperationMultiplyTotal multiplies what there is so far by one plus the amount.
	OperationMultiplyTotal Operation = 2
	// OperationCap holds the value at or under the amount.
	OperationCap Operation = 3
)

// UUID identifies a modifier: an instance holds at most one modifier per UUID. BDS saves it
// as two longs, UUIDMost and UUIDLeast.
type UUID [16]byte

// ParseUUID reads a UUID written as 32 hex digits with or without the four dashes
// ("D208FC00-42AA-4AAD-9276-D5446530DE43"); false when s is not one.
func ParseUUID(s string) (UUID, bool) {
	var raw [32]byte
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			continue
		}
		if n == len(raw) {
			return UUID{}, false
		}
		raw[n] = s[i]
		n++
	}
	var u UUID
	if n != len(raw) {
		return UUID{}, false
	}
	if _, err := hex.Decode(u[:], raw[:]); err != nil {
		return UUID{}, false
	}
	return u, true
}

// MustUUID is ParseUUID for UUIDs written in code: a malformed one is the zero UUID, never a
// panic. A test checks every UUID the engine writes.
func MustUUID(s string) UUID {
	u, _ := ParseUUID(s)
	return u
}

// String is the UUID in its usual upper-case dashed form, as BDS's names show it.
func (u UUID) String() string {
	const digits = "0123456789ABCDEF"
	var b [36]byte
	j := 0
	for i, c := range u {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			b[j] = '-'
			j++
		}
		b[j], b[j+1] = digits[c>>4], digits[c&0xF]
		j += 2
	}
	return string(b[:])
}

// Halves are the UUID as BDS saves it: the first eight bytes big-endian as UUIDMost, the
// last eight as UUIDLeast.
func (u UUID) Halves() (most, least int64) {
	var m, l uint64
	for i := range 8 {
		m = m<<8 | uint64(u[i])
		l = l<<8 | uint64(u[8+i])
	}
	return int64(m), int64(l) //nolint:gosec // the bits are the UUID's, not a quantity
}

// NameUUID is the UUID BDS makes from a name with its MD5 name hash (version 3), as the
// armour knockback modifier "knockback_modifier_<slot>" gets one. BDS reads the digest's two
// halves as little-endian longs, then sets the version (3) in bits 12 to 15 of the first and
// the variant in the top two bits of the second; those longs are UUIDMost and UUIDLeast. So
// it is not the RFC 4122 byte order of a version 3 UUID. Read in BDS 1.21.3.
func NameUUID(name string) UUID {
	d := md5.Sum([]byte(name)) //nolint:gosec // see above
	most := binary.LittleEndian.Uint64(d[:8])&^0xF000 | 0x3000
	least := binary.LittleEndian.Uint64(d[8:])&0x3FFFFFFFFFFFFFFF | 0x8000000000000000
	return FromHalves(int64(most), int64(least)) //nolint:gosec // the bits are the UUID's, not a quantity
}

// FromHalves is the UUID BDS saved as UUIDMost and UUIDLeast.
func FromHalves(most, least int64) UUID {
	var u UUID
	m, l := uint64(most), uint64(least) //nolint:gosec // the bits are the UUID's, not a quantity
	for i := 7; i >= 0; i-- {
		u[i], u[8+i] = byte(m), byte(l)
		m >>= 8
		l >>= 8
	}
	return u
}

// Modifier is one change to an attribute, BDS's attribute modifier.
type Modifier struct {
	// ID is the modifier's UUID; an instance keeps one modifier per ID.
	ID UUID
	// Name is BDS's label for it ("Sprinting speed boost"), saved but never read back.
	Name string
	// Amount is the change, used as its Operation says.
	Amount float32
	// Operation is how Amount applies; Operand what it changes.
	Operation Operation
	Operand   Operand
	// Saved marks a modifier that goes into the actor's save. BDS saves the modifiers it
	// marks serializable (a zombie's spawn bonus, the freeze slowdown) and leaves out those
	// it puts back itself (sprinting, effects, which are restored from the effect list).
	Saved bool
}

// Instance is one attribute of an actor. The zero value is an attribute named "" with a
// range of 0 to 0; New makes a real one. Not safe for use by more than one goroutine: the
// actor's owner (its region) reads and changes it.
type Instance struct {
	// name is the attribute's name, such as "minecraft:movement".
	name string
	// defMin and defMax are the range before modifiers; base the value before modifiers.
	defMin, defMax, base float32
	// min, max and value are the range and value after modifiers: what the actor uses.
	min, max, value float32
	// free marks an attribute whose value changes by itself (health, absorption, hunger):
	// with no modifier on its value, working out the modifiers keeps the value as it is
	// instead of setting it to the base. Other attributes (movement) always follow their
	// base and modifiers.
	free bool
	// mods are the modifiers, in the order they were added; BDS applies multiply totals in
	// this order.
	mods []Modifier
}

// New makes the attribute name with its range lo..hi and its base value, which is also its
// value. free marks an attribute whose value changes by itself (see Instance.free): health,
// absorption, hunger and the like.
func New(name string, lo, base, hi float32, free bool) Instance {
	return Instance{name: name, defMin: lo, defMax: hi, base: base, min: lo, max: hi, value: min(max(base, lo), hi), free: free}
}

// Name is the attribute's name, such as "minecraft:health".
func (a *Instance) Name() string { return a.name }

// Value is the attribute's current value, modifiers included.
func (a *Instance) Value() float32 { return a.value }

// Base is the value before modifiers (for health, the health a mob has at full).
func (a *Instance) Base() float32 { return a.base }

// Min and Max are the range after modifiers: Max is health's maximum with Health Boost.
func (a *Instance) Min() float32 { return a.min }

// Max is the most the value can be now, modifiers included; caps hold the value lower still.
func (a *Instance) Max() float32 { return a.max }

// DefaultMin is the range's minimum before modifiers.
func (a *Instance) DefaultMin() float32 { return a.defMin }

// DefaultMax is the range's maximum before modifiers (health's maximum without Health Boost).
func (a *Instance) DefaultMax() float32 { return a.defMax }

// Free reports an attribute whose value changes by itself (see New).
func (a *Instance) Free() bool { return a.free }

// Modifiers are the attribute's modifiers in the order they were added. Shared: do not
// change or keep the slice.
func (a *Instance) Modifiers() []Modifier { return a.mods }

// Modifier is the modifier with the ID; false when there is none.
func (a *Instance) Modifier(id UUID) (Modifier, bool) {
	for _, m := range a.mods {
		if m.ID == id {
			return m, true
		}
	}
	return Modifier{}, false
}

// HasModifier reports a modifier with the ID.
func (a *Instance) HasModifier(id UUID) bool {
	_, ok := a.Modifier(id)
	return ok
}

// SetValue sets the current value, as a hurt or heal sets health, held within the range
// and under every cap. It reports whether the value changed.
func (a *Instance) SetValue(v float32) bool {
	v = a.clamp(v)
	if v == a.value {
		return false
	}
	a.value = v
	return true
}

// SetBase sets the base, as BDS's default value: a free attribute's value is set to it too,
// any other follows it through its modifiers. It reports whether the value changed.
func (a *Instance) SetBase(v float32) bool {
	was := a.value
	a.base = v
	if a.free {
		a.value = v
	}
	a.recompute()
	return a.value != was
}

// SetRange sets the range before modifiers and the base, as BDS sets an attribute from an
// entity's component (health's base and maximum together): the value becomes the base
// within the new range. It reports whether the value changed.
func (a *Instance) SetRange(lo, base, hi float32) bool {
	was := a.value
	a.defMin, a.defMax, a.base = lo, hi, base
	a.value = base
	a.recompute()
	return a.value != was
}

// SetDefaultMax sets the range's maximum before modifiers, as BDS's set max: the value is
// cut down to the new maximum and never raised. It reports whether the value changed.
func (a *Instance) SetDefaultMax(hi float32) bool {
	was := a.value
	a.defMax = hi
	a.recompute()
	return a.value != was
}

// AddModifier adds m unless a modifier with its ID is there already (BDS keeps the first),
// then works the attribute out again. It reports whether m was added. Allocates only when
// the list grows past what it held before.
func (a *Instance) AddModifier(m Modifier) bool {
	if a.HasModifier(m.ID) {
		return false
	}
	a.mods = append(a.mods, m)
	a.recompute()
	return true
}

// PutModifier sets the modifier with m's ID to m, adding it or replacing the one there, as
// BDS's update of a modifier; the attribute is worked out again only when something changed.
// It reports whether anything changed.
func (a *Instance) PutModifier(m Modifier) bool {
	for i := range a.mods {
		if a.mods[i].ID == m.ID {
			if a.mods[i] == m {
				return false
			}
			a.mods[i] = m
			a.recompute()
			return true
		}
	}
	a.mods = append(a.mods, m)
	a.recompute()
	return true
}

// RemoveModifier takes off the modifier with the ID and works the attribute out again. It
// reports whether there was one.
func (a *Instance) RemoveModifier(id UUID) bool {
	for i := range a.mods {
		if a.mods[i].ID == id {
			a.mods = append(a.mods[:i], a.mods[i+1:]...)
			a.recompute()
			return true
		}
	}
	return false
}

// ClearModifiers takes every modifier off.
func (a *Instance) ClearModifiers() {
	if len(a.mods) == 0 {
		return
	}
	a.mods = a.mods[:0]
	a.recompute()
}

// Restore puts back a saved attribute as BDS loads one: each field only when the save has
// it (has says which), the base setting the value too, a saved minimum or maximum only ever
// lowering the live one (a raised maximum comes back from its modifier), and the saved
// value cut to the maximum. mods replace the modifiers with the same IDs. The fields come
// from the save's Base, DefaultMin, DefaultMax, Min, Max and Current.
func (a *Instance) Restore(s Saved) {
	if s.Has&HasBase != 0 {
		a.base, a.value = s.Base, s.Base
	}
	if s.Has&HasDefaultMin != 0 {
		a.defMin, a.min = s.DefaultMin, s.DefaultMin
	}
	if s.Has&HasDefaultMax != 0 {
		a.defMax, a.max = s.DefaultMax, s.DefaultMax
	}
	for _, m := range s.Modifiers {
		a.RemoveModifier(m.ID)
		a.mods = append(a.mods, m)
	}
	a.recompute()
	if s.Has&HasMin != 0 {
		a.min = min(a.min, s.Min)
	}
	if s.Has&HasMax != 0 {
		a.max = min(a.max, s.Max)
	}
	if s.Has&HasCurrent != 0 {
		a.value = min(a.max, s.Current)
	}
}

// Saved is an attribute as a save holds it (BDS's "Attributes" entry), for Restore.
type Saved struct {
	// Has says which of the fields the save held (the Has* bits).
	Has uint8
	// Base, DefaultMin, DefaultMax, Min, Max and Current are the saved floats.
	Base, DefaultMin, DefaultMax, Min, Max, Current float32
	// Modifiers are the saved modifiers, each marked Saved.
	Modifiers []Modifier
}

// The bits of Saved.Has, one per saved field.
const (
	// HasBase marks a saved Base.
	HasBase uint8 = 1 << iota
	// HasDefaultMin marks a saved DefaultMin.
	HasDefaultMin
	// HasDefaultMax marks a saved DefaultMax.
	HasDefaultMax
	// HasMin marks a saved Min.
	HasMin
	// HasMax marks a saved Max.
	HasMax
	// HasCurrent marks a saved Current.
	HasCurrent
)

// clamp holds v under the maximum and every cap, else raises it to the minimum, in BDS's
// order (a cap below the minimum wins).
func (a *Instance) clamp(v float32) float32 {
	upper := a.max
	for _, m := range a.mods {
		if m.Operation == OperationCap && m.Operand == OperandValue {
			upper = min(upper, m.Amount)
		}
	}
	if v > upper {
		return upper
	}
	return max(a.min, v)
}

// recompute works out the range and value from the defaults, the base and the modifiers
// (see the package comment).
func (a *Instance) recompute() {
	// Accumulators per operand: min, max, value.
	acc := [3]float32{a.defMin, a.defMax, a.base}
	touched := [3]bool{}
	for _, m := range a.mods {
		if m.Operation == OperationAdd && m.Operand <= OperandValue {
			acc[m.Operand] += m.Amount
			touched[m.Operand] = true
		}
	}
	sum := acc
	for _, m := range a.mods {
		if m.Operation == OperationMultiplyBase && m.Operand <= OperandValue {
			acc[m.Operand] += sum[m.Operand] * m.Amount
			touched[m.Operand] = true
		}
	}
	for _, m := range a.mods {
		if m.Operation == OperationMultiplyTotal && m.Operand <= OperandValue {
			acc[m.Operand] *= 1 + m.Amount
			touched[m.Operand] = true
		}
	}
	a.min, a.max = acc[OperandMin], acc[OperandMax]
	v := acc[OperandValue]
	if a.free && !touched[OperandValue] {
		// A value that changes by itself keeps what it is when nothing modifies it.
		v = a.value
	}
	if math.IsNaN(float64(v)) {
		v = a.base
	}
	a.value = a.clamp(v)
}
