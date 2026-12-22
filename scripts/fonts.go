package scripts

// The characters the packaged fonts hold, and the TrueType subsetter that
// font_subset.go runs and fonts_test.go checks with.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// notation is every character of a move in Chinese notation (xiaoju-core's
// rules.Position.Notation), in both scripts.
const notation = "帅仕相马车炮兵将士象卒帥傌俥將馬車砲进退平進前中后後一二三四五六七八九十"

// Charset is what the packaged fonts hold, from the repository at root: the
// printable ASCII (numbers and names the app formats), every character of the
// three catalogs in locales/, and those of the string literals in the UI's
// code under view/, which hold the pieces, the river and the files' numbers
// the board draws, and those of move notation. Characters users type are not in it: the system's font
// draws them.
func Charset(root string) ([]rune, error) {
	set := map[rune]bool{}
	for r := rune(0x20); r < 0x7f; r++ {
		set[r] = true
	}
	add := func(s string) {
		for _, r := range s {
			if r >= 0x20 && r != 0x7f {
				set[r] = true
			}
		}
	}
	cats, err := catalogText(filepath.Join(root, "locales"))
	if err != nil {
		return nil, err
	}
	add(cats)
	add(notation)
	err = filepath.WalkDir(filepath.Join(root, "view"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && (l.Kind == token.STRING || l.Kind == token.CHAR) {
				if s, err := strconv.Unquote(l.Value); err == nil {
					add(s)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]rune, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	slices.Sort(out)
	return out, nil
}

// catalogText is the text of the messages of every catalog (*.json) in dir;
// entries whose key starts with @ are about the catalog, not shown.
func catalogText(dir string) (string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		return "", fmt.Errorf("no catalogs in %s: %v", dir, err)
	}
	var b strings.Builder
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			b.WriteString(v)
		case []any:
			for _, x := range v {
				walk(x)
			}
		case map[string]any:
			for k, x := range v {
				if !strings.HasPrefix(k, "@") {
					walk(x)
				}
			}
		}
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		var v map[string]any
		if err := json.Unmarshal(data, &v); err != nil {
			return "", fmt.Errorf("%s: %v", f, err)
		}
		walk(v)
	}
	return b.String(), nil
}

var be = binary.BigEndian

// tables reads the table directory of a TrueType font (not a collection,
// not CFF, not WOFF).
func tables(font []byte) (map[string][]byte, error) {
	if len(font) < 12 || be.Uint32(font) != 0x00010000 && string(font[:4]) != "true" {
		return nil, errors.New("not a TrueType font")
	}
	n := int(be.Uint16(font[4:]))
	if len(font) < 12+16*n {
		return nil, errors.New("short table directory")
	}
	t := map[string][]byte{}
	for i := range n {
		rec := font[12+16*i:]
		off, size := int(be.Uint32(rec[8:])), int(be.Uint32(rec[12:]))
		if off < 0 || size < 0 || off+size > len(font) {
			return nil, fmt.Errorf("table %q out of the file", rec[:4])
		}
		t[string(rec[:4])] = font[off : off+size]
	}
	for _, need := range []string{"head", "hhea", "maxp", "cmap", "glyf", "loca", "hmtx", "post"} {
		if t[need] == nil {
			return nil, fmt.Errorf("no %s table", need)
		}
	}
	return t, nil
}

// Glyphs maps each character of a TrueType font's Unicode cmap to its glyph.
func Glyphs(font []byte) (map[rune]int, error) {
	t, err := tables(font)
	if err != nil {
		return nil, err
	}
	return readCmap(t["cmap"])
}

