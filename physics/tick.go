package physics

import "github.com/helix-bedrock/entity/trace"

// inputDecay is how much of the move input MobTravelIntentSystem keeps each
// tick.
const inputDecay = 0.98

// Tick runs one movement tick of a mob, in BDS's order: the jump systems of
// the AI step, then the movement pipeline.
//
// It is called from the mob's own tick; w must stay valid for the call.
func (b *Body) Tick(w World) {
	b.Input = scale(b.Input, inputDecay)
	if b.Jumping {
		if b.Jump.NoJumpDelay > 0 {
			b.Jump.NoJumpDelay--
		}
		b.mobJump(w)
		b.traceStep(w, trace.StepJump)
	} else {
		b.Jump.NoJumpDelay = 0
	}

	b.delta = Vec3{}
	if b.navTravel(w) {
		b.sense(w)
		b.setSpeed(w)
		b.travelMove(w)
		b.traceStep(w, trace.StepTravel)
		b.prePos = b.Pos
		b.addMove(b.Vel)
	} else {
		b.travel, b.liquid = TravelNone, false
	}
	b.moveCollide(w)
	b.traceStep(w, trace.StepCollide)
	b.fall()
	b.afterMove(w)
	b.traceStep(w, trace.StepAfter)
	b.stickyBlocks(w)
}

// Enter readies a mob that is new in the world for its first Tick, as measured on BDS: it is pushed
// out of the blocks it was put in, without counting as having run into them, it stands on the
// ground until its first move says otherwise, and it knows the liquid it is in. A mob
// loaded from a save has all that already. The host sets Box, Flags and NoBlockCollision before it.
func (b *Body) Enter(w World, inBoat bool) {
	vel := b.Vel
	b.delta = Vec3{}
	b.moveCollide(w)
	b.Vel = vel
	b.HorizontalCollision, b.VerticalCollision, b.OnGround = [2]bool{}, false, true
	b.UpdateLiquid(w, inBoat)
}

// traceStep records the velocity and what the body touches after a step.
func (b *Body) traceStep(w World, step string) {
	if !b.Trace.Wants(trace.KindPhysics) {
		return
	}
	var n int64
	if b.horizontalCollision() {
		n |= trace.BitHorizontal
	}
	if b.VerticalCollision {
		n |= trace.BitVertical
	}
	if b.OnGround {
		n |= trace.BitGround
	}
	if b.climbing(w) {
		n |= trace.BitClimbing
	}
	if b.autoClimb {
		n |= trace.BitAutoClimb
	}
	if b.liquid {
		n |= trace.BitLiquid
	}
	b.Trace.Add(trace.Record{Kind: trace.KindPhysics, What: step, N: n, V: [3]float32{b.Vel.X, b.Vel.Y, b.Vel.Z}})
}
