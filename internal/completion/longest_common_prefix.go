package completion

import (
	"slices"
	"strings"
)

func LongestCommonPrefix(words []string) string {
	if len(words) == 0 {
		return ""
	}

	var subString strings.Builder

	slices.SortFunc(words, func(a string, b string) int {
		return strings.Compare(a, b)
	})

	for x, letter := range words[0] {
		subString.WriteString(string(letter))

		for i := 1; i < len(words); i++ {
			if subString.String() != words[i][:x+1] {
				return subString.String()[:x]
			}
		}
	}

	return subString.String()
}
