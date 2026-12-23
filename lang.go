package main

import (
	"strings"
)

// lang is a language a story can be in: its code, its flag and its name
// in itself.
type lang struct{ code, flag, name string }

// langs are the languages a story's id can end in, as NAME_de or NAME.de.
var langs = []lang{
	{"en", "🇬🇧", "English"},
	{"de", "🇩🇪", "Deutsch"},
	{"fr", "🇫🇷", "Français"},
	{"es", "🇪🇸", "Español"},
	{"es-419", "🌎", "Español (Latinoamérica)"},
	{"it", "🇮🇹", "Italiano"},
	{"pt", "🇵🇹", "Português"},
	{"nl", "🇳🇱", "Nederlands"},
	{"pl", "🇵🇱", "Polski"},
	{"sv", "🇸🇪", "Svenska"},
	{"tr", "🇹🇷", "Türkçe"},
	{"ru", "🇷🇺", "Русский"},
	{"uk", "🇺🇦", "Українська"},
	{"ja", "🇯🇵", "日本語"},
	{"ko", "🇰🇷", "한국어"},
	{"zh", "🇨🇳", "中文"},
	{"zh-fixed", "🇨🇳", "中文（修正版）"}, // the game's own, with corrections, beside it
}

// langAliases are other codes for a language, by the code langs has.
var langAliases = map[string]string{"cn": "zh"}

// findLang is the language with code, or an alias of it, whatever its
// case.
func findLang(code string) (lang, bool) {
	code = strings.ToLower(code)
	if c, ok := langAliases[code]; ok {
		code = c
	}
	for _, l := range langs {
		if l.code == code {
			return l, true
		}
	}
	return lang{}, false
}

// langOf is the language code a story's id ends in, after its last _ or
// ., as langs has it; false if it has none.
func langOf(id string) (string, bool) {
	i := strings.LastIndexAny(id, "_.")
	if i < 0 {
		return "", false
	}
	l, ok := findLang(id[i+1:])
	return l.code, ok
}

// langLabel is a language's button: its flag and name.
func langLabel(code string) string {
	l, _ := findLang(code)
	return strings.TrimSpace(l.flag + " " + l.name)
}

// langFlag is a language's flag.
func langFlag(code string) string {
	l, _ := findLang(code)
	return l.flag
}

// fileLang is the language code a package file's stem ends in, after
// its last -, _ or ., as langs has it; "" if it has none. Only compiled
// ink parts and their strings tables are told apart by it, so a story
// id's language is still langOf's.
func fileLang(stem string) string {
	i := strings.LastIndexAny(stem, "-_.")
	if i < 0 {
		return ""
	}
	l, ok := findLang(stem[i+1:])
	if !ok {
		return ""
	}
	return l.code
}
