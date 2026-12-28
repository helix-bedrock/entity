package spawn

import (
	"math"

	"github.com/helix-bedrock/entity/behavior"
	"github.com/helix-bedrock/entity/path"

	"github.com/helix-bedrock/helix-data/entityname"
)

// class is the BDS actor class a mob is made from, which decides its own
// spawn check (its overrides).
type class uint8

const (
	classMob class = iota
	classMonster
	// classDarkMonster is a Monster whose isDarkEnoughToSpawn is always
	// true: piglins, blazes, ghasts, pillagers, guardians.
	classDarkMonster
	classAnimal
	classWater
	classGuardian
	classPigZombie
	classMushroomCow
	classSlime
	classMagmaCube
	classSilverfish
	classEndermite
	classPhantom
	// classAlways always passes: warden, creaking, sulfur cube.
	classAlways
	classStrider
	classParrot
	classTurtle
	// classZeroWalkMonster is a Monster whose walk target is 0
	// (vindicators).
	classZeroWalkMonster
	// classZeroWalkDark is a Monster that is always dark enough and whose
	// walk target is 0 (ghasts, pillagers).
	classZeroWalkDark
	// classAxolotl is an Animal whose walk target is 0.
	classAxolotl
	// classShulker only needs its block free of other shulkers.
	classShulker
)

// classOf maps identifiers to their class, from BDS's ActorFactory. Mobs
// not listed are plain Mobs.
func classOf(id string) class {
	switch id {
	case entityname.Zombie, entityname.Husk, entityname.Drowned, entityname.ZombieVillager,
		entityname.ZombieVillagerV2, entityname.Skeleton, entityname.Stray,
		entityname.WitherSkeleton, entityname.Bogged, entityname.Parched, entityname.Spider,
		entityname.CaveSpider, entityname.Creeper, entityname.Enderman, entityname.Witch,
		entityname.Breeze, entityname.Zoglin, entityname.EvocationIllager, entityname.Vex,
		entityname.Ravager, entityname.Wither, entityname.EnderDragon, entityname.Frostbite:
		return classMonster
	case entityname.Vindicator:
		return classZeroWalkMonster
	case entityname.Piglin, entityname.PiglinBrute, entityname.Blaze:
		return classDarkMonster
	case entityname.Ghast, entityname.Pillager:
		return classZeroWalkDark
	case entityname.Guardian, entityname.ElderGuardian:
		return classGuardian
	case entityname.ZombiePigman:
		return classPigZombie
	case entityname.Slime:
		return classSlime
	case entityname.MagmaCube:
		return classMagmaCube
	case entityname.Silverfish:
		return classSilverfish
	case entityname.Endermite:
		return classEndermite
	case entityname.Phantom:
		return classPhantom
	case entityname.Warden, entityname.Creaking, entityname.SulfurCube:
		return classAlways
	case entityname.Mooshroom:
		return classMushroomCow
	case entityname.Strider:
		return classStrider
	case entityname.Parrot:
		return classParrot
	case entityname.Turtle:
		return classTurtle
	case entityname.Cow, entityname.Chicken, entityname.Pig, entityname.Sheep, entityname.Wolf,
		entityname.Rabbit, entityname.Ocelot, entityname.Cat, entityname.Llama,
		entityname.TraderLlama, entityname.PolarBear, entityname.Panda, entityname.Bee,
		entityname.Goat, entityname.Camel, entityname.CamelHusk, entityname.Sniffer,
		entityname.Armadillo, entityname.Horse, entityname.Donkey, entityname.Mule,
		entityname.SkeletonHorse, entityname.ZombieHorse, entityname.Fox, entityname.Frog,
		entityname.HappyGhast:
		return classAnimal
	case entityname.Axolotl:
		return classAxolotl
	case entityname.Shulker:
		return classShulker
	case entityname.Dolphin, entityname.Salmon, entityname.Pufferfish, entityname.Cod,
		entityname.Tropicalfish, entityname.Tadpole, entityname.Squid, entityname.GlowSquid,
		entityname.Nautilus, entityname.ZombieNautilus:
		return classWater
	}
	return classMob
}

func floorPos(v path.Vec3) path.Pos {
	return path.Pos{X: int32(math.Floor(float64(v.X))), Y: int32(math.Floor(float64(v.Y))), Z: int32(math.Floor(float64(v.Z)))}
}

func below(p path.Pos) path.Pos { return path.Pos{X: p.X, Y: p.Y - 1, Z: p.Z} }

