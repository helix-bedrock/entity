package spawn

import (
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/helix-data/blockname"
	files "github.com/helix-bedrock/helix-data/data/files"
	"github.com/helix-bedrock/helix-data/entityname"
	"github.com/helix-bedrock/helix-data/entitytable"

	"github.com/helix-bedrock/entity/path"
)

// flat is a flat plains world: stone below y 64, grass on 64, air above.
type flat struct {
	player path.Vec3
	mobs   []*fakeMob
	areas  []Area
	// sleepers are the players in the order they joined.
	sleepers []Sleeper
}

const ground = 64

func (f *flat) Block(p path.Pos) Block {
	switch {
	case p.Y < ground:
		return Block{Name: "minecraft:stone", Material: 3, Flags: FlagBlocksMotion | FlagSolid | FlagSolidBlocking}
	case p.Y == ground:
		return Block{Name: "minecraft:grass_block", Material: 1, Flags: FlagBlocksMotion | FlagSolid | FlagSolidBlocking | FlagGrass}
	}
	return Block{Name: "minecraft:air", Material: MaterialAir}
}
func (f *flat) Biome(path.Pos) uint32                       { return 0 }
func (f *flat) HeightRange() (int32, int32)                 { return -64, 320 }
func (f *flat) Loaded(path.Pos) bool                        { return true }
func (f *flat) TickedRecently(int32, int32) bool            { return true }
func (f *flat) InAncientCity(path.Pos) bool                 { return false }
func (f *flat) StructureSpawns(path.Pos) bool               { return false }
func (f *flat) SeesSky(p path.Pos) bool                     { return p.Y > ground }
func (f *flat) SeaLevel() int32                             { return ground + 1 }
func (f *flat) SpawnAreas(int32, int32) []Area              { return f.areas }
func (f *flat) MobEvent(string) bool                        { return true }
func (f *flat) PlayerInVillage(path.Pos, int32, int32) bool { return false }
func (f *flat) Light(p path.Pos) (uint8, uint8) {
	if p.Y > ground {
		return 15, 0
	}
	return 0, 0
}
func (f *flat) NearestPlayer(p path.Vec3, maxDist float32) (path.Vec3, bool) {
	dx, dy, dz := p.X-f.player.X, p.Y-f.player.Y, p.Z-f.player.Z
	return f.player, dx*dx+dy*dy+dz*dz <= maxDist*maxDist
}
func (f *flat) Mobs(minX, minZ, maxX, maxZ int32, fn func(string, bool)) {
	for _, m := range f.mobs {
		cx, cz := ffloor(m.pos.X)>>4, ffloor(m.pos.Z)>>4
		if cx >= minX && cx <= maxX && cz >= minZ && cz <= maxZ {
			fn(m.id, m.surface)
		}
	}
}
func (f *flat) EntitiesIn(path.Box) int { return 0 }
func (f *flat) MobsIn(b path.Box, id string) int {
	n := 0
	for _, m := range f.mobs {
		if o := m.Box(); m.id == id && o.Min.X <= b.Max.X && o.Max.X >= b.Min.X && o.Min.Y <= b.Max.Y && o.Max.Y >= b.Min.Y && o.Min.Z <= b.Max.Z && o.Max.Z >= b.Min.Z {
			n++
		}
	}
	return n
}
func (f *flat) Players(fn func(p Sleeper) bool) {
	for _, p := range f.sleepers {
		if !fn(p) {
			return
		}
	}
}
func (f *flat) NewMob(id string, pos path.Vec3, surface bool) Mob {
	return &fakeMob{w: f, id: id, pos: pos, surface: surface}
}

type fakeMob struct {
	w       *flat
	id      string
	pos     path.Vec3
	surface bool
	events  []string
}

func (m *fakeMob) Box() path.Box {
	return path.Box{Min: path.Vec3{X: m.pos.X - 0.45, Y: m.pos.Y, Z: m.pos.Z - 0.45},
		Max: path.Vec3{X: m.pos.X + 0.45, Y: m.pos.Y + 1.4, Z: m.pos.Z + 0.45}}
}
func (m *fakeMob) Obstructed() bool   { return solidIn(m.w, m.Box()) }
func (m *fakeMob) Pos() path.Vec3     { return m.pos }
func (m *fakeMob) SetPos(p path.Vec3) { m.pos = p }
func (m *fakeMob) FireImmune() bool   { return false }
func (m *fakeMob) Add()               { m.w.mobs = append(m.w.mobs, m) }
func (m *fakeMob) Event(name string)  { m.events = append(m.events, name) }
func (m *fakeMob) Persist()           {}

