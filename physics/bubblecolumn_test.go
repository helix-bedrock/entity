package physics

import (
	"testing"

	"github.com/helix-bedrock/entity/path"
)

// columnWorld is a column of bubble column cells from y 64 to 66 at x 0, z 0, air above.
type columnWorld struct {
	testWorld
	down bool
}

func (w columnWorld) Block(p path.Pos) Block {
	if p.X == 0 && p.Z == 0 && p.Y >= 64 && p.Y <= 66 {
		return Block{BubbleColumn: true, DragDown: w.down}
	}
	return w.testWorld.Block(p)
}

func TestBubblePush(t *testing.T) {
	cases := []struct {
		vy, want  float32
		down, top bool
	}{
		{0, 0.06, false, false},
		{0.68, 0.7, false, false},
		{0, 0.1, false, true},
		{1.75, 1.8, false, true},
		{0, -0.03, true, false},
		{-0.29, -0.3, true, false},
		{-0.89, -0.9, true, true},
		{-1, -0.9, true, true},
	}
	for _, c := range cases {
		if got := BubblePush(c.vy, c.down, c.top); !near(got, c.want) {
			t.Errorf("BubblePush(%v, down %v, top %v) = %v, want %v", c.vy, c.down, c.top, got, c.want)
		}
	}
}

func TestInsideBubbleColumn(t *testing.T) {
	b := mob(0.5, 64.2, 0.5)
	b.FallDistance = 3
	// A box from y 64.2 to 66.0 is in cells 64 and 65: two inside pushes.
	b.Box.Max.Y = 66
	b.insideBubbleColumn(columnWorld{})
	if !near(b.Vel.Y, 0.12) || b.FallDistance != 0 {
		t.Fatalf("up column: vy %v fall %v, want 0.12 and 0", b.Vel.Y, b.FallDistance)
	}
	b = mob(0.5, 66.2, 0.5)
	b.Box.Max.Y = 66.9
	b.insideBubbleColumn(columnWorld{down: true})
	if !near(b.Vel.Y, -0.03) {
		t.Fatalf("down column top: vy %v, want -0.03", b.Vel.Y)
	}
}
