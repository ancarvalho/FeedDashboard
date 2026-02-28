package utils

import (
	"regexp"
	"strings"
)

var (
	spaceBetweenTagsRegex = regexp.MustCompile(`>\s+<`)
	multipleSpacesRegex   = regexp.MustCompile(`\s{2,}`)
)

func MinifyString(s string) string {
	if s == "" {
		return ""
	}
	r := strings.NewReplacer("\n", "", "\r", "", "\t", "")
	minified := r.Replace(s)
	minified = spaceBetweenTagsRegex.ReplaceAllString(minified, "><")
	minified = multipleSpacesRegex.ReplaceAllString(minified, " ")
	return strings.TrimSpace(minified)
}
