// Package assets embeds the images the UI shows, copies of the originals in
// the workspace's materials/design/ui/assets.
package assets

import _ "embed"

var (
	//go:embed avatar-m.jpg
	AvatarM []byte
	//go:embed avatar-f.jpg
	AvatarF []byte
	//go:embed avatar-guest.jpg
	AvatarGuest []byte
	//go:embed logo/png/logo-square-512.png
	Logo []byte
	//go:embed logo/svg/wordmark.svg
	Wordmark []byte
)
