package path_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"github.com/unipe/invest-graph/backend/server/internal/path"
	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

func buildDemoGraph(t *testing.T) (*pathgraph.Graph, int, int) {
	t.Helper()
	anaID := uuid.New()
	brunoID := uuid.New()
	xpmlID := uuid.New()
	ana := models.User{ID: anaID, DisplayName: "Ana Lima"}
	bruno := models.User{ID: brunoID, DisplayName: "Bruno Melo"}
	xpml := models.Asset{ID: xpmlID, Ticker: "XPML11", Name: "XPML11 FII"}

	g := pathgraph.Build(pathgraph.BuildInput{
		Users: []models.User{ana, bruno},
		Portfolios: map[uuid.UUID]map[string]struct{}{
			anaID:   {"TESOURO": {}, "CDB": {}, "KNRI11": {}},
			brunoID: {"ITUB4": {}, "XPML11": {}, "TESOURO": {}, "CDB": {}},
		},
		Assets: []models.Asset{xpml},
	})
	src, _ := g.IndexOf(anaID)
	tgt, _ := g.IndexOf(xpmlID)
	return g, src, tgt
}

func TestAllPathAlgorithms_FindExplanationRoute(t *testing.T) {
	g, src, tgt := buildDemoGraph(t)
	algos := []struct {
		name string
		run  func() *path.PathResult
	}{
		{"bfs", func() *path.PathResult { return path.RunBFS(g, src, tgt, 10, false) }},
		{"dfs", func() *path.PathResult { return path.RunDFS(g, src, tgt, 10, false) }},
		{"dijkstra", func() *path.PathResult { return path.RunDijkstra(g, src, tgt, false) }},
		{"astar", func() *path.PathResult { return path.RunAStar(g, src, tgt, false) }},
		{"greedy", func() *path.PathResult { return path.RunGreedy(g, src, tgt, 10, false) }},
	}
	for _, tc := range algos {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.run()
			if !res.Found {
				t.Fatal("expected path to XPML11")
			}
			if len(res.PathNodeIDs) < 3 {
				t.Fatalf("expected user→user→asset path, got %d nodes", len(res.PathNodeIDs))
			}
			if res.PathKinds[len(res.PathKinds)-1] != "asset" {
				t.Fatalf("expected asset at end, got %v", res.PathKinds)
			}
			if res.TargetTicker != "XPML11" {
				t.Fatalf("unexpected ticker %s", res.TargetTicker)
			}
		})
	}
}

func TestBFS_StepsIncluded(t *testing.T) {
	g, src, tgt := buildDemoGraph(t)
	res := path.RunBFS(g, src, tgt, 10, true)
	if !res.Found {
		t.Fatal("expected path")
	}
	if len(res.Steps) == 0 {
		t.Fatal("expected animation steps")
	}
}
