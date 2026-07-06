package cursor

import (
	"encoding/base64"
	"encoding/json"
)

type Cursor struct {
	BlockNumber int64 `json:"blockNumber"`
	TxIndex     int64 `json:"txIndex"`
}

func Encode(c Cursor) string { b, _ := json.Marshal(c); return base64.RawURLEncoding.EncodeToString(b) }
func Decode(s string) (Cursor, error) {
	var c Cursor
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}
