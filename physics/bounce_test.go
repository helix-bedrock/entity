package physics

import (
	"math"
	"testing"

	"github.com/helix-bedrock/entity/path"
)

// bouncyWorld has a floor with its top at 0 and, with a ceiling, a block over it, all of one
// restitution.
type bouncyWorld struct {
	testWorld
	restitution, ceiling float32
}

func (w bouncyWorld) Block(p path.Pos) Block {
	if p.Y == -1 {
		return Block{Material: 3, Friction: 0.6, Restitution: w.restitution}
	}
	return Block{Air: true, Friction: 0.6}
}

func (w bouncyWorld) CollisionBoxes(dst []Box, _ Box) []Box {
	dst = append(dst, Box{Min: Vec3{X: 0, Y: -1, Z: 0}, Max: Vec3{X: 1, Y: 0, Z: 1}})
	if w.ceiling > 0 {
		dst = append(dst, Box{Min: Vec3{X: 0, Y: w.ceiling, Z: 0}, Max: Vec3{X: 1, Y: w.ceiling + 1, Z: 1}})
	}
	return dst
}

// TestBounce drops bodies on a bouncy floor and throws them at a ceiling, and compares the
// first two moves after each of the first bounces with what BDS 1.26.70 mobs do.
func TestBounce(t *testing.T) {
	for _, c := range []struct {
		name                   string
		block, own             float32
		height, speed, ceiling float32
		want                   [][2]float32
	}{
		{"slime from 3", 1, 0, 3, -1e-05, 0, [][2]float32{{0.59602, 0.50570}, {0.52474, 0.43585}, {0.46846, 0.38068}}},
		{"slime from 10", 1, 0, 10, -1e-05, 0, [][2]float32{{1.06094, 0.96133}, {0.88013, 0.78414}}},
		{"bed from 5", 0.75, 0, 4.4375, -1e-05, 0, [][2]float32{{0.53240, 0.44335}, {0.35416, 0.26867}, {0.23470, 0.15160}}},
		{"own half", 0, 0.5, 5, -1e-05, 0, [][2]float32{{0.34943, 0.26405}, {0.14127, 0.06005}, {0.04132, -0.03790}}},
		{"own half on slime", 1, 0.5, 3, -1e-05, 0, [][2]float32{{0.59602, 0.50570}, {0.52474, 0.43585}, {0.46846, 0.38068}}},
		{"own under a ceiling", 0, 1, 0.25, 0.66999, 3, [][2]float32{{-0.23235, -0.30611}, {0.56170, 0.47206}, {0.49824, 0.40987}}},
		{"own half under a ceiling", 0, 0.5, 0.55, 1.09, 3, [][2]float32{{-0.46503, -0.53414}, {0.29474, 0.21045}, {0.10580, 0.02529}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := bouncyWorld{restitution: c.block, ceiling: c.ceiling}
			b := mob(0.5, c.height, 0.5)
			b.Box = Box{Min: Vec3{X: 0.2, Y: c.height, Z: 0.2}, Max: Vec3{X: 0.8, Y: c.height + 0.6, Z: 0.8}}
			b.Vel.Y = c.speed
			if c.own > 0 {
				b.Attrs.Restitution = &c.own
			}
			const ticks = 60
			moves := make([]float32, 0, ticks)
			for range ticks {
				y := b.Pos.Y
				b.Tick(w)
				moves = append(moves, b.Pos.Y-y)
			}
			i := 1
			for n, want := range c.want {
				for i < len(moves)-2 && moves[i-1]*moves[i] >= 0 {
					i++
				}
				if math.Abs(float64(moves[i]-want[0])) > 5e-5 || math.Abs(float64(moves[i+1]-want[1])) > 5e-5 {
					t.Errorf("bounce %d: moves %.5f %.5f, want %.5f %.5f", n+1, moves[i], moves[i+1], want[0], want[1])
				}
				// On to the next landing, past the top.
				for i++; i < len(moves)-2 && moves[i] > 0; i++ {
				}
				i++
			}
		})
	}
}
