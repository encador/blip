package search

import "strings"

// unknownBangs reports the `!`/`:`-prefixed tokens the instance did not
// consume: a token still carrying the prefix in the echoed query was
// searched as literal text (DESIGN §6). Tokens are listed in order of first
// appearance and deduplicated; a lone `!` or `:` is one rune, too short to
// name an engine or category, and is not a bang.
func unknownBangs(echoed string) []string {
	bangs := []string{}
	seen := make(map[string]bool)
	for _, token := range strings.Fields(echoed) {
		runes := []rune(token)
		if len(runes) < 2 || (runes[0] != '!' && runes[0] != ':') {
			continue
		}
		if seen[token] {
			continue
		}
		seen[token] = true
		bangs = append(bangs, token)
	}
	return bangs
}
