from investgraph_worker.llm import mock


def test_narrate_includes_ticker_and_score():
    snapshot = {
        "user": {"displayName": "Ana Lima", "profile": "conservador", "holdings": ["TESOURO", "CDB"]},
        "recommendation": {
            "ticker": "XPML11",
            "name": "XPML11 FII",
            "assetType": "fii",
            "riskLevel": "médio",
            "score": 0.42,
            "rank": 1,
        },
        "whyUsers": [{"displayName": "Bruno Melo", "similarity": 0.4}],
        "deterministicExplanation": "vizinhos similares possuem XPML11",
    }
    text, model, tokens = mock.narrate(snapshot)
    assert "XPML11" in text
    assert "42%" in text
    assert model == "mock"
    assert tokens > 0
    assert "não constitui recomendação" in text


def test_narrate_handles_empty_why_users():
    snapshot = {
        "user": {"profile": "moderado"},
        "recommendation": {"ticker": "ITUB4", "score": 0.2},
        "whyUsers": [],
    }
    text, model, _ = mock.narrate(snapshot)
    assert "ITUB4" in text
    assert model == "mock"
