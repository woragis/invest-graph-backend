package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	"gorm.io/gorm"
)

func (s *Service) FindByTicker(ctx context.Context, userID uuid.UUID, ticker string, p Params) (*RecommendationItem, error) {
	ticker = strings.ToUpper(strings.TrimSpace(ticker))
	if ticker == "" {
		return nil, apperrors.NotFound(apperrors.CodeExplanationPostV1ServiceTickerNotFound, apperrors.MsgExplanationPostV1ServiceTickerNotFound)
	}
	out, err := s.GetForUser(ctx, userID, p)
	if err != nil {
		return nil, err
	}
	for i := range out.Recommendations {
		if strings.EqualFold(out.Recommendations[i].Asset.Ticker, ticker) {
			return &out.Recommendations[i], nil
		}
	}
	return nil, apperrors.NotFound(apperrors.CodeExplanationPostV1ServiceTickerNotFound, apperrors.MsgExplanationPostV1ServiceTickerNotFound)
}

func (s *Service) ListHoldingsTickers(ctx context.Context, userID uuid.UUID) ([]string, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeExplanationPostV1ServiceUserNotFound, apperrors.MsgExplanationPostV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}
	tickers, err := s.holdings.ListTickersByUserID(ctx, userID)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeExplanationPostV1ServiceLoadFailed, apperrors.MsgExplanationPostV1ServiceLoadFailed, err)
	}
	return tickers, nil
}