func readCmap(c []byte) (map[rune]int, error) {
	if len(c) < 4 {
		return nil, errors.New("short cmap")
	}
	var f4, f12 []byte
	for i := range int(be.Uint16(c[2:])) {
		rec := c[4+8*i:]
		if len(rec) < 8 {
			return nil, errors.New("short cmap")
		}
		pid, eid, off := be.Uint16(rec), be.Uint16(rec[2:]), int(be.Uint32(rec[4:]))
		if off+4 > len(c) || !(pid == 0 || pid == 3 && (eid == 1 || eid == 10)) {
			continue
		}
		switch be.Uint16(c[off:]) {
		case 4:
			f4 = c[off:]
		case 12:
			f12 = c[off:]
		}
	}
	m := map[rune]int{}
	switch {
	case f12 != nil:
		n := int(be.Uint32(f12[12:]))
		if len(f12) < 16+12*n {
			return nil, errors.New("short cmap format 12")
		}
		for i := range n {
			g := f12[16+12*i:]
			lo, hi, gid := be.Uint32(g), be.Uint32(g[4:]), be.Uint32(g[8:])
			for r := lo; r <= hi; r++ {
				m[rune(r)] = int(gid + r - lo)
			}
		}
	case f4 != nil:
		seg := int(be.Uint16(f4[6:])) / 2
		if len(f4) < 16+8*seg {
			return nil, errors.New("short cmap format 4")
		}
		ends, starts, deltas, ranges := 14, 16+2*seg, 16+4*seg, 16+6*seg
		for i := range seg {
			end, start := int(be.Uint16(f4[ends+2*i:])), int(be.Uint16(f4[starts+2*i:]))
			delta, ro := int(be.Uint16(f4[deltas+2*i:])), int(be.Uint16(f4[ranges+2*i:]))
			for r := start; r <= end && r != 0xffff; r++ {
				g := (r + delta) & 0xffff
				if ro != 0 {
					at := ranges + 2*i + ro + 2*(r-start)
					if at+2 > len(f4) {
						return nil, errors.New("short cmap format 4")
					}
					if g = int(be.Uint16(f4[at:])); g != 0 {
						g = (g + delta) & 0xffff
					}
				}
				if g != 0 {
					m[rune(r)] = g
				}
			}
		}
	default:
		return nil, errors.New("no Unicode cmap")
	}
	return m, nil
}

// The tables a subset keeps as they are: none of them refers to glyphs by
// number. Every other table the subset does not write is left out, the layout
// tables (GSUB, GPOS, GDEF: no ligatures, kerning or vertical forms) and HVAR
// (advances then vary by gvar's phantom points) among them.
var keptTables = []string{"OS/2", "fvar", "avar", "STAT", "MVAR", "cvt ", "fpgm", "prep", "cvar", "gasp"}

