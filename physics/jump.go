package physics

import (
	"github.com/helix-bedrock/entity/path"
	"github.com/helix-bedrock/helix-data/sinetable"
)

// The jump constants.
const (
	liquidJump        = 0.04
	pendingLiquidJump = 0.028
	scaffoldJump      = 0.15
	groundJump        = 0.42
	// squidJump is a squid's jump speed, in water and off the ground.
	squidJump     = 0.2
	lowJumpFactor = 0.6
	variantJump   = 0.1
	jumpDelay     = 10
	// sprintJump is the forward push of a sprinting mob's ground jump.
	sprintJump = 0.2
	// degToTable turns degrees into an index of BDS's 65536-entry sine table.
	degToTable = 0.017453292 * 10430.378
)

// jumpBoost is the jump boost effect's extra jump.
func (b *Body) jumpBoost() float32 {
	if b.JumpBoost < 0 {
		return 0
	}
	return float32(b.JumpBoost+1) * 0.1
}

// mobJump is MobJumpSystem and, for the ground jump it
// requests, JumpFromGround for non-player mobs.
func (b *Body) mobJump(w World) {
	inc := float32(liquidJump)
	if b.Jump.Pending {
		b.Jump.Pending = false
		inc = pendingLiquidJump
	}
	if b.Flags.Has(FlagSwimming) && !b.HeadInWater || b.SwimAmount > 0 && b.SwimAmount < 1 {
		if b.WasInWater {
			b.Vel.Y = 0
		}
		return
	}
	descend := b.Flags.Has(FlagDescendThroughBlk)
	if !descend && (b.Flags.Has(FlagInScaffolding) || b.Flags.Has(FlagInAscendingBlock)) {
		b.Vel.Y = scaffoldJump
		b.Jump.NoJumpDelay = jumpDelay
		return
	}
	if b.WasInWater && !b.Flags.Has(FlagCanSwim) {
		b.Jump.Start = b.Pos
		b.Vel.Y += inc
		return
	}
	if b.WasInWater && b.Jump.NoJumpDelay == 0 {
		b.Jump.Start = b.Pos
		b.Vel.Y = b.basePower() + b.jumpBoost()
		return
	}
	if !b.ImmuneToLavaDrag && b.touchesLava(w) {
		b.Jump.Start = b.Pos
		b.Vel.Y += inc
		return
	}
	if b.OnGround && b.Jump.NoJumpDelay == 0 {
		b.Jump.NoJumpDelay = jumpDelay
		b.jumpFromGround(w)
	}
}

// jumpFromGround is the non-player jump of BDS 1.26.60's JumpFromGroundSystem: weaker off
// a low-jump block at the feet or, when the feet are on a block boundary, just below.
// A magma cube's jump sets the speed and grows with its size; every other
// mob's keeps a faster rise and, while it sprints, pushes it 0.2 forward. A squid's
// jump is weaker and ignores its jump control.
func (b *Body) jumpFromGround(w World) {
	var factor float32 = 1
	if _, low := b.LowJumpBlock(w); low {
		factor = lowJumpFactor
	}
	if b.LavaSlime {
		b.Vel.Y = factor * (b.jumpBoost() + b.jumpPower())
		return
	}
	b.Vel.Y = max(factor*(b.basePower()+b.jumpBoost()), b.Vel.Y)
	if b.Flags.Has(FlagSprinting) {
		a := b.Yaw * degToTable
		b.Vel.X -= sinetable.At(a) * sprintJump
		b.Vel.Z += sinetable.At(a+16384) * sprintJump
	}
}

// basePower is the jump speed before jump boost and the block under the mob, in water
// and off the ground: a squid's own, else the jump control's, else 0.42.
func (b *Body) basePower() float32 {
	switch {
	case b.Squid:
		return squidJump
	case b.JumpControl:
		return b.JumpPower
	}
	return groundJump
}

// JumpMultiplier matches BDS: 0.6 on the
// ground over a low-jump block (honey), else 1.
func (b *Body) JumpMultiplier(w World) float32 {
	if !b.OnGround {
		return 1
	}
	if _, low := b.LowJumpBlock(w); low {
		return lowJumpFactor
	}
	return 1
}

// LowJumpBlock is the low-jump block test BDS's jumps share: the block at the
// feet, or, when that block lets mobs jump from below or the feet are on a
// block boundary, the block just under it.
func (b *Body) LowJumpBlock(w World) (path.Pos, bool) {
	feet := b.feet()
	blk := w.Block(feet)
	switch {
	case blk.LowJump:
		return feet, true
	case blk.JumpFromBelow || float32(feet.Y) >= b.Box.Min.Y:
		below := path.Pos{X: feet.X, Y: feet.Y - 1, Z: feet.Z}
		if w.Block(below).LowJump {
			return below, true
		}
	}
	return path.Pos{}, false
}

// jumpPower is a magma cube's ground jump speed: 0.42 plus 0.1 per variant step
// (its size), read from the variant actor data. BDS's ground jump never reads
// minecraft:jump.static's jump_power.
func (b *Body) jumpPower() float32 {
	return float32(b.Variant)*variantJump + groundJump
}
