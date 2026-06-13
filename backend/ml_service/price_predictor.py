"""
Simple price prediction using linear regression + moving average.

For v1, this provides basic trend extrapolation.
Upgrade to Prophet/NeuralProphet when 90+ days of data is available.
"""

import numpy as np
from datetime import datetime, timedelta


def predict_prices(listing_id: str, history: list[dict]) -> list[dict]:
    """Predict prices for the next 30 days based on historical data."""
    if len(history) < 7:
        return _naive_prediction(history)

    # Parse dates and prices
    dates = []
    prices = []
    for point in history:
        try:
            dt = datetime.strptime(point["date"], "%Y-%m-%d")
            dates.append(dt)
            prices.append(point["price"])
        except (ValueError, KeyError):
            continue

    if len(prices) < 7:
        return _naive_prediction(history)

    prices_arr = np.array(prices, dtype=float)

    # Linear regression for trend
    x = np.arange(len(prices_arr), dtype=float)
    coeffs = np.polyfit(x, prices_arr, 1)
    slope, intercept = coeffs[0], coeffs[1]

    # Calculate residual std for confidence intervals
    predicted_hist = slope * x + intercept
    residual_std = np.std(prices_arr - predicted_hist)

    # Moving average (7-day) for smoothing
    window = min(7, len(prices_arr))
    ma = np.convolve(prices_arr, np.ones(window) / window, mode="valid")
    recent_ma = ma[-1] if len(ma) > 0 else prices_arr[-1]

    # Generate predictions for next 30 days
    last_date = dates[-1] if dates else datetime.now()
    predictions = []

    for day in range(1, 31):
        future_x = len(prices_arr) + day - 1
        trend_price = slope * future_x + intercept

        # Blend linear trend with recent moving average
        blend_weight = min(day / 30.0, 1.0)  # More weight to trend over time
        predicted = (1 - blend_weight * 0.5) * recent_ma + (blend_weight * 0.5) * trend_price

        # Ensure price doesn't go negative
        predicted = max(predicted, 0)

        # Confidence interval widens over time
        ci_factor = 1.0 + (day / 30.0) * 0.5
        confidence_low = max(predicted - residual_std * ci_factor * 1.96, 0)
        confidence_high = predicted + residual_std * ci_factor * 1.96

        pred_date = last_date + timedelta(days=day)

        predictions.append({
            "date": pred_date.strftime("%Y-%m-%d"),
            "predicted_price": round(float(predicted), 2),
            "confidence_low": round(float(confidence_low), 2),
            "confidence_high": round(float(confidence_high), 2),
        })

    return predictions


def _naive_prediction(history: list[dict]) -> list[dict]:
    """Fallback: return last known price as flat prediction."""
    if not history:
        return []

    last_price = history[-1].get("price", 0)
    try:
        last_date = datetime.strptime(history[-1]["date"], "%Y-%m-%d")
    except (ValueError, KeyError):
        last_date = datetime.now()

    predictions = []
    for day in range(1, 31):
        pred_date = last_date + timedelta(days=day)
        predictions.append({
            "date": pred_date.strftime("%Y-%m-%d"),
            "predicted_price": round(float(last_price), 2),
            "confidence_low": round(float(last_price * 0.9), 2),
            "confidence_high": round(float(last_price * 1.1), 2),
        })

    return predictions
