import json


def narrate(snapshot: dict) -> tuple[str, str, int]:
    user = snapshot.get("user", {})
    rec = snapshot.get("recommendation", {})
    why = snapshot.get("whyUsers", [])
    names = ", ".join(w.get("displayName", "").split()[0] for w in why[:3] if w.get("displayName"))
    ticker = rec.get("ticker", "—")
    score = int(round(float(rec.get("score", 0)) * 100))
    profile = user.get("profile", "—")
    text = (
        f"Com base no perfil {profile} e na similaridade Jaccard no grafo, "
        f"{ticker} aparece com score {score}% porque usuários parecidos"
        + (f" ({names})" if names else "")
        + " também possuem este ativo. "
        "Esta explicação é educacional e não constitui recomendação de investimento."
    )
    return text, "mock", 120
