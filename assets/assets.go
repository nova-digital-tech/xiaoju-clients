// Package assets embeds the images and the fonts of the UI, copies of the
// originals in the workspace's materials/design/ui/assets.
//
// The pictures are smaller than the originals: three times the largest size
// they show at is enough. Made with sips from the originals:
//
//	sips -Z 288 logo/png/logo-square-512.png   (shows at 92)
//	sips -Z 352 -s formatOptions 85 avatar-*.jpg   (shows at up to 110)
//
// bg-game-pavilion.jpg is the original; bg-game-qingxi.jpg keeps its size and
// is encoded again:
//
//	sips -s format jpeg -s formatOptions 70 bg-game-qingxi.jpg
//
// Make them again from the originals when a picture is shown larger.
//
// 楷体 is LXGW WenKai. Its licence keeps that name from a changed copy packaged
// in an app, so the copies here carry the name XJ Kai, in the file and in the
// font's name table; the glyphs are unchanged. Rename again when replacing them.
package assets

import _ "embed"

var (
	//go:embed avatar-m.jpg
	AvatarM []byte
	//go:embed avatar-f.jpg
	AvatarF []byte
	//go:embed avatar-guest.jpg
	AvatarGuest []byte
	//go:embed avatar-bot.jpg
	AvatarBot []byte
	//go:embed bg-game-pavilion.jpg
	ScenePavilion []byte
	//go:embed bg-game-qingxi.jpg
	SceneQingxi []byte
	//go:embed logo/png/logo-square-512.png
	Logo []byte
	//go:embed logo/svg/wordmark.svg
	Wordmark []byte
	// The official marks of WeChat and QQ, shown as they are (visual spec 3.6).
	//go:embed wechat-symbol-pc.png
	WeChatSymbol []byte
	//go:embed qq-symbol.png
	QQSymbol []byte

	//go:embed fonts/NotoSerifSC-subset.woff2
	Song []byte // 400 to 700, variable
	//go:embed fonts/XJKai-Regular-subset.woff2
	KaiRegular []byte
	//go:embed fonts/XJKai-Medium-subset.woff2
	KaiMedium []byte
)
