package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
	"github.com/helix-bedrock/helix-data/entityname"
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

// refusals counts the attempts of area mobs that ended without a mob.
type refusals int

func (n *refusals) Track(_, _, _ int32, identifier string, _ Pool, o Outcome) {
	if identifier == entityname.Pillager && o != Spawned {
		*n++
	}
}

// TestRefusedAreaEndsTheStep checks a refused spot is the last a chunk tries in a tick, however many
// areas it holds: with a player beside them all, eight areas make one attempt, not four.
func TestRefusedAreaEndsTheStep(t *testing.T) {
	rules, biomes := vanilla(t)
	area := Area{MaxX: 15, MinY: ground - 2, MaxY: ground + 20, MaxZ: 15, Type: AreaOutpost}
	f := &flat{player: path.Vec3{X: 8, Y: ground + 1, Z: 8}, areas: []Area{area, area, area, area, area, area, area, area}}
	s := New(rules, biomes).NewState()
	var n refusals
	s.Tracker = &n
	lv := &Level{MobSpawning: true, TickRange: 4, Difficulty: 2, Time: 1000, DayTime: 6000}
	r := pcg{rand.New(rand.NewPCG(5, 6))}
	tried := 0
	for range 20000 {
		n = 0
		s.TickChunk(f, lv, r, 0, 0)
		if n > 1 {
			t.Fatalf("%d refused attempts in one tick, want one at most", n)
		}
		tried += int(n)
	}
	if tried == 0 {
		t.Fatal("no attempt at all")
	}
}
