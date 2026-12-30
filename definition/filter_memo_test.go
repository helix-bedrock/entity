package definition

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	vanilla "github.com/helix-bedrock/helix-data/data"

	"github.com/helix-bedrock/entity/jsonkey"
)

// filterTexts are the texts of every filters member in the vanilla entity files, the ones mobs
// read again on each component change, and some broken ones.
func filterTexts(t *testing.T) []json.RawMessage {
	t.Helper()
	files, err := vanilla.Entities()
	if err != nil {
		t.Fatal(err)
	}
	texts := []json.RawMessage{nil, json.RawMessage(`null`), json.RawMessage(`[`), json.RawMessage(`{"test":"is_family","value":`), json.RawMessage(`{"any_of":[{"test":7}]}`)}
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, m := range v {
				if k == jsonkey.Filters {
					raw, err := json.Marshal(m)
					if err != nil {
						t.Fatal(err)
					}
					texts = append(texts, raw)
				}
				walk(m)
			}
		case []any:
			for _, m := range v {
				walk(m)
			}
		}
	}
	for _, raw := range files {
		var v any
		if json.Unmarshal(raw, &v) == nil {
			walk(v)
		}
	}
	return texts
}

// errText is an error's text, empty for none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprint(err)
}

// TestParseFilterKept checks ParseFilter gives what a fresh read gives for every vanilla filter,
// read twice and on many goroutines at once, and the same group each time.
func TestParseFilterKept(t *testing.T) {
	texts := filterTexts(t)
	if len(texts) < 100 {
		t.Fatalf("only %d filters found", len(texts))
	}
	p := NewParser()
	diffs := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for _, raw := range texts {
				want, wantErr := NewParser().parseFilter(raw)
				got, err := p.ParseFilter(raw)
				again, againErr := p.ParseFilter(raw)
				if !reflect.DeepEqual(got, want) || errText(err) != errText(wantErr) || again != got || !errors.Is(againErr, err) {
					mu.Lock()
					diffs++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	if diffs != 0 {
		t.Errorf("%d of %d filters differ", diffs, 4*len(texts))
	}
}

// BenchmarkParseFilter is a tempt goal's filters read again, as on a component change: kept, and
// read afresh as before.
func BenchmarkParseFilter(b *testing.B) {
	raw := json.RawMessage(`{"all_of":[{"test":"is_family","subject":"other","value":"player"},{"any_of":[{"test":"has_equipment","domain":"hand","subject":"other","value":"wheat"},{"test":"is_sneaking","subject":"other"}]}]}`)
	b.Run("kept", func(b *testing.B) {
		p := NewParser()
		b.ReportAllocs()
		for b.Loop() {
			_, _ = p.ParseFilter(raw)
		}
	})
	b.Run("afresh", func(b *testing.B) {
		p := NewParser()
		b.ReportAllocs()
		for b.Loop() {
			_, _ = p.parseFilter(raw)
		}
	})
}
