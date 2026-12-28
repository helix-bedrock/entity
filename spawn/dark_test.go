package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
	"github.com/helix-bedrock/helix-data/entityname"
)

// lit is the flat world with one block light everywhere and no sky.
type lit struct {
	*flat
	block uint8
}

func (l lit) Light(path.Pos) (sky, block uint8) { return 0, l.block }

// TestDarkEnough checks any block light keeps a skeleton away, but in the Nether only a bright one.
func TestDarkEnough(t *testing.T) {
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	for _, c := range []struct {
		dim   Dimension
		block uint8
		want  Outcome
	}{
		{Overworld, 0, Spawned}, {Overworld, 1, FailBright},
		{Nether, 7, Spawned}, {Nether, 8, FailBright},
	} {
		w := lit{&flat{}, c.block}
		m := &fakeMob{w: w.flat, id: entityname.Skeleton, pos: path.Vec3{X: 8, Y: ground + 1, Z: 8}}
		if got := checkWhy(w, &Level{Dimension: c.dim, Difficulty: 2}, r, m.id, m); got != c.want {
			t.Errorf("dimension %v, block light %d: %v, want %v", c.dim, c.block, got, c.want)
		}
	}
}
