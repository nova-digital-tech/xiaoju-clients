// Package assets embeds the images and the fonts of the UI, copies of the
// originals in the workspace's materials/design/ui/assets.
//
// The pictures are smaller than the originals: three times the largest size
// they show at is enough. Made with sips from the originals:
//
//	sips -Z 288 logo/png/logo-square-512.png   (shows at 92)
//	sips -Z 352 -s formatOptions 85 avatar-*.jpg   (shows at up to 110)
//
// scene-*.svg are the scenes over the ways to play with a friend (scene-wifi also
// that of the guide), drawn by the visual draft's scenery() and written out by its code.
//
// mode-*.svg are the three ink pictures of the cards that choose a way to play
// (对战模式卡 D), written out by the visual draft's modeIllustration() on its
// 220 by 150 field, coordinates rounded to two decimals; the three characters
// of mode-board.svg ask for the app's own 楷体 first.
//
// bg-game-*.jpg are the originals at their full size, compressed without loss.
//
// bg-preview-*.jpg are the middle of the upright bg-game-*.jpg for the small
// preview of a skin in the settings (120 by 65), at three times that width and
// with room above and below, so that the settings decode 360 by 320 pixels and
// not a whole scene. Made from the pictures here, which stay as they are:
//
//	sips --resampleWidth 360 -s format png bg-game-pavilion.jpg --out p.png
//	sips -c 320 360 p.png
//	sips -s format jpeg -s formatOptions 90 p.png --out bg-preview-pavilion.jpg
//
// Make them again when a scene changes or the preview grows.
//
// bg-low-*.jpg are the bg-game-*.jpg whole at a quarter of their width, for
// the frames a page draws while its scene is still being decoded:
//
//	sips --resampleWidth 216 -s format jpeg -s formatOptions 80 bg-game-pavilion.jpg --out bg-low-pavilion.jpg
//
// (215 for chunxiao, 396 for chunxiao-wide.) Make them again when a scene changes.
//
// Make them again from the originals when a picture is shown larger.
//
// sounds/knock.wav is a piece set down on a wooden board, recorded by the Lead
// (IMG_1251.MOV at 8.895 s, 2026-12-18): 120 ms from 3 ms before the hit,
// 400 Hz and below raised by 6 dB (a low shelf), a 1 ms fade-in, a fade-out
// from 40 ms that takes the room's echo away, peak at 80%, then 24 kHz mono.
//
// sounds/countdown.wav is the tick of a user's last ten seconds: a wooden fish
// (木鱼), synthesized, 0.16 s, 44.1 kHz mono (design: ui/assets/sounds/countdown-muyu.wav).
//
// sounds/move-refused.ogg is heard when the piece picked is told to go where
// it cannot: a short dull knock, synthesized, 0.12 s, 44.1 kHz mono (design:
// ui/assets/sounds/move-refused.ogg).
//
// voice/ holds the calls of moves (棋子语音), one line per piece, motion and,
// where Black's piece has a name of its own, colour; check.ogg says 将军, checkmate.ogg 绝杀,
// stalemate.ogg 困毙.
// Each line is brought to a mean of -20 dB, 将军, 绝杀 and 困毙 to -17 dB. check and the six
// king-* lines are joined from characters said alone (江 + 军,
// 平 / 上 / 下 + 匠 or 帅, 25 or 20 ms apart; 帅 said slowly): said together,
// the voice dropped the -ng of jiāng and flattened the falling tones of jiàng
// and shuài.
// The lines are Ogg Vorbis, mono at 48 kbit/s (oggenc -b 48; these, made at
// 16 kHz, stay at 16 kHz); a WAV would also do, never both for one name. A
// recording replaces a line by its name: keep the 48 kHz WAV master in the
// workspace's materials/, encode it with oggenc --resample 24000 -b 48 (mono)
// and put the .ogg here; view's tests check every line.
// shortcut: the B2 calls use macOS's Mandarin Reed voice for development, and
// 绝杀 and 困毙 its Tingting (say -r 190); replace them with licensed recordings under the same names before release.
//
// The fonts are subsets made by scripts/font_subset.go from the originals:
// 宋体 is Noto Serif SC, 楷体 is LXGW WenKai. Its licence keeps that name from
// a changed copy packaged in an app, so the script names the copies XJ Kai, in
// the file and in the font's name table; the glyphs are unchanged.
package assets

import "embed"

var (
	//go:embed avatar-m.jpg
	AvatarM []byte
	//go:embed avatar-f.jpg
	AvatarF []byte
	//go:embed avatar-k.jpg
	AvatarK []byte
	//go:embed avatar-bot.jpg
	AvatarBot []byte
	//go:embed bg-game-pavilion.jpg
	ScenePavilion []byte
	//go:embed bg-game-chunxiao.jpg
	SceneChunxiao []byte
	//go:embed bg-game-chunxiao-wide.jpg
	SceneChunxiaoWide []byte // for a window of three columns
	//go:embed bg-preview-pavilion.jpg
	PreviewPavilion []byte // the middle of ScenePavilion, small, for the settings
	//go:embed bg-preview-chunxiao.jpg
	PreviewChunxiao []byte
	//go:embed bg-low-pavilion.jpg
	RoughPavilion []byte // ScenePavilion at a quarter of its size, shown while that is decoded
	//go:embed bg-low-chunxiao.jpg
	RoughChunxiao []byte
	//go:embed bg-low-chunxiao-wide.jpg
	RoughChunxiaoWide []byte
	//go:embed scene-online.svg
	SceneOnline []byte
	//go:embed scene-wifi.svg
	SceneWifi []byte
	//go:embed mode-pavilion.svg
	ModePavilion []byte
	//go:embed mode-bamboo.svg
	ModeBamboo []byte
	//go:embed mode-board.svg
	ModeBoard []byte
	//go:embed logo/png/logo-square-512.png
	Logo []byte
	//go:embed logo/svg/wordmark.svg
	Wordmark []byte
	// A saved game with moves, and one that is only a position, from the
	// visual draft (bookGlyph).
	//go:embed book.svg
	Book []byte
	//go:embed book-start.svg
	BookStart []byte
	//go:embed sounds/knock.wav
	Knock []byte // the move sound, a WAV file
	//go:embed sounds/countdown.wav
	Countdown []byte // the tick of the last seconds, a WAV file
	//go:embed sounds/move-refused.ogg
	Refused []byte // a move refused, an Ogg Vorbis file
	//go:embed voice
	Voices embed.FS // the calls of moves, Ogg Vorbis (or WAV) files named as view.voiceFile says
	// The official marks of WeChat and QQ, shown as they are (visual spec 3.6).
	//go:embed wechat-symbol-pc.png
	WeChatSymbol []byte
	//go:embed qq-symbol.png
	QQSymbol []byte

	//go:embed fonts/NotoSerifSC-subset.ttf
	Song []byte // 200 to 900, variable
	//go:embed fonts/XJKai-Regular-subset.ttf
	KaiRegular []byte
	//go:embed fonts/XJKai-Medium-subset.ttf
	KaiMedium []byte
)
