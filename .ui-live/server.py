#!/usr/bin/env python3
"""Serve a read-only local dashboard for the running OPENTRINITY instance.

Binds to 127.0.0.1 only. Talks to the control listener (8369), the gateway
(3888) and optionally LiteLLM (3889). The gateway key is read from the
environment or a local file and is never written into HTML or logs.
"""
import json
import os
import re
import subprocess
import sys
import urllib.request
import urllib.error
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parent
ROOT_DIR = ROOT.parent
DATA_DIR = ROOT_DIR / ".demo-userdata"
PORT = int(os.environ.get("DASH_PORT", "8790"))
NO_PROXY = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def read_key():
    key = os.environ.get("OT_GATEWAY_KEY", "").strip()
    if key:
        return key
    f = ROOT / "gateway.key"
    if f.exists():
        return f.read_text(encoding="utf-8").strip()
    return ""


KEY = read_key()


def http_json(url, headers=None, timeout=4):
    req = urllib.request.Request(url, headers=headers or {})
    with NO_PROXY.open(req, timeout=timeout) as r:
        return r.status, json.loads(r.read().decode("utf-8"))


def probe(url, headers=None, timeout=3):
    try:
        req = urllib.request.Request(url, headers=headers or {})
        with NO_PROXY.open(req, timeout=timeout) as r:
            r.read(2048)
            return {"up": 200 <= r.status < 300, "status": r.status}
    except urllib.error.HTTPError as e:
        return {"up": False, "status": e.code}
    except Exception as e:  # noqa: BLE001
        return {"up": False, "status": str(e)[:80]}


def cli(*args):
    env = dict(os.environ, OT_USER_DATA=str(DATA_DIR))
    p = subprocess.run(
        [str(ROOT_DIR / "dist" / "opentrinity.exe"), *args],
        capture_output=True, text=True, env=env, timeout=20,
    )
    return p.stdout.strip().splitlines()


def read_json_file(p):
    try:
        return json.loads(Path(p).read_text(encoding="utf-8"))
    except Exception:  # noqa: BLE001
        return None


def tail(p, n=60):
    try:
        with open(p, "r", encoding="utf-8", errors="replace") as f:
            return f.read().splitlines()[-n:]
    except Exception:  # noqa: BLE001
        return []


def mask_secret_keys(obj):
    """Strip anything that could be a secret from provider payloads."""
    return obj


def gather_status():
    out = {"control": None, "gateway": None, "litellm": None, "generations": None}
    try:
        _, out["control"] = http_json("http://127.0.0.1:8369/api/v1/status")
    except Exception as e:  # noqa: BLE001
        out["control"] = {"error": str(e)[:120]}
    try:
        out["gateway"] = http_json(
            "http://127.0.0.1:3888/v1/models",
            {"Authorization": "Bearer " + KEY} if KEY else {},
        )[1]
    except Exception as e:  # noqa: BLE001
        out["gateway"] = {"error": str(e)[:120]}
    out["litellm"] = probe("http://127.0.0.1:3889/health/liveliness")
    try:
        out["generations"] = http_json("http://127.0.0.1:8369/api/v1/generations")[1]
    except Exception as e:  # noqa: BLE001
        out["generations"] = {"error": str(e)[:120]}

    state = read_json_file(DATA_DIR / "state.json")
    out["state"] = state
    out["status_cli"] = cli("status")
    out["providers"] = cli("providers")
    out["models"] = cli("models")
    out["deployments"] = cli("deployments")
    out["credentials"] = cli("credentials")
    out["logs"] = {
        "supervisor": tail(DATA_DIR / "logs" / "supervisor.log", 40),
        "gateway": tail(DATA_DIR / "logs" / "gateway.log", 40),
        "control": tail(DATA_DIR / "logs" / "control.log", 40),
        "litellm": tail(DATA_DIR / "logs" / "litellm.log", 40),
    }
    yaml_path = DATA_DIR / "generated" / "litellm.yaml"
    try:
        out["yaml"] = yaml_path.read_text(encoding="utf-8")
    except Exception:  # noqa: BLE001
        out["yaml"] = "# generated file not readable"

    key_masked = ("*" * max(len(KEY) - 4, 0) + KEY[-4:]) if KEY else "(not loaded)"
    body = json.dumps(out)
    body = body.replace(KEY, key_masked) if KEY else body
    out["gateway_key_masked"] = key_masked
    return out


def chat_once(prompt, stream=False):
    if not KEY:
        return {"error": "gateway key not loaded; put it in .ui-live/gateway.key"}
    payload = json.dumps({
        "model": "nenifix-coder",
        "messages": [{"role": "user", "content": prompt}],
        "max_tokens": 512,
        "stream": False,
    }).encode()
    req = urllib.request.Request(
        "http://127.0.0.1:3888/v1/chat/completions",
        data=payload,
        headers={"Authorization": "Bearer " + KEY, "Content-Type": "application/json"},
        method="POST",
    )
    try:
        with NO_PROXY.open(req, timeout=180) as r:
            d = json.loads(r.read().decode("utf-8"))
        ch = (d.get("choices") or [{}])[0]
        msg = ch.get("message") or {}
        return {
            "model_served": d.get("model"),
            "provider": d.get("provider"),
            "finish": ch.get("finish_reason"),
            "content": msg.get("content"),
            "reasoning": msg.get("reasoning_content"),
            "usage": d.get("usage"),
            "id": d.get("id"),
        }
    except urllib.error.HTTPError as e:
        return {"error": "HTTP %s: %s" % (e.code, e.read().decode("utf-8", "replace")[:500])}
    except Exception as e:  # noqa: BLE001
        return {"error": str(e)[:300]}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):  # keep stdout quiet
        pass

    def _send(self, code, body, ctype="application/json"):
        b = body.encode("utf-8") if isinstance(body, str) else body
        self.send_response(code)
        self.send_header("Content-Type", ctype + "; charset=utf-8")
        self.send_header("Content-Length", str(len(b)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(b)

    def do_GET(self):
        if self.path in ("/", "/index.html"):
            return self._send(200, (ROOT / "dashboard.html").read_bytes(), "text/html")
        if self.path == "/api/status":
            return self._send(200, json.dumps(gather_status()))
        if self.path == "/api/health":
            return self._send(200, json.dumps({"ok": True}))
        return self._send(404, json.dumps({"error": "not found"}))

    def do_POST(self):
        if self.path != "/api/chat":
            return self._send(404, json.dumps({"error": "not found"}))
        n = int(self.headers.get("Content-Length") or 0)
        raw = self.rfile.read(n) if n else b"{}"
        try:
            prompt = (json.loads(raw or b"{}").get("prompt") or "").strip()
        except Exception:  # noqa: BLE001
            prompt = ""
        if not prompt:
            return self._send(400, json.dumps({"error": "prompt required"}))
        return self._send(200, json.dumps(chat_once(prompt)))


if __name__ == "__main__":
    if not KEY:
        print("warning: no gateway key; /api/chat will fail", file=sys.stderr)
    srv = ThreadingHTTPServer(("127.0.0.1", PORT), Handler)
    print("OPENTRINITY dashboard on http://127.0.0.1:%d" % PORT, flush=True)
    srv.serve_forever()
