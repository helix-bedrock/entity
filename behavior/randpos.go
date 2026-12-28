package behavior

import (
	"slices"

	"github.com/helix-bedrock/entity/path"

	"github.com/helix-bedrock/helix-data/blockname"

	"github.com/helix-bedrock/helix-data/entityname"
)

// scoreFloor is the starting best score of the position searches.
const scoreFloor = -99999

// homeSlack is subtracted from the squared reach before a far home is
// ignored.
const homeSlack = 4

// footing is whether a random position is snapped to the ground below or above it.
type footing uint8

const (
	// footingByMob leaves a spot in the air for a mob that can fly.
	footingByMob footing = iota
	// footingGround snaps for every mob, footingAir for none.
	footingGround
	footingAir
)

// inAir reports that m gets spots in the air.
func (f footing) inAir(m Mob) bool {
	return f == footingAir || f == footingByMob && m.Flag(FlagCanFly)
}

// posSearch is the arguments of BDS's random position helper.
type posSearch struct {
	h, v int32
	// yOffset shifts the vertical range.
	yOffset int32
	// dir, when set, flips offsets that point against it (away searches).
	dir *Vec3
	// collision uses the collision shape test instead of the ground test
	// when snapping to the ground.
	collision bool
	tries     int32
	// footing says whether a spot is snapped to the ground.
	footing footing
	// hover lifts a snapped spot by a random number of free blocks in
	// [Min, Max) (random_hover's hover_height).
	hover Range[int32]
}

// restriction is the leash or home limit on a search.
type restriction struct {
	on     bool
	centre Pos
	radius float32
}

func restrict(m Mob, h int32) restriction {
	var r restriction
	if m.Flag(FlagLeashed) {
		if c, max, ok := m.Leash(); ok {
			b := m.Box()
			size := max32(b.Max.Y-b.Min.Y, b.Max.X-b.Min.X)
			r = restriction{on: true, centre: blockOf(c), radius: max32(0, size*-0.5+max)}
		}
	}
	hc, hr, ok := m.Home()
	if !ok || hr <= 0 {
		// The radius is 0 when the home restricts no movement; such a home is ignored.
		return r
	}
	mp := blockOf(m.Pos())
	dx, dy, dz := int64(hc.X-mp.X), int64(hc.Y-mp.Y), int64(hc.Z-mp.Z)
	reach := float32(h) + float32(hr)
	if dx*dx+dy*dy+dz*dz >= int64(reach*reach-homeSlack) {
		return r
	}
	if !r.on || r.radius > float32(hr) {
		r = restriction{on: true, centre: hc, radius: float32(hr)}
	}
	return r
}

// randomPos is BDS's random position helper: it tries random offsets
// around the mob, snaps walkers to the ground, and keeps the one with the
// best walk target value.
func randomPos(w World, m Mob, s posSearch) (Vec3, bool) {
	if s.tries <= 0 {
		return Vec3{}, false
	}
	// BDS's wrappers draw from the mob's random.
	r := w.ThreadRandom()
	res := restrict(m, s.h)
	flier, swimmer := s.footing.inAir(m), m.Flag(FlagCanSwim)
	mp := m.Pos()
	base := blockOf(mp)
	radius2 := int64(res.radius * res.radius)
	best := float32(scoreFloor)
	var out Pos
	found := false
	for i := int32(0); i < s.tries; i++ {
		var dx, dz, dy int32
		if s.h >= 0 {
			dx = r.NextInt(2*s.h + 1)
			dz = r.NextInt(2*s.h + 1)
		}
		// BDS subtracts h even when it drew nothing, so a negative h
		// offsets by -h.
		dx -= s.h
		dz -= s.h
		if s.v >= 0 {
			dy = r.NextInt(2*s.v + 1)
		}
		dy += s.yOffset - s.v
		if s.dir != nil && float32(dx)*s.dir.X+float32(dz)*s.dir.Z < 0 {
			dx, dz = -dx, -dz
		}
		if res.on && s.h >= 2 {
			k := int32(uint32(s.h) >> 1)
			n := r.NextInt(k)
			if mp.X > float32(res.centre.X) {
				n = -n
			}
			dx += n
			n = r.NextInt(k)
			if mp.Z > float32(res.centre.Z) {
				n = -n
			}
			dz += n
		}
		c := Pos{X: base.X + dx, Y: base.Y + dy, Z: base.Z + dz}
		if !flier && !swimmer && !m.InLava() && !m.InWater() {
			lift := randomRange(r, s.hover.Min, s.hover.Max)
			y, ok := snap(w, c, base.Y-s.v, base.Y+s.v, s.collision)
			if !ok || !raise(w, c, &y, lift, s.collision) {
				continue
			}
			c.Y = y
		}
		if res.on {
			ex, ey, ez := int64(c.X-res.centre.X), int64(c.Y-res.centre.Y), int64(c.Z-res.centre.Z)
			if ex*ex+ey*ey+ez*ez >= radius2 {
				continue
			}
		}
		if swimmer && w.Block(c).Solid {
			continue
		}
		if v := m.WalkTargetValue(c); v > best {
			best, out, found = v, c, true
		}
	}
	return Vec3{X: float32(out.X), Y: float32(out.Y), Z: float32(out.Z)}, found
}

