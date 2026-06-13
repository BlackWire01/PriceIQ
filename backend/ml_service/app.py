import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI
from pydantic import BaseModel

from review_classifier import classify_reviews, _load_model as load_bert
from price_predictor import predict_prices
from product_matcher import match_products

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Pre-load BERT model on startup so first request isn't slow."""
    logger.info("Loading ML models...")
    try:
        load_bert()
        logger.info("BERT model loaded successfully")
    except Exception as e:
        logger.warning(f"BERT model failed to load (will retry on first request): {e}")
    yield


app = FastAPI(title="PriceIQ ML Service", version="2.0.0", lifespan=lifespan)


# ─── Request/Response Models ─────────────────────────────────────────────────


class ReviewInput(BaseModel):
    id: str
    text: str
    rating: float
    verified_purchase: bool = False
    helpful_votes: int = 0
    review_date: str = ""


class ClassifyRequest(BaseModel):
    reviews: list[ReviewInput]


class PricePoint(BaseModel):
    date: str
    price: float


class PredictRequest(BaseModel):
    listing_id: str
    history: list[PricePoint]


class MatchRequest(BaseModel):
    product_name: str
    candidates: list[str]


# ─── Endpoints ────────────────────────────────────────────────────────────────


@app.get("/health")
def health():
    from review_classifier import _model
    return {
        "status": "ok",
        "service": "priceiq-ml",
        "bert_loaded": _model is not None,
    }


@app.post("/classify-reviews")
def classify(req: ClassifyRequest):
    results = classify_reviews([r.model_dump() for r in req.reviews])
    return {"results": results}


@app.post("/predict-price")
def predict(req: PredictRequest):
    predictions = predict_prices(
        req.listing_id,
        [p.model_dump() for p in req.history],
    )
    return {"predictions": predictions}


@app.post("/match-products")
def match(req: MatchRequest):
    matches = match_products(req.product_name, req.candidates)
    return {"matches": matches}
