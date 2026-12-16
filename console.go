package console

import (
	"regexp"
	"unicode"
)

const (
	ZeroWidthSpace         rune = '\u200B'
	ZeroWidthNonJoiner     rune = '\u200C'
	ZeroWidthJoiner        rune = '\u200D'
	LRM                    rune = '\u200E'
	RLM                    rune = '\u200F'
	WordJoiner             rune = '\u2060'
	BOM                    rune = '\uFEFF'
	EmojiVariationSelector rune = '\uFE0F'
	LightCheckMark         rune = 0x1F5F8
)

type UTFRange struct {
	Ranges  []*unicode.RangeTable
	TCWidth int
}

var UTFRangesList = []UTFRange{
	{
		Ranges: []*unicode.RangeTable{
			{
				R16: []unicode.Range16{

					{0x00A0, 0x088F, 1},
				},
			},
			{
				R32: []unicode.Range32{
					{0x1F321, 0x1F329, 1}, // Weather symbols 1
					{0x1F32A, 0x1F32C, 1}, // Weather symbols 2
					{0x1F5F8, 0x1F5F8, 1}, // 🗸
					{0x1FBB1, 0x1FBB2, 1}, // inverse check mark
					{0x1FB00, 0x1FBFF, 1}, // symbols for legacy computing
					{0x2190, 0x21FF, 1},
					{0x231C, 0x2328, 1},
					{0x2330, 0x23E8, 1},
					{0x2713, 0x2714, 1}, // check marks
					{0x2B00, 0x2B19, 1},
				},
			},
		},
		TCWidth: 1,
	},

	{
		Ranges: []*unicode.RangeTable{
			//unicode.Han, // CJK Unified Ideographs (e.g., 世, 界)
			//unicode.Hiragana, // Japanese Hiragana
			//unicode.Katakana, // Japanese Katakana
			//unicode.Hangul,   // Korean Hangul
			{
				R32: []unicode.Range32{
					{0x1F310, 0x1F335, 1},
				},
			},
			{
				R16: []unicode.Range16{ // Miscellaneous Symbols, Dingbats & Fullwidth ASCII/Punctuation

					{0x23E9, 0x23EB, 1}, // ⏩⏪⏫
					{0x2705, 0x2705, 1}, // ✅
					{0x274E, 0x274E, 1}, // ❎
					{0xFF01, 0xFF60, 1},
					{0xFFE0, 0xFFE6, 1},
				},
			},
			{
				R32: []unicode.Range32{
					{0x1F411, 0x1F437, 1},
				},
			},
		},
		TCWidth: 2,
	},
	{
		Ranges: []*unicode.RangeTable{
			{
				R32: []unicode.Range32{
					{0x1F337, 0x1F379, 1},
				},
			},
		},
		TCWidth: 2,
	},
	{
		Ranges: []*unicode.RangeTable{
			{
				R32: []unicode.Range32{
					{0x270A, 0x270B, 1},
				},
			},
		},
		TCWidth: 2,
	},
}

func runeWidth(r rune) int {
	// Variation selectors - 0xFE00 ... 0xFE0F
	if r == 0 || r == ZeroWidthJoiner || (r >= 0xFE00 && r <= 0xFE0F) {
		return 0
	}

	if r == 0 || unicode.IsControl(r) || unicode.Is(unicode.Mn, r) ||
		unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
		return 0
	}

	for _, u := range UTFRangesList {
		if unicode.In(r, u.Ranges...) {
			return u.TCWidth
		}
	}

	return 1

}

func StringWidth(s string) int {
	l := 0
	rg, e := regexp.Compile(
		`\x1b\[[0-?]*[ -/]*[@-~]` + // CSI: colors, cursor movement
			`|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)` + // OSC: titles, hyperlinks
			`|\x1b[PX^_][^\x1b]*\x1b\\` + // DCS, SOS, PM, APC
			`|\x1b[ -/]*[0-~]`) // other short sequences)

	if e == nil {
		s = rg.ReplaceAllString(s, "")
	}

	for _, r := range s {
		l += runeWidth(r)
	}
	return l
}
