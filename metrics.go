package main

import (
	"strings"
	"unicode"
)

// Stats summarises the length and repetition profile of one prompt.
type Stats struct {
	Chars         int
	Words         int
	UniqueWords   int
	Bigrams       int
	UniqueBigrams int
	Repetition    float64
	AvgWordLen    float64
}

// tokenize lowercases text and splits it on any rune that is not a letter or
// digit, so punctuation never counts as a word.
func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// Analyze computes length counters and a bigram repetition ratio for text.
func Analyze(text string) Stats {
	tokens := tokenize(text)
	st := Stats{Chars: len([]rune(text)), Words: len(tokens)}

	unique := make(map[string]struct{}, len(tokens))
	for _, tok := range tokens {
		unique[tok] = struct{}{}
	}
	st.UniqueWords = len(unique)

	if len(tokens) > 1 {
		pairs := make(map[string]struct{}, len(tokens)-1)
		for i := 0; i+1 < len(tokens); i++ {
			pairs[tokens[i]+" "+tokens[i+1]] = struct{}{}
		}
		st.Bigrams = len(tokens) - 1
		st.UniqueBigrams = len(pairs)
		st.Repetition = 1 - float64(len(pairs))/float64(st.Bigrams)
	}

	if len(tokens) > 0 {
		var runes int
		for _, tok := range tokens {
			runes += len([]rune(tok))
		}
		st.AvgWordLen = float64(runes) / float64(len(tokens))
	}
	return st
}

// TypeTokenRatio returns unique words divided by total words, a quick signal
// for how much fresh vocabulary a prompt carries.
func TypeTokenRatio(st Stats) float64 {
	if st.Words == 0 {
		return 0
	}
	return float64(st.UniqueWords) / float64(st.Words)
}
