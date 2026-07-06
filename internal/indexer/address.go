package indexer

import (
	"fmt"
	"regexp"
	"strings"
)

var addressRE = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

func NormalizeAddress(a string) (string, error) {
	a = strings.ToLower(strings.TrimSpace(a))
	if !addressRE.MatchString(a) {
		return "", fmt.Errorf("invalid ethereum address")
	}
	return a, nil
}
