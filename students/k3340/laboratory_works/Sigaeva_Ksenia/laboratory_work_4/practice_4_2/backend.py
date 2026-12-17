"""Small local API for the Vue 4.2 exercise."""

import json
from http.server import BaseHTTPRequestHandler, HTTPServer


warriors = []
allowed_origins = {"http://localhost:5173", "http://127.0.0.1:5173"}


class Handler(BaseHTTPRequestHandler):
    def send_json(self, status, value):
        body = b"" if status == 204 else json.dumps(value, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        origin = self.headers.get("Origin")
        if origin in allowed_origins:
            self.send_header("Vary", "Origin")
            self.send_header("Access-Control-Allow-Origin", origin)
            self.send_header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
            self.send_header("Access-Control-Allow-Headers", "Content-Type")
        self.end_headers()
        self.wfile.write(body)

    def do_OPTIONS(self):
        self.send_json(204, {})

    def do_GET(self):
        if self.path == "/warriors/list/":
            self.send_json(200, {
                "count": len(warriors),
                "next": None,
                "previous": None,
                "results": warriors[:20],
            })
        else:
            self.send_json(404, {"error": "Not found"})

    def do_POST(self):
        if self.path != "/warrior/create1":
            self.send_json(404, {"error": "Not found"})
            return
        try:
            length = int(self.headers.get("Content-Length", "0"))
            if length < 1 or length > 65536:
                raise ValueError("Invalid body size")
            value = json.loads(self.rfile.read(length))
            name = value["name"]
            race = value["race"]
            if not isinstance(name, str) or not 1 <= len(name.strip()) <= 120:
                raise ValueError("Invalid name")
            if race not in ("s", "d", "t"):
                raise ValueError("Invalid race")
        except (ValueError, KeyError, TypeError):
            self.send_json(400, {"error": "Expected name and race (s, d or t)"})
            return
        warrior = {"id": len(warriors) + 1, "name": name.strip(), "race": race}
        warriors.append(warrior)
        self.send_json(201, warrior)


if __name__ == "__main__":
    server = HTTPServer(("127.0.0.1", 8000), Handler)
    print("Practice API: http://127.0.0.1:8000")
    server.serve_forever()
