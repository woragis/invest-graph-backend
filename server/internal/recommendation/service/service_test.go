package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type fakeHoldings struct {
	byUser map[uuid.UUID][]string
}

func (f *fakeHoldings) ListTickersByUserID(_ context.Context, userID uuid.UUID) ([]string, error) {
	return f.byUser[userID], nil
}

type fakeUsers struct {
	users []models.User
}

func (f *fakeUsers) FindByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			copy := u
			return &copy, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakeUsers) ListAll(_ context.Context) ([]models.User, error) {
	return f.users, nil
}

type fakeAssets struct {
	byTicker map[string]models.Asset
}

func (f *fakeAssets) FindByTicker(_ context.Context, ticker string) (*models.Asset, error) {
	if a, ok := f.byTicker[ticker]; ok {
		copy := a
		return &copy, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func TestGetForUser_AnaGetsNeighborAssets(t *testing.T) {
	anaID := uuid.New()
	brunoID := uuid.New()
	elenaID := uuid.New()

	svc := New(
		&fakeUsers{users: []models.User{
			{ID: anaID, DisplayName: "Ana Lima", Profile: "conservador"},
			{ID: brunoID, DisplayName: "Bruno Melo", Profile: "moderado"},
			{ID: elenaID, DisplayName: "Elena Castro", Profile: "conservador"},
		}},
		&fakeHoldings{byUser: map[uuid.UUID][]string{
			anaID:   {"TESOURO", "CDB", "KNRI11"},
			brunoID: {"ITUB4", "XPML11", "TESOURO", "CDB"},
			elenaID: {"TESOURO", "CDB", "BTLG11"},
		}},
		&fakeAssets{byTicker: map[string]models.Asset{
			"IVVB11": {Ticker: "IVVB11", Name: "IVVB11 S&P500", AssetType: "etf"},
			"XPML11": {Ticker: "XPML11", Name: "XPML11 FII", AssetType: "fii"},
			"BTLG11": {Ticker: "BTLG11", Name: "BTLG11 FII", AssetType: "fii"},
			"ITUB4":  {Ticker: "ITUB4", Name: "Itaú", AssetType: "acao"},
		}},
	)
	svc.defaultK = 4
	svc.defaultLimit = 5

	res, err := svc.GetForUser(context.Background(), anaID, Params{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Recommendations) == 0 {
		t.Fatal("expected recommendations for Ana")
	}
	tickers := make(map[string]bool)
	for _, r := range res.Recommendations {
		tickers[r.Asset.Ticker] = true
	}
	for _, want := range []string{"XPML11", "BTLG11", "ITUB4"} {
		if !tickers[want] {
			t.Fatalf("expected %s in recommendations, got %v", want, tickers)
		}
	}
}

func TestGetForUser_UserNotFound(t *testing.T) {
	svc := New(&fakeUsers{}, &fakeHoldings{byUser: map[uuid.UUID][]string{}}, &fakeAssets{byTicker: map[string]models.Asset{}})
	_, err := svc.GetForUser(context.Background(), uuid.New(), Params{})
	if err == nil {
		t.Fatal("expected error")
	}
	var ae interface{ Error() string }
	_ = errors.As(err, &ae)
}
