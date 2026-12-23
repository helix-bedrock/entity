package spawn

import (
	"github.com/helix-bedrock/entity/path"
)

// Phantoms and the players without sleep, as BDS checks them: the natural spawner's phantom goes
// above a player who has not slept, wherever the spawner put it.
const (
	// hauntReach is how far from where the spawner put the phantom the player may be.
	hauntReach = 100
	// hauntSide is how far beside the player the phantom may appear, on x and z.
	hauntSide = 10
	// hauntUp is the least it appears above the player, and hauntUpMore how many heights there are
	// from there.
	hauntUp, hauntUpMore = 20, 15
	// hauntRoom is the box around the new place, by its half size, in which hauntMost phantoms keep
	// another out.
	hauntRoom = 48
	hauntMost = 5
	// openSky is the sky light of a place that sees the sky.
	openSky = 15
)

// haunt looks for the player a phantom comes for and moves the phantom above it. It asks the
// players in the order they joined and ends at the first the phantom cannot come for, as BDS does:
// after it nobody is asked. The last one it can come for has it. Spawned when it has a place.
func haunt(w World, lv *Level, r Rand, typ string, m Mob) Outcome {
	o := FailMobCheck
	w.Players(func(p Sleeper) bool {
		at, ok := hauntAt(w, r, typ, m.Pos(), p)
		if !ok {
			return false
		}
		m.SetPos(at)
		o = monsterWhy(w, lv, typ, classPhantom, m)
		return o == Spawned
	})
	return o
}

// hauntAt is where a phantom at from may come for p, false when it may not: under a roof, too far
// away, asleep not long ago (the longer ago, the likelier), or with too many phantoms there.
func hauntAt(w World, r Rand, typ string, from path.Vec3, p Sleeper) (path.Vec3, bool) {
	if p.Insomnia <= 0 {
		return path.Vec3{}, false
	}
	if sky, _ := w.Light(floorPos(p.Pos)); sky < openSky {
		return path.Vec3{}, false
	}
	dx, dy, dz := p.Pos.X-from.X, p.Pos.Y-from.Y, p.Pos.Z-from.Z
	if dx*dx+dy*dy+dz*dz >= hauntReach*hauntReach || r.Int(max(p.SinceRest, 1)) < p.Insomnia {
		return path.Vec3{}, false
	}
	x, y, z := r.Int(2*hauntSide+1)-hauntSide, r.Int(hauntUpMore)+hauntUp, r.Int(2*hauntSide+1)-hauntSide
	b := floorPos(path.Vec3{X: p.Pos.X + float32(x), Y: p.Pos.Y + float32(y), Z: p.Pos.Z + float32(z)})
	if !w.Loaded(b) {
		// Helix's own rule: a place the caller does not hold gets no mob.
		return path.Vec3{}, false
	}
	at := path.Vec3{X: float32(b.X), Y: float32(b.Y), Z: float32(b.Z)}
	room := path.Box{
		Min: path.Vec3{X: at.X - hauntRoom, Y: at.Y - hauntRoom, Z: at.Z - hauntRoom},
		Max: path.Vec3{X: at.X + hauntRoom, Y: at.Y + hauntRoom, Z: at.Z + hauntRoom},
	}
	return at, w.MobsIn(room, typ) < hauntMost
}
