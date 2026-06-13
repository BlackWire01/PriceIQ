"""
Hybrid fake review classifier:
  Layer 1: BERT sentiment analysis (nlptown/bert-base-multilingual-uncased-sentiment)
  Layer 2: Rule-based heuristic signals
  Final score: weighted combination of both layers

The BERT model predicts star ratings (1-5). We use sentiment-rating mismatch
as a strong fake signal — e.g., a 5-star review with negative sentiment text
is likely fake.
"""

import re
import logging
from collections import Counter
from functools import lru_cache

import torch
from transformers import AutoTokenizer, AutoModelForSequenceClassification
from scipy.special import softmax
import numpy as np

logger = logging.getLogger(__name__)

# ─── Model Loading (singleton, cached) ───────────────────────────────────────

MODEL_NAME = "nlptown/bert-base-multilingual-uncased-sentiment"
_tokenizer = None
_model = None
_device = None


def _load_model():
    """Load BERT sentiment model. Called once on first request."""
    global _tokenizer, _model, _device
    if _model is not None:
        return

    logger.info(f"Loading BERT model: {MODEL_NAME}")
    _device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    _tokenizer = AutoTokenizer.from_pretrained(MODEL_NAME)
    _model = AutoModelForSequenceClassification.from_pretrained(MODEL_NAME)
    _model.to(_device)
    _model.eval()
    logger.info(f"BERT model loaded on {_device}")


def _predict_sentiment(texts: list[str]) -> list[dict]:
    """
    Run BERT sentiment prediction on a batch of texts.
    Returns list of {predicted_stars: int, confidence: float, star_probs: [5 floats]}
    """
    _load_model()

    results = []
    # Process in batches of 16 to manage memory
    batch_size = 16
    for i in range(0, len(texts), batch_size):
        batch = texts[i : i + batch_size]
        # Truncate to 512 tokens max
        encoded = _tokenizer(
            batch,
            padding=True,
            truncation=True,
            max_length=512,
            return_tensors="pt",
        ).to(_device)

        with torch.no_grad():
            outputs = _model(**encoded)
            logits = outputs.logits.cpu().numpy()

        for j in range(len(batch)):
            probs = softmax(logits[j])
            predicted_stars = int(np.argmax(probs)) + 1  # 1-5
            confidence = float(probs[predicted_stars - 1])
            results.append({
                "predicted_stars": predicted_stars,
                "confidence": confidence,
                "star_probs": [float(p) for p in probs],
            })

    return results


# ─── Main Classification ─────────────────────────────────────────────────────


def classify_reviews(reviews: list[dict]) -> list[dict]:
    """
    Classify a batch of reviews as fake or genuine using hybrid approach:
      1. BERT sentiment analysis → detect sentiment-rating mismatch
      2. Rule-based heuristics → structural/behavioral signals
      3. Combine with 0.45 BERT + 0.55 heuristic weighting
    """
    if not reviews:
        return []

    # Detect text duplicates within the batch
    text_counts = Counter(r["text"].strip().lower()[:100] for r in reviews)

    # Run BERT on all review texts
    texts = [r.get("text", "")[:512] for r in reviews]
    try:
        sentiments = _predict_sentiment(texts)
    except Exception as e:
        logger.error(f"BERT prediction failed, falling back to heuristics only: {e}")
        sentiments = [None] * len(reviews)

    results = []
    for review, sentiment in zip(reviews, sentiments):
        heuristic_score = _heuristic_score(review, text_counts)
        bert_score = _bert_fake_score(review, sentiment) if sentiment else 0.0

        # Weighted combination
        if sentiment is not None:
            final_score = 0.45 * bert_score + 0.55 * heuristic_score
        else:
            final_score = heuristic_score

        final_score = min(final_score, 1.0)
        is_fake = final_score >= 0.55

        results.append({
            "review_id": review["id"],
            "is_fake": is_fake,
            "fake_confidence": round(final_score, 3),
        })

    return results


# ─── BERT-based Score ─────────────────────────────────────────────────────────


def _bert_fake_score(review: dict, sentiment: dict) -> float:
    """
    Use BERT sentiment prediction to detect fake reviews.
    Key signal: mismatch between the star rating given and BERT's predicted sentiment.
    """
    score = 0.0
    given_rating = review.get("rating", 3.0)
    predicted_stars = sentiment["predicted_stars"]
    confidence = sentiment["confidence"]
    star_probs = sentiment["star_probs"]

    # Sentiment-rating mismatch (the core signal)
    rating_diff = abs(given_rating - predicted_stars)

    if rating_diff >= 3:
        # Extreme mismatch: 5-star review but BERT says 1-2 star sentiment (or vice versa)
        score += 0.7 * confidence
    elif rating_diff >= 2:
        # Significant mismatch
        score += 0.45 * confidence
    elif rating_diff >= 1:
        # Mild mismatch
        score += 0.15 * confidence

    # Suspiciously extreme: review is 5 stars but BERT is very confident it's negative
    if given_rating >= 4.5 and predicted_stars <= 2 and confidence > 0.5:
        score += 0.2

    # Review is 1 star but BERT detects positive sentiment
    if given_rating <= 1.5 and predicted_stars >= 4 and confidence > 0.5:
        score += 0.2

    # Low BERT confidence on any prediction → text might be generic/meaningless
    if confidence < 0.3:
        score += 0.1

    # Probability spread: if BERT is confused (uniform distribution), text may be nonsensical
    entropy = -sum(p * np.log(p + 1e-10) for p in star_probs)
    max_entropy = np.log(5)
    if entropy > 0.85 * max_entropy:
        score += 0.1

    return min(score, 1.0)


# ─── Heuristic Score ─────────────────────────────────────────────────────────


def _heuristic_score(review: dict, text_counts: Counter) -> float:
    """Compute a fake probability from structural/behavioral signals."""
    score = 0.0
    text = review.get("text", "")
    rating = review.get("rating", 3.0)
    verified = review.get("verified_purchase", False)
    helpful = review.get("helpful_votes", 0)
    stripped = text.strip()

    # 1. Very short review
    if len(stripped) < 20:
        score += 0.3
    elif len(stripped) < 50:
        score += 0.1

    # 2. Not verified purchase
    if not verified:
        score += 0.15

    # 3. Extreme rating with short text
    if rating in (1.0, 5.0) and len(stripped) < 50:
        score += 0.15

    # 4. All caps
    alpha_chars = [c for c in text if c.isalpha()]
    if alpha_chars and sum(1 for c in alpha_chars if c.isupper()) / len(alpha_chars) > 0.7:
        score += 0.15

    # 5. Excessive punctuation
    if len(re.findall(r"[!?]{2,}", text)) >= 2:
        score += 0.1

    # 6. No helpful votes
    if helpful == 0:
        score += 0.05

    # 7. Duplicate text in batch
    text_key = stripped.lower()[:100]
    if text_counts.get(text_key, 0) > 1:
        score += 0.3

    # 8. Generic phrases
    generic_phrases = [
        "best product", "worst product", "amazing product",
        "very good", "very bad", "nice product", "good product",
        "waste of money", "value for money", "must buy",
        "highly recommend", "do not buy", "totally worth",
        "superb quality", "poor quality",
    ]
    text_lower = text.lower()
    generic_hits = sum(1 for p in generic_phrases if p in text_lower)
    if generic_hits >= 2:
        score += 0.15
    elif generic_hits == 1 and len(stripped) < 80:
        score += 0.1

    # 9. Repetitive characters (e.g., "gooooood", "baaad")
    if re.search(r"(.)\1{4,}", text.lower()):
        score += 0.1

    return min(score, 1.0)
