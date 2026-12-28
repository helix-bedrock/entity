package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
)

// TestFortressCountsUnderground checks a fortress fills up to the Nether's monsters underground, one
// herd over at most, though every tick finds the top of the roof first, where none may be.
func TestFortressCountsUnderground(t *testing.T) {
	rules, _ := vanilla(t)
	f := &flat{player: path.Vec3{X: 40, Y: 65, Z: 8}, areas: []Area{{MinX: 0, MinY: 0, MinZ: 0, MaxX: 15, MaxY: 80, MaxZ: 15, Type: AreaFortress}}}
	s := New(rules, nil).NewState()
	lv := &Level{Dimension: Nether, MobSpawning: true, Difficulty: 2, TickRange: 6}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	for range 40000 {
		s.TickChunk(f, lv, r, 0, 0)
	}
	limit := int(caps[Nether][surfaceIndex(false)][PoolMonster])
	if n := len(f.mobs); n < limit || n > limit+1 {
		t.Errorf("%d mobs, want %d or one more", n, limit)
	}
	for _, m := range f.mobs {
		if m.surface {
			t.Fatalf("%s counts among the surface's mobs", m.id)
		}
	}
}
