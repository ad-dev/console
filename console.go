package console

import (
	"unicode"
)

const (
	zeroWidthJoiner        = '\u200D'
	EmojiVariationSelector = '\uFE0F'
)

var wideCharacters = []*unicode.RangeTable{
	unicode.Han,      // CJK Unified Ideographs (e.g., 世, 界)
	unicode.Hiragana, // Japanese Hiragana
	unicode.Katakana, // Japanese Katakana
	unicode.Hangul,   // Korean Hangul
	{ // Supplemental Symbols, Pictographs & Emojis (e.g., 🧅, 😀, 😼)
		R32: []unicode.Range32{
			{0x1F300, 0x1FAFF, 1},
		},
	},
	{
		R16: []unicode.Range16{ // Miscellaneous Symbols, Dingbats & Fullwidth ASCII/Punctuation
			{0x2600, 0x27BF, 1},
			{0xFF01, 0xFF60, 1},
			{0xFFE0, 0xFFE6, 1},
		},
	},
}

var emojis = []*unicode.RangeTable{
	{
		R16: []unicode.Range16{
			{0x2194, 0x2199, 1}, // Arrows
			{0x231A, 0x23FF, 1}, // Misc Technical (⌚, ⏰, ⏩, etc.)
			{0x2600, 0x27BF, 1}, // Misc Symbols & Dingbats (☀, ✔, ✨, etc.)
		},
	},
}

func runeWidth(r rune) int {
	// Variation selectors - 0xFE00 ... 0xFE0F
	if r == 0 || r == zeroWidthJoiner || (r >= 0xFE00 && r <= 0xFE0F) {
		return 0
	}
	if r == 0 || unicode.IsControl(r) || unicode.Is(unicode.Mn, r) ||
		unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}

	if unicode.IsOneOf(emojis, r) {
		return 1
	}
	if unicode.IsOneOf(wideCharacters, r) {
		return 2
	}

	return 1

}

func StringWidth(s string) int {
	l := 0
	for _, r := range s {
		l += runeWidth(r)
	}
	return l
}
