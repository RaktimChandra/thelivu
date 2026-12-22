"""Portal audit (G-081, G-084): every page each of the seven roles can open, at
desktop (1280) and phone (390) widths, in the synthetic demo build: no console
errors, no page wider than the screen, no WCAG 2.1 A/AA violation found by axe.
Usage: tools/portal/audit.sh (builds the demo, then runs this)."""
import functools, http.server, json, pathlib, socketserver, sys, threading
from playwright.sync_api import sync_playwright
demo, out = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]); out.mkdir(parents=True, exist_ok=True)
AXE = (pathlib.Path(__file__).resolve().parents[2] / "apps/clinic-portal/node_modules/axe-core/axe.min.js").read_text()
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
    def send_head(self):  # single-page app: unknown paths serve index.html
        p = pathlib.Path(self.translate_path(self.path.split("?")[0]))
        if not p.exists(): self.path = "/index.html"
        return super().send_head()
socketserver.TCPServer.allow_reuse_address = True
srv = socketserver.TCPServer(("127.0.0.1", 0), functools.partial(H, directory=str(demo))); port = srv.server_address[1]
threading.Thread(target=srv.serve_forever, daemon=True).start()
PAGES = ["/overview", "/patients", "/alerts", "/staff", "/clinics", "/email", "/errors", "/data-quality", "/billing", "/audit", "/legal", "/account", "/help"]
ROLES = ["clinic_admin", "clinician", "clinic_viewer", "clinic_billing", "platform_admin", "platform_support", "platform_billing"]
report = {"errors": [], "axe": {}, "nav": {}, "overflow": [], "focus": [], "pages": 0}
with sync_playwright() as p:
    import os; b = p.chromium.launch(executable_path=os.environ.get("CHROME", "/usr/bin/google-chrome"), args=["--no-sandbox"])
    for role in ROLES:
        for w, h in [(1280, 860), (390, 844)]:
            ctx = b.new_context(viewport={"width": w, "height": h})
            sess = {"token": "demo", "userId": "demo-me", "role": role, "name": "Dr. Demo (synthetic data)", "clinicId": "" if role.startswith("platform") else "demo", "demo": True}
            ctx.add_init_script(f"sessionStorage.setItem('thelivu.portal.session', {json.dumps(json.dumps(sess))})")
            pg = ctx.new_page()
            pg.on("console", lambda m, r=role: m.type == "error" and report["errors"].append(f"{r}: {m.text[:200]}"))
            pg.on("pageerror", lambda e, r=role: report["errors"].append(f"{r}: PAGEERROR {str(e)[:200]}"))
            pg.goto(f"http://127.0.0.1:{port}/")
            pg.wait_for_timeout(900)
            links = pg.eval_on_selector_all("nav.nav a", "els => els.map(e => e.getAttribute('href'))")
            if w == 1280: report["nav"][role] = links
            paths = [x for x in PAGES if any(l and l.rstrip("/").endswith(x) for l in links)]
            # Deeper pages: the first patient's record and report, the first invoice.
            if "/patients" in paths:
                pg.goto(f"http://127.0.0.1:{port}/#/patients"); pg.wait_for_timeout(800)
                pid = pg.evaluate("() => { const r = document.querySelector('tr.row'); if (!r) return null; r.click(); return location.hash; }")
                pg.wait_for_timeout(300)
                if pid: h2 = pg.evaluate("location.hash").lstrip("#"); paths += [h2, h2 + "/report"]
            if "/billing" in paths:
                pg.goto(f"http://127.0.0.1:{port}/#/billing"); pg.wait_for_timeout(800)
                inv = pg.evaluate("() => { const a = [...document.querySelectorAll('a')].find(x => (x.getAttribute('href')||'').includes('/billing/invoices/')); return a ? a.getAttribute('href') : null; }")
                if inv: paths.append(inv.lstrip("#"))
            for path in paths:
                pg.goto(f"http://127.0.0.1:{port}/#{path}")
                pg.wait_for_timeout(900)
                report["pages"] += 1
                sw = pg.evaluate("document.documentElement.scrollWidth")
                if sw > w + 1: report["overflow"].append(f"{role} {w} {path}: {sw}px wide")
                pg.screenshot(path=str(out / f"{role}_{w}{path.replace('/', '_')[:60]}.png"), full_page=(w == 1280))
                if w == 1280:
                    # Keyboard: the first 15 Tab stops each show a visible focus ring.
                    pg.evaluate("() => document.activeElement && document.activeElement.blur()")
                    for stop in range(15):
                        pg.keyboard.press("Tab")
                        f = pg.evaluate("""() => { const e = document.activeElement; if (!e || e === document.body) return null;
                            const s = getComputedStyle(e); const ring = (s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0) || (s.boxShadow && s.boxShadow !== 'none');
                            return ring ? '' : (e.tagName + ' ' + (e.type || '') + ' ' + s.outlineStyle + '/' + s.outlineWidth + ' ' + (e.textContent || e.getAttribute('aria-label') || e.getAttribute('placeholder') || '').trim().slice(0, 30)); }""")
                        if f: report["focus"].append(f"{role}{path} stop {stop + 1}: {f}")
                    pg.add_script_tag(content=AXE)
                    res = pg.evaluate("async () => (await axe.run(document, {runOnly: ['wcag2a','wcag2aa','wcag21aa']})).violations.map(v => ({id: v.id, impact: v.impact, n: v.nodes.length, help: v.help, target: v.nodes[0].target.join(' ')}))")
                    for v in res:
                        report["axe"].setdefault(f"{v['id']} ({v['impact']}): {v['help']}", []).append(f"{role}{path} x{v['n']} e.g. {v['target'][:80]}")
            ctx.close()
    b.close()
srv.shutdown()
json.dump(report, open(out / "report.json", "w"), indent=1)
print("nav per role:"); [print(" ", r, [l.split('/')[-1] for l in ls]) for r, ls in report["nav"].items()]
print("console/page errors:", len(report["errors"])); [print("  ", e) for e in sorted(set(report["errors"]))[:15]]
print("pages visited:", report["pages"]); print("pages wider than the screen:", len(report["overflow"])); [print("  ", o) for o in report["overflow"][:30]]
print("focus stops without a visible ring:", len(report["focus"])); [print("  ", f) for f in sorted(set(report["focus"]))[:20]]
print("axe violation kinds:", len(report["axe"]))
for k, v in report["axe"].items(): print("  ", k, "|", len(v), "pages |", v[0])
bad = len(report["errors"]) + len(report["overflow"]) + len(report["axe"]) + len(report["focus"])
print("PORTAL AUDIT", "PASS" if bad == 0 else "FAIL", f"({report['pages']} pages)")
sys.exit(1 if bad else 0)
