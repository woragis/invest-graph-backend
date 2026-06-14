package path

import (
	"container/heap"
	"math"

	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

type dijkItem struct {
	node int
	dist float64
}

type dijkPQ []*dijkItem

func (p dijkPQ) Len() int           { return len(p) }
func (p dijkPQ) Less(i, j int) bool { return p[i].dist < p[j].dist }
func (p dijkPQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *dijkPQ) Push(x any)        { *p = append(*p, x.(*dijkItem)) }
func (p *dijkPQ) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

func RunDijkstra(g *pathgraph.Graph, source, target int, includeSteps bool) *PathResult {
	res := &PathResult{
		Algorithm:     AlgoDijkstra,
		SourceUserID:  g.Nodes[source].ID,
		TargetAssetID: g.Nodes[target].ID,
		TargetTicker:  g.Nodes[target].Ticker,
	}

	dist := make([]float64, len(g.Nodes))
	for i := range dist {
		dist[i] = math.MaxFloat64
	}
	parent := make([]int, len(g.Nodes))
	for i := range parent {
		parent[i] = -1
	}
	visited := make([]bool, len(g.Nodes))

	dist[source] = 0
	pq := &dijkPQ{}
	heap.Init(pq)
	heap.Push(pq, &dijkItem{node: source, dist: 0})

	if includeSteps {
		res.Steps = append(res.Steps, Step{
			Action: "enqueue", NodeID: g.Nodes[source].ID, NodeKind: "user",
			Label: g.Nodes[source].Label, Score: 0, Message: "Dijkstra: origem (custo 0)",
		})
	}

	found := false
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*dijkItem)
		if visited[cur.node] {
			continue
		}
		visited[cur.node] = true
		res.VisitedNodeIDs = append(res.VisitedNodeIDs, g.Nodes[cur.node].ID)

		if includeSteps {
			res.Steps = append(res.Steps, Step{
				Action: "visit", NodeID: g.Nodes[cur.node].ID, NodeKind: g.Nodes[cur.node].Kind,
				Label: g.Nodes[cur.node].Label, Score: cur.dist,
				Message: "Dijkstra: menor custo acumulado",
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
			alt := dist[cur.node] + e.Weight
			if alt >= dist[e.To] {
				continue
			}
			dist[e.To] = alt
			parent[e.To] = cur.node
			heap.Push(pq, &dijkItem{node: e.To, dist: alt})
			if includeSteps {
				msg := "Dijkstra: aresta possui"
				if e.Kind == pathgraph.KindSim {
					msg = "Dijkstra: similaridade relaxada"
				}
				res.Steps = append(res.Steps, Step{
					Action: "enqueue", NodeID: g.Nodes[e.To].ID, NodeKind: g.Nodes[e.To].Kind,
					Label: g.Nodes[e.To].Label, Score: alt, Message: msg,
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
				Message: "Dijkstra: caminho de maior confiança",
			})
		}
	}
	return res
}