// raise lifts a snapped height by n blocks, failing when ground is in the
// way.
func raise(w World, c Pos, y *int32, n int32, collision bool) bool {
	for ; n > 0; n-- {
		b := w.Block(Pos{X: c.X, Y: *y + 1, Z: c.Z})
		if collision && b.HasCollision || !collision && b.Ground {
			return false
		}
		*y++
	}
	return true
}

// snap moves c to the nearest standable height in [lo, hi]: first down
// from c, then up. It returns the height of the free block on the ground.
func snap(w World, c Pos, lo, hi int32, collision bool) (int32, bool) {
	ground := func(y int32) bool {
		b := w.Block(Pos{X: c.X, Y: y, Z: c.Z})
		if collision {
			return b.HasCollision
		}
		return b.Ground
	}
	cur, above := ground(c.Y), ground(c.Y+1)
	if cur && !above {
		return c.Y + 1, true
	}
	if c.Y >= lo {
		for y := c.Y; ; y-- {
			g := ground(y)
			if g && !above {
				return y + 1, true
			}
			above = g
			if y <= lo {
				break
			}
		}
	}
	prev := cur
	for y := c.Y; y < hi; {
		y++
		g := ground(y)
		if !g && prev {
			return y, true
		}
		prev = g
	}
	return 0, false
}

// awayPos is BDS's away-from helper: a random position whose
// offset points away from from. Every caller in 1.26.52 passes 10 tries.
func awayPos(w World, m Mob, h, v int32, from Vec3, collision bool) (Vec3, bool) {
	p := m.Pos()
	d := Vec3{X: p.X - from.X, Y: p.Y - from.Y, Z: p.Z - from.Z}
	return randomPos(w, m, posSearch{h: h, v: v, dir: &d, collision: collision, tries: landTries})
}

// towardsPos is BDS's towards helper: a random position whose
// offset points towards to, with 10 tries and the ground test.
func towardsPos(w World, m Mob, h, v int32, to Vec3) (Vec3, bool) {
	d := sub(to, m.Pos())
	return randomPos(w, m, posSearch{h: h, v: v, dir: &d, tries: landTries})
}

// landTries is how many spots the land position helper tries; every
// caller in 1.26.52 passes 10.
const landTries = 10

// landPos is BDS's land position helper.
func landPos(w World, m Mob, h, v int32) (Vec3, bool) {
	return randomPos(w, m, posSearch{h: h, v: v, tries: landTries})
}

// WalkKind is which walk score a mob has: the score random strolling, panic
// and the spawner give a position. Checked against BDS 1.26.60 with the
// component oracle.
type WalkKind uint8

const (
	// WalkMob is the base Mob: every position scores 0. The
	// pillager, vindicator, ghast, axolotl and glow squid override back to
	// this.
	WalkMob WalkKind = iota
	// WalkAnimal scores 10 over grass, -0.5 over magma unless
	// fire immune, else brightness - 0.5.
	WalkAnimal
	// WalkMonster scores -0.5 over magma unless fire immune,
	// else 0.5 - brightness.
	WalkMonster
	// WalkSilverfish scores 10 inside its hideout stones, else
	// as a monster.
	WalkSilverfish
	// WalkSlime (also magma cubes and sulfur cubes) scores -0.5
	// over magma unless fire immune, else 0.
	WalkSlime
	// WalkStrider scores 10 inside lava, else 0.
	WalkStrider
	// WalkTurtle scores inside water by the water above it.
	WalkTurtle
	// WalkDolphin scores 10 inside water, else 0.
	WalkDolphin
	// WalkMooshroom scores 10 over mycelium, else as an animal.
	WalkMooshroom
	// WalkParrot scores 10 in air or inside a log or wood,
	// else 0.
	WalkParrot
)

