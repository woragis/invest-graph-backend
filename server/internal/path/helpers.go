package path

import (
	"github.com/google/uuid"
	pathgraph "github.com/unipe/invest-graph/backend/server/internal/path/graph"
)

func nodeIDs(g *pathgraph.Graph, indices []int) []uuid.UUID {
	out := make([]uuid.UUID, len(indices))
	for i, idx := range indices {
		out[i] = g.Nodes[idx].ID
	}
	return out
}

func pathLabels(g *pathgraph.Graph, indices []int) []string {
	out := make([]string, len(indices))
	for i, idx := range indices {
		out[i] = g.Nodes[idx].Label
	}
	return out
}

func pathKinds(g *pathgraph.Graph, indices []int) []string {
	out := make([]string, len(indices))
	for i, idx := range indices {
		out[i] = g.Nodes[idx].Kind
	}
	return out
}

func reconstructIndices(parent []int, source, target int) []int {
	if parent[target] < 0 && source != target {
		return nil
	}
	cur := target
	stack := []int{target}
	for cur != source && parent[cur] >= 0 {
		cur = parent[cur]
		stack = append(stack, cur)
	}
	for i, j := 0, len(stack)-1; i < j; i, j = i+1, j-1 {
		stack[i], stack[j] = stack[j], stack[i]
	}
	if stack[0] != source {
		return nil
	}
	return stack
}

func pathCost(g *pathgraph.Graph, indices []int) float64 {
	var total float64
	for i := 0; i+1 < len(indices); i++ {
		from, to := indices[i], indices[i+1]
		for _, e := range g.Adj[from] {
			if e.To == to {
				total += e.Weight
				break
			}
		}
	}
	return total
}

func fillPathResult(res *PathResult, g *pathgraph.Graph, indices []int) {
	if len(indices) == 0 {
		res.Found = false
		return
	}
	res.Found = true
	res.PathNodeIDs = nodeIDs(g, indices)
	res.PathLabels = pathLabels(g, indices)
	res.PathKinds = pathKinds(g, indices)
	res.HopCount = len(indices) - 1
	res.TotalCost = pathCost(g, indices)
}
