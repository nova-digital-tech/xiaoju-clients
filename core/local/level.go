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

// depth is how many plies the engine searches, 0 for a level not in Levels.
func (l Level) depth() int { return slices.Index(Levels[:], l) + 1 }