// Subset is the TrueType font holding only chars of font, and the glyphs they
// are made of: glyphs are numbered anew, gvar is kept for a variable font,
// and the name table's strings have each old of rename replaced by new
// (old, new pairs). missing are the chars font has no glyph for.
func Subset(font []byte, chars []rune, rename ...string) (out []byte, missing []rune, err error) {
	t, err := tables(font)
	if err != nil {
		return nil, nil, err
	}
	cmap, err := readCmap(t["cmap"])
	if err != nil {
		return nil, nil, err
	}
	head, glyf, loca := t["head"], t["glyf"], t["loca"]
	if len(head) < 54 || len(t["maxp"]) < 6 || len(t["hhea"]) < 36 {
		return nil, nil, errors.New("short head, maxp or hhea")
	}
	count := int(be.Uint16(t["maxp"][4:]))
	long := be.Uint16(head[50:]) == 1
	offset := func(g int) int {
		if long {
			return int(be.Uint32(loca[4*g:]))
		}
		return 2 * int(be.Uint16(loca[2*g:]))
	}
	if long && len(loca) < 4*(count+1) || !long && len(loca) < 2*(count+1) {
		return nil, nil, errors.New("short loca")
	}
	glyph := func(g int) []byte {
		a, b := offset(g), offset(g+1)
		if a > b || b > len(glyf) {
			return nil
		}
		return glyf[a:b]
	}

	// The glyphs kept: .notdef, those of the chars and their components.
	keep := map[int]bool{0: true}
	var todo []int
	var kept []rune
	for _, r := range chars {
		g, ok := cmap[r]
		if !ok || g >= count {
			missing = append(missing, r)
			continue
		}
		kept = append(kept, r)
		if !keep[g] {
			keep[g] = true
			todo = append(todo, g)
		}
	}
	for len(todo) > 0 {
		g := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		err := components(glyph(g), func(at int, c int) {
			if c < count && !keep[c] {
				keep[c] = true
				todo = append(todo, c)
			}
		})
		if err != nil {
			return nil, nil, fmt.Errorf("glyph %d: %v", g, err)
		}
	}
	old := make([]int, 0, len(keep))
	for g := range keep {
		old = append(old, g)
	}
	slices.Sort(old)
	renum := make(map[int]int, len(old))
	for i, g := range old {
		renum[g] = i
	}
	n := len(old)

	// glyf and loca, long offsets.
	var newGlyf bytes.Buffer
	newLoca := make([]byte, 4*(n+1))
	for i, g := range old {
		be.PutUint32(newLoca[4*i:], uint32(newGlyf.Len()))
		data := slices.Clone(glyph(g))
		_ = components(data, func(at int, c int) { be.PutUint16(data[at:], uint16(renum[c])) })
		newGlyf.Write(data)
		for newGlyf.Len()%4 != 0 {
			newGlyf.WriteByte(0)
		}
	}
	be.PutUint32(newLoca[4*n:], uint32(newGlyf.Len()))

	// hmtx with a full metric for every glyph.
	hmtx, metrics := t["hmtx"], int(be.Uint16(t["hhea"][34:]))
	if metrics == 0 || len(hmtx) < 4*metrics+2*(count-metrics) {
		return nil, nil, errors.New("short hmtx")
	}
	newHmtx := make([]byte, 4*n)
	for i, g := range old {
		adv, lsb := hmtx[4*(metrics-1):], hmtx[4*metrics+2*(g-metrics):]
		if g < metrics {
			adv, lsb = hmtx[4*g:], hmtx[4*g+2:]
		}
		copy(newHmtx[4*i:], adv[:2])
		copy(newHmtx[4*i+2:], lsb[:2])
	}

	out2 := map[string][]byte{
		"glyf": newGlyf.Bytes(),
		"loca": newLoca,
		"hmtx": newHmtx,
		"cmap": writeCmap(kept, cmap, renum),
		"head": slices.Clone(head),
		"hhea": slices.Clone(t["hhea"]),
		"maxp": slices.Clone(t["maxp"]),
		"post": slices.Clone(t["post"][:32]),
	}
	be.PutUint32(out2["head"][8:], 0) // checksumAdjustment, set last
	be.PutUint16(out2["head"][50:], 1)
	be.PutUint16(out2["hhea"][34:], uint16(n))
	be.PutUint16(out2["maxp"][4:], uint16(n))
	be.PutUint32(out2["post"], 0x00030000) // no glyph names
	for _, k := range keptTables {
		if t[k] != nil {
			out2[k] = slices.Clone(t[k])
		}
	}
	if os2 := out2["OS/2"]; len(os2) >= 68 && len(kept) > 0 {
		be.PutUint16(os2[64:], uint16(min(kept[0], 0xffff)))
		be.PutUint16(os2[66:], uint16(min(kept[len(kept)-1], 0xffff)))
	}
	if t["gvar"] != nil {
		if out2["gvar"], err = subsetGvar(t["gvar"], old, count); err != nil {
			return nil, nil, err
		}
	}
	if t["name"] != nil {
		if out2["name"], err = renameAll(t["name"], rename); err != nil {
			return nil, nil, err
		}
	}
	return writeFont(out2), missing, nil
}

// components calls f with the place and the glyph of each component of a
// composite glyph; a simple glyph has none.
func components(g []byte, f func(at, glyph int)) error {
	if len(g) < 10 || int16(be.Uint16(g)) >= 0 {
		return nil
	}
	for at := 10; ; {
		if at+4 > len(g) {
			return errors.New("short composite glyph")
		}
		flags := be.Uint16(g[at:])
		f(at+2, int(be.Uint16(g[at+2:])))
		at += 4
		if flags&0x1 != 0 { // ARG_1_AND_2_ARE_WORDS
			at += 4
		} else {
			at += 2
		}
		switch {
		case flags&0x8 != 0: // WE_HAVE_A_SCALE
			at += 2
		case flags&0x40 != 0: // WE_HAVE_AN_X_AND_Y_SCALE
			at += 4
		case flags&0x80 != 0: // WE_HAVE_A_TWO_BY_TWO
			at += 8
		}
		if flags&0x20 == 0 { // MORE_COMPONENTS
			return nil
		}
	}
}

