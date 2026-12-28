package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
	"github.com/helix-bedrock/helix-data/entityname"
)

// TestObstructedMobIsRefused checks a mob whose box is partly inside a block does not spawn, with
// nobody else near.
func TestObstructedMobIsRefused(t *testing.T) {
	f := &flat{}
	lv := &Level{Dimension: Nether, MobSpawning: true, Difficulty: 2}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	for _, c := range []struct {
		y    float32
		want Outcome
	}{{ground + 1, Spawned}, {ground + 0.5, FailNoSpace}} {
		m := &fakeMob{w: f, id: entityname.MagmaCube, pos: path.Vec3{X: 8, Y: c.y, Z: 8}}
		if got := checkWhy(f, lv, r, m.id, m); got != c.want {
			t.Errorf("at height %v: %v, want %v", c.y, got, c.want)
		}
	}
}
