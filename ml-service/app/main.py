from fastapi import FastAPI
from pydantic import BaseModel, Field
from typing import Dict, Literal, Tuple, List

app = FastAPI(title="TracerDesk ML Service", version="0.1.0")

class WalletFeatures(BaseModel):
    total_volume_usd: float = Field(ge=0, description="Total volume in USD")
    tx_frequency_per_day: float = Field(ge=0, description="Transaction frequency per day")
    unique_counterparties: float = Field(ge=0, description="Unique counterparties")
    sanctions_match: bool = False

class ClassifyRequest(BaseModel): 
    address: str = Field(min_length=3)
    chain: Literal["eth", "btc"]
    features: WalletFeatures

class ClassifyResponse(BaseModel):
    risk_score: float = Field(ge=0.0, le=1.0, description="Risk score between 0 and 1")
    classification: Literal["ILLICIT", "LICIT", "UNCERTAIN"]
    confidence_label: str = Field(description="Confidence label")
    top_features: Dict[str, float]
    model_version: str = Field(description="Model version")
    caveat: str = Field(description="Caveat about model")


@app.get("/health")
def health() -> Dict[str, str]:
    return {"status": "ok"}

def _score(payload: ClassifyRequest) -> Tuple[float, List[Tuple[str, float]]]:
    f = payload.features
    total_volume = f.total_volume_usd
    tx_frequency = f.tx_frequency_per_day
    unique_counterparties = f.unique_counterparties
    sanctions_match = 1.0 if f.sanctions_match else 0.0

    contributions = {
        "total_volume_usd": min(total_volume / 50000.0, 1.0) * 0.2,
        "tx_frequency_per_day": min(tx_frequency / 50.0, 1.0) * 0.15,
        "unique_counterparties": min(unique_counterparties / 200.0, 1.0) * 0.1,
        "sanctions_match": sanctions_match * 0.55,
    }

    risk_score = max(0.0, min(sum(contributions.values()), 1.0))
    ranked = sorted(contributions.items(), key=lambda x: x[1], reverse=True)
    return risk_score, ranked

@app.post("/classify", response_model=ClassifyResponse)
def classify(payload: ClassifyRequest) -> ClassifyResponse:
    risk_score, ranked = _score(payload)
    if risk_score >= 0.7:
        classification = "ILLICIT"
    elif risk_score <= 0.3:
        classification = "LICIT"
    else:
        classification = "UNCERTAIN"

    confidence_label = f"{risk_score * 100:.1f}% illicit probability"
    top_features = {k: round(v, 4) for k, v in ranked[:5]}
    return ClassifyResponse(
        risk_score=round(risk_score, 4),
        classification=classification,
        confidence_label=confidence_label,
        top_features=top_features,
        model_version="tracerdesk_rule_stub_v2",
        caveat="Deterministic placeholder scoring for integration; not a trained production model."
    )
