"""User-acceptance scenarios, run by tools/uat/run.sh.

Each scenario is a story from the client's brief, done the way a person would do
it: in the portal with a browser, and on the patient's side with the same API
calls the app makes. A screenshot is saved after each scenario.
"""
import json
import os
import re
import subprocess
import sys
import time
import urllib.request
import uuid

from playwright.sync_api import expect, sync_playwright

API, WEB, DB, OUT = os.environ["UAT_API"], os.environ["UAT_WEB"], os.environ["UAT_DB"], os.environ["UAT_OUT"]
done, failed = [], []


def sql(q):
    return subprocess.run(["psql", DB, "-tAc", q], capture_output=True, text=True, check=True).stdout.strip()


def api(method, path, tok=None, body=None):
    req = urllib.request.Request(API + path, data=json.dumps(body).encode() if body is not None else None, method=method)
    req.add_header("Content-Type", "application/json")
    if tok:
        req.add_header("Authorization", "Bearer " + tok)
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            t = r.read()
            return r.status, json.loads(t) if t else {}
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def scenario(page, n, title):
    def wrap(fn):
        try:
            fn()
            done.append(n)
            print(f"  pass  UAT-{n:02d} {title}")
        except Exception as e:  # noqa: BLE001 - report and continue
            failed.append(n)
            print(f"  FAIL  UAT-{n:02d} {title}: {str(e)[:600]}")
            if os.environ.get("UAT_STOP"):
                page.screenshot(path=f"{OUT}/uat-{n:02d}.png", full_page=True)
                sys.exit(1)
        page.screenshot(path=f"{OUT}/uat-{n:02d}.png", full_page=True)
    return wrap


def sign_in(page, email, password):
    page.goto(WEB + "/")
    page.get_by_label("Email").fill(email)
    page.get_by_label("Password").fill(password)
    page.get_by_role("button", name=re.compile("^Sign in")).click()


def sign_out(page):
    page.get_by_role("button", name="Sign out").click()
    expect(page.get_by_label("Email")).to_be_visible()


def fill_blanks(page):
    page.get_by_role("button", name="Edit").click()
    area = page.get_by_label("Text (Markdown)")
    text = area.input_value()
    area.fill(re.sub(r"\{\{(?!VERSION|DATE|CLINIC_NAME)[A-Z_]+\}\}", "UAT value", text))
    page.get_by_role("button", name="Save draft").click()
    expect(page.get_by_text("Draft saved.")).to_be_visible()


def publish(page):
    page.get_by_role("button", name="Publish").click()
    page.locator(".confirm-box .btn:not(.ghost)").click()
    expect(page.get_by_text(re.compile("^Published"))).to_be_visible()


