"""Screenshot every patient-app screen and some games in Tamil and Hindi from the
web build, at a phone's size, for the reviewers to check text shaping and fit
(GAP-REGISTER G-198). Real phones are still needed: Android draws text with its
own shaping engine.

  python3 -P tools/i18n/screens.py WEB_BUILD_DIR OUT_DIR
"""
import functools, http.server, pathlib, socketserver, sys, threading
from playwright.sync_api import sync_playwright

web, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)

class H(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Cross-Origin-Opener-Policy", "same-origin")
        self.send_header("Cross-Origin-Embedder-Policy", "require-corp")
        super().end_headers()
    def log_message(self, *a): pass

srv = socketserver.TCPServer(("127.0.0.1", 4210), functools.partial(H, directory=str(web)))
threading.Thread(target=srv.serve_forever, daemon=True).start()
screens = ["language", "signin", "privacy", "home", "library", "progress", "settings", "readiness", "rest", "session_done", "safety", "daily_life"]
games = ["d2_sort_deliveries", "d4_shopping_list", "d7_emotion_context", "d6_shop_budget"]
n = 0
with sync_playwright() as p:
    b = p.chromium.launch(executable_path="/usr/bin/google-chrome", args=["--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--ignore-gpu-blocklist"])
    pg = b.new_page(viewport={"width": 412, "height": 915}, device_scale_factor=1)
    errors = []
    pg.on("pageerror", lambda e: errors.append(str(e)))
    for lang in ("ta", "hi"):
        for frag in [f"screen={s}" for s in screens] + [f"play={g}&level=3" for g in games]:
            pg.goto("about:blank")
            pg.goto(f"http://127.0.0.1:4210/index.html?v={n}#{frag}&lang={lang}")
            pg.wait_for_timeout(6000)
            name = frag.split("=")[1].split("&")[0]
            pg.screenshot(path=str(out / f"{lang}-{name}.png"))
            n += 1
    b.close()
srv.shutdown()
print(f"{n} screenshots in {out}; page errors: {len(errors)}")
for e in errors[:5]:
    print("  ", e[:200])
