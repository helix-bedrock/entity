package definition

import (
	"encoding/json"
	"testing"
)

// valueTester reads every value of each test it gets.
type valueTester struct{ last *Test }

func (v *valueTester) Test(t *Test) (pass, resolved bool) {
	v.last = t
	return t.Bool() || t.Text() != "" || t.DomainText() != "" || t.Float() != 0, true
}

// TestTestValues checks the values read by the parser against the raw JSON,
// for every kind of value, and that running a test allocates nothing.
func TestTestValues(t *testing.T) {
	tests := []struct {
		value, text string
		num         float32
		flag        bool
	}{
		{value: ``, flag: true},
		{value: `true`, flag: true},
		{value: `false`},
		{value: `null`},
		{value: `"true"`, text: "true", flag: true},
		{value: `"minecraft:cow"`, text: "minecraft:cow", flag: true},
		{value: `"a b"`, text: "a b", flag: true},
		{value: `4.5`, num: 4.5, flag: true},
		{value: `[1]`, flag: true},
	}
	for _, tt := range tests {
		src := `{"test": "x", "domain": "feet"}`
		if tt.value != "" {
			src = `{"test": "x", "domain": "feet", "value": ` + tt.value + `}`
		}
		f, err := NewParser().ParseFilter(json.RawMessage(src))
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		v := &valueTester{}
		if n := testing.AllocsPerRun(100, func() { f.Eval(v) }); n != 0 {
			t.Errorf("%s: %v allocs", src, n)
		}
		byHand := &Test{Domain: v.last.Domain, Value: v.last.Value}
		for _, got := range []*Test{v.last, byHand} {
			if got.Text() != tt.text || got.Float() != tt.num || got.Bool() != tt.flag || got.DomainText() != "feet" {
				t.Errorf("value %s (read %v): got %q %v %v %q", tt.value, got.read, got.Text(), got.Float(), got.Bool(), got.DomainText())
			}
		}
	}
}
