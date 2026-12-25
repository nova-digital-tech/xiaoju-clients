package local

import "slices"

// Level is the id of a strength of the computer. The UI has the names.
type Level string

const (
	LevelNovice   Level = "novice"   // 入门
	LevelBeginner Level = "beginner" // 初级
	LevelMedium   Level = "medium"   // 中级
	LevelAdvanced Level = "advanced" // 高级
)

// Levels are the levels the user picks from, the weakest first. The engine
// searches as many plies as the level's place in the list, from 1.
var Levels = [...]Level{LevelNovice, LevelBeginner, LevelMedium, LevelAdvanced}

// BaseMs and MoveLimitMs are the times a game may have besides none at all; a
// move limit of 0 is none. They are the ones a friend room has on the server
// (xiaoju, driver/room), kept here so that they need no network.
var (
	BaseMs      = [...]int64{300_000, 600_000, 900_000}
	MoveLimitMs = [...]int64{0, 30_000, 60_000}
)

// depth is how many plies the engine searches, 0 for a level not in Levels.
func (l Level) depth() int { return slices.Index(Levels[:], l) + 1 }
