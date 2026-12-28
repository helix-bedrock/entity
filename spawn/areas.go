package spawn

import (
	"math"

	"github.com/helix-bedrock/entity/eventname"
	"github.com/helix-bedrock/helix-data/entityname"

	"github.com/helix-bedrock/entity/path"
)

// Structure spawn areas: boxes some structures leave in the chunks they cover, where the
// spawner keeps spawning the structure's own mobs (BDS's hardcoded spawn areas). Killing
// the mobs does not empty an area. Read from BDS 1.21.3; the numbers were not found in
// 1.26.70's code, which saves the boxes no longer, so the engine rebuilds them from the
// structure when a chunk loads (World.SpawnAreas).

// AreaType is the structure a spawn area belongs to, numbered as BDS numbers it.
type AreaType uint8

// The area types BDS uses.
const (
	// AreaFortress is a nether fortress piece.
	AreaFortress AreaType = 1
	// AreaSwampHut is a swamp hut.
	AreaSwampHut AreaType = 2
	// AreaMonument is an ocean monument piece.
	AreaMonument AreaType = 3
	// AreaOutpost is a pillager outpost's watchtower.
	AreaOutpost AreaType = 5
)

// Area is one structure spawn area of a chunk: a box in block coordinates, both corners
// inside, clipped to the chunk.
type Area struct {
	// MinX, MinY, MinZ is the lowest corner.
	MinX, MinY, MinZ int32
	// MaxX, MaxY, MaxZ is the highest corner.
	MaxX, MaxY, MaxZ int32
	// Type is the structure the area belongs to.
	Type AreaType
}

// AreaMob is one mob an area type may spawn.
type AreaMob struct {
	// Rule holds the mob's identifier, pool, herd size (one Herds entry, its Event run on
	// every mob of the herd), whether it spawns under water, whether it counts among the
	// surface's mobs or those underground (Surface), wherever it comes, and the player
	// distances the position check uses (BDS: 24 to 128, capped at 44 at a tick range of 4).
	Rule Rule
	// Weight is the mob's share of the area's weighted pick.
	Weight int32
	// Cap is the most mobs of this identifier on the rule's side, surface or underground,
	// counted in the 9×9 chunks around the ticking chunk, for an area to add more; 0 is no
	// cap of its own.
	Cap int32
	// WeatherBrightness, when on, refuses the spawn in a thunderstorm (rain times thunder
	// above 0.9) unless the ground's brightness less WeatherDarken is within
	// Rule.BrightnessMin..Rule.BrightnessMax. In any other weather the area spawn sees a
	// brightness of 0, so the range always passes.
	WeatherBrightness bool
	// WeatherDarken is what a thunderstorm takes from the brightness. BDS: 10.
	WeatherDarken int32
}

// AreaSpawn is how one area type spawns.
type AreaSpawn struct {
	// Mobs is the weighted list.
	Mobs []AreaMob
	// Drop is how far under the area's top the ground search starts. BDS: 3 for swamp
	// huts and outposts, 0 otherwise.
	Drop int32
}

// AreaSpawns is every area type's spawning, by type.
type AreaSpawns map[AreaType]AreaSpawn

// areaRule is a rule for an area mob with BDS's hardcoded settings.
func areaRule(id string, pool Pool, herdMin, herdMax int32, event string, underwater, surface bool) Rule {
	r := defaultRule(id, pool)
	r.Surface, r.Underground = surface, !surface
	r.Herds = []Herd{{Min: herdMin, Max: herdMax, Event: event}}
	r.Underwater = underwater
	r.BrightnessMax = 8
	return r
}

