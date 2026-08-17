package heartbeat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Transport interface {
	RoundTrip(*http.Request) (*http.Response, error)
}
type Reporter struct {
	Endpoint  string
	Transport Transport
}

func (r Reporter) Report(ctx context.Context, sessions []Session) error {
	body, err := json.Marshal(sessions)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	response, err := r.Transport.RoundTrip(request)
	if err != nil {
		return fmt.Errorf("send heartbeat report: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("heartbeat report status %d", response.StatusCode)
	}
	return nil
}
