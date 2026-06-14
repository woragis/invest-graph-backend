package service

import (
	"context"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
)

type HoldingReader interface {
	ListTickersByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type Service struct {
	users    *userrepo.Repository
	holdings HoldingReader
}

func New(users *userrepo.Repository, holdings HoldingReader) *Service {
	return &Service{users: users, holdings: holdings}
}

type Member struct {
	UserID      uuid.UUID `json:"userId"`
	DisplayName string    `json:"displayName"`
	Profile     string    `json:"profile"`
}

type ClusterInfo struct {
	ID               int      `json:"id"`
	Label            string   `json:"label"`
	MemberCount      int      `json:"memberCount"`
	Members          []Member `json:"members"`
	DominantProfile  string   `json:"dominantProfile"`
	ProfileAgreement float64 `json:"profileAgreementInCluster"`
}

type Result struct {
	Algorithm          string             `json:"algorithm"`
	Modularity         float64            `json:"modularity"`
	Threshold          float64            `json:"threshold"`
	ProfileAgreement   float64            `json:"profileAgreementOverall"`
	Clusters           []ClusterInfo      `json:"clusters"`
	Assignments        map[string]int     `json:"assignments"`
}

type UserClusterResult struct {
	UserID    uuid.UUID `json:"userId"`
	ClusterID int       `json:"clusterId"`
	Cluster   ClusterInfo `json:"cluster"`
}

func (s *Service) Compute(ctx context.Context, threshold float64) (*Result, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeClusterGetV1ServiceLoadFailed, apperrors.MsgClusterGetV1ServiceLoadFailed, err)
	}
	if len(users) == 0 {
		return &Result{
			Algorithm:   "louvain",
			Threshold:   threshold,
			Clusters:    []ClusterInfo{},
			Assignments: map[string]int{},
		}, nil
	}

	portfolios := make([]map[string]struct{}, len(users))
	profiles := make([]string, len(users))
	ids := make([]uuid.UUID, len(users))
	for i, u := range users {
		ids[i] = u.ID
		profiles[i] = u.Profile
		tickers, err := s.holdings.ListTickersByUserID(ctx, u.ID)
		if err != nil {
			return nil, apperrors.InternalCause(apperrors.CodeClusterGetV1ServiceLoadFailed, apperrors.MsgClusterGetV1ServiceLoadFailed, err)
		}
		set := make(map[string]struct{}, len(tickers))
		for _, t := range tickers {
			set[t] = struct{}{}
		}
		portfolios[i] = set
	}

	var edges []weightedEdge
	for i := 0; i < len(users); i++ {
		for j := i + 1; j < len(users); j++ {
			sim := recsvc.Jaccard(portfolios[i], portfolios[j])
			if sim > threshold {
				edges = append(edges, weightedEdge{i: i, j: j, w: sim})
			}
		}
	}

	comm, q := louvain(len(users), edges)
	dominant := dominantProfiles(profiles, comm)

	clustersMap := make(map[int][]int)
	for i, c := range comm {
		clustersMap[c] = append(clustersMap[c], i)
	}

	assignments := make(map[string]int, len(users))
	clusterInfos := make([]ClusterInfo, 0, len(clustersMap))

	clusterIDs := make([]int, 0, len(clustersMap))
	for cid := range clustersMap {
		clusterIDs = append(clusterIDs, cid)
	}
	sort.Ints(clusterIDs)

	for _, cid := range clusterIDs {
		idxs := clustersMap[cid]
		members := make([]Member, 0, len(idxs))
		for _, idx := range idxs {
			u := users[idx]
			members = append(members, Member{
				UserID: u.ID, DisplayName: u.DisplayName, Profile: u.Profile,
			})
			assignments[u.ID.String()] = cid
		}
		sort.Slice(members, func(a, b int) bool {
			return members[a].DisplayName < members[b].DisplayName
		})
		dom := dominant[cid]
		var agree float64
		for _, m := range members {
			if m.Profile == dom {
				agree++
			}
		}
		if len(members) > 0 {
			agree /= float64(len(members))
		}
		clusterInfos = append(clusterInfos, ClusterInfo{
			ID: cid, Label: clusterLabel(cid), MemberCount: len(members),
			Members: members, DominantProfile: dom,
			ProfileAgreement: roundModularity(agree),
		})
	}

	return &Result{
		Algorithm:        "louvain",
		Modularity:       roundModularity(q),
		Threshold:        threshold,
		ProfileAgreement: roundModularity(profileAgreement(profiles, comm, dominant)),
		Clusters:         clusterInfos,
		Assignments:      assignments,
	}, nil
}

func (s *Service) GetUserCluster(ctx context.Context, userID uuid.UUID, threshold float64) (*UserClusterResult, error) {
	all, err := s.Compute(ctx, threshold)
	if err != nil {
		return nil, err
	}
	key := userID.String()
	cid, ok := all.Assignments[key]
	if !ok {
		return nil, apperrors.NotFound(apperrors.CodeClusterGetV1ServiceUserNotFound, apperrors.MsgClusterGetV1ServiceUserNotFound)
	}
	for _, c := range all.Clusters {
		if c.ID == cid {
			copy := c
			return &UserClusterResult{UserID: userID, ClusterID: cid, Cluster: copy}, nil
		}
	}
	return nil, apperrors.NotFound(apperrors.CodeClusterGetV1ServiceUserNotFound, apperrors.MsgClusterGetV1ServiceUserNotFound)
}

func dominantProfiles(profiles []string, comm []int) map[int]string {
	counts := make(map[int]map[string]int)
	for i, p := range profiles {
		c := comm[i]
		if counts[c] == nil {
			counts[c] = make(map[string]int)
		}
		counts[c][p]++
	}
	out := make(map[int]string)
	for c, m := range counts {
		best, n := "", 0
		for p, cnt := range m {
			if cnt > n {
				best, n = p, cnt
			}
		}
		out[c] = best
	}
	return out
}

func clusterLabel(id int) string {
	return "cluster-" + strconv.Itoa(id)
}