// WalkBlocks is the blocks the walk target scores look for, by name. The
// defaults are BDS's (DefaultWalkBlocks); a server may change them.
type WalkBlocks struct {
	// Grass is what animals prefer to stand on.
	Grass []string
	// Magma is what mobs that are not fire immune avoid standing on.
	Magma []string
	// Mycelium is what mooshrooms prefer to stand on.
	Mycelium []string
	// Water is what dolphins prefer to be in.
	Water []string
	// Air and Perch are what parrots prefer to be in: air, or the two log
	// groups BDS keeps (VanillaBlockTypeGroups, also random_fly's).
	Air, Perch []string
	// Hideout is what silverfish prefer to be in.
	Hideout []string
	// Lava is the material striders prefer to be in, and TurtleWater the
	// material turtles score.
	Lava, TurtleWater path.Material
	// TurtleBase is a turtle's score in water with no water two blocks up,
	// rising by one per further block of water, TurtleTop blocks at most.
	TurtleBase float32
	TurtleTop  int32
	// Prefer is the score of a preferred block, Avoid of magma.
	Prefer, Avoid float32
}

// DefaultWalkBlocks is BDS 1.26.60's blocks and scores; the log groups and
// the silverfish stones were read from the running server.
func DefaultWalkBlocks() WalkBlocks {
	// Logs, then woods, each plain and stripped.
	perch := []string{
		blockname.OakLog, blockname.StrippedOakLog,
		blockname.SpruceLog, blockname.StrippedSpruceLog,
		blockname.BirchLog, blockname.StrippedBirchLog,
		blockname.JungleLog, blockname.StrippedJungleLog,
		blockname.AcaciaLog, blockname.StrippedAcaciaLog,
		blockname.DarkOakLog, blockname.StrippedDarkOakLog,
		blockname.MangroveLog, blockname.StrippedMangroveLog,
		blockname.CherryLog, blockname.StrippedCherryLog,
		blockname.PaleOakLog, blockname.StrippedPaleOakLog,
		blockname.PoplarLog, blockname.StrippedPoplarLog,
		blockname.OakWood, blockname.StrippedOakWood,
		blockname.SpruceWood, blockname.StrippedSpruceWood,
		blockname.BirchWood, blockname.StrippedBirchWood,
		blockname.JungleWood, blockname.StrippedJungleWood,
		blockname.AcaciaWood, blockname.StrippedAcaciaWood,
		blockname.DarkOakWood, blockname.StrippedDarkOakWood,
		blockname.MangroveWood, blockname.StrippedMangroveWood,
		blockname.CherryWood, blockname.StrippedCherryWood,
		blockname.PaleOakWood, blockname.StrippedPaleOakWood,
		blockname.PoplarWood, blockname.StrippedPoplarWood,
	}
	return WalkBlocks{
		Grass:    []string{blockname.GrassBlock},
		Magma:    []string{blockname.Magma},
		Mycelium: []string{blockname.Mycelium},
		Water:    []string{blockname.Water, blockname.FlowingWater},
		Air:      []string{blockname.Air},
		Perch:    perch,
		Hideout: []string{blockname.Stone, blockname.Granite, blockname.PolishedGranite, blockname.Diorite,
			blockname.PolishedDiorite, blockname.Andesite, blockname.PolishedAndesite},
		Lava: path.MaterialLava, TurtleWater: path.MaterialWater,
		TurtleBase: 3, TurtleTop: 9, Prefer: 10, Avoid: -0.5,
	}
}

// WalkKindOf is the walk target kind of a vanilla mob identifier: the C++
// class BDS 1.26.60's ActorFactory makes it from, read from each live mob's
// by the component oracle. Identifiers not listed are plain Mobs.
func WalkKindOf(id string) WalkKind {
	switch id {
	case entityname.Cow, entityname.Chicken, entityname.Pig, entityname.Sheep, entityname.Wolf,
		entityname.Rabbit, entityname.Ocelot, entityname.Cat, entityname.Llama, entityname.TraderLlama,
		entityname.PolarBear, entityname.Panda, entityname.Bee, entityname.Goat, entityname.Camel,
		entityname.Sniffer, entityname.Armadillo, entityname.Horse, entityname.Donkey, entityname.Mule,
		entityname.SkeletonHorse, entityname.ZombieHorse, entityname.Fox, entityname.Frog,
		entityname.HappyGhast:
		return WalkAnimal
	case entityname.Zombie, entityname.Husk, entityname.Drowned, entityname.ZombieVillager,
		entityname.ZombieVillagerV2, entityname.Skeleton, entityname.Stray, entityname.WitherSkeleton,
		entityname.Bogged, entityname.Parched, entityname.Spider, entityname.CaveSpider, entityname.Creeper,
		entityname.Enderman, entityname.Endermite, entityname.Witch, entityname.Blaze, entityname.Breeze,
		entityname.Creaking, entityname.Zoglin, entityname.ZombiePigman, entityname.Piglin,
		entityname.PiglinBrute, entityname.EvocationIllager, entityname.Vex, entityname.Ravager,
		entityname.Guardian, entityname.ElderGuardian, entityname.Phantom, entityname.Warden,
		entityname.Wither, entityname.EnderDragon, entityname.Frostbite:
		return WalkMonster
	case entityname.Silverfish:
		return WalkSilverfish
	case entityname.Slime, entityname.MagmaCube, entityname.SulfurCube:
		return WalkSlime
	case entityname.Strider:
		return WalkStrider
	case entityname.Turtle:
		return WalkTurtle
	case entityname.Dolphin:
		return WalkDolphin
	case entityname.Mooshroom:
		return WalkMooshroom
	case entityname.Parrot:
		return WalkParrot
	}
	// The camel husk is a Camel, whose version scores 0 for it.
	return WalkMob
}