// writeCmap is the cmap of the chars, for Unicode and Windows: format 4 for
// those in the BMP, a segment for each run of consecutive chars and glyphs,
// and, when a char is beyond the BMP, format 12 for all of them as well.
func writeCmap(chars []rune, cmap map[rune]int, renum map[int]int) []byte {
	type seg struct{ start, end, delta int }
	var segs, groups []seg
	add := func(segs []seg, r rune) []seg {
		g := renum[cmap[r]]
		if l := len(segs) - 1; l >= 0 && segs[l].end == int(r)-1 && segs[l].delta == g-int(r) {
			segs[l].end++
			return segs
		}
		return append(segs, seg{int(r), int(r), g - int(r)})
	}
	for _, r := range chars {
		if r <= 0xfffe {
			segs = add(segs, r)
		}
		groups = add(groups, r)
	}
	segs = append(segs, seg{0xffff, 0xffff, 1})
	sc := len(segs)
	entry := 0
	for 1<<(entry+1) <= sc {
		entry++
	}
	f4 := make([]byte, 16+8*sc)
	be.PutUint16(f4[0:], 4)
	be.PutUint16(f4[2:], uint16(len(f4)))
	be.PutUint16(f4[6:], uint16(2*sc))
	be.PutUint16(f4[8:], uint16(2<<entry))
	be.PutUint16(f4[10:], uint16(entry))
	be.PutUint16(f4[12:], uint16(2*sc-2<<entry))
	for i, s := range segs {
		be.PutUint16(f4[14+2*i:], uint16(s.end))
		be.PutUint16(f4[16+2*sc+2*i:], uint16(s.start))
		be.PutUint16(f4[16+4*sc+2*i:], uint16(s.delta))
	}
	encs := [][3]uint16{{0, 3, 4}, {3, 1, 4}}
	var f12 []byte
	if len(chars) > 0 && chars[len(chars)-1] > 0xffff {
		encs = [][3]uint16{{0, 3, 4}, {0, 4, 12}, {3, 1, 4}, {3, 10, 12}}
		f12 = make([]byte, 16+12*len(groups))
		be.PutUint16(f12[0:], 12)
		be.PutUint32(f12[4:], uint32(len(f12)))
		be.PutUint32(f12[12:], uint32(len(groups)))
		for i, s := range groups {
			be.PutUint32(f12[16+12*i:], uint32(s.start))
			be.PutUint32(f12[20+12*i:], uint32(s.end))
			be.PutUint32(f12[24+12*i:], uint32(s.start+s.delta))
		}
	}
	c := make([]byte, 4+8*len(encs))
	be.PutUint16(c[2:], uint16(len(encs)))
	for i, e := range encs {
		be.PutUint16(c[4+8*i:], e[0])
		be.PutUint16(c[6+8*i:], e[1])
		at := len(c)
		if e[2] == 12 {
			at += len(f4)
		}
		be.PutUint32(c[8+8*i:], uint32(at))
	}
	return append(append(c, f4...), f12...)
}

// subsetGvar keeps the variations of the old glyphs, in their new order.
func subsetGvar(v []byte, old []int, count int) ([]byte, error) {
	if len(v) < 20 || int(be.Uint16(v[12:])) != count {
		return nil, errors.New("gvar does not match maxp")
	}
	axes, shared := int(be.Uint16(v[4:])), int(be.Uint16(v[6:]))
	sharedAt, flags, dataAt := int(be.Uint32(v[8:])), be.Uint16(v[14:]), int(be.Uint32(v[16:]))
	offset := func(g int) int {
		if flags&1 != 0 {
			return int(be.Uint32(v[20+4*g:]))
		}
		return 2 * int(be.Uint16(v[20+2*g:]))
	}
	if flags&1 != 0 && len(v) < 20+4*(count+1) || len(v) < 20+2*(count+1) || sharedAt+2*axes*shared > len(v) {
		return nil, errors.New("short gvar")
	}
	tuples := v[sharedAt : sharedAt+2*axes*shared]
	n := len(old)
	out := make([]byte, 20+4*(n+1), 20+4*(n+1)+len(tuples))
	copy(out, v[:8])
	newShared := len(out)
	out = append(out, tuples...)
	newData := len(out)
	be.PutUint32(out[8:], uint32(newShared))
	be.PutUint16(out[12:], uint16(n))
	be.PutUint16(out[14:], flags|1)
	be.PutUint32(out[16:], uint32(newData))
	for i, g := range old {
		be.PutUint32(out[20+4*i:], uint32(len(out)-newData))
		a, b := dataAt+offset(g), dataAt+offset(g+1)
		if a > b || b > len(v) {
			return nil, fmt.Errorf("gvar of glyph %d out of the table", g)
		}
		out = append(out, v[a:b]...)
	}
	be.PutUint32(out[20+4*n:], uint32(len(out)-newData))
	return out, nil
}