type pcg struct{ r *rand.Rand }

func (p pcg) Int(n int32) int32 { return p.r.Int32N(n) }
func (p pcg) Float() float32    { return p.r.Float32() }

func vanilla(t testing.TB) (*Rules, []BiomeInfo) {
	t.Helper()
	data, err := entitytable.Doc(entitytable.TableSpawnRules)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	biomes, err := LoadBiomes(files.Files(), "vanilla/biomes")
	if err != nil {
		t.Fatal(err)
	}
	plains, ok := biomes["plains"]
	if !ok {
		t.Fatal("no plains biome")
	}
	return rules, []BiomeInfo{plains}
}

func TestLoadVanilla(t *testing.T) {
	rules, _ := vanilla(t)
	if len(rules.All) < 90 {
		t.Fatalf("%d rule conditions, want at least 90", len(rules.All))
	}
	if p := rules.Pool("minecraft:zombie"); p != PoolMonster {
		t.Errorf("zombie pool %d, want monster", p)
	}
	if p := rules.Pool("minecraft:cow"); p != PoolAnimal {
		t.Errorf("cow pool %d, want animal", p)
	}
	patrols := 0
	for _, r := range rules.All {
		if r.VillageDistance == 0 {
			continue
		}
		if patrols++; r.VillageDistance != 48 || r.VillageBorder != 32 {
			t.Errorf("a patrol keeps %d blocks from players within %d of a village", r.VillageDistance, r.VillageBorder)
		}
	}
	if patrols == 0 {
		t.Error("no patrol")
	}
	// The frostbite is built on BDS's zombie class, so it spawns as a monster.
	if p := rules.Pool("minecraft:frostbite"); p != PoolMonster || classOf("minecraft:frostbite") != classMonster {
		t.Errorf("frostbite pool %d class %d, want a monster", p, classOf("minecraft:frostbite"))
	}
}

func TestFindFloor(t *testing.T) {
	w := &flat{}
	p := path.Pos{X: 3, Y: 320, Z: 5}
	if !findFloor(w, &p, true, -64) || p.Y != ground {
		t.Fatalf("surface floor %v, want y %d", p, ground)
	}
	if findFloor(w, &p, false, -64) {
		t.Fatalf("found a cave floor at %v in solid stone", p)
	}
}

// run ticks chunk (0, 0) until mobs spawn or the tries run out.
func run(t *testing.T, lv *Level) *flat {
	t.Helper()
	rules, biomes := vanilla(t)
	s := New(rules, biomes).NewState()
	w := &flat{player: path.Vec3{X: 8, Y: ground + 1, Z: 60}}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	for range 200000 {
		s.TickChunk(w, lv, r, 0, 0)
	}
	return w
}

func TestAnimalsByDay(t *testing.T) {
	w := run(t, &Level{MobSpawning: true, TickRange: 5, Difficulty: 2, Time: 1000, DayTime: 6000})
	if len(w.mobs) == 0 {
		t.Fatal("nothing spawned")
	}
	animals := 0
	for _, m := range w.mobs {
		if isMonster(classOf(m.id)) {
			t.Errorf("monster %s spawned in daylight", m.id)
		}
		if classOf(m.id) == classAnimal {
			animals++
		}
		if ffloor(m.pos.Y) != ground+1 {
			t.Errorf("%s spawned at y %v, want on the grass", m.id, m.pos.Y)
		}
	}
	// The surface animal cap is 4 in the 9×9 chunks around.
	if animals > 4 {
		t.Errorf("%d animals, cap is 4", animals)
	}
}

