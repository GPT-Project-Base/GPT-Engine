package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// httpTimeout caps each request to the API, so a hung backend can't hang the engine.
const httpTimeout = 30 * time.Second

var client = &http.Client{Timeout: httpTimeout}

// doneEvent is what the engine sends once every state is saved.
var doneEvent = map[string]string{"layer": "engine", "status": "DONE"}

// FetchInput gets the setup from the API's GET /project.
//
// Unlike ReadInput, unknown JSON fields are ignored: the API's rows carry an
// extra "id" (its database row id) that the engine doesn't use.
func FetchInput(baseURL string) (*Input, error) {
	url := baseURL + "/project"
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s: %s", url, resp.Status, readMessage(resp.Body))
	}

	var in Input
	if err := json.NewDecoder(resp.Body).Decode(&in); err != nil {
		return nil, fmt.Errorf("%s: decoding: %w", url, err)
	}
	return &in, nil
}

// PostOutput sends the run's states to the API (POST /project/state), then
// marks the engine done (PATCH /event). The event only goes out if the
// states were saved, so the API never sees "done" for a run it doesn't have.
func PostOutput(baseURL string, out *Output) error {
	if err := sendJSON(http.MethodPost, baseURL+"/project/state", out); err != nil {
		return fmt.Errorf("sending states: %w", err)
	}
	if err := sendJSON(http.MethodPatch, baseURL+"/event", doneEvent); err != nil {
		return fmt.Errorf("sending DONE event: %w", err)
	}
	return nil
}

// sendJSON sends v as JSON with the given method and expects 201 Created.
// Any other answer is an error that includes the response body, which says
// what the API rejected.
func sendJSON(method, url string, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("converting to json: %w", err)
	}

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("%s %s: %s: %s", method, url, resp.Status, readMessage(resp.Body))
	}
	return nil
}

// readMessage returns the start of an error response's body.
func readMessage(r io.Reader) []byte {
	msg, _ := io.ReadAll(io.LimitReader(r, 4096))
	return bytes.TrimSpace(msg)
}