// DefaultAreaSpawns is the vanilla structure spawning: the fortress's blazes, zombified
// piglins, magma cubes, skeletons and wither skeletons; the swamp hut's witches; the
// monument's guardians; the outpost's pillagers and captains (half each), at most 7
// pillagers and 1 captain around.
func DefaultAreaSpawns() AreaSpawns {
	// A fortress picks each of its kinds as often as the others.
	fortress := func(id string) AreaMob {
		r := areaRule(id, PoolMonster, 2, 3, "", false, false)
		r.BrightnessMax = 15
		return AreaMob{Rule: r, Weight: 1}
	}
	return AreaSpawns{
		AreaFortress: {Mobs: []AreaMob{
			fortress(entityname.Blaze),
			fortress(entityname.ZombiePigman),
			fortress(entityname.MagmaCube),
			fortress(entityname.Skeleton),
			fortress(entityname.WitherSkeleton),
		}},
		AreaSwampHut: {Drop: 3, Mobs: []AreaMob{{
			Rule: areaRule(entityname.Witch, PoolMonster, 1, 1, "", false, true), Weight: 1,
			WeatherBrightness: true, WeatherDarken: 10,
		}}},
		AreaMonument: {Mobs: []AreaMob{{
			Rule: areaRule(entityname.Guardian, PoolMonster, 2, 4, "", true, false), Weight: 1, Cap: 40,
		}}},
		AreaOutpost: {Drop: 3, Mobs: []AreaMob{
			{Rule: areaRule(entityname.Pillager, PoolPillager, 1, 2, "", false, true), Weight: 1, Cap: 7},
			{Rule: areaRule(entityname.Pillager, PoolPillager, 1, 1, eventname.SpawnAsIllagerCaptain, false, true), Weight: 1, Cap: 1},
		}},
	}
}

// AreaSpawns returns the structure spawning in use.
func (s *Spawner) AreaSpawns() AreaSpawns {
	if a := s.areas.Load(); a != nil {
		return *a
	}
	return nil
}

// SetAreaSpawns replaces the structure spawning; nil turns it off. Safe while spawning
// runs: each tick reads the set in use when it starts.
func (s *Spawner) SetAreaSpawns(a AreaSpawns) { s.areas.Store(&a) }

// structureSpawn is the structure step of a chunk's tick, after its normal clusters: up to
// half the chunk's areas (at least one), each picked at random, try to spawn at their
// middle column. The first try whose spot is refused ends the step. x and z are the tick's
// random column, whose water every area goes by.
func (s *State) structureSpawn(w World, lv *Level, r Rand, cx, cz, x, z int32) {
	areas := w.SpawnAreas(cx, cz)
	n := int32(len(areas))
	if n == 0 {
		return
	}
	spawns := s.AreaSpawns()
	minY, maxY := w.HeightRange()
	top := path.Pos{X: x, Y: maxY, Z: z}
	findFloor(w, &top, false, minY)
	water := w.Block(path.Pos{X: x, Y: top.Y + 1, Z: z}).Material == MaterialWater &&
		w.Block(path.Pos{X: x, Y: top.Y + 2, Z: z}).Material == MaterialWater
	for range max(1, n/2) {
		a := &areas[r.Int(n)]
		as, ok := spawns[a.Type]
		if !ok {
			continue
		}
		p := path.Pos{X: a.MinX + (a.MaxX-a.MinX+1)/2, Y: a.MaxY - as.Drop, Z: a.MinZ + (a.MaxZ-a.MinZ+1)/2}
		if !areaGround(w, &p, water, minY) {
			continue
		}
		if !s.areaSpawn(w, lv, r, a, &as, p) {
			return
		}
	}
}

// areaGround moves p down to the ground an area mob stands on: the first block a mob may
// stand on, or, when the tick's column is under water, the block under the first two of
// water (BDS's search as read; a guardian then spawns in the upper of them).
func areaGround(w World, p *path.Pos, water bool, minY int32) bool {
	if !water {
		return findFloor(w, p, false, minY)
	}
	for ; p.Y > minY; p.Y-- {
		if w.Block(*p).Material == MaterialWater && w.Block(path.Pos{X: p.X, Y: p.Y + 1, Z: p.Z}).Material == MaterialWater {
			p.Y--
			return true
		}
	}
	return false
}

