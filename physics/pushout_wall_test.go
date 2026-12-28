package physics

import "testing"

// boxWorld is a world of the given boxes, handing out only those touching the area asked for.
type boxWorld struct {
	World
	boxes []Box
}

func (w boxWorld) CollisionBoxes(dst []Box, area Box) []Box {
	for _, b := range w.boxes {
		if overlaps(b, area) {
			dst = append(dst, b)
		}
	}
	return dst
}

// TestPushOutOfPit has sand land on a cow in a glass pit one block wide. As measured on BDS 1.26.70 the sand
// pushes it out into the glass, the glass pushes it back in the next tick, and there it stays.
func TestPushOutOfPit(t *testing.T) {
	block := func(x float32) Box {
		return Box{Min: Vec3{X: x, Y: 0, Z: 4}, Max: Vec3{X: x + 1, Y: 1, Z: 5}}
	}
	pit := boxWorld{boxes: []Box{block(3), block(4), block(5)}}
	b := &Body{Box: Box{Min: Vec3{X: 4.05, Y: 0, Z: 4.05}, Max: Vec3{X: 4.95, Y: 1.4, Z: 4.95}}}
	for tick, want := range []float32{5.45, 4.55, 4.55} {
		b.moveCollide(pit)
		if d := b.Pos.X - want; d > eps || d < -eps {
			t.Errorf("tick %d: the cow is at %v, want %v", tick, b.Pos.X, want)
		}
	}
}
