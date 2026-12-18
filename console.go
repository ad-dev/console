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
			unicode.Han, // CJK Unified Ideographs (e.g., 世, 界)
			{
				R32: []unicode.Range32{

					{0x1F0CF, 0x1F0CF, 1}, // 🃏
					{0x1F191, 0x1F19A, 1}, // 🆑..🆚
					{0x1F300, 0x1F30F, 1}, // 🌀..🌏
					{0x1F310, 0x1F320, 1}, //
					{0x1F32D, 0x1F335, 1}, //
					{0x1F337, 0x1F350, 1}, //
					{0x1F550, 0x1F567, 1}, // clock faces
				},
			},
			{
				R16: []unicode.Range16{ // Miscellaneous Symbols, Dingbats & Fullwidth ASCII/Punctuation
					{0x231A, 0x231B, 1}, // ⌚⌛
					{0x23E9, 0x23EB, 1}, // ⏩⏪⏫
					{0x23F0, 0x23F0, 1},
					{0x23F3, 0x23F3, 1},
					{0x25FD, 0x25FE, 1},
					{0x2614, 0x2615, 1},
					{0x2648, 0x2653, 1},
					{0x267F, 0x267F, 1},
					{0x2693, 0x2693, 1},
					{0x26A1, 0x26A1, 1},
					{0x26AA, 0x26AB, 1},
					{0x26BD, 0x26BE, 1},
					{0x26C4, 0x26C5, 1},
					{0x26CE, 0x26CE, 1},
					{0x26D4, 0x26D4, 1},
					{0x26EA, 0x26EA, 1},
					{0x26F2, 0x26F3, 1},
					{0x26F5, 0x26F5, 1},
					{0x26FA, 0x26FA, 1},
					{0x26FD, 0x26FD, 1},
					{0x2705, 0x2705, 1}, // ✅
					{0x2728, 0x2728, 1},
					{0x274C, 0x274C, 1},
					{0x274E, 0x274E, 1}, // ❎
					{0x2753, 0x2755, 1},
					{0x2757, 0x2757, 1},
					{0x2795, 0x2797, 1},
					{0x27B0, 0x27B0, 1},
					{0x27BF, 0x27BF, 1},
					{0x2B1B, 0x2B1C, 1},
					{0x2B50, 0x2B50, 1},
					{0x2B55, 0x2B55, 1},
					{0x3041, 0x3096, 1}, // Kana, Bopomofo, Hangul compatibility jamo, CJK letters
					{0x309D, 0x30FF, 1}, // Hiragana / Katakana
					{0xAC00, 0xD7A3, 1}, // Hangul syllables
					{0xFF01, 0xFF60, 1}, // wide digits / letters
					{0xFFE0, 0xFFE6, 1},
				},
			},
			{
				R32: []unicode.Range32{
					{0x1F18E, 0x1F18E, 1}, // 🆎
					{0x1F411, 0x1F437, 1},
					{0x1F466, 0x1F469, 1}, // 👦👧👨👩
					{0x1F4FF, 0x1F53D, 1}, // includes 🔑
					{0x1F5FB, 0x1F64F, 1}, // includes emoticons 😀..🙏
					{0x1F993, 0x1F993, 1}, // 🦓
					{0x1F9C5, 0x1F9C5, 1}, // 🧅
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
