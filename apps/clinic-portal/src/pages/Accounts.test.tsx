import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { api, demoSession } from "../api/client";
import { EnrolPatient } from "../components/EnrolPatient";
import Staff from "./Staff";
import Alerts from "./Alerts";

afterEach(() => { cleanup(); vi.restoreAllMocks(); });
const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

describe("Enrol patient", () => {
  it("rejects a trivial PIN, then shows the hand-over card with the new ID and PIN", async () => {
    const enrolled = vi.fn();
    render(<EnrolPatient session={demoSession()} onDone={() => undefined} onEnrolled={enrolled} />);
    type(/Name the patient uses/, "Lakshmipriya");
    type(/Date of birth/, "1988-03-21");
    type(/PIN/, "12");
    fireEvent.click(screen.getByText("Enrol"));
    expect((await screen.findByRole("alert")).textContent).toContain("4 to 6 digits");
    type(/PIN/, "1234");
    fireEvent.click(screen.getByText("Enrol"));
    expect((await screen.findByRole("alert")).textContent).toContain("simple run");
    expect(enrolled).not.toHaveBeenCalled();
    type(/PIN/, "4729");
    fireEvent.click(screen.getByText("Enrol"));
    expect(await screen.findByText("Hand-over card")).toBeTruthy();
    expect(screen.getByText(/^LAK-2103-/)).toBeTruthy();
    expect(screen.getByText("4729")).toBeTruthy();
    expect(screen.getByText(/about 45 minutes a day/)).toBeTruthy(); // the same as the app's Home
    expect(document.querySelector('[lang="ta"]')?.textContent).toContain("45 நிமிடங்கள்"); // and in the patient's language
    expect(enrolled).toHaveBeenCalledTimes(1); // the list behind the card shows the new patient at once
  });
});

describe("Staff", () => {
  it("adds a clinician and disables them, never offering to disable yourself", async () => {
        render(<Staff session={demoSession()} />);
    expect(await screen.findByText("Dr. Demo")).toBeTruthy();
    expect(screen.getAllByText("Disable").length).toBe(2); // two colleagues, not yourself
    type(/^Name/, "Kavya S.");
    type(/Work email/, "kavya@clinic.example");
    fireEvent.click(screen.getByLabelText(/I set a first password/));
    type(/First password/, "short");
    fireEvent.click(screen.getByText("Add"));
    expect((await screen.findByRole("status")).textContent).toContain("12 characters");
    type(/First password/, "a long first password");
    fireEvent.click(screen.getByText("Add"));
    expect(await screen.findByText("Kavya S.")).toBeTruthy();
    fireEvent.click(screen.getAllByText("Disable")[2]);
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Kavya S. is disabled"));
  });

  it("invites by email by default, so nobody types a colleague's password", async () => {
    render(<Staff session={demoSession()} />);
    await screen.findByText("Dr. Demo");
    expect(screen.queryByLabelText(/First password/)).toBeNull();
    type(/^Name/, "Nila V.");
    type(/Work email/, "nila@clinic.example");
    fireEvent.click(screen.getByText("Send invitation"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("An invitation is on its way to nila@clinic.example"));
    expect(await screen.findByText("invited")).toBeTruthy();
    fireEvent.click(screen.getByLabelText("Resend invitation to Nila V."));
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("A new invitation is on its way"));
  });

  it("flags people who have not signed in for 90 days and sends a password link", async () => {
    render(<Staff session={demoSession()} />);
    await screen.findByText("Dr. Demo");
    const review = screen.getByRole("note");
    expect(review.textContent).toContain("Arun K. (psychologist)");
    expect(review.textContent).not.toContain("Priya");
    expect(screen.getByText("104 days ago")).toBeTruthy();
    fireEvent.click(screen.getByLabelText("Send a set-password link to Priya R. (OT)"));
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("works for 30 minutes"));
  });
});

describe("Alerts", () => {
  it("records a follow-up note and clears the alert", async () => {
    render(<MemoryRouter><Alerts session={demoSession()} /></MemoryRouter>);
    expect(await screen.findByText("Stopped playing")).toBeTruthy();
    expect(screen.getByText("escalated")).toBeTruthy(); // open more than a day: the admins were emailed
    for (let i = 0; i < 2; i++) {
      fireEvent.click((await screen.findAllByText("Record follow-up"))[0]);
      type(/What was done/, "Called; resting today");
      fireEvent.click(screen.getByText("Save"));
      await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Recorded for"));
    }
    expect(await screen.findByText("No open alerts.")).toBeTruthy();
  });
});

import Login from "./Login";
import Audit from "./Audit";
import Account from "./Account";

