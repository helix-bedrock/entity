package spawn

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/helix-bedrock/helix-data/entityname"

	"github.com/helix-bedrock/entity/path"
)

// TestPhantomComesForTheSleepless checks who a natural phantom comes for and where it appears.
func TestPhantomComesForTheSleepless(t *testing.T) {
	const days = 72000
	awake := func(x, y float32) Sleeper {
		return Sleeper{Pos: path.Vec3{X: x, Y: y}, SinceRest: math.MaxInt32, Insomnia: days}
	}
	out, rested, roofed := awake(50, ground+2.6), awake(50, ground+2.6), awake(50, ground-10)
	rested.SinceRest = days
	never := out
	never.Insomnia = 0
	phantoms := func(n int, x float32) (list []*fakeMob) {
		for range n {
			list = append(list, &fakeMob{id: entityname.Phantom, pos: path.Vec3{X: x, Y: ground + 30}})
		}
		return list
	}
	for name, c := range map[string]struct {
		players []Sleeper
		mobs    []*fakeMob
		// at is the player it comes for, -1 for none.
		at int
	}{
		"nobody":            {nil, nil, -1},
		"awake":             {[]Sleeper{out}, nil, 0},
		"slept":             {[]Sleeper{rested}, nil, -1},
		"no insomnia":       {[]Sleeper{never}, nil, -1},
		"under a roof":      {[]Sleeper{roofed}, nil, -1},
		"far":               {[]Sleeper{awake(101, ground+2.6)}, nil, -1},
		"behind a sleeper":  {[]Sleeper{rested, out}, nil, -1},
		"before a sleeper":  {[]Sleeper{out, rested}, nil, 0},
		"the last of two":   {[]Sleeper{out, awake(-20, ground+2.6)}, nil, 1},
		"four phantoms":     {[]Sleeper{out}, phantoms(4, 50), 0},
		"five phantoms":     {[]Sleeper{out}, phantoms(5, 50), -1},
		"five far phantoms": {[]Sleeper{out}, phantoms(5, 150), 0},
	} {
		t.Run(name, func(t *testing.T) {
			r := pcg{rand.New(rand.NewPCG(1, 2))}
			for range 200 {
				w := &flat{sleepers: c.players, mobs: c.mobs}
				m := &fakeMob{w: w, id: entityname.Phantom, pos: path.Vec3{Y: ground + 1}}
				why := checkWhy(w, &Level{SkyDarken: 11}, r, m.id, m)
				got := why == Spawned
				if got != (c.at >= 0) {
					t.Fatalf("answer %v at %v", why, m.pos)
				}
				if !got {
					continue
				}
				p := c.players[c.at].Pos
				if dx, dy, dz := m.pos.X-p.X, m.pos.Y-p.Y, m.pos.Z-p.Z; max(dx, -dx) > 11 || max(dz, -dz) > 11 || dy < 19 || dy > 34 {
					t.Fatalf("appears at %v for the player at %v", m.pos, p)
				}
			}
		})
	}
	// A monster spawner's phantom needs nobody awake.
	w := &flat{}
	m := &fakeMob{w: w, id: entityname.Phantom, pos: path.Vec3{Y: ground + 1}}
	if !CheckSpawnRules(w, &Level{SkyDarken: 11}, pcg{rand.New(rand.NewPCG(1, 2))}, m.id, m) {
		t.Error("a monster spawner makes no phantom")
	}
}
