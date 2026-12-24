#!/usr/bin/env python3
"""ORBITAL-NEXUS lightweight Python AI/ML worker (stdlib HTTP server).

Provides z-score anomaly evaluation and horizon forecasting for 5G NR cell KPIs.
Uses only Python stdlib by default to fit constrained 5.7-8 GB development hosts.
All responses are explicitly labelled with model_version and data_origin.
"""

from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os


def forecast(payload: dict) -> dict:
    prb = float(payload.get("prb_utilization_pct", 50.0))
    dl = float(payload.get("dl_throughput_mbps", 380.0))
    horizon = int(payload.get("horizon_minutes", 30))

    # Damped linear projection reflecting sustained congestion growth.
    growth_factor = 1.0 + min(0.18, 0.002 * horizon)
    predicted_prb = round(min(100.0, prb * growth_factor), 1)
    predicted_dl = round(max(15.0, dl * max(0.75, 1.0 - 0.0025 * horizon)), 1)

    if predicted_prb >= 90.0 or predicted_dl < 120.0:
        risk = "CRITICAL"
    elif predicted_prb >= 78.0 or predicted_dl < 200.0:
        risk = "HIGH"
    elif predicted_prb >= 65.0:
        risk = "MEDIUM"
    else:
        risk = "LOW"

    return {
        "element_id": payload.get("element_id", "unknown"),
        "horizon_minutes": horizon,
        "predicted_prb_pct": predicted_prb,
        "predicted_dl_mbps": predicted_dl,
        "risk_level": risk,
        "confidence": 0.81,
        "model_version": "py-forecast-damped@1.0.0",
        "data_origin": os.getenv("DATA_ORIGIN", "SIMULATED"),
        "evaluated_at": datetime.now(timezone.utc).isoformat(),
    }


def anomaly(payload: dict) -> dict:
    series = [float(x) for x in payload.get("values", [])]
    if len(series) < 3:
        return {
            "anomaly_detected": False,
            "z_score": 0.0,
            "reason": "insufficient window (need >= 3 samples)",
            "model_version": "py-zscore@1.0.0",
            "data_origin": os.getenv("DATA_ORIGIN", "SIMULATED"),
        }
    hist = series[:-1]
    latest = series[-1]
    mean = sum(hist) / len(hist)
    var = sum((x - mean) ** 2 for x in hist) / len(hist)
    std = var ** 0.5 or 1e-6
    z = (latest - mean) / std
    return {
        "anomaly_detected": abs(z) >= 2.5,
        "z_score": round(z, 3),
        "latest": latest,
        "baseline_mean": round(mean, 3),
        "model_version": "py-zscore@1.0.0",
        "data_origin": os.getenv("DATA_ORIGIN", "SIMULATED"),
    }


class Handler(BaseHTTPRequestHandler):
    def _send(self, code: int, body: dict) -> None:
        raw = json.dumps(body).encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self) -> None:
        if self.path == "/healthz":
            self._send(200, {
                "status": "ok",
                "service": "ai-engine",
                "runtime": "python-stdlib",
                "data_origin": os.getenv("DATA_ORIGIN", "SIMULATED"),
            })
            return
        self._send(404, {"error": "not found"})

    def do_POST(self) -> None:
        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length) if length > 0 else b"{}"
        try:
            payload = json.loads(raw.decode("utf-8"))
        except json.JSONDecodeError:
            self._send(400, {"error": "invalid json"})
            return

        if self.path == "/forecast":
            self._send(200, forecast(payload))
            return
        if self.path == "/anomaly":
            self._send(200, anomaly(payload))
            return
        self._send(404, {"error": "not found"})

    def log_message(self, fmt: str, *args) -> None:
        print(f"[ai-engine] {self.address_string()} - {fmt % args}", flush=True)


if __name__ == "__main__":
    host = os.getenv("AI_ENGINE_HOST", "0.0.0.0")
    port = int(os.getenv("AI_ENGINE_PORT", "8090"))
    print(f"ORBITAL-NEXUS ai-engine listening on {host}:{port}", flush=True)
    HTTPServer((host, port), Handler).serve_forever()
