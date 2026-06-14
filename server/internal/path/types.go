package path

import "github.com/google/uuid"

const (
	AlgoBFS      = "bfs"
	AlgoDFS      = "dfs"
	AlgoDijkstra = "dijkstra"
	AlgoAStar    = "astar"
	AlgoGreedy   = "greedy"
)

type Step struct {
	Action    string      `json:"action"`
	NodeID    uuid.UUID   `json:"nodeId,omitempty"`
	NodeKind  string      `json:"nodeKind,omitempty"`
	Label     string      `json:"label,omitempty"`
	Hop       int         `json:"hop,omitempty"`
	Score     float64     `json:"score,omitempty"`
	Path      []uuid.UUID `json:"path,omitempty"`
	Neighbors []uuid.UUID `json:"neighbors,omitempty"`
	Message   string      `json:"message,omitempty"`
}

type PathResult struct {
	Algorithm      string      `json:"algorithm"`
	SourceUserID   uuid.UUID   `json:"sourceUserId"`
	TargetAssetID  uuid.UUID   `json:"targetAssetId"`
	TargetTicker   string      `json:"targetTicker"`
	Found          bool        `json:"found"`
	PathNodeIDs    []uuid.UUID `json:"pathNodeIds"`
	PathLabels     []string    `json:"pathLabels"`
	PathKinds      []string    `json:"pathKinds"`
	HopCount       int         `json:"hopCount"`
	TotalCost      float64     `json:"totalCost"`
	VisitedCount   int         `json:"visitedCount"`
	VisitedNodeIDs []uuid.UUID `json:"visitedNodeIds"`
	Steps          []Step      `json:"steps,omitempty"`
}
