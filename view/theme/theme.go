// Package theme holds the design values of 小J对弈: colours, text styles,
// spacing, corner radii and shadows.
//
// The values are in tokens_gen.go, generated from tokens.json. Do not edit
// that file by hand: change tokens.json and run `go generate ./view/theme`.
// tokens.json is a copy of the Design System's project/tokens.json, whose
// source is the visual spec (materials/design/ui/视觉V1.0.md in the workspace).
// The sizes of the board, which it does not have, are in board.go.
//
// UI code takes colours and sizes from this package and writes no literal
// colour or size of its own.
package theme

import "github.com/egoist/mygo/style"

//go:generate go run ./gen

// Family is a font family of the visual spec, by its key in tokens.json.
// Which registered font each one maps to is decided where fonts are loaded.
type Family string

// TextStyle is one step of the type scale. Size and LineHeight are in DIPs.
type TextStyle struct {
	Family     Family
	Size       float32
	LineHeight float32
	Weight     style.Weight
	Italic     bool
}

// Untinted leaves a picture drawn with it as it is; its alpha fades the picture.
var Untinted = style.RGBA(255, 255, 255, 1)