// WalkWorld is what the walk target scores read: World has it, and so can a
// caller outside the goals (the spawner).
type WalkWorld interface {
	Block(p Pos) Block
	Brightness(p Pos) float32
}

// NetherAmbient is the Nether's base ambient light (NetherBrightnessRamp);
// the other dimensions have none.
const NetherAmbient = 0.1

// brightnessRamp is DimensionBrightnessRamp's table before the ambient
// light: the brightness of each raw light level.
var brightnessRamp = [16]float32{0, 0.017543858, 0.037037037, 0.058823526, 0.083333328, 0.11111113,
	0.14285712, 0.1794872, 0.22222225, 0.27272731, 0.33333334, 0.40740743, 0.50000006,
	0.61904764, 0.77777773, 1}

// BrightnessRamp matches BDS for a raw light level (0 to
// 15; higher levels count as 15): the ramp value plus the dimension's
// ambient light, clamped to 0..1.
func BrightnessRamp(raw uint8, ambient float32) float32 {
	return min(max(brightnessRamp[min(raw, 15)]+ambient, 0), 1)
}

// WalkTarget matches BDS for the class kind at p. Scores
// over a block read the block below p; scores in a block read p itself.
func WalkTarget(k WalkKind, b *WalkBlocks, w WalkWorld, p Pos, fireImmune bool) float32 {
	switch k {
	case WalkAnimal:
		return animalWalk(b, w, p, fireImmune)
	case WalkMonster:
		return monsterWalk(b, w, p, fireImmune)
	case WalkSilverfish:
		if slices.Contains(b.Hideout, w.Block(p).Name) {
			return b.Prefer
		}
		return monsterWalk(b, w, p, fireImmune)
	case WalkSlime:
		if !fireImmune && slices.Contains(b.Magma, w.Block(belowPos(p)).Name) {
			return b.Avoid
		}
	case WalkStrider:
		if w.Block(p).Material == b.Lava {
			return b.Prefer
		}
	case WalkTurtle:
		return turtleWalk(b, w, p)
	case WalkDolphin:
		if slices.Contains(b.Water, w.Block(p).Name) {
			return b.Prefer
		}
	case WalkMooshroom:
		if slices.Contains(b.Mycelium, w.Block(belowPos(p)).Name) {
			return b.Prefer
		}
		return animalWalk(b, w, p, fireImmune)
	case WalkParrot:
		if n := w.Block(p).Name; slices.Contains(b.Air, n) || slices.Contains(b.Perch, n) {
			return b.Prefer
		}
	}
	return 0
}

func belowPos(p Pos) Pos { return Pos{X: p.X, Y: p.Y - 1, Z: p.Z} }

func animalWalk(b *WalkBlocks, w WalkWorld, p Pos, fireImmune bool) float32 {
	below := w.Block(belowPos(p)).Name
	if slices.Contains(b.Grass, below) {
		return b.Prefer
	}
	if !fireImmune && slices.Contains(b.Magma, below) {
		return b.Avoid
	}
	return w.Brightness(p) - 0.5
}

func monsterWalk(b *WalkBlocks, w WalkWorld, p Pos, fireImmune bool) float32 {
	if !fireImmune && slices.Contains(b.Magma, w.Block(belowPos(p)).Name) {
		return b.Avoid
	}
	return 0.5 - w.Brightness(p)
}

// turtleWalk scores water by the water above it: the block one up is never
// looked at, and the count stops TurtleTop blocks up.
func turtleWalk(b *WalkBlocks, w WalkWorld, p Pos) float32 {
	if w.Block(p).Material != b.TurtleWater {
		return 0
	}
	v := b.TurtleBase
	for i := int32(2); ; i++ {
		if w.Block(Pos{X: p.X, Y: p.Y + i, Z: p.Z}).Material != b.TurtleWater || i > b.TurtleTop {
			return v
		}
		v++
	}
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
