package scanning

import (
	"encoding/json"
	"fmt"
)

const (
	Version = iota
	V1
	V2
)

type Scan struct {
	Ip          string      `json:"ip"`
	Port        uint32      `json:"port"`
	Service     string      `json:"service"`
	Timestamp   int64       `json:"timestamp"`
	DataVersion int         `json:"data_version"`
	Data        interface{} `json:"data"`
}

type V1Data struct {
	ResponseBytesUtf8 []byte `json:"response_bytes_utf8"`
}

type V2Data struct {
	ResponseStr string `json:"response_str"`
}

// ExtractResponse extracts the response string from a scan based on its data version
func (s *Scan) ExtractResponse() (string, error) {
	dataBytes, err := json.Marshal(s.Data)
	if err != nil {
		return "", fmt.Errorf("failed to marshal data: %w", err)
	}

	switch s.DataVersion {
	case V1:
		var v1Data V1Data
		if err := json.Unmarshal(dataBytes, &v1Data); err != nil {
			return "", fmt.Errorf("failed to unmarshal V1 data: %w", err)
		}
		return string(v1Data.ResponseBytesUtf8), nil

	case V2:
		var v2Data V2Data
		if err := json.Unmarshal(dataBytes, &v2Data); err != nil {
			return "", fmt.Errorf("failed to unmarshal V2 data: %w", err)
		}
		return v2Data.ResponseStr, nil

	default:
		return "", fmt.Errorf("unknown data version: %d", s.DataVersion)
	}
}
