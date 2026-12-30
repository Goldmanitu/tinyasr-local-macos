package hotkey

import (
	"cmp"
	"slices"
	"strings"

	"tinyasr-desktop/internal/i18n"
)

// Биты CGEventFlags, различающие левую и правую клавиши-модификаторы.
var modifierFlags = map[uint16]uint64{
	54: 0x10, 55: 0x08, // ⌘ правый, левый
	56: 0x02, 60: 0x04, // ⇧ левый, правый
	58: 0x20, 61: 0x40, // ⌥ левый, правый
	59: 0x01, 62: 0x2000, // ⌃ левый, правый
	63: 0x800000, // fn
}

// Key — как показать клавишу.
type Key struct {
	Symbol string
	Side   string // "L" или "R" у парных модификаторов
	order  int    // порядок в сочетании, как в меню macOS: fn ⌃ ⌥ ⇧ ⌘, потом F1–F20
}

var keys = map[uint16]Key{
	63: {"fn", "", 0},
	59: {"⌃", "L", 1}, 62: {"⌃", "R", 1},
	58: {"⌥", "L", 2}, 61: {"⌥", "R", 2},
	56: {"⇧", "L", 3}, 60: {"⇧", "R", 3},
	55: {"⌘", "L", 4}, 54: {"⌘", "R", 4},
	122: {"F1", "", 5}, 120: {"F2", "", 5}, 99: {"F3", "", 5}, 118: {"F4", "", 5},
	96: {"F5", "", 5}, 97: {"F6", "", 5}, 98: {"F7", "", 5}, 100: {"F8", "", 5},
	101: {"F9", "", 5}, 109: {"F10", "", 5}, 103: {"F11", "", 5}, 111: {"F12", "", 5},
	105: {"F13", "", 5}, 107: {"F14", "", 5}, 113: {"F15", "", 5}, 106: {"F16", "", 5},
	64: {"F17", "", 5}, 79: {"F18", "", 5}, 80: {"F19", "", 5}, 90: {"F20", "", 5},
	0:   {"A", "", 6},
	1:   {"S", "", 6},
	2:   {"D", "", 6},
	3:   {"F", "", 6},
	4:   {"H", "", 6},
	5:   {"G", "", 6},
	6:   {"Z", "", 6},
	7:   {"X", "", 6},
	8:   {"C", "", 6},
	9:   {"V", "", 6},
	11:  {"B", "", 6},
	12:  {"Q", "", 6},
	13:  {"W", "", 6},
	14:  {"E", "", 6},
	15:  {"R", "", 6},
	16:  {"Y", "", 6},
	17:  {"T", "", 6},
	18:  {"1", "", 6},
	19:  {"2", "", 6},
	20:  {"3", "", 6},
	21:  {"4", "", 6},
	22:  {"6", "", 6},
	23:  {"5", "", 6},
	24:  {"=", "", 6},
	25:  {"9", "", 6},
	26:  {"7", "", 6},
	27:  {"-", "", 6},
	28:  {"8", "", 6},
	29:  {"0", "", 6},
	30:  {"]", "", 6},
	31:  {"O", "", 6},
	32:  {"U", "", 6},
	33:  {"[", "", 6},
	34:  {"I", "", 6},
	35:  {"P", "", 6},
	36:  {"Return", "", 6},
	37:  {"L", "", 6},
	38:  {"J", "", 6},
	39:  {"'", "", 6},
	40:  {"K", "", 6},
	41:  {";", "", 6},
	42:  {"\\", "", 6},
	43:  {",", "", 6},
	44:  {"/", "", 6},
	45:  {"N", "", 6},
	46:  {"M", "", 6},
	47:  {".", "", 6},
	48:  {"Tab", "", 6},
	49:  {"Space", "", 6},
	50:  {"`", "", 6},
	51:  {"Backspace", "", 6},
	123: {"←", "", 6},
	124: {"→", "", 6},
	125: {"↓", "", 6},
	126: {"↑", "", 6},
}

// Info возвращает вид клавиши.
func Info(code uint16) Key {
	if k, ok := keys[code]; ok {
		return k
	}
	return Key{Symbol: "?"}
}

// SideName — сторона словом. Пометка "R" читалась как клавиша R.
func (k Key) SideName() string {
	switch k.Side {
	case "L":
		return i18n.T("левый", "left")
	case "R":
		return i18n.T("правый", "right")
	}
	return ""
}

// Label — сочетание одной строкой, например "правый ⌥ + правый ⌘".
func Label(codes []uint16) string {
	parts := make([]string, len(codes))
	for i, c := range codes {
		k := Info(c)
		parts[i] = strings.TrimSpace(k.SideName() + " " + k.Symbol)
	}
	return strings.Join(parts, " + ")
}

func sortCodes(codes []uint16) {
	slices.SortFunc(codes, func(a, b uint16) int {
		return cmp.Or(cmp.Compare(Info(a).order, Info(b).order), cmp.Compare(a, b))
	})
}

// validChord allows 2–3 distinct keys, with at least one modifier and at most one ordinary key.
// A regular key alone would intercept normal typing; combinations must be unreserved by the OS.
func validChord(codes []uint16) bool {
	if len(codes) < 2 || len(codes) > 3 {
		return false
	}
	modifiers := 0
	standard := 0
	seen := map[uint16]bool{}
	for _, c := range codes {
		if seen[c] {
			return false
		}
		seen[c] = true
		if _, ok := keys[c]; !ok {
			return false
		}
		if _, ok := modifierFlags[c]; ok {
			modifiers++
		} else {
			standard++
		}
	}
	return modifiers > 0 && standard <= 1
}
func exactChord(codes []uint16, pressed map[uint16]bool) bool {
	if !validChord(codes) {
		return false
	}
	for _, c := range codes {
		if !pressed[c] {
			return false
		}
	}
	for c, down := range pressed {
		if down && !slices.Contains(codes, c) {
			return false
		}
	}
	return true
}

func ValidChord(codes []uint16) bool { return validChord(codes) }
