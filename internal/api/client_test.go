package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// fakeAPI records every request it gets and answers /project/state with
// stateStatus and /event with 201.
type fakeAPI struct {
	paths  []string
	bodies [][]byte
}

func (f *fakeAPI) server(t *testing.T, stateStatus int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		wantMethod := map[string]string{"/project/state": http.MethodPost, "/event": http.MethodPatch}[r.URL.Path]
		if r.Method != wantMethod || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("%s %s with Content-Type %q, want %s with application/json", r.Method, r.URL.Path, r.Header.Get("Content-Type"), wantMethod)
		}
		f.paths = append(f.paths, r.URL.Path)
		f.bodies = append(f.bodies, body)
		switch r.URL.Path {
		case "/project/state":
			w.WriteHeader(stateStatus)
			if stateStatus != http.StatusCreated {
				io.WriteString(w, "bad agent id")
			}
		case "/event":
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func sampleOutput() *Output {
	return &Output{
		LocationStates: []LocationState{{AgentID: 1, LocationID: 2, Frame: 1}},
		OpinionStates:  []OpinionState{{AgentID: 1, OpinionID: 1, Value: -0.5, Confidence: 0.3, Frame: 1}},
		RelationStates: []RelationState{{ObserverID: 1, ObserveeID: 2, Frame: 1, Familiarity: 0.1, Judgement: -0.2}},
	}
}

func TestPostOutput(t *testing.T) {
	var f fakeAPI
	srv := f.server(t, http.StatusCreated)
	out := sampleOutput()

	if err := PostOutput(srv.URL, out); err != nil {
		t.Fatal(err)
	}

	if want := []string{"/project/state", "/event"}; !reflect.DeepEqual(f.paths, want) {
		t.Fatalf("requests %v, want %v (states first, then the event)", f.paths, want)
	}

	var gotStates Output
	if err := json.Unmarshal(f.bodies[0], &gotStates); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&gotStates, out) {
		t.Errorf("states sent %+v, want %+v", gotStates, *out)
	}

	var gotEvent map[string]string
	if err := json.Unmarshal(f.bodies[1], &gotEvent); err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"layer": "engine", "status": "DONE"}; !reflect.DeepEqual(gotEvent, want) {
		t.Errorf("event %v, want %v", gotEvent, want)
	}
}

// If the API rejects the states, the engine reports why and never says DONE.
func TestPostOutputRejectedStates(t *testing.T) {
	var f fakeAPI
	srv := f.server(t, http.StatusBadRequest)

	err := PostOutput(srv.URL, sampleOutput())
	if err == nil {
		t.Fatal("want an error when the API answers 400")
	}
	if !strings.Contains(err.Error(), "bad agent id") {
		t.Errorf("error %q should include the API's message", err)
	}
	if len(f.paths) != 1 {
		t.Errorf("requests %v: the DONE event must not be sent after a failed POST", f.paths)
	}
}

// An API that isn't running is an error, not a hang.
func TestPostOutputNoServer(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	if err := PostOutput(url, sampleOutput()); err == nil {
		t.Fatal("want an error when nothing is listening")
	}
}

// FetchInput reads GET /project, ignoring the API's extra row "id" fields.
func TestFetchInput(t *testing.T) {
	const body = `{"name":"api","seed":7,"max_frames":2,
		"opinions":[{"id":1,"topic":"Economy"}],
		"opinion_states":[{"id":9,"agent_id":1,"opinion_id":1,"value":0.5,"confidence":0.2,"frame":0}],
		"locations":[{"id":1,"links":[]}],
		"location_states":[{"id":9,"agent_id":1,"location_id":1,"frame":0}],
		"agents":[{"id":1,"name":"Ana","susceptibility":0.3,"willingness":0.4}],
		"relation_states":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/project" {
			t.Errorf("%s %s, want GET /project", r.Method, r.URL.Path)
		}
		io.WriteString(w, body)
	}))
	defer srv.Close()

	in, err := FetchInput(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if in.Name != "api" || in.Seed != 7 || len(in.Agents) != 1 || in.OpinionStates[0].Value != 0.5 || in.LocationStates[0].LocationID != 1 {
		t.Errorf("got %+v", in)
	}
	if problems := Validate(in); len(problems) > 0 {
		t.Errorf("valid setup rejected: %v", problems)
	}
}

// A 404 (no project yet) is an error with the API's message.
func TestFetchInputNoProject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "record not found", http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := FetchInput(srv.URL); err == nil || !strings.Contains(err.Error(), "record not found") {
		t.Errorf("got error %v, want one mentioning the API's message", err)
	}
}
