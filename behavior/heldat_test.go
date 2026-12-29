package behavior

import "testing"

// TestGoalsMeasureToHeldPosition checks that a distance to a player counts from where its eyes are when it stands,
// and one to a mob from its feet: a pet beside its owner is nearer on the ground than its stop distance.
func TestGoalsMeasureToHeldPosition(t *testing.T) {
	w := &flatWorld{r: &seqRandom{}}
	pet := newMob(w, 1, Vec3{Y: 64}, "minecraft:wolf")
	const stop = 2
	for _, c := range []struct {
		away float32
		near bool
	}{{1.1, true}, {1.3, false}, {1.9, false}} {
		at := Vec3{X: c.away, Y: 64}
		owner := &ownerActor{fakeMob: newMob(w, 2, at, "minecraft:player")}
		if near := heldDist2(pet, owner) <= stop*stop; near != c.near {
			t.Errorf("a player %v blocks away is within %d: %v, want %v", c.away, stop, near, c.near)
		}
		if heldDist2(pet, newMob(w, 3, at, "minecraft:cow")) > stop*stop {
			t.Errorf("a cow %v blocks away is not within %d", c.away, stop)
		}
	}
}