// areaSpawn spawns one herd of a's mobs standing on ground. It reports whether the chunk's next
// area may try: not after a refused spot, but after one outside the area or a full cap.
func (s *State) areaSpawn(w World, lv *Level, r Rand, a *Area, as *AreaSpawn, ground path.Pos) bool {
	if ground.Y < a.MinY || w.Block(ground).Material == MaterialAir || len(as.Mobs) == 0 {
		return true
	}
	var total int32
	for i := range as.Mobs {
		total += as.Mobs[i].Weight
	}
	var m *AreaMob
	if total > 0 {
		roll := r.Int(total)
		for i := range as.Mobs {
			if roll -= as.Mobs[i].Weight; roll < 0 {
				m = &as.Mobs[i]
				break
			}
		}
	}
	if m == nil {
		return true
	}
	rule := &m.Rule
	herd := Herd{Min: 1, Max: 1}
	if k := int32(len(rule.Herds)); k > 0 {
		herd = rule.Herds[r.Int(k)]
	}
	f := r.Float()
	n := herd.Min + int32(math.Round(float64(f*f*float32(herd.Max-herd.Min))))
	if m.WeatherBrightness && stormy(lv) {
		b := rawBrightness(w, ground, lv.SkyDarken) - m.WeatherDarken
		if b < rule.BrightnessMin || b > rule.BrightnessMax {
			s.trackUp(ground, rule.Identifier, FailBright)
			return false
		}
	}
	up := path.Pos{X: ground.X, Y: ground.Y + 1, Z: ground.Z}
	if n <= 0 {
		s.track(up, rule.Identifier, FailDensity)
		return false
	}
	if o := s.placement(w, lv, rule, up); o != Spawned {
		s.track(up, rule.Identifier, o)
		return false
	}
	// The rule says on which side its mobs count, not the tick's column: a fortress lies under
	// the Nether's roof, whose surface holds no monsters.
	si := surfaceIndex(rule.Surface)
	if m.Cap > 0 {
		n = min(n, m.Cap-s.density[si][rule.Identifier])
	}
	if s.herdTotal+n >= maxHerdTotal+1 {
		n = max(maxHerdTotal-s.herdTotal, 0)
	}
	if n <= 0 {
		s.track(up, rule.Identifier, FailDensity)
	}
	// Every mob of the herd stands on the block's corner, as BDS builds the position from
	// the block's coordinates.
	pos := path.Vec3{X: float32(up.X), Y: float32(up.Y), Z: float32(up.Z)}
	for ; n > 0; n-- {
		if !s.areaCapOK(lv, rule, si) {
			s.track(up, rule.Identifier, FailMobCap)
			continue
		}
		mob := w.NewMob(rule.Identifier, pos, rule.Surface)
		if mob == nil {
			s.track(up, rule.Identifier, FailNoMob)
			continue
		}
		if o := checkWhy(w, lv, r, rule.Identifier, mob); o != Spawned {
			s.track(up, rule.Identifier, o)
			continue
		}
		mob.Add()
		s.track(up, rule.Identifier, Spawned)
		if herd.Event != "" {
			mob.Event(herd.Event)
		}
		if p := s.rules.Pool(rule.Identifier); p != PoolNone {
			s.counts[si][p]++
		}
		s.density[si][rule.Identifier]++
		s.herdTotal++
	}
	return true
}

// areaCapOK is the pool cap as the area spawn applies it: one more than a cluster may
// reach.
func (s *State) areaCapOK(lv *Level, rule *Rule, si int) bool {
	if rule.Pool == PoolNone || int(lv.Dimension) >= len(caps) {
		return false
	}
	return s.counts[si][rule.Pool] < caps[lv.Dimension][si][rule.Pool]+1
}
