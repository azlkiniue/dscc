package docker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dockerclient "github.com/docker/docker/client"
)

func TestSDKClient_ListInspectRemove(t *testing.T) {
	now := time.Now().UTC()

	// Test server that implements minimal endpoints used by the SDK client.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && strings.Contains(r.URL.Path, "/containers/json"):
			// return two containers
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"Id":"id1"},{"Id":"id2"}]`))
			return
		case r.Method == "GET" && strings.Contains(r.URL.Path, "/containers/") && strings.Contains(r.URL.Path, "/json"):
			// /containers/{id}/json
			parts := strings.Split(r.URL.Path, "/")
			// find the path segment after "containers"
			id := ""
			for i := range parts {
				if parts[i] == "containers" && i+1 < len(parts) {
					id = parts[i+1]
					break
				}
			}
			if id == "id1" {
				resp := map[string]interface{}{
					"Id":      "id1",
					"Name":    "/one",
					"Created": now.Add(-24 * time.Hour).Format(time.RFC3339Nano),
					"Config":  map[string]interface{}{"Image": "busybox"},
					"State":   map[string]interface{}{"FinishedAt": now.Add(-3 * time.Hour).Format(time.RFC3339Nano), "Status": "exited", "ExitCode": 0},
				}
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
			// id2 is running
			resp := map[string]interface{}{
				"Id":      "id2",
				"Name":    "/two",
				"Created": now.Add(-1 * time.Hour).Format(time.RFC3339Nano),
				"Config":  map[string]interface{}{"Image": "alpine"},
				"State":   map[string]interface{}{"FinishedAt": "0001-01-01T00:00:00Z", "Status": "running", "ExitCode": 0},
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		case r.Method == "DELETE" && strings.Contains(r.URL.Path, "/containers/"):
			// DELETE /containers/{id}
			parts := strings.Split(r.URL.Path, "/")
			id := ""
			for i := range parts {
				if parts[i] == "containers" && i+1 < len(parts) {
					id = parts[i+1]
					break
				}
			}
			if id == "id1" || id == "id2" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			http.NotFound(w, r)
			return
		case r.Method == "GET" && strings.Contains(r.URL.Path, "_ping"):
			w.WriteHeader(200)
			_, _ = w.Write([]byte("OK"))
			return
		default:
			http.NotFound(w, r)
			return
		}
	}))
	defer srv.Close()

	// Create a docker client that points at the test server
	cli, err := dockerclient.NewClientWithOpts(dockerclient.WithHost(srv.URL), dockerclient.WithAPIVersionNegotiation())
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	s := &sdkClient{c: cli}

	ctx := context.Background()

	ids, err := s.ListContainers(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(ids) != 2 || ids[0] != "id1" || ids[1] != "id2" {
		t.Fatalf("unexpected ids: %v", ids)
	}

	// inspect id1
	ir, err := s.InspectContainer(ctx, "id1")
	if err != nil {
		t.Fatalf("inspect id1: %v", err)
	}
	if ir.ID != "id1" || ir.Name != "/one" || ir.Config.Image != "busybox" {
		t.Fatalf("inspect returned unexpected: %+v", ir)
	}

	// remove id1
	if err := s.RemoveContainer(ctx, "id1", false); err != nil {
		t.Fatalf("remove id1: %v", err)
	}

	// removing unknown id should return error
	if err := s.RemoveContainer(ctx, "missing", false); err == nil {
		t.Fatalf("expected error removing missing id")
	}
}
