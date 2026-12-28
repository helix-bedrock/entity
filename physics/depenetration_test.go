package physics

import "testing"

// TestLooseMovePushesSideways puts a TNT's box 0.19 into a wall, on the ground, as /tp does on BDS 1.26.70: its next
// move takes it out sideways to the wall's face and leaves its height alone; resting there it stays.
func TestLooseMovePushesSideways(t *testing.T) {
	const half = 0.49
	wall := Box{Min: Vec3{X: 5, Y: 0, Z: -1}, Max: Vec3{X: 6, Y: 4, Z: 2}}
	floor := Box{Min: Vec3{X: 0, Y: -1, Z: -1}, Max: Vec3{X: 10, Y: 0, Z: 2}}
	box := Box{Min: Vec3{X: 4.7 - half, Y: 0, Z: 0.5 - half}, Max: Vec3{X: 4.7 + half, Y: 2 * half, Z: 0.5 + half}}
	var d Depenetration
	for tick := range 3 {
		_, box = d.Move(box, Vec3{Y: -0.04}, []Box{floor, wall})
		if x := box.Min.X + half; x < 4.51-eps || x > 4.51+eps || box.Min.Y < -eps || box.Min.Y > eps {
			t.Fatalf("tick %d: at x %v, feet %v; want 4.51 on the floor", tick, x, box.Min.Y)
		}
	}
}
