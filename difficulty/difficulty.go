// Package difficulty is a world's difficulty and how the game's files write it.
package difficulty

import "slices"

// Level is a difficulty, by the number the game saves and sends.
type Level uint8

// The difficulties.
const (
	// Peaceful has no monsters.
	Peaceful Level = iota
	// Easy has monsters that do less damage.
	Easy
	// Normal is the middle one.
	Normal
	// Hard has monsters that do more damage.
	Hard
)

// levelNames are the names the game's files use, by level.
var levelNames = [...]string{"peaceful", "easy", "normal", "hard"}

// Names returns the names of the difficulties, by number.
func Names() []string { return slices.Clone(levelNames[:]) }

// Parse returns the difficulty with a name; false for any other word.
func Parse(name string) (Level, bool) {
	i := slices.Index(levelNames[:], name)
	return Level(max(i, 0)), i >= 0 //nolint:gosec // 0 to 3
}

// String returns the name the game's files use.
func (l Level) String() string {
	if int(l) < len(levelNames) {
		return levelNames[l]
	}
	return "unknown"
}
