package difficulty

import "testing"

func TestParse(t *testing.T) {
	for i, n := range Names() {
		if l, ok := Parse(n); !ok || int(l) != i || l.String() != n {
			t.Errorf("Parse(%q) = %v, %v", n, l, ok)
		}
	}
	if l, ok := Parse("Hard"); ok || l != Peaceful {
		t.Errorf("Parse(Hard) = %v, %v", l, ok)
	}
}
