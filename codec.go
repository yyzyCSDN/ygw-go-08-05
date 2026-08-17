package heartbeat

import (
	"encoding/json"
	"fmt"
	"io"
)

type Snapshot struct {
	Version  int       `json:"version"`
	Sessions []Session `json:"sessions"`
}

func EncodeSnapshot(writer io.Writer, sessions []Session) error {
	copies := make([]Session, len(sessions))
	for i, value := range sessions {
		copies[i] = value.Clone()
	}
	return json.NewEncoder(writer).Encode(Snapshot{Version: 1, Sessions: copies})
}
func DecodeSnapshot(reader io.Reader) ([]Session, error) {
	var snapshot Snapshot
	if err := json.NewDecoder(reader).Decode(&snapshot); err != nil {
		return nil, fmt.Errorf("decode heartbeat snapshot: %w", err)
	}
	if snapshot.Version != 1 {
		return nil, fmt.Errorf("unsupported heartbeat snapshot %d", snapshot.Version)
	}
	result := make([]Session, len(snapshot.Sessions))
	for i, value := range snapshot.Sessions {
		if value.ID == "" {
			return nil, ErrInvalidBeat
		}
		result[i] = value.Clone()
	}
	return result, nil
}