// CheckSpawnRules is the mob's own spawn check (its overrides),
// which BDS also runs for a monster spawner's mobs: BDS asks it of every mob
// spawned with its natural spawn flag set, and the spawner's flag changes
// nothing in the mob's or monster's (darkness first) checks. A phantom of a monster
// spawner needs nobody without sleep, and a slime of one comes half as often as the moon
// is bright.
func CheckSpawnRules(w World, lv *Level, r Rand, typ string, m Mob) bool {
	switch c := classOf(typ); c {
	case classPhantom:
		return monsterWhy(w, lv, typ, c, m) == Spawned
	case classSlime:
		if slimeThinned(lv, r) || moon[moonPhase(lv.DayTime)] <= r.Float() || r.Float() >= spawnerSlimeChance {
			return false
		}
		return mobWhy(w, lv, typ, m) == Spawned
	}
	return checkWhy(w, lv, r, typ, m) == Spawned
}

// checkWhy is checkSpawn with the check that refused: Spawned when the mob may spawn, else
// the failing check's outcome. It makes the same checks and random draws as BDS, in its
// order.
func checkWhy(w World, lv *Level, r Rand, typ string, m Mob) Outcome {
	c := classOf(typ)
	switch c {
	case classAlways:
		return Spawned
	case classShulker:
		if s, ok := m.(ShulkerMob); ok && s.ShulkerBlocked() {
			return FailNoSpace
		}
		return Spawned
	case classWater:
		return pass(waterCheck(w, r, m), FailLiquid)
	case classGuardian:
		if r.Int(20) == 0 {
			return Spawned
		}
		return pass(!openWater(w, floorPos(m.Pos())), FailBright)
	case classPigZombie:
		return pass(w.EntitiesIn(m.Box()) == 0, FailNoSpace)
	case classMushroomCow:
		p := feet(m)
		if w.Block(below(p)).Flags&FlagMycelium == 0 {
			return FailWrongBlock
		}
		return mobWhy(w, lv, typ, m)
	case classPhantom:
		return haunt(w, lv, r, typ, m)
	case classSlime:
		if slimeThinned(lv, r) {
			return FailSlime
		}
		return mobWhy(w, lv, typ, m)
	case classSilverfish:
		if _, near := w.NearestPlayer(m.Pos(), 5); near {
			return FailTooClose
		}
		return mobWhy(w, lv, typ, m)
	case classEndermite:
		if !darkEnough(w, lv, c, m) {
			return FailBright
		}
		if o := mobWhy(w, lv, typ, m); o != Spawned {
			return o
		}
		_, near := w.NearestPlayer(m.Pos(), 5)
		return pass(!near, FailTooClose)
	}
	return monsterWhy(w, lv, typ, c, m)
}

// openWater is BDS's test for the sky above a spot in water: above the sea the spot itself must
// see the sky, below it the column at sea level must, with the sea's top block a liquid.
func openWater(w World, p path.Pos) bool {
	sea := w.SeaLevel()
	if p.Y >= sea {
		return w.SeesSky(p)
	}
	top := path.Pos{X: p.X, Y: sea - 1, Z: p.Z}
	if !w.SeesSky(path.Pos{X: p.X, Y: sea, Z: p.Z}) {
		return false
	}
	m := w.Block(top).Material
	return top.Y <= p.Y || m == MaterialWater || m == MaterialLava
}

// flatSlimeOdds is the one in how many slimes a flat world lets live.
const flatSlimeOdds = 4

// spawnerSlimeChance is the chance a monster spawner's slime has on top of the moon's.
const spawnerSlimeChance = 0.5

// slimeThinned reports whether a slime is refused because the world is flat: such a world lies
// low enough for every slime chunk to spawn them, so it keeps one in flatSlimeOdds.
func slimeThinned(lv *Level, r Rand) bool { return lv.Flat && r.Int(flatSlimeOdds) != 1 }

// monsterWhy is the darkness a monster needs, then the check of every mob.
func monsterWhy(w World, lv *Level, typ string, c class, m Mob) Outcome {
	if !darkEnough(w, lv, c, m) {
		return FailBright
	}
	return mobWhy(w, lv, typ, m)
}

// pass is Spawned when ok, else fail.
func pass(ok bool, fail Outcome) Outcome {
	if ok {
		return Spawned
	}
	return fail
}

func isMonster(c class) bool {
	switch c {
	case classMonster, classDarkMonster, classZeroWalkMonster, classZeroWalkDark, classMagmaCube, classEndermite, classPhantom:
		return true
	}
	return false
}

