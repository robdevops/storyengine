package main

import "unicode"

// The blocks whose characters a terminal shows two columns wide: East
// Asian wide and fullwidth (CJK, kana, Hangul, fullwidth forms).
const (
	hangulJamoFirst      = 0x1100
	hangulJamoLast       = 0x115F
	cjkRadicalsFirst     = 0x2E80 // radicals, ideographic description, CJK symbols and punctuation
	cjkPunctuationLast   = 0x303E
	kanaFirst            = 0x3041 // hiragana, katakana, bopomofo, Hangul compatibility jamo, CJK compatibility
	cjkCompatibilityLast = 0x33FF
	cjkExtAFirst         = 0x3400
	cjkExtALast          = 0x4DBF
	cjkUnifiedFirst      = 0x4E00
	cjkUnifiedLast       = 0x9FFF
	yiFirst              = 0xA000
	yiLast               = 0xA4CF
	hangulJamoExtAFirst  = 0xA960
	hangulJamoExtALast   = 0xA97F
	hangulSyllablesFirst = 0xAC00
	hangulSyllablesLast  = 0xD7A3
	cjkCompatIdeoFirst   = 0xF900
	cjkCompatIdeoLast    = 0xFAFF
	verticalFormsFirst   = 0xFE10
	verticalFormsLast    = 0xFE19
	cjkCompatFormsFirst  = 0xFE30 // and small form variants
	smallFormsLast       = 0xFE6F
	fullwidthFirst       = 0xFF00
	fullwidthLast        = 0xFF60
	fullwidthSignsFirst  = 0xFFE0
	fullwidthSignsLast   = 0xFFE6
	cjkPlanesFirst       = 0x20000 // the supplementary and tertiary ideographic planes
	cjkPlanesLast        = 0x3FFFD
	kanaSupplementFirst  = 0x1B000 // kana supplement and extensions, small kana
	smallKanaLast        = 0x1B16F
)

// Hangul medial vowels and final consonants join the leading consonant
// before them, so they take no column of their own.
const (
	hangulJamoJoinFirst = 0x1160
	hangulJamoJoinLast  = 0x11FF
)

// wideRanges are the ranges above, in order.
var wideRanges = [...][2]rune{
	{hangulJamoFirst, hangulJamoLast},
	{cjkRadicalsFirst, cjkPunctuationLast},
	{kanaFirst, cjkCompatibilityLast},
	{cjkExtAFirst, cjkExtALast},
	{cjkUnifiedFirst, cjkUnifiedLast},
	{yiFirst, yiLast},
	{hangulJamoExtAFirst, hangulJamoExtALast},
	{hangulSyllablesFirst, hangulSyllablesLast},
	{cjkCompatIdeoFirst, cjkCompatIdeoLast},
	{verticalFormsFirst, verticalFormsLast},
	{cjkCompatFormsFirst, smallFormsLast},
	{fullwidthFirst, fullwidthLast},
	{fullwidthSignsFirst, fullwidthSignsLast},
	{kanaSupplementFirst, smallKanaLast},
	{cjkPlanesFirst, cjkPlanesLast},
}

// runeWidth is how many columns a terminal gives r: 0 for a combining
// mark, a joining Hangul jamo or an invisible format character, 2 for a wide one, else 1.
func runeWidth(r rune) int {
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) || (r >= hangulJamoJoinFirst && r <= hangulJamoJoinLast) {
		return 0
	}
	for _, w := range wideRanges {
		if r < w[0] {
			break
		}
		if r <= w[1] {
			return 2
		}
	}
	return 1
}

// displayWidth is how many columns a terminal gives s.
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}
