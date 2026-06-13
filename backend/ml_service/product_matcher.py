"""
Product name matching using string similarity.
Uses Jaro-Winkler similarity for fuzzy matching.
"""

import re
import jellyfish


NOISE_WORDS = {
    "buy", "online", "india", "best", "price", "new", "latest",
    "original", "genuine", "pack", "combo", "set", "free", "shipping",
    "delivery", "sale", "offer", "discount", "deal",
}


def match_products(product_name: str, candidates: list[str]) -> list[dict]:
    """Match a product name against a list of candidates.
    Returns candidates with similarity >= 0.5, sorted by score descending.
    """
    normalized_name = _normalize(product_name)

    matches = []
    for i, candidate in enumerate(candidates):
        normalized_candidate = _normalize(candidate)

        # Jaro-Winkler similarity
        jw_score = jellyfish.jaro_winkler_similarity(
            normalized_name, normalized_candidate
        )

        # Token-based Jaccard similarity as secondary signal
        jaccard = _jaccard_similarity(
            set(normalized_name.split()),
            set(normalized_candidate.split()),
        )

        # Weighted blend
        score = 0.6 * jw_score + 0.4 * jaccard

        if score >= 0.5:
            matches.append({
                "index": i,
                "name": candidate,
                "similarity": round(score, 3),
            })

    # Sort by similarity descending
    matches.sort(key=lambda x: x["similarity"], reverse=True)
    return matches


def _normalize(text: str) -> str:
    """Normalize product name for comparison."""
    text = text.lower()
    # Remove parentheses content
    text = re.sub(r'\([^)]*\)', '', text)
    # Remove special chars
    text = re.sub(r'[^a-z0-9\s]', ' ', text)
    # Remove noise words
    words = [w for w in text.split() if w not in NOISE_WORDS and len(w) > 1]
    return " ".join(words)


def _jaccard_similarity(set_a: set, set_b: set) -> float:
    """Compute Jaccard similarity between two sets."""
    if not set_a or not set_b:
        return 0.0
    intersection = set_a & set_b
    union = set_a | set_b
    return len(intersection) / len(union) if union else 0.0
