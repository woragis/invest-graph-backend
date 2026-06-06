-- Invest Graph: users, assets, holdings (grafo bipartido)

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name  TEXT NOT NULL,
    profile       TEXT NOT NULL CHECK (profile IN ('conservador', 'moderado', 'arrojado')),
    initials      TEXT NOT NULL DEFAULT '',
    avatar_color  TEXT NOT NULL DEFAULT '#7F77DD',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS assets (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticker        TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    asset_type    TEXT NOT NULL CHECK (asset_type IN ('acao', 'fii', 'renda_fixa', 'etf')),
    sector        TEXT NOT NULL DEFAULT '',
    risk_level    TEXT NOT NULL DEFAULT 'médio' CHECK (risk_level IN ('baixo', 'médio', 'alto')),
    yield_label   TEXT NOT NULL DEFAULT '—',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS holdings (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    asset_id    UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, asset_id)
);

CREATE INDEX IF NOT EXISTS idx_holdings_user_id ON holdings(user_id);
CREATE INDEX IF NOT EXISTS idx_holdings_asset_id ON holdings(asset_id);
CREATE INDEX IF NOT EXISTS idx_assets_ticker ON assets(ticker);
CREATE INDEX IF NOT EXISTS idx_users_profile ON users(profile);
