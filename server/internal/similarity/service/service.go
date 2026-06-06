package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type UserReader interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	ListAll(ctx context.Context) ([]models.User, error)
}

type HoldingReader interface {
	ListTickersByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type Service struct {
	users    UserReader
	holdings HoldingReader
}

func New(users UserReader, holdings HoldingReader) *Service {
	return &Service{users: users, holdings: holdings}
}

type Neighbor struct {
	UserID          uuid.UUID `json:"userId"`
	DisplayName     string    `json:"displayName"`
	Profile         string    `json:"profile"`
	Similarity      float64   `json:"similarity"`
	SharedHoldings  []string  `json:"sharedHoldings"`
}

type Result struct {
	UserID    uuid.UUID  `json:"userId"`
	Neighbors []Neighbor `json:"neighbors"`
}

func (s *Service) GetForUser(ctx context.Context, userID uuid.UUID, k int, minSim float64) (*Result, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeSimilarityGetV1ServiceUserNotFound, apperrors.MsgSimilarityGetV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeSimilarityGetV1ServiceLoadFailed, apperrors.MsgSimilarityGetV1ServiceLoadFailed, err)
	}
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeSimilarityGetV1ServiceLoadFailed, apperrors.MsgSimilarityGetV1ServiceLoadFailed, err)
	}
	targetTickers, err := s.tickerSet(ctx, userID)
	if err != nil {
		return nil, err
	}

	var neighbors []Neighbor
	for _, u := range users {
		if u.ID == userID {
			continue
		}
		other, err := s.tickerSet(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		sim := recsvc.Jaccard(targetTickers, other)
		if sim <= minSim {
			continue
		}
		shared := sharedTickers(targetTickers, other)
		neighbors = append(neighbors, Neighbor{
			UserID:         u.ID,
			DisplayName:    u.DisplayName,
			Profile:        u.Profile,
			Similarity:     sim,
			SharedHoldings: shared,
		})
	}
	sort.Slice(neighbors, func(i, j int) bool { return neighbors[i].Similarity > neighbors[j].Similarity })
	if k > 0 && len(neighbors) > k {
		neighbors = neighbors[:k]
	}
	return &Result{UserID: userID, Neighbors: neighbors}, nil
}

func (s *Service) tickerSet(ctx context.Context, userID uuid.UUID) (map[string]struct{}, error) {
	tickers, err := s.holdings.ListTickersByUserID(ctx, userID)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeSimilarityGetV1ServiceLoadFailed, apperrors.MsgSimilarityGetV1ServiceLoadFailed, err)
	}
	set := make(map[string]struct{}, len(tickers))
	for _, t := range tickers {
		set[strings.ToUpper(t)] = struct{}{}
	}
	return set, nil
}

func sharedTickers(a, b map[string]struct{}) []string {
	var out []string
	for t := range a {
		if _, ok := b[t]; ok {
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}