func TestMonstersAtNight(t *testing.T) {
	w := run(t, &Level{MobSpawning: true, TickRange: 5, Difficulty: 2, Time: 1000, DayTime: 18000, SkyDarken: 11})
	monsters := 0
	for _, m := range w.mobs {
		if classOf(m.id) == classAnimal {
			t.Errorf("animal %s spawned in the dark", m.id)
		}
		if isMonster(classOf(m.id)) {
			monsters++
		}
	}
	if monsters == 0 || monsters > 8 {
		t.Fatalf("%d monsters, want 1 to the surface cap of 8", monsters)
	}
}

func TestPeacefulNoMonsters(t *testing.T) {
	w := run(t, &Level{MobSpawning: true, TickRange: 5, Difficulty: 0, Time: 1000, DayTime: 18000, SkyDarken: 11})
	for _, m := range w.mobs {
		if isMonster(classOf(m.id)) {
			t.Fatalf("monster %s on peaceful", m.id)
		}
	}
}

func BenchmarkTickChunk(b *testing.B) {
	rules, biomes := vanilla(b)
	s := New(rules, biomes).NewState()
	w := &flat{player: path.Vec3{X: 8, Y: ground + 1, Z: 60}}
	lv := &Level{MobSpawning: true, TickRange: 5, Difficulty: 2, Time: 1000, DayTime: 18000, SkyDarken: 11}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	for range 100000 {
		s.TickChunk(w, lv, r, 0, 0)
	}
	b.ReportAllocs()
	for b.Loop() {
		s.TickChunk(w, lv, r, 0, 0)
	}
}

// TestOutpostAreaSpawns runs a chunk holding an outpost area in daylight: pillagers spawn at
// the area's middle column, on the block corner, and stop at the cap of 7, as in BDS.
func TestOutpostAreaSpawns(t *testing.T) {
	rules, biomes := vanilla(t)
	s := New(rules, biomes).NewState()
	w := &flat{player: path.Vec3{X: 8, Y: ground + 1, Z: 40},
		areas: []Area{{MinX: 0, MinY: ground - 2, MinZ: 0, MaxX: 15, MaxY: ground + 20, MaxZ: 15, Type: AreaOutpost}}}
	lv := &Level{MobSpawning: true, TickRange: 4, Difficulty: 2, Time: 1000, DayTime: 6000}
	r := pcg{rand.New(rand.NewPCG(3, 4))}
	for range 100000 {
		s.TickChunk(w, lv, r, 0, 0)
	}
	var pillagers int
	for _, m := range w.mobs {
		if m.id != "minecraft:pillager" {
			continue
		}
		pillagers++
		if m.pos != (path.Vec3{X: 8, Y: ground + 1, Z: 8}) {
			t.Fatalf("pillager at %v, want the corner of block 8, %d, 8", m.pos, ground+1)
		}
	}
	if pillagers == 0 || pillagers > 7 {
		t.Fatalf("%d pillagers, want 1 to the cap of 7", pillagers)
	}
}

// TestFlatSlimes: a flat world keeps one slime in four, any other world all of them.
func TestFlatSlimes(t *testing.T) {
	f := &flat{}
	r := pcg{rand.New(rand.NewPCG(1, 2))}
	const tries = 4000
	for _, isFlat := range []bool{false, true} {
		n, lv := 0, &Level{Difficulty: 2, Flat: isFlat}
		for range tries {
			if checkWhy(f, lv, r, entityname.Slime, f.NewMob(entityname.Slime, path.Vec3{X: .5, Y: ground + 1, Z: .5}, true)) == Spawned {
				n++
			}
		}
		if lo, hi := tries/5, tries*3/10; !isFlat && n != tries || isFlat && (n < lo || n > hi) {
			t.Errorf("flat %v: %d of %d slimes spawned", isFlat, n, tries)
		}
	}
}

// TestRenameBlocks: zombie horses come on grass, which their rule calls by its old name.
func TestRenameBlocks(t *testing.T) {
	rules, _ := vanilla(t)
	rules.RenameBlocks(func(name string) []string {
		if name == "minecraft:grass" {
			return []string{blockname.GrassBlock}
		}
		return []string{name}
	})
	for _, rule := range rules.All {
		if rule.Identifier == entityname.ZombieHorse && !contains(rule.OnBlocks, blockname.GrassBlock) {
			t.Errorf("zombie horses spawn on %v, want the grass block", rule.OnBlocks)
		}
	}
}
