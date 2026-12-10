package utils

import (
	"strings"
	"unicode/utf8"
)

// searchEscaper makes every LIKE metacharacter literal, then turns * into %.
// Postgres's default LIKE escape character is \, so a lone \ would otherwise
// end the pattern with an escape and fail the query.
var searchEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`, `*`, `%`)

const (
	maxSearchTerms   = 10
	maxSearchTermLen = 100
)

// SearchTerms splits a search into lower-case words, with * as a % wildcard.
// The queries match each word against whole values, not %word%: that's what
// lets "decorated" find Decorated without Undecorated (see "Search" in
// support/rules/platform.md). Don't wrap terms in % here. Past the first
// maxSearchTerms words, and a word's first maxSearchTermLen characters, are
// ignored: each is one more pattern over every row, so an unbounded search
// could tie up the database.
func SearchTerms(s string) (terms []string) {
	terms = strings.Fields(strings.ToLower(s))
	terms = terms[:min(len(terms), maxSearchTerms)]
	for i, term := range terms {
		if utf8.RuneCountInString(term) > maxSearchTermLen {
			term = string([]rune(term)[:maxSearchTermLen])
		}
		terms[i] = searchEscaper.Replace(term)
	}
	return
}
