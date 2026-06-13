package scraper

import (
	"strings"
	"unicode"
)

// MatchScore computes a simple similarity score between two product names
// Returns value between 0.0 and 1.0
func MatchScore(a, b string) float64 {
	a = normalize(a)
	b = normalize(b)

	if a == b {
		return 1.0
	}

	// Use Jaccard similarity on word tokens
	tokensA := tokenize(a)
	tokensB := tokenize(b)

	if len(tokensA) == 0 || len(tokensB) == 0 {
		return 0.0
	}

	setA := make(map[string]bool)
	for _, t := range tokensA {
		setA[t] = true
	}
	setB := make(map[string]bool)
	for _, t := range tokensB {
		setB[t] = true
	}

	intersection := 0
	for t := range setA {
		if setB[t] {
			intersection++
		}
	}

	union := len(setA) + len(setB) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func normalize(s string) string {
	s = strings.ToLower(s)
	// Remove common noise words
	noise := []string{"buy", "online", "india", "best", "price", "new", "latest", "original", "genuine"}
	for _, n := range noise {
		s = strings.ReplaceAll(s, n, "")
	}
	// Remove extra whitespace
	return strings.Join(strings.Fields(s), " ")
}

func tokenize(s string) []string {
	var tokens []string
	for _, word := range strings.Fields(s) {
		cleaned := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		}, word)
		if len(cleaned) > 1 {
			tokens = append(tokens, cleaned)
		}
	}
	return tokens
}