// renameAll is the name table with each old of pairs replaced by new in the
// font's names (family, full, unique and PostScript names); copyright and
// licence stay as they are. Macintosh strings are dropped.
func renameAll(name []byte, pairs []string) ([]byte, error) {
	if len(name) < 6 {
		return nil, errors.New("short name")
	}
	n, strs := int(be.Uint16(name[2:])), int(be.Uint16(name[4:]))
	if len(name) < 6+12*n {
		return nil, errors.New("short name")
	}
	r := strings.NewReplacer(pairs...)
	type rec struct {
		ids [4]uint16
		s   []byte
	}
	var recs []rec
	for i := range n {
		h := name[6+12*i:]
		pid := be.Uint16(h)
		size, off := int(be.Uint16(h[8:])), strs+int(be.Uint16(h[10:]))
		if pid != 0 && pid != 3 {
			continue
		}
		if off+size > len(name) {
			return nil, errors.New("name string out of the table")
		}
		raw := name[off : off+size]
		u := make([]uint16, len(raw)/2)
		for j := range u {
			u[j] = be.Uint16(raw[2*j:])
		}
		s := string(utf16.Decode(u))
		if slices.Contains([]uint16{1, 3, 4, 6, 16, 18, 21, 25}, be.Uint16(h[6:])) {
			s = r.Replace(s)
		}
		enc := utf16.Encode([]rune(s))
		b := make([]byte, 2*len(enc))
		for j, c := range enc {
			be.PutUint16(b[2*j:], c)
		}
		recs = append(recs, rec{[4]uint16{pid, be.Uint16(h[2:]), be.Uint16(h[4:]), be.Uint16(h[6:])}, b})
	}
	head := make([]byte, 6+12*len(recs))
	be.PutUint16(head[2:], uint16(len(recs)))
	be.PutUint16(head[4:], uint16(len(head)))
	var data []byte
	for i, x := range recs {
		h := head[6+12*i:]
		for j, id := range x.ids {
			be.PutUint16(h[2*j:], id)
		}
		be.PutUint16(h[8:], uint16(len(x.s)))
		be.PutUint16(h[10:], uint16(len(data)))
		data = append(data, x.s...)
	}
	return append(head, data...), nil
}

// writeFont lays the tables out as a TrueType file, with their checksums and
// head's checksum adjustment.
func writeFont(t map[string][]byte) []byte {
	tags := make([]string, 0, len(t))
	for k := range t {
		tags = append(tags, k)
	}
	sort.Strings(tags)
	n := len(tags)
	entry := 0
	for 1<<(entry+1) <= n {
		entry++
	}
	out := make([]byte, 12+16*n)
	be.PutUint32(out, 0x00010000)
	be.PutUint16(out[4:], uint16(n))
	be.PutUint16(out[6:], uint16(16<<entry))
	be.PutUint16(out[8:], uint16(entry))
	be.PutUint16(out[10:], uint16(16*n-16<<entry))
	headAt := 0
	for i, tag := range tags {
		data := t[tag]
		rec := out[12+16*i:]
		copy(rec, tag)
		be.PutUint32(rec[4:], checksum(data))
		be.PutUint32(rec[8:], uint32(len(out)))
		be.PutUint32(rec[12:], uint32(len(data)))
		if tag == "head" {
			headAt = len(out)
		}
		out = append(out, data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	be.PutUint32(out[headAt+8:], 0xb1b0afba-checksum(out))
	return out
}

func checksum(b []byte) uint32 {
	var sum uint32
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		sum += be.Uint32(w[:])
	}
	return sum
}
