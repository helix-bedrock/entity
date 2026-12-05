package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/entity/path"
)

type shulkerFake struct {
	fakeMob
	blocked bool
}

func (m *shulkerFake) ShulkerBlocked() bool { return m.blocked }

// TestShulkerSpawnCheck lets a shulker spawn anywhere, light or not, unless another shulker
// is in its block.
func TestShulkerSpawnCheck(t *testing.T) {
	w := &flat{}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	at := path.Vec3{X: 0.5, Y: ground + 1, Z: 0.5}
	free := &shulkerFake{fakeMob: fakeMob{w: w, id: "minecraft:shulker", pos: at}}
	if !CheckSpawnRules(w, nil, r, "minecraft:shulker", free) {
		t.Error("a shulker in the sun with its block free did not spawn")
	}
	if CheckSpawnRules(w, nil, r, "minecraft:shulker", &shulkerFake{fakeMob: free.fakeMob, blocked: true}) {
		t.Error("a shulker spawned in another shulker's block")
	}
}
