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

// TestPushOutStopsAtWall has a piston's arm push a mob out of itself while a hit throws it the
// same way: together further than the move looked for blocks, but the wall there still stops it.
func TestPushOutStopsAtWall(t *testing.T) {
	arm := Box{Min: Vec3{X: 2, Y: 0, Z: 1}, Max: Vec3{X: 2.25, Y: 1, Z: 2}}
	wall := Box{Min: Vec3{X: 3, Y: 0, Z: 1}, Max: Vec3{X: 4, Y: 1, Z: 3}}
	b := &Body{Box: Box{Min: Vec3{X: 2, Y: 0, Z: 1.7}, Max: Vec3{X: 2.6, Y: 1.8, Z: 2.3}}, delta: Vec3{X: 0.325, Y: 0.4, Z: -0.2325}}
	b.moveCollide(boxWorld{boxes: []Box{arm, wall}})
	if b.Box.Max.X > wall.Min.X+eps {
		t.Errorf("the mob went %v into the wall", b.Box.Max.X-wall.Min.X)
	}
}
