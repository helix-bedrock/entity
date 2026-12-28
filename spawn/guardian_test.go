package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
	"github.com/helix-bedrock/helix-data/entityname"
)

// sea is a world under water from depth up, with a roof over the columns of negative x.
type sea struct {
	flat
	depth int32
}

func (s *sea) Block(p path.Pos) Block {
	if p.Y > s.depth && p.Y < s.SeaLevel() {
		return Block{Name: "minecraft:water", Material: MaterialWater}
	}
	return s.flat.Block(p)
}
func (s *sea) SeesSky(p path.Pos) bool { return p.X >= 0 && p.Y >= s.SeaLevel() }

// TestGuardianShunsOpenWater checks a guardian comes under open water one time in twenty, however deep,
// and always under a roof.
func TestGuardianShunsOpenWater(t *testing.T) {
	const tries = 4000
	w := &sea{depth: ground - 20}
	r := pcg{rand.New(rand.NewPCG(7, 8))}
	count := func(pos path.Vec3) (n int) {
		for range tries {
			if checkWhy(w, &Level{Difficulty: 2}, r, entityname.Guardian, &fakeMob{pos: pos}) == Spawned {
				n++
			}
		}
		return n
	}
	for _, y := range []float32{ground - 1, ground - 10} {
		if n := count(path.Vec3{X: 5, Y: y, Z: 5}); n < tries/40 || n > tries/10 {
			t.Errorf("%d of %d guardians came at y %v under open water, want about %d", n, tries, y, tries/20)
		}
		if n := count(path.Vec3{X: -5, Y: y, Z: 5}); n != tries {
			t.Errorf("%d of %d guardians came at y %v under a roof, want all", n, tries, y)
		}
	}
}
