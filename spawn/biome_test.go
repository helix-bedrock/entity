package spawn

import (
	"encoding/json"
	"testing"
)

// TestBiomeFilterOperators checks every spelling of equal and not equal that Mojang's documentation
// lists for filters (bedrock-samples, documentation/Entities.html). Vanilla's own spawn rules use
// only "==", "!=", "not" and none; "=", "equals" and "<>" are for the files of add-ons.
func TestBiomeFilterOperators(t *testing.T) {
	const tag = "monster"
	with, without := &BiomeInfo{Tags: []string{tag}}, &BiomeInfo{}
	for op, equal := range map[string]bool{"": true, "=": true, "==": true, "equals": true, "!=": false, "not": false, "<>": false} {
		raw, err := json.Marshal(map[string]string{"test": testBiomeTag, "operator": op, "value": tag})
		if err != nil {
			t.Fatal(err)
		}
		f, err := parseFilter(raw)
		if err != nil {
			t.Errorf("operator %q: %v", op, err)
			continue
		}
		if f.test(with) != equal || f.test(without) == equal {
			t.Errorf("operator %q: tagged %v, untagged %v, want %v, %v", op, f.test(with), f.test(without), equal, !equal)
		}
	}
	for _, op := range []string{"<", ">=", "is"} {
		if _, err := parseFilter([]byte(`{"test":"has_biome_tag","operator":"` + op + `","value":"monster"}`)); err == nil {
			t.Errorf("operator %q was taken for a tag", op)
		}
	}
}
