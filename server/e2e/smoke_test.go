//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func apiBase() string {
	if v := os.Getenv("API_BASE"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://127.0.0.1:8080"
}

func internalToken() string {
	if v := os.Getenv("INTERNAL_JOB_TOKEN"); v != "" {
		return v
	}
	return "dev-internal-token"
}

func httpJSON(t *testing.T, method, path string, body any, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, apiBase()+path, r)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("%s %s: decode json: %v body=%s", method, path, err, string(data))
		}
	}
	return res.StatusCode, out
}

func waitReady(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		res, err := http.Get(apiBase() + "/ready")
		if err == nil && res.StatusCode == http.StatusOK {
			res.Body.Close()
			return
		}
		if res != nil {
			res.Body.Close()
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatal("API not ready within timeout")
}

func findUserID(t *testing.T, name string) string {
	t.Helper()
	code, body := httpJSON(t, http.MethodGet, "/v1/users", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /v1/users status=%d", code)
	}
	items, ok := body["items"].([]any)
	if !ok || len(items) == 0 {
		t.Fatal("expected users list")
	}
	for _, it := range items {
		u, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if u["displayName"] == name {
			return fmt.Sprint(u["id"])
		}
	}
	t.Fatalf("user %q not found", name)
	return ""
}

func recommendationTickers(t *testing.T, userID string) []string {
	t.Helper()
	code, body := httpJSON(t, http.MethodGet, "/v1/users/"+userID+"/recommendations", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET recommendations status=%d body=%v", code, body)
	}
	recs, ok := body["recommendations"].([]any)
	if !ok || len(recs) == 0 {
		t.Fatal("expected recommendations")
	}
	var tickers []string
	for _, r := range recs {
		item, ok := r.(map[string]any)
		if !ok {
			continue
		}
		asset, ok := item["asset"].(map[string]any)
		if !ok {
			continue
		}
		tickers = append(tickers, fmt.Sprint(asset["ticker"]))
	}
	return tickers
}

func TestSmoke_DemoFlow(t *testing.T) {
	waitReady(t)

	code, _ := httpJSON(t, http.MethodGet, "/health", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /health status=%d", code)
	}

	code, seed := httpJSON(t, http.MethodPost, "/v1/internal/seed-demo", nil, map[string]string{
		"X-Internal-Token": internalToken(),
	})
	if code != http.StatusOK {
		t.Fatalf("POST seed-demo status=%d", code)
	}
	if seed["usersCreated"] != float64(10) {
		t.Fatalf("expected 10 users seeded, got %v", seed["usersCreated"])
	}

	anaID := findUserID(t, "Ana Lima")
	carlaID := findUserID(t, "Carla Souza")

	anaTickers := recommendationTickers(t, anaID)
	carlaTickers := recommendationTickers(t, carlaID)

	for _, want := range []string{"XPML11", "BTLG11", "ITUB4"} {
		found := false
		for _, tk := range anaTickers {
			if tk == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Ana recommendations missing %s, got %v", want, anaTickers)
		}
	}

	if anaTickers[0] == carlaTickers[0] && len(anaTickers) > 0 && len(carlaTickers) > 0 {
		// profiles differ — top pick should usually differ; allow same only if both lists differ elsewhere
		same := true
		if len(anaTickers) == len(carlaTickers) {
			for i := range anaTickers {
				if anaTickers[i] != carlaTickers[i] {
					same = false
					break
				}
			}
		} else {
			same = false
		}
		if same {
			t.Fatalf("conservador and arrojado users returned identical recommendation lists")
		}
	}

	code, graph := httpJSON(t, http.MethodGet, "/v1/graph", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /v1/graph status=%d", code)
	}
	nodes, _ := graph["nodes"].([]any)
	edges, _ := graph["edges"].([]any)
	if len(nodes) < 10 || len(edges) < 10 {
		t.Fatalf("graph too small: nodes=%d edges=%d", len(nodes), len(edges))
	}

	code, clusters := httpJSON(t, http.MethodGet, "/v1/graph/clusters?threshold=0", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /v1/graph/clusters status=%d", code)
	}
	cl, _ := clusters["clusters"].([]any)
	assignments, _ := clusters["assignments"].(map[string]any)
	if len(cl) == 0 {
		t.Fatal("expected at least one cluster")
	}
	if len(assignments) != 10 {
		t.Fatalf("expected 10 cluster assignments, got %d", len(assignments))
	}

	code, _ = httpJSON(t, http.MethodGet, "/v1/users/"+anaID+"/similarity", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET similarity status=%d", code)
	}

	for _, algo := range []string{"bfs", "dfs", "dijkstra", "astar", "greedy"} {
		t.Run("path_"+algo, func(t *testing.T) {
			code, pathOut := httpJSON(t, http.MethodPost, "/v1/users/"+anaID+"/paths", map[string]any{
				"algorithm":    algo,
				"targetTicker": "XPML11",
				"includeSteps": true,
				"maxHops":      12,
			}, nil)
			if code != http.StatusOK {
				t.Fatalf("POST paths status=%d body=%v", code, pathOut)
			}
			if pathOut["found"] != true {
				t.Fatalf("expected path to XPML11 for %s", algo)
			}
			labels, _ := pathOut["pathLabels"].([]any)
			if len(labels) < 3 {
				t.Fatalf("expected user→user→asset path, got %v", labels)
			}
		})
	}

	topTicker := anaTickers[0]
	code, enq := httpJSON(t, http.MethodPost,
		"/v1/users/"+anaID+"/recommendations/"+topTicker+"/explain", nil, nil)
	if code != http.StatusAccepted {
		t.Fatalf("POST explain status=%d body=%v", code, enq)
	}
	jobID, ok := enq["jobId"].(string)
	if !ok || jobID == "" {
		t.Fatalf("missing jobId: %v", enq)
	}

	var narrative string
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		code, job := httpJSON(t, http.MethodGet, "/v1/explanation-jobs/"+jobID, nil, nil)
		if code != http.StatusOK {
			t.Fatalf("GET explanation job status=%d", code)
		}
		status, _ := job["status"].(string)
		if status == "completed" {
			narrative, _ = job["narrative"].(string)
			break
		}
		if status == "failed" {
			t.Fatalf("explain job failed: %v", job["errorMessage"])
		}
		time.Sleep(800 * time.Millisecond)
	}
	if strings.TrimSpace(narrative) == "" {
		t.Fatal("expected non-empty narrative from worker")
	}
	if !strings.Contains(strings.ToUpper(narrative), strings.ToUpper(topTicker)) {
		t.Fatalf("narrative should mention %s: %q", topTicker, narrative)
	}
}