// darkEnough matches BDS; other classes pass.
func darkEnough(w World, lv *Level, c class, m Mob) bool {
	if c == classDarkMonster || c == classZeroWalkDark || c == classMagmaCube {
		return true
	}
	if !isMonster(c) {
		return true
	}
	p := floorPos(m.Pos())
	// The Nether, lit by its lava, asks only how bright it is.
	if _, block := w.Light(p); block > 0 && lv.Dimension != Nether {
		return false
	}
	raw := rawBrightness(w, p, lv.SkyDarken)
	if stormy(lv) {
		raw = rawBrightness(w, p, 10)
	}
	return raw < 8
}

// feet is the block position BDS's Mob check uses: the mob's x and z with
// the bottom of its box.
func feet(m Mob) path.Pos {
	v := m.Pos()
	v.Y = m.Box().Min.Y
	return floorPos(v)
}

// mobWhy is BDS's Mob spawn check, with the check that refused: Spawned, FailNoSpace, FailWrongBlock or
// FailMobCheck.
func mobWhy(w World, lv *Level, typ string, m Mob) Outcome {
	p := feet(m)
	if solidIn(w, m.Box()) && m.Obstructed() {
		return FailNoSpace
	}
	if !m.FireImmune() {
		if f := w.Block(below(p)).Flags; f&(FlagMagma|FlagCampfire) != 0 {
			return FailWrongBlock
		}
	}
	return pass(walkTarget(w, lv, typ, m, p) >= 0, FailMobCheck)
}

// walkWorld is the spawner's world as the walk target scores read it.
type walkWorld struct {
	w  World
	lv *Level
}

func (w walkWorld) Block(p path.Pos) behavior.Block {
	b := w.w.Block(p)
	return behavior.Block{Name: b.Name, Material: path.Material(b.Material)}
}

func (w walkWorld) Brightness(p path.Pos) float32 { return brightness(w.w, w.lv, p) }

// walkTarget is the mob's getWalkTargetValue at p (behavior.WalkTarget).
func walkTarget(w World, lv *Level, typ string, m Mob, p path.Pos) float32 {
	b := behavior.DefaultWalkBlocks()
	return behavior.WalkTarget(behavior.WalkKindOf(typ), &b, walkWorld{w, lv}, p, m.FireImmune())
}

// waterCheck matches BDS: the mob is moved down a random
// amount below the top of the water column, then needs water around it.
func waterCheck(w World, r Rand, m Mob) bool {
	pos := m.Pos()
	p := floorPos(pos)
	top := p.Y
	for w.Block(path.Pos{X: p.X, Y: top + 1, Z: p.Z}).Material == MaterialWater {
		top++
	}
	y := max(top-r.Int(4)-2, int32(pos.Y))
	m.SetPos(path.Vec3{X: float32(p.X), Y: float32(y), Z: float32(p.Z)})
	b := m.Box()
	if solidIn(w, b) || !materialIn(w, b, MaterialWater) {
		return false
	}
	return w.Block(path.Pos{X: p.X, Y: y, Z: p.Z}).Flags&FlagSource != 0
}

// solidIn reports whether a block that blocks motion and is not translucent
// overlaps b.
func solidIn(w World, b path.Box) bool {
	x0, x1 := ffloor(b.Min.X), fceil(b.Max.X)
	y0, y1 := ffloor(b.Min.Y), fceil(b.Max.Y)
	z0, z1 := ffloor(b.Min.Z), fceil(b.Max.Z)
	if x0 == x1 || y0 == y1 || z0 == z1 {
		return false
	}
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			for z := z0; z < z1; z++ {
				f := w.Block(path.Pos{X: x, Y: y, Z: z}).Flags
				if f&FlagTranslucent == 0 && f&FlagBlocksMotion != 0 {
					return true
				}
			}
		}
	}
	return false
}

// materialIn reports whether a block of material m is in the blocks b
// touches.
func materialIn(w World, b path.Box, m Material) bool {
	for x := ffloor(b.Min.X); x <= ffloor(b.Max.X); x++ {
		for y := ffloor(b.Min.Y); y <= ffloor(b.Max.Y); y++ {
			for z := ffloor(b.Min.Z); z <= ffloor(b.Max.Z); z++ {
				if w.Block(path.Pos{X: x, Y: y, Z: z}).Material == m {
					return true
				}
			}
		}
	}
	return false
}

func ffloor(f float32) int32 { return int32(math.Floor(float64(f))) }
func fceil(f float32) int32  { return int32(math.Ceil(float64(f))) }