describe("Sign-in with two-factor", () => {
  it("asks for the authenticator code when the server says so, then sends it", async () => {
    const bodies: string[] = [];
    vi.stubGlobal("fetch", vi.fn(async (_url: string, init: RequestInit) => {
      bodies.push(String(init.body));
      if (!JSON.parse(String(init.body)).otp) return new Response(JSON.stringify({ code: "otp_required" }), { status: 401 });
      return new Response(JSON.stringify({ access_token: "a.eyJzdWIiOiJ1MSJ9.c", role: "clinic_admin", name: "A", clinic_id: "c" }), { status: 200 });
    }));
    const signed = vi.fn();
    render(<Login onSignIn={signed} />);
    type(/Email/, "a@clinic.example");
    type(/Password/, "a long password here");
    fireEvent.click(screen.getByText("Sign in"));
    const field = await screen.findByLabelText(/Code from your authenticator app/);
    fireEvent.change(field, { target: { value: "123 456" } });
    fireEvent.click(screen.getByText("Verify and sign in"));
    await waitFor(() => expect(signed).toHaveBeenCalled());
    expect(JSON.parse(bodies[1]).otp).toBe("123456");
    expect(signed.mock.calls[0][0].userId).toBe("u1");
    vi.unstubAllGlobals();
  });
});

describe("Audit trail and two-factor set-up (demo)", () => {
  it("lists audit entries in plain words", async () => {
    render(<Audit session={demoSession()} />);
    expect((await screen.findAllByText(/viewed a patient's three outcomes/)).length).toBeGreaterThan(0);
  });
  it("shows a QR code and turns two-factor on with a 6-digit code", async () => {
    const onToken = vi.fn();
    render(<MemoryRouter><Account session={demoSession()} onToken={onToken} /></MemoryRouter>);
    fireEvent.click(await screen.findByText("Set up two-factor sign-in"));
    expect(await screen.findByAltText(/QR code/)).toBeTruthy();
    type(/Code from the app/, "654321");
    fireEvent.click(screen.getByText("Turn on"));
    await waitFor(() => expect(onToken).toHaveBeenCalled());
    expect(await screen.findByText(/Two-factor sign-in is on/)).toBeTruthy();
  });
});

describe("Audit wording", () => {
  it("says what happened in plain words", async () => {
    const { describe: say } = await import("./Audit");
    const e = (action: string, entity: string) => say({ action, entity, at: "", actor_id: "x", actor_role: "clinic_admin", actor_name: "A", entity_id: "y" } as never);
    expect(e("acknowledge:patient_notice:2026-12", "patient")).toBe("read the privacy notice (version 2026-12) and made their choices");
    expect(e("acknowledge", "alert")).toBe("recorded follow-up of a safety alert");
    expect(e("erase:identifiers", "patient")).toBe("erased a patient's identifying details");
    expect(e("accept:data_processing_agreement:2026-12", "legal_document")).toBe("accepted the data processing agreement (version 2026-12)");
    expect(e("something_new", "thing")).toBe("something new thing");
    expect(e("issue:TLV/2627/00001", "invoice")).toBe("issued invoice TLV/2627/00001");
    expect(e("update", "billing_account")).toMatch(/^changed the clinic's billing details/);
    expect(e("payment:void", "invoice")).toBe("voided an invoice");
  });
  it("names the service owner's team, not an ID, to a clinic", async () => {
    const entry = { action: "issue:TLV/2627/00001", entity: "invoice", at: new Date().toISOString(), actor_id: "7e797e53-aaaa", actor_role: "platform_admin",
      actor_name: null, entity_id: "y", ip: "", user_agent: "" };
    const spy = vi.spyOn(api, "audit").mockResolvedValue([entry] as never);
    render(<Audit session={demoSession("clinic_admin")} />);
    expect(await screen.findByText("Thelivu team")).toBeTruthy();
    expect(screen.getByText("Owner")).toBeTruthy();
    expect(screen.queryByText("7e797e53")).toBeNull();
    spy.mockRestore();
  });
});

describe("Staff, as the owner", () => {
  it("shows one clinic's staff at a time when asked", async () => {
    render(<Staff session={demoSession("platform_admin")} />);
    const pick = await screen.findByLabelText(/Show staff of/);
    const all = document.querySelectorAll("tbody tr").length;
    expect(screen.getByText(`${all} of ${all}`)).toBeTruthy();
    const clinic = (pick as HTMLSelectElement).options[2];
    fireEvent.change(pick, { target: { value: clinic.value } });
    const rows = document.querySelectorAll("tbody tr");
    expect(rows.length).toBeLessThanOrEqual(all);
    rows.forEach((tr) => expect(tr.textContent).toContain(clinic.text));
    expect(screen.getByText(`${rows.length} of ${all}`)).toBeTruthy();
  });
});