state = {}
with sync_playwright() as p:
    browser = p.chromium.launch(executable_path=os.environ.get("UAT_CHROME", "/usr/bin/google-chrome"), args=["--no-sandbox"])
    page = browser.new_page(viewport={"width": 1360, "height": 900})
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("console", lambda m: m.type == "error" and "403" not in m.text and errors.append(m.text))
    page.set_default_timeout(15000)

    @scenario(page, 1, "Owner signs in and adds a subscribing clinic")
    def _():
        sign_in(page, "admin@dev.thelivu.in", "thelivu-dev")
        expect(page.get_by_role("heading", name="Patients")).to_be_visible()
        assert page.get_by_text("Explore with synthetic demo data").count() == 0
        page.get_by_role("link", name="Clinics").click()
        form = page.locator("form", has=page.get_by_role("heading", name="Add a clinic"))
        form.get_by_label("Name").fill("UAT Clinic Madurai")
        form.get_by_label("City").fill("Madurai")
        form.get_by_role("button", name="Add clinic").click()
        expect(page.get_by_role("cell", name="UAT Clinic Madurai")).to_be_visible()

    @scenario(page, 2, "Owner invites the clinic's admin by email; she chooses her own password")
    def _():
        page.get_by_role("link", name="Staff").click()
        form = page.locator("form", has=page.get_by_role("heading", name="Add a staff member"))
        form.locator("label", has_text=re.compile("^Clinic")).locator("select").select_option(label="UAT Clinic Madurai")
        form.get_by_label("Name").fill("Dr. Kavitha S")
        form.get_by_label("Work email").fill("kavitha@uat.test")
        form.get_by_label("Role").select_option("clinic_admin")
        expect(form.get_by_label(re.compile("Email them an invitation"))).to_be_checked()   # the default: nobody types her password
        form.get_by_role("button", name="Send invitation").click()
        expect(page.get_by_text(re.compile("An invitation is on its way to kavitha@uat.test"))).to_be_visible()
        expect(page.locator("tr", has_text="kavitha@uat.test").get_by_text("invited", exact=True)).to_be_visible()
        link = None
        for _ in range(40):   # the API's development mailer writes the email to its log
            m = re.findall(r"(#/reset-password\?token=[A-Za-z0-9_-]{43}&welcome=1)", open("/tmp/thelivu-uat-api.log").read())
            if m:
                link = m[-1]
                break
            time.sleep(0.25)
        assert link, "invitation email not sent"
        # She opens the email on her own computer: a separate browser, not signed in.
        her = browser.new_context(viewport={"width": 1360, "height": 900}).new_page()
        her.goto(WEB + "/" + link)
        expect(her.get_by_text("Welcome: choose your password")).to_be_visible()
        her.get_by_label(re.compile("^Password \\(12")).fill("uat clinic admin pass")
        her.get_by_label("Password again").fill("uat clinic admin pass")
        her.get_by_role("button", name="Set my password").click()
        expect(her.get_by_text(re.compile("Your account is ready"))).to_be_visible()
        her.context.close()
        page.reload()
        expect(page.locator("tr", has_text="kavitha@uat.test").get_by_text("active", exact=True)).to_be_visible()

    @scenario(page, 3, "Owner fills in and publishes the agreements and the patient notice")
    def _():
        page.get_by_role("link", name="Notices & agreements").click()
        expect(page.get_by_text(re.compile("^Not published yet"))).to_be_visible()
        for kind in ["Clinic subscription agreement", "Data processing agreement", "Staff terms of use", "Patient privacy notice"]:
            group = page.locator(".doc-list > div", has=page.locator(".k", has_text=kind))
            group.get_by_role("button", name=re.compile(r"New draft from template \(English\)")).click()
            expect(page.get_by_text(re.compile("^Draft created"))).to_be_visible()
            expect(page.locator(".card h2").last).to_be_visible()
            page.wait_for_timeout(300)
            if page.get_by_text(re.compile("^Still to fill in")).count():
                fill_blanks(page)
            publish(page)
        expect(page.get_by_text(re.compile("^Not published yet"))).to_have_count(0)

    @scenario(page, 4, "Clinic admin must read and accept before working")
    def _():
        sign_out(page)
        sign_in(page, "kavitha@uat.test", "uat clinic admin pass")
        expect(page.get_by_role("heading", name="Before you continue")).to_be_visible()
        boxes = page.get_by_role("checkbox")
        expect(boxes).to_have_count(3)
        accept = page.get_by_role("button", name="Accept all 3")
        expect(accept).to_be_disabled()
        for i in range(3):
            boxes.nth(i).check()
        accept.click()
        expect(page.get_by_role("heading", name="Patients")).to_be_visible()

    @scenario(page, 5, "Clinic admin enrols a patient and gets the hand-over card")
    def _():
        page.get_by_role("button", name=re.compile("Enrol")).first.click()
        form = page.locator("form", has=page.get_by_role("heading", name="Enrol a patient"))
        form.get_by_label("Name the patient uses").fill("Selvi Murugan")
        form.get_by_label("Date of birth").fill("1988-07-14")
        form.get_by_label("Sex").select_option("female")
        form.get_by_label("App language").select_option("ta")
        assert form.get_by_label("Study arm").count() == 0, "a blinded admin must not see the study arm"
        form.get_by_label(re.compile("^PIN")).fill("58241")
        form.get_by_role("button", name="Enrol").click()
        expect(page.get_by_role("heading", name="Hand-over card")).to_be_visible()
        card = page.locator("section", has=page.get_by_role("heading", name="Hand-over card")).inner_text()
        state["tid"] = re.search(r"[A-Z]{3}-\d{4}-[A-Z0-9]{2}", card).group(0)
        page.get_by_role("button", name="Done").click()
        expect(page.get_by_role("row", name=re.compile("Selvi Murugan"))).to_be_visible()
        expect(page.locator(".stat", has_text="Not seen for 3+ days")).to_contain_text("0")

    @scenario(page, 6, "Patient signs in on the phone, reads the Tamil-or-English notice, chooses, trains, asks for help")
    def _():
        code, j = api("POST", "/v1/auth/patient/login", body={"thelivu_id": state["tid"], "pin": "58241"})
        assert code == 200, (code, j)
        tok = state["ptok"] = j["access_token"]
        code, ml = api("GET", "/v1/me/legal", tok)
        assert code == 200 and ml["notice"] and not ml["acknowledged"], ml
        assert "UAT Clinic Madurai" in ml["notice"]["body"], "the patient's own clinic is named in the notice"
        code, _ = api("POST", "/v1/me/legal/accept", tok, {"document_id": ml["notice"]["id"], "choices": {"research": True}})
        assert code == 204, code
        sid, now = str(uuid.uuid4()), time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        trials = [{"event_id": str(uuid.uuid4()), "session_id": sid, "module_id": "d2_sort_deliveries", "module_version": "1.0.0",
                   "theme_id": "post", "level": 3, "index": k, "practice": k < 2, "outcome": "correct", "correct": True, "rt_ms": 900 + k,
                   "t_onset_ms": k * 1000, "soft_goal_ms": 2500, "stair_success": True, "scored": True, "n": 1, "n_correct": 1,
                   "stimulus": {}, "response": {}, "recorded_at": now, "schema_version": "1.1"} for k in range(12)]
        code, j = api("POST", "/v1/telemetry/trials:batch", tok, {"trials": trials})
        assert code == 200 and j.get("accepted", 12) == 12, (code, j)
        code, _ = api("PUT", f"/v1/me/sessions/{sid}", tok, {"started_at": now, "ended_at": now, "minutes": 12.5, "games": 2, "complete": False, "focus_domain": "speed"})
        assert code in (200, 204), code
        code, _ = api("POST", "/v1/me/alerts", tok, {"kind": "not_well", "context": "after sorting game"})
        assert code == 201, code

    @scenario(page, 7, "Clinic sees today's training, the alert and the patient's choice")
    def _():
        page.reload()
        row = page.get_by_role("row", name=re.compile("Selvi Murugan"))
        expect(row).to_contain_text("10")      # scored trials today (practice excluded)
        page.get_by_role("link", name=re.compile("Safety alerts")).click()
        expect(page.get_by_text("after sorting game")).to_be_visible()
        page.get_by_role("button", name="Record follow-up").click()
        page.get_by_label("What was done").fill("Called; resting today")
        page.get_by_role("button", name="Save").click()
        expect(page.get_by_text("after sorting game")).to_have_count(0)
        page.get_by_role("link", name="Patients").click()
        page.get_by_role("row", name=re.compile("Selvi Murugan")).click()
        expect(page.locator("#act-h")).to_be_visible()
        expect(page.get_by_text(re.compile("Read the privacy notice"))).to_be_visible()
        expect(page.get_by_text("Dr. Kavitha S enrolled the patient")).to_be_visible()
        expect(page.get_by_text(re.compile("acknowledge patient notice"))).to_have_count(0)
        expect(page.get_by_text(re.compile("Consent for research: granted \\(patient's choice in the app\\)"))).to_be_visible()

    @scenario(page, 8, "Clinic records the signed form, signed by a legal representative with a witness")
    def _():
        panel = page.locator("section", has=page.get_by_role("heading", name=re.compile("^Consent")))
        panel.get_by_label("Signed by").select_option("representative")
        panel.get_by_label("Name and relationship").fill("Murugan, husband")
        panel.get_by_label(re.compile("^Impartial witness")).fill("Nurse R. Devi")
        panel.locator("tr", has_text="Care").get_by_role("button").click()
        expect(panel.get_by_text("by Murugan, husband")).to_be_visible()

    @scenario(page, 9, "Clinic downloads everything held about the patient (access request)")
    def _():
        with page.expect_download() as d:
            page.get_by_role("button", name="Download all data").click()
        data = json.loads(open(d.value.path()).read())
        assert data["patient"]["thelivu_id"] == state["tid"], data.get("patient")
        assert len(data["notices_acknowledged"]) == 1 and data["consents"], "export has notices and consents"

    @scenario(page, 10, "Patient withdraws; clinic erases the identifying data; sign-in stops")
    def _():
        acc = page.locator("section", has=page.get_by_role("heading", name="Account"))
        acc.get_by_role("button", name="Withdraw").click()
        page.locator(".confirm-box .btn:not(.ghost)").click()
        expect(page.get_by_label("Reason for erasure")).to_be_visible()
        page.get_by_label("Reason for erasure").fill("Patient asked in writing, 10 Dec")
        page.get_by_label("Type the Thelivu ID to confirm").fill(state["tid"])
        page.get_by_role("button", name="Erase", exact=True).click()
        page.locator(".confirm-box .btn:not(.ghost)").click()
        expect(page.get_by_text(re.compile("^Erased\\. Identifying details removed"))).to_be_visible()
        code, _ = api("POST", "/v1/auth/patient/login", body={"thelivu_id": state["tid"], "pin": "58241"})
        assert code == 401, code
        assert sql(f"select display_name from patients where thelivu_id = '{state['tid']}'") == "Erased participant"

    @scenario(page, 11, "Owner sees every clinic, every acceptance and the audit trail")
    def _():
        sign_out(page)
        sign_in(page, "admin@dev.thelivu.in", "thelivu-dev")
        expect(page.get_by_role("columnheader", name="Clinic")).to_be_visible()
        expect(page.get_by_role("cell", name="UAT Clinic Madurai")).to_be_visible()
        page.get_by_role("link", name="Notices & agreements").click()
        page.get_by_role("tab", name=re.compile("^Acceptances")).click()
        expect(page.locator("tbody tr")).to_have_count(4)   # 3 by the clinic admin + the patient's notice
        page.get_by_role("link", name="Audit trail").click()
        expect(page.get_by_text(re.compile("erase"))).to_be_visible()

    @scenario(page, 12, "Owner's overview shows totals, the 30-day trend and what needs attention")
    def _():
        page.get_by_role("link", name="Overview").click()
        expect(page.get_by_text("Patients who played each day")).to_be_visible()
        expect(page.get_by_role("heading", name="Needs attention")).to_be_visible()
        expect(page.get_by_role("cell", name=re.compile("UAT Clinic Madurai"))).to_be_visible()

    @scenario(page, 13, "Owner sets up billing, issues a GST invoice and records the payment; the clinic admin sees it")
    def _():
        page.get_by_role("link", name="Billing").click()
        page.get_by_label("Legal name", exact=True).fill("Thelivu Health Pvt Ltd")
        page.get_by_label("Address", exact=True).fill("Chennai 600001")
        page.get_by_label("GSTIN", exact=True).fill("33ABCDE1234F1Z5")
        page.get_by_label(re.compile("^State")).select_option("33")
        page.get_by_role("button", name="Save business details").click()
        expect(page.get_by_text(re.compile("New invoices use these details"))).to_be_visible()
        row = page.locator("tr", has_text="UAT Clinic Madurai")
        row.get_by_role("button", name="Edit").click()
        form = page.get_by_role("form", name=re.compile("Billing for UAT Clinic Madurai"))
        form.get_by_label("Legal name on invoice").fill("UAT Hospital Trust")
        form.get_by_label("Billing address").fill("Madurai 625001")
        form.get_by_label("State").select_option("33")
        form.get_by_label(re.compile("^Fee per month")).fill("12000")
        form.get_by_role("button", name="Save").click()
        page.locator("tr", has_text="UAT Clinic Madurai").get_by_role("button", name="Issue invoice").click()
        page.locator(".confirm-box .btn:not(.ghost)").click()
        expect(page.get_by_text(re.compile("issued for ₹14,160.00"))).to_be_visible()   # 12,000 + 9% CGST + 9% SGST
        # The hospital deducts 10% TDS on the fee (₹1,200) and pays the rest.
        page.get_by_role("button", name="Record payment").click()
        page.get_by_label(re.compile("^Amount received")).fill("12960")
        page.get_by_label(re.compile("^TDS deducted")).fill("1200")
        page.get_by_label("UTR, UPI or cheque number").fill("UTR 552019")
        page.get_by_role("button", name="Save payment").click()
        expect(page.get_by_text(re.compile("^settled "))).to_be_visible()
        _, tok = api("POST", "/v1/auth/staff/login", body={"email": "kavitha@uat.test", "password": "uat clinic admin pass"})
        code, inv = api("GET", "/v1/billing/invoices", tok["access_token"])
        assert code == 200 and len(inv["invoices"]) == 1 and inv["invoices"][0]["status"] == "paid", inv

    @scenario(page, 14, "A clinic admin forgets the password, resets it by email and signs in")
    def _():
        sign_out(page)
        page.get_by_role("button", name="Forgot your password?").click()
        page.get_by_label("Email").fill("kavitha@uat.test")
        links = lambda: re.findall(r"(#/reset-password\?token=[A-Za-z0-9_-]{43})(?!&)", open("/tmp/thelivu-uat-api.log").read())
        before = len(links())   # her invitation link is already in the log: wait for a new one
        page.get_by_role("button", name="Send reset link").click()
        expect(page.get_by_text(re.compile("a reset link is on its way"))).to_be_visible()
        link = None
        for _ in range(40):   # the API's development mailer writes the email to its log
            m = links()
            if len(m) > before:
                link = m[-1]
                break
            time.sleep(0.25)
        assert link, "reset email not sent"
        page.goto(WEB + "/" + link)
        page.get_by_label(re.compile("^New password \\(12")).fill("kavitha new passphrase")
        page.get_by_label("New password again").fill("kavitha new passphrase")
        page.get_by_role("button", name="Set new password").click()
        expect(page.get_by_text(re.compile("every other sign-in has ended"))).to_be_visible()
        assert "token" not in page.url, page.url
        page.get_by_role("button", name="Go to sign-in").click()
        sign_in(page, "kavitha@uat.test", "kavitha new passphrase")
        expect(page.get_by_role("button", name="Sign out")).to_be_visible()
        sign_out(page)
        sign_in(page, "admin@dev.thelivu.in", "thelivu-dev")
        expect(page.get_by_role("button", name="Sign out")).to_be_visible()

    @scenario(page, 15, "Owner suspends the clinic: its staff can no longer sign in")
    def _():
        page.get_by_role("link", name="Clinics").click()
        page.locator("tr", has_text="UAT Clinic Madurai").get_by_role("button", name="Suspend").click()
        if page.locator(".confirm-box").count():
            page.locator(".confirm-box .btn:not(.ghost)").click()
        expect(page.locator("tr", has_text="UAT Clinic Madurai").get_by_role("button", name="Reactivate")).to_be_visible()
        code, _ = api("POST", "/v1/auth/staff/login", body={"email": "kavitha@uat.test", "password": "kavitha new passphrase"})
        assert code == 401, code

    browser.close()

print(f"\nUAT: {len(done)} passed, {len(failed)} failed; browser errors: {errors[:5] if errors else 'none'}")
sys.exit(1 if failed or errors else 0)
