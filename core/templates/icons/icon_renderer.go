package icons

import (
	"fmt"
	"strings"
)

const (
	tablerVersion      = "3.35.0"
	simpleIconsVersion = "15.16.0"
	heroiconsVersion   = "2.2.0"
)

func GetIconURL(iconString string) (string, error) {
	parts := strings.SplitN(iconString, ":", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid icon format: expected 'library:icon-name', got '%s'", iconString)
	}

	library := parts[0]
	name := parts[1]

	switch library {
	case "tabler":
		return fmt.Sprintf("https://cdn.jsdelivr.net/npm/@tabler/icons@%s/icons/outline/%s.svg", tablerVersion, name), nil
	case "tabler-filled":
		return fmt.Sprintf("https://cdn.jsdelivr.net/npm/@tabler/icons@%s/icons/filled/%s.svg", tablerVersion, name), nil
	case "simple-icons":
		return fmt.Sprintf("https://cdn.jsdelivr.net/npm/simple-icons@%s/icons/%s.svg", simpleIconsVersion, name), nil
	case "heroicons":
		return fmt.Sprintf("https://cdn.jsdelivr.net/npm/heroicons@%s/24/solid/%s.svg", heroiconsVersion, name), nil
	default:
		return "", fmt.Errorf("unknown icon library: '%s'", library)
	}
}
