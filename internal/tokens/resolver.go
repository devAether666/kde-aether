package tokens

import (
	"fmt"
	"regexp"
	"strings"
)

var refPattern = regexp.MustCompile(`\{([^}]+)\}`)

// Resolve expands {key} references in a TokenMap until all references are resolved.
// Returns a new map; the original is not mutated.
// Returns error if any reference remains unresolved after 10 passes.
func Resolve(m TokenMap) (TokenMap, error) {
	result := make(TokenMap, len(m))
	for k, v := range m {
		result[k] = v
	}

	for pass := 0; pass < 10; pass++ {
		changed := false
		for k, v := range result {
			expanded := refPattern.ReplaceAllStringFunc(v, func(match string) string {
				ref := match[1 : len(match)-1]
				if val, ok := result[ref]; ok {
					// Only expand if the target is itself resolved (no more refs)
					if !refPattern.MatchString(val) {
						changed = true
						return val
					}
				}
				return match
			})
			result[k] = expanded
		}
		if !changed {
			break
		}
	}

	for k, v := range result {
		if refPattern.MatchString(v) {
			ref := refPattern.FindStringSubmatch(v)[1]
			return nil, fmt.Errorf("unresolved reference {%s} in token %q", ref, k)
		}
	}

	return result, nil
}

// Filter returns a new TokenMap with only keys having the given prefix.
func (m TokenMap) Filter(prefix string) TokenMap {
	out := make(TokenMap)
	for k, v := range m {
		if strings.HasPrefix(k, prefix) {
			out[k] = v
		}
	}
	return out
}
