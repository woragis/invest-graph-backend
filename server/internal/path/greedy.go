package path

import (
	"sort"

	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

// RunGreedy walks the graph by always picking the locally best neighbor:
// highest Jaccard sim edge, boosted when that user already owns the target asset.
// Not guaranteed optimal — contrasts with BFS/Dijkstra in the demo.
func RunGreedy(g *pathgraph.Graph, source, target int, maxHops int, includeSteps bool) *PathResult {
	if maxHops <= 0 {
		maxHops = 12
	}
	res := &PathResult{
		Algorithm:     AlgoGreedy,
		SourceUserID:  g.Nodes[source].ID,
		TargetAssetID: g.Nodes[target].ID,
		TargetTicker:  g.Nodes[target].Ticker,
	}

	visited := make([]bool, len(g.Nodes))
	path := []int{source}
	visited[source] = true
	res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[source].ID)

	if includeSteps {
		res.Steps = append(res.Steps, Step{
			Action: "visit", NodeID: g.Nodes[source].ID, NodeKind: "user",
			Label: g.Nodes[source].Label, Hop: 0, Message: "Greedy: origem",
		})
	}

	found := false
	if g.UserOwnsAsset(source, target) {
		path = append(path, target)
		visited[target] = true
		res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[target].ID)
		found = true
	} else {
		current := source
		for hop := 0; hop < maxHops && !found; hop++ {
			type candidate struct {
				node  int
				score float64
			}
			var options []candidate
			for _, e := range g.Adj[current] {
				if visited[e.To] {
					continue
				}
				if score := greedyNeighborScore(g, e, target); score >= 0 {
					options = append(options, candidate{node: e.To, score: score})
				}
			}
			if len(options) == 0 {
				break
			}
			sort.Slice(options, func(i, j int) bool {
				if options[i].score == options[j].score {
					return options[i].node < options[j].node
				}
				return options[i].score > options[j].score
			})
			pick := options[0]

			if includeSteps {
				res.Steps = append(res.Steps, Step{
					Action: "pick", NodeID: g.Nodes[pick.node].ID, NodeKind: g.Nodes[pick.node].Kind,
					Label: g.Nodes[pick.node].Label, Hop: hop + 1, Score: pick.score,
					Message: "Greedy: vizinho com maior score local",
				})
			}

			path = append(path, pick.node)
			visited[pick.node] = true
			res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[pick.node].ID)
			current = pick.node

			if current == target {
				found = true
				break
			}
			if g.Nodes[current].Kind == "user" && g.UserOwnsAsset(current, target) {
				path = append(path, target)
				visited[target] = true
				res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[target].ID)
				if includeSteps {
					res.Steps = append(res.Steps, Step{
						Action: "visit", NodeID: g.Nodes[target].ID, NodeKind: "asset",
						Label: g.Nodes[target].Label, Hop: hop + 2,
						Message: "Greedy: ativo alvo via vizinho detentor",
					})
				}
				found = true
				break
			}
		}
	}

	res.VisitedCount = len(res.VisitedNodeIDs)
	if found {
		fillPathResult(res, g, path)
		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "found", Path: res.PathNodeIDs, Hop: res.HopCount, Score: res.TotalCost,
				Message: "Greedy: caminho explicativo montado",
			})
		}
	}
	return res
}

func greedyNeighborScore(g *pathgraph.Graph, e pathgraph.Edge, target int) float64 {
	if e.To == target {
		if e.Kind == pathgraph.KindOwns {
			return 1000
		}
		return -1
	}
	if e.Kind != pathgraph.KindSim || g.Nodes[e.To].Kind != "user" {
		return -1
	}
	score := e.Sim
	if g.UserOwnsAsset(e.To, target) {
		score += 2.0
	}
	return score
}
