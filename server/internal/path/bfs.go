package path

import (
	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

func RunBFS(g *pathgraph.Graph, source, target int, maxHops int, includeSteps bool) *PathResult {
	if maxHops <= 0 {
		maxHops = 12
	}
	res := &PathResult{
		Algorithm:     AlgoBFS,
		SourceUserID:  g.Nodes[source].ID,
		TargetAssetID: g.Nodes[target].ID,
		TargetTicker:  g.Nodes[target].Ticker,
	}

	parent := make([]int, len(g.Nodes))
	for i := range parent {
		parent[i] = -1
	}
	hop := make([]int, len(g.Nodes))
	for i := range hop {
		hop[i] = -1
	}
	visited := make([]bool, len(g.Nodes))

	queue := []int{source}
	visited[source] = true
	hop[source] = 0
	res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[source].ID)

	if includeSteps {
		res.Steps = append(res.Steps, Step{
			Action: "visit", NodeID: g.Nodes[source].ID, NodeKind: "user",
			Label: g.Nodes[source].Label, Hop: 0, Message: "BFS: origem enfileirada",
		})
	}

	head := 0
	found := false
	for head < len(queue) && !found {
		cur := queue[head]
		head++
		if cur == target {
			found = true
			break
		}
		if hop[cur] >= maxHops {
			continue
		}

		var neighbors []int
		for _, e := range g.Adj[cur] {
			if !visited[e.To] {
				neighbors = append(neighbors, e.To)
			}
		}
		if includeSteps && len(neighbors) > 0 {
			res.Steps = append(res.Steps, Step{
				Action: "expand", NodeID: g.Nodes[cur].ID, NodeKind: g.Nodes[cur].Kind,
				Label: g.Nodes[cur].Label, Hop: hop[cur], Neighbors: nodeIDs(g, neighbors),
				Message: "BFS: expandindo vizinhos",
			})
		}

		for _, next := range neighbors {
			visited[next] = true
			parent[next] = cur
			hop[next] = hop[cur] + 1
			res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[next].ID)
			queue = append(queue, next)
			if includeSteps {
				res.Steps = append(res.Steps, Step{
					Action: "enqueue", NodeID: g.Nodes[next].ID, NodeKind: g.Nodes[next].Kind,
					Label: g.Nodes[next].Label, Hop: hop[next], Message: "BFS: nó descoberto",
				})
			}
			if next == target {
				found = true
				break
			}
		}
	}

	res.VisitedCount = len(res.VisitedNodeIDs)
	if found {
		path := reconstructIndices(parent, source, target)
		fillPathResult(res, g, path)
		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "found", Path: res.PathNodeIDs, Hop: res.HopCount,
				Message: "BFS: caminho mais curto encontrado",
			})
		}
	}
	return res
}
