package attribute

import "testing"

// The UUIDs BDS writes survive the trip through its two saved longs and back to text.
func TestUUIDHalves(t *testing.T) {
	const s = "D208FC00-42AA-4AAD-9276-D5446530DE43"
	u, ok := ParseUUID(s)
	if !ok {
		t.Fatal("not parsed")
	}
	if got := FromHalves(u.Halves()); got != u || got.String() != s {
		t.Errorf("round trip %v, want %v", got, s)
	}
	if _, ok := ParseUUID("D208FC00"); ok {
		t.Error("short UUID parsed")
	}
}

// Movement follows its base and modifiers in BDS's order: additions, then multiply base on
// the sum, then each multiply total; a removed modifier takes its change with it.
func TestRecomputeOrder(t *testing.T) {
	a := New("minecraft:movement", 0, 0.25, 100, false)
	sprint := Modifier{ID: MustUUID("D208FC00-42AA-4AAD-9276-D5446530DE43"), Amount: 0.3, Operation: OperationMultiplyTotal, Operand: OperandValue}
	add := Modifier{ID: UUID{1}, Amount: 0.05, Operation: OperationAdd, Operand: OperandValue}
	half := Modifier{ID: UUID{2}, Amount: 0.5, Operation: OperationMultiplyBase, Operand: OperandValue}
	a.AddModifier(sprint)
	a.AddModifier(add)
	a.AddModifier(half)
	want := float32(0.3) * 1.5 * 1.3
	if d := a.Value() - want; d > 1e-6 || d < -1e-6 {
		t.Errorf("value %v, want %v", a.Value(), want)
	}
	if a.AddModifier(Modifier{ID: sprint.ID, Amount: 9}) {
		t.Error("second modifier with the same ID added")
	}
	a.RemoveModifier(sprint.ID)
	a.RemoveModifier(add.ID)
	a.RemoveModifier(half.ID)
	if a.Value() != 0.25 {
		t.Errorf("value %v after removing every modifier, want the base", a.Value())
	}
}

// Health keeps its value through a maximum modifier and is cut when the maximum drops.
func TestFreeValueAndMax(t *testing.T) {
	h := New("minecraft:health", 0, 20, 20, true)
	boost := Modifier{ID: UUID{3}, Amount: 8, Operation: OperationAdd, Operand: OperandMax}
	h.AddModifier(boost)
	if h.Max() != 28 || h.Value() != 20 {
		t.Fatalf("max %v value %v, want 28 and 20", h.Max(), h.Value())
	}
	h.SetValue(26)
	h.RemoveModifier(boost.ID)
	if h.Max() != 20 || h.Value() != 20 {
		t.Errorf("max %v value %v after the boost went, want 20 and 20", h.Max(), h.Value())
	}
	h.SetValue(5)
	h.Restore(Saved{Has: HasMax | HasCurrent, Max: 40, Current: 30})
	if h.Max() != 20 || h.Value() != 20 {
		t.Errorf("a saved max raised the maximum: max %v value %v", h.Max(), h.Value())
	}
}

// Modifiers that cancel out to the base leave the value as it was; the base returns when the
// last one goes, or at once when the base is set.
func TestCancelledModifiers(t *testing.T) {
	a := New("minecraft:movement", 0, 1, 100, false)
	up := Modifier{ID: UUID{1}, Amount: 1, Operation: OperationAdd, Operand: OperandValue}
	down := Modifier{ID: UUID{2}, Amount: -1, Operation: OperationAdd, Operand: OperandValue}
	a.AddModifier(up)
	a.AddModifier(down)
	if a.Value() != 2 {
		t.Errorf("value %v, want 2 kept", a.Value())
	}
	a.SetBase(3)
	if a.Value() != 3 {
		t.Errorf("value %v after setting the base, want 3", a.Value())
	}
	a.ClearModifiers()
	if a.Value() != 3 {
		t.Errorf("value %v without modifiers, want the base", a.Value())
	}
}

// A name UUID carries version 3 and the RFC variant in BDS's halves, and is the same for the
// same name.
func TestNameUUID(t *testing.T) {
	u := NameUUID("knockback_modifier_3")
	most, least := u.Halves()
	if most>>12&0xF != 3 || uint64(least)>>62 != 2 {
		t.Errorf("version or variant wrong: %v", u)
	}
	if NameUUID("knockback_modifier_3") != u || NameUUID("knockback_modifier_2") == u {
		t.Error("name UUID not stable per name")
	}
}
