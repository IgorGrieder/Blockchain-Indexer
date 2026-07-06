package eth

import (
	"fmt"
	"strconv"
	"strings"
)

func HexToInt64(s string) (int64, error) {
	s = strings.TrimPrefix(strings.ToLower(s), "0x")
	if s == "" {
		return 0, fmt.Errorf("empty hex")
	}
	v, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid hex %q: %w", s, err)
	}
	return v, nil
}

func Int64ToHex(v int64) string { return fmt.Sprintf("0x%x", v) }
