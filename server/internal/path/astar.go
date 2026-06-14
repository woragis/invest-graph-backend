package path

import (
	"container/heap"
	"math"

	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

type astarItem struct {
	node int
	g    float64
	f    float64
}

type astarPQ []*astarItem

func (p astarPQ) Len() int           { return len(p) }
func (p astarPQ) Less(i, j int) bool { return p[i].f < p[j].f }
func (p astarPQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *astarPQ) Push(x any)        { *p = append(*p, x.(*astarItem)) }
func (p *astarPQ) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func heuristic(g *pathgraph.Graph, node, target int) float64 {
	if node == target {
		return 0
	}
	if g.Nodes[node].Kind == "asset" {
		return 1
	}
	if g.UserOwnsAsset(node, target) {
		return 0.05
	}
	return 1
}

func RunAStar(g *pathgraph.Graph, source, target int, includeSteps bool) *PathResult {
	res := &PathResult{
		Algorithm:     AlgoAStar,
		SourceUserID:  g.Nodes[source].ID,
		TargetAssetID: g.Nodes[target].ID,
		TargetTicker:  g.Nodes[target].Ticker,
	}

	gScore := make([]float64, len(g.Nodes))
	for i := range gScore {
		gScore[i] = math.MaxFloat64
	}
	parent := make([]int, len(g.Nodes))
	for i := range parent {
		parent[i] = -1
	}
	visited := make([]bool, len(g.Nodes))

	gScore[source] = 0
	startF := heuristic(g, source, target)
	pq := &astarPQ{}
	heap.Init(pq)
	heap.Push(pq, &astarItem{node: source, g: 0, f: startF})

	if includeSteps {
		res.Steps = append(res.Steps, Step{
			Action: "enqueue", NodeID: g.Nodes[source].ID, NodeKind: "user",
			Label: g.Nodes[source].Label, Score: startF, Message: "A*: origem priorizada",
		})
	}

	found := false
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*astarItem)
		if visited[cur.node] {
			continue
		}
		visited[cur.node] = true
		res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[cur.node].ID)

		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "visit", NodeID: g.Nodes[cur.node].ID, NodeKind: g.Nodes[cur.node].Kind,
				Label: g.Nodes[cur.node].Label, Score: cur.f,
				Message: "A*: expandindo nó promissor",
			})
		}

		if cur.node == target {
			found = true
			break
		}

		for _, e := range g.Adj[cur.node] {
			if visited[e.To] {
				continue
			}
			tentative := gScore[cur.node] + e.Weight
			if tentative >= gScore[e.To] {
				continue
			}
			parent[e.To] = cur.node
			gScore[e.To] = tentative
			f := tentative + heuristic(g, e.To, target)
			heap.Push(pq, &astarItem{node: e.To, g: tentative, f: f})
			if includeSteps {
				res.Steps = append(res.Steps, Step{
					Action: "enqueue", NodeID: g.Nodes[e.To].ID, NodeKind: g.Nodes[e.To].Kind,
					Label: g.Nodes[e.To].Label, Score: f, Message: "A*: vizinho enfileirado",
				})
			}
		}
	}

	res.VisitedCount = len(res.VisitedNodeIDs)
	if found {
		path := reconstructIndices(parent, source, target)
		fillPathResult(res, g, path)
		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "found", Path: res.PathNodeIDs, Hop: res.HopCount, Score: res.TotalCost,
				Message: "A*: caminho explicativo encontrado",
			})
		}
	}
	return res
}
