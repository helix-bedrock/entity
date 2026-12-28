package physics

import "github.com/helix-bedrock/entity/path"

// Bubble columns push what is inside them, as BDS 1.26.70's entity inside system does: for
// each column cell the box is in, the vertical speed changes by the column's way and by
// whether the cell is the column's top (air right above it), and the fall distance is
// cleared. Players, mobs and items share these numbers; a boat inside a column uses the
// inside ones and its top is the boat's own business.
const (
	// BubbleDownStep and BubbleDownMax: inside a downward column the speed drops by
	// 0.03 a tick, down to -0.3.
	BubbleDownStep = 0.03
	BubbleDownMax  = -0.3
	// BubbleDownTopMax is the lowest speed at a downward column's top: -0.9.
	BubbleDownTopMax = -0.9
	// BubbleUpStep and BubbleUpMax: inside an upward column the speed rises by 0.06 a
	// tick, up to 0.7.
	BubbleUpStep = 0.06
	BubbleUpMax  = 0.7
	// BubbleUpTopStep and BubbleUpTopMax: at an upward column's top the speed rises by
	// 0.1 a tick, up to 1.8, which throws what it carries out of the water.
	BubbleUpTopStep = 0.1
	BubbleUpTopMax  = 1.8
)

// BubblePush is a bubble column cell's push on vertical speed vy, blocks a tick: down is
// the column's way (drag_down), top is set when air is right above the cell.
func BubblePush(vy float32, down, top bool) float32 {
	switch {
	case down && top:
		return max(BubbleDownTopMax, vy-BubbleDownStep)
	case down:
		return max(BubbleDownMax, vy-BubbleDownStep)
	case top:
		return min(BubbleUpTopMax, vy+BubbleUpTopStep)
	}
	return min(BubbleUpMax, vy+BubbleUpStep)
}

// insideBubbleColumn is the entity inside system for bubble columns: each column cell the
// box is in pushes the mob and clears its fall distance.
func (b *Body) insideBubbleColumn(w World) {
	lo := path.Pos{X: floorInt(b.Box.Min.X + insideShrink), Y: floorInt(b.Box.Min.Y + insideShrink), Z: floorInt(b.Box.Min.Z + insideShrink)}
	hi := path.Pos{X: floorInt(b.Box.Max.X - insideShrink), Y: floorInt(b.Box.Max.Y - insideShrink), Z: floorInt(b.Box.Max.Z - insideShrink)}
	for x := lo.X; x <= hi.X; x++ {
		for y := lo.Y; y <= hi.Y; y++ {
			for z := lo.Z; z <= hi.Z; z++ {
				c := w.Block(path.Pos{X: x, Y: y, Z: z})
				if !c.BubbleColumn {
					continue
				}
				top := w.Block(path.Pos{X: x, Y: y + 1, Z: z}).Air
				b.Vel.Y = BubblePush(b.Vel.Y, c.DragDown, top)
				b.FallDistance = 0
			}
		}
	}
}
