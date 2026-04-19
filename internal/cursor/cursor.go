package cursor

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

func Encode(data any) (string, error) {
	marshData, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor: %v", err)
	}

	encodedCursor := base64.URLEncoding.EncodeToString(marshData)
	return encodedCursor, nil
}

func Decode(in string, to any) error {
	decodedCursor, err := base64.URLEncoding.DecodeString(in)
	if err != nil {
		return fmt.Errorf("failed to decode base64 cursor: %v", err)
	}
	return json.Unmarshal(decodedCursor, to)
}
