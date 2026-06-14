package path

import pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"

func RunDFS(g *pathgraph.Graph, source, target int, maxHops int, includeSteps bool) *PathResult {
	if maxHops <= 0 {
		maxHops = 12
	}
	res := &PathResult{
		Algorithm:     AlgoDFS,
		SourceUserID:  g.Nodes[source].ID,
		TargetAssetID: g.Nodes[target].ID,
		TargetTicker:  g.Nodes[target].Ticker,
	}

	onPath := make([]bool, len(g.Nodes))
	global := make([]bool, len(g.Nodes))
	stack := []int{source}
	onPath[source] = true
	global[source] = true
	res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[source].ID)

	if includeSteps {
		res.Steps = append(res.Steps, Step{
			Action: "visit", NodeID: g.Nodes[source].ID, NodeKind: "user",
			Label: g.Nodes[source].Label, Hop: 0, Message: "DFS: início da busca",
		})
	}

	var dfs func(node, depth int) bool
	dfs = func(node, depth int) bool {
		if node == target {
			return true
		}
		if depth >= maxHops {
			return false
		}
		for _, e := range g.Adj[node] {
			if onPath[e.To] {
				continue
			}
			onPath[e.To] = true
			if !global[e.To] {
				global[e.To] = true
				res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[e.To].ID)
			}
			stack = append(stack, e.To)
			if includeSteps {
				res.Steps = append(res.Steps, Step{
					Action: "visit", NodeID: g.Nodes[e.To].ID, NodeKind: g.Nodes[e.To].Kind,
					Label: g.Nodes[e.To].Label, Hop: depth + 1, Message: "DFS: descendo",
				})
			}
			if dfs(e.To, depth+1) {
				return true
			}
			stack = stack[:len(stack)-1]
			onPath[e.To] = false
			if includeSteps {
				res.Steps = append(res.Steps, Step{
					Action: "backtrack", NodeID: g.Nodes[e.To].ID, NodeKind: g.Nodes[e.To].Kind,
					Label: g.Nodes[e.To].Label, Hop: depth + 1, Message: "DFS: retrocedendo",
				})
			}
		}
		return false
	}

	if dfs(source, 0) {
		fillPathResult(res, g, stack)
		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "found", Path: res.PathNodeIDs, Hop: res.HopCount,
				Message: "DFS: caminho explicativo encontrado",
			})
		}
	}
	res.VisitedCount = len(res.VisitedNodeIDs)
	return res
}
