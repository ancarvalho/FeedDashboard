package utils

import (
	"regexp"
	"strings"
)

func RemoveDuplicateWithLineAggregated(commaAggValue string) []string {
	rawValues := strings.Split(commaAggValue, "\n")
	return RemoveDuplicateUniqueValues(rawValues)
}

func RemoveDuplicateWithLineAggregatedAsString(value string) string {
	return strings.Join(RemoveDuplicateWithLineAggregated(value), "\n")
}

func RemoveDuplicateWithCommaAggregated(commaAggValue string) []string {
	rawValues := strings.Split(commaAggValue, ",")
	return RemoveDuplicateUniqueValues(rawValues)
}

func RemoveDuplicateWithCommaAggregatedAsString(commaAggValue string) string {
	return strings.Join(RemoveDuplicateWithCommaAggregated(commaAggValue), ",")
}

func RemoveDuplicateUniqueValues(values []string) []string {
	uniqueMap := make(map[string]struct{})
	uniqueValuesList := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			if _, exists := uniqueMap[trimmed]; !exists {
				uniqueMap[trimmed] = struct{}{}
				uniqueValuesList = append(uniqueValuesList, trimmed)
			}
		}
	}
	return uniqueValuesList
}

func RemoveDuplicateUniqueValuesNormalizing(values []string) []string {
	uniqueMap := make(map[string]struct{})
	uniqueValuesList := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(strings.ToLower(value))
		if trimmed != "" {
			if _, exists := uniqueMap[trimmed]; !exists {
				uniqueMap[trimmed] = struct{}{}
				uniqueValuesList = append(uniqueValuesList, trimmed)
			}
		}
	}
	return uniqueValuesList
}

var slugifyRegexp = regexp.MustCompile(`[^a-z0-9\-]+`)

// Slugify converts a string into a URL-friendly slug.
// It lowercases the string, replaces spaces with hyphens, removes non-alphanumeric characters (except hyphens),
// and collapses multiple hyphens.
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = slugifyRegexp.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "--", "-")
	return strings.Trim(s, "-")
}
