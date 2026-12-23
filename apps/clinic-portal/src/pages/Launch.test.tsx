import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { demoSession } from "../api/client";
import { launchApi, rupees } from "../api/launch";
import type { ClinicTotals } from "../api/types";
import Overview, { attention } from "./Overview";
import Billing from "./Billing";
import InvoiceView from "./InvoiceView";
import ResetPassword, { ForgotPassword } from "./ResetPassword";

afterEach(() => { cleanup(); vi.restoreAllMocks(); });
const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

const clinic = (o: Partial<ClinicTotals>): ClinicTotals => ({
  clinic_id: "c", name: "C", city: "Chennai", status: "active", plan: "standard", enrolled: 10, active: 10, played_7d: 8, trials_30d: 900,
  open_alerts: 0, staff: 2, last_activity: new Date().toISOString(), monthly_fee_paise: 0, patient_limit: null, outstanding_paise: 0, overdue_invoices: 0, ...o,
});

describe("Overview", () => {
  it("names what needs attention in plain words", () => {
    expect(attention(clinic({}))).toEqual([]);
    expect(attention(clinic({ played_7d: 2 }))[0]).toContain("2 of 10 active patients");
    expect(attention(clinic({ open_alerts: 1, overdue_invoices: 2 }))).toEqual(["1 safety alert not yet followed up", "2 invoices overdue"]);
    expect(attention(clinic({ last_activity: "2020-01-01T00:00:00Z" }))).toContain("No patient has played for over a week");
    expect(attention(clinic({ enrolled: 46, patient_limit: 50 }))[0]).toContain("plan limit close");
    expect(attention(clinic({ enrolled: 0, active: 0, last_activity: null }))).toContain("No patients enrolled yet: check onboarding");
  });
  it("shows the owner every clinic and a clinic admin only theirs", async () => {
    render(<MemoryRouter><Overview session={demoSession("platform_admin")} /></MemoryRouter>);
    expect((await screen.findAllByText("SCARF Chennai (demo)")).length).toBeGreaterThan(0);
    expect(screen.getByText("Monthly contract value")).toBeTruthy();
    expect(screen.getByRole("img").getAttribute("aria-label")).toContain("last 30 days");
    cleanup();
    render(<MemoryRouter><Overview session={demoSession()} /></MemoryRouter>);
    expect((await screen.findAllByText("SRM MCH&RC Psychiatry (demo)")).length).toBeGreaterThan(0);
    expect(screen.queryAllByText("SCARF Chennai (demo)")).toHaveLength(0);
    expect(screen.queryByText("Monthly contract value")).toBeNull();
  });
  it("says so when nobody has played yet instead of an empty chart", async () => {
    const days = Array.from({ length: 30 }, (_, i) => ({ day: `2026-11-${String(i + 1).padStart(2, "0")}`, patients: 0, trials: 0 }));
    vi.spyOn(launchApi, "overview").mockResolvedValue({ clinics: [clinic({ enrolled: 0, active: 0, played_7d: 0, last_activity: null })], days });
    render(<MemoryRouter><Overview session={demoSession("platform_admin")} /></MemoryRouter>);
    expect(await screen.findByText(/No patient has played in the last 30 days yet/)).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
  });
});

describe("Billing", () => {
  it("refuses to invoice before the owner's details are set, then issues a GST invoice and records payment", async () => {
    const s = demoSession("platform_admin");
    render(<MemoryRouter><Billing session={s} /></MemoryRouter>);
    expect(await screen.findByText("needed before the first invoice")).toBeTruthy();
    fireEvent.click(screen.getAllByText("Issue invoice")[0]);
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    expect((await screen.findByRole("status")).textContent).toContain("business name, address and state");
    type(/^Legal name$/, "Thelivu Health Pvt Ltd");
    type(/^Address$/, "Chennai 600001");
    type(/^GSTIN$/, "33ABCDE1234F1Z5");
    fireEvent.click(screen.getByText("Save business details"));
    await screen.findByText(/New invoices use these details/);
    fireEvent.click(screen.getAllByText("Issue invoice")[0]);
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    // ₹15,000 a month × 3 months = ₹45,000 + 9% CGST + 9% SGST = ₹53,100
    await waitFor(() => expect(screen.getAllByRole("status").some((x) => x.textContent?.includes(`issued for ${rupees(5310000)}`))).toBe(true));
    // The hospital pays ₹40,000 now and deducts ₹4,500 TDS (10% of the fee).
    fireEvent.click(screen.getByText("Record payment"));
    type(/Amount received/, "40,000");
    type(/TDS deducted/, "4500");
    type(/UTR, UPI or cheque number/, "UTR 99812");
    fireEvent.click(screen.getByText("Save payment"));
    await waitFor(() => expect(screen.getAllByRole("status").some((x) => x.textContent?.includes(`${rupees(860000)} is still due`))).toBe(true));
    expect(screen.getByText(/part paid, ₹8,600.00 left/)).toBeTruthy();
    expect(screen.queryByText("Void")).toBeNull(); // money came in: a credit note, not a void
    // The rest: the amount offered is the balance.
    fireEvent.click(screen.getByText("Record payment"));
    expect((screen.getByLabelText(/Amount received/) as HTMLInputElement).value).toBe("8600.00");
    type(/UTR, UPI or cheque number/, "UTR 99813");
    fireEvent.click(screen.getByText("Save payment"));
    expect(await screen.findByText(/^settled /)).toBeTruthy();
    // The revenue report for this financial year.
    fireEvent.click(screen.getByText("Show"));
    const report = await screen.findByRole("region", { name: "Revenue report" });
    await waitFor(() => expect(report.textContent).toContain(rupees(5310000)));
    expect(report.textContent).toContain(rupees(450000)); // TDS
  });
  it("takes a monthly fee typed with Indian commas, and refuses one that is not a number", async () => {
    const s = demoSession("platform_admin");
    const put = vi.spyOn(launchApi, "putBillingAccount");
    render(<MemoryRouter><Billing session={s} /></MemoryRouter>);
    fireEvent.click((await screen.findAllByText("Edit"))[0]);
    type(/Fee per month/, "twelve thousand");
    fireEvent.click(screen.getByText("Save"));
    expect(await screen.findByText(/type an amount in rupees/)).toBeTruthy();
    expect(put).not.toHaveBeenCalled();
    type(/Fee per month/, "1,20,000");
    fireEvent.click(screen.getByText("Save"));
    await waitFor(() => expect(put).toHaveBeenCalled());
    expect(put.mock.calls[0][2].monthly_fee_paise).toBe(12000000);
  });
  it("calls the report billing history for a clinic, not revenue", async () => {
    render(<MemoryRouter><Billing session={demoSession("clinic_billing")} /></MemoryRouter>);
    expect(await screen.findByRole("region", { name: "Billing history" })).toBeTruthy();
    expect(screen.queryByRole("region", { name: "Revenue report" })).toBeNull();
    expect(screen.getByText(/What Thelivu billed your clinic/)).toBeTruthy();
    expect(screen.queryByText(/\d mo$/)).toBeNull();   // "Billed every" reads "month", not "1 mo"
  });
  it("prints the invoice from its stored copy", async () => {
    const s = demoSession("platform_admin");
    render(<MemoryRouter><Billing session={s} /></MemoryRouter>);
    const link = (await screen.findAllByText("View / print"))[0];
    const id = link.getAttribute("href")!.split("/").pop()!;
    cleanup();
    render(<MemoryRouter initialEntries={[`/billing/invoices/${id}`]}><Routes><Route path="/billing/invoices/:id" element={<InvoiceView session={s} />} /></Routes></MemoryRouter>);
    expect(await screen.findByText("Tax invoice")).toBeTruthy();
    expect(screen.getByText("CGST 9%")).toBeTruthy();
    expect(screen.getByText("SGST 9%")).toBeTruthy();
    expect(screen.getAllByText(rupees(5310000)).length).toBeGreaterThan(0);
    expect(screen.getByText("PO/SRM/2026/118")).toBeTruthy(); // the hospital's purchase order is printed
    const paid = screen.getByRole("region", { name: "Payments and credit notes" });
    expect(paid.textContent).toContain("incl. TDS ₹4,500.00");
    expect(paid.textContent).toContain("Still due₹0.00");
  });

  it("issues a credit note, which reopens nothing it should not, and removes a payment with a reason", async () => {
    const s = demoSession("platform_admin");
    render(<MemoryRouter><Billing session={s} /></MemoryRouter>);
    const id = (await screen.findAllByText("View / print"))[0].getAttribute("href")!.split("/").pop()!;
    cleanup();
    render(<MemoryRouter initialEntries={[`/billing/invoices/${id}`]}><Routes><Route path="/billing/invoices/:id" element={<InvoiceView session={s} />} /></Routes></MemoryRouter>);
    // Remove the second payment: the invoice is open again for ₹8,600.
    fireEvent.click(await screen.findByLabelText("Remove the payment UTR 99813"));
    type(/Why remove the payment UTR 99813/, "cheque bounced");
    fireEvent.click(screen.getAllByText("Remove").find((b) => b.tagName === "BUTTON" && b.closest("form"))!);
    await screen.findByText(/the invoice is open again/);
    // Credit ₹2,000 + 18% GST for days not delivered.
    type(/Amount before GST/, "2000");
    type(/Reason \(printed/, "2 days not delivered");
    fireEvent.click(screen.getByText("Issue credit note", { selector: "button" }));
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    expect(await screen.findByText(/Credit note TLVC\/\d{4}\/00001 issued for ₹2,360.00/)).toBeTruthy();
    expect(screen.getByRole("article", { name: /Credit note TLVC/ }).textContent).toContain("CGST 9%");
    expect(screen.getByRole("region", { name: "Payments and credit notes" }).textContent).toContain("Still due₹6,240.00");
  });
});

describe("Password reset", () => {
  it("asks for a link and always gives the same answer", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(null, { status: 202 }));
    render(<ForgotPassword onBack={() => undefined} />);
    type(/Email/, "nobody@clinic.example");
    fireEvent.click(screen.getByText("Send reset link"));
    expect((await screen.findByRole("status")).textContent).toContain("If nobody@clinic.example has a Thelivu account");
    expect(String(fetchMock.mock.calls[0][0])).toContain("/v1/auth/staff/password/forgot");
  });
  it("reads the token from the link, removes it from the address bar and sets the password", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(null, { status: 204 }));
    render(<MemoryRouter initialEntries={["/reset-password?token=" + "a".repeat(43)]}><Routes><Route path="*" element={<ResetPassword />} /></Routes></MemoryRouter>);
    type(/^New password \(12/, "a long new passphrase");
    type(/^New password again/, "a different one entirely");
    fireEvent.click(screen.getByText("Set new password"));
    expect((await screen.findByRole("alert")).textContent).toContain("do not match");
    type(/^New password again/, "a long new passphrase");
    fireEvent.click(screen.getByText("Set new password"));
    expect((await screen.findByRole("status")).textContent).toContain("every other sign-in has ended");
    expect(JSON.parse(fetchMock.mock.calls[0][1]!.body as string)).toEqual({ token: "a".repeat(43), password: "a long new passphrase" });
  });
  it("explains an incomplete link", () => {
    render(<MemoryRouter initialEntries={["/reset-password"]}><Routes><Route path="*" element={<ResetPassword />} /></Routes></MemoryRouter>);
    expect(screen.getByRole("alert").textContent).toContain("incomplete");
  });
});

describe("Large rosters", () => {
  it("says when only the first page is loaded and searches on the server", async () => {
    const { default: Patients } = await import("./Patients");
    const row = (i: number) => ({ id: `id-${i}`, thelivu_id: `PAT-0101-A${i}`, display_name: `Patient ${i}`, language: "ta", status: "active", study_arm: null,
      last_active: null, days_active_7: 0, trials_today: 0, signed_in_today: false, open_alerts: 0, clinic_id: "c1", clinic_name: "C1", enrolled_at: "2026-01-01T00:00:00Z" });
    const fetchMock = vi.spyOn(globalThis, "fetch").mockImplementation(async (url) =>
      new Response(JSON.stringify(String(url).includes("q=Zara") ? { patients: [{ ...row(9), display_name: "Zara" }], total: 1 } : { patients: [row(1), row(2)], total: 12000 }),
        { status: 200, headers: { "Content-Type": "application/json" } }));
    render(<MemoryRouter><Patients session={{ token: "t", userId: "u", role: "platform_admin", name: "Owner", clinicId: "", demo: false }} /></MemoryRouter>);
    expect((await screen.findByRole("status")).textContent).toContain("first 2 of 12,000 patients");
    fireEvent.change(screen.getByLabelText("Search patients"), { target: { value: "Zara" } });
    expect(await screen.findByText("Zara")).toBeTruthy();
    expect(fetchMock.mock.calls.some(([u]) => String(u).includes("limit=2000&q=Zara"))).toBe(true);
  });
});

describe("Idle sign-out", () => {
  it("warns a minute before and signs out after the quiet spell", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    const { renderHook, act } = await import("@testing-library/react");
    const { useIdle } = await import("../lib/useIdle");
    const onTimeout = vi.fn();
    const { result } = renderHook(() => useIdle(true, onTimeout, 2));
    expect(result.current[0]).toBeNull();
    await act(async () => { vi.advanceTimersByTime(61_000); });
    expect(result.current[0]).toBeGreaterThan(0);
    act(() => result.current[1]());   // "Stay signed in"
    expect(result.current[0]).toBeNull();
    await act(async () => { vi.advanceTimersByTime(121_000); });
    expect(onTimeout).toHaveBeenCalled();
    vi.useRealTimers();
  });
});

describe("Blinding and minors", () => {
  it("hides the study arm from blinded staff and asks for a guardian for a minor", async () => {
    const { EnrolPatient, ageToday } = await import("../components/EnrolPatient");
    expect(ageToday("2010-06-01", new Date("2026-12-10"))).toBe(16);
    expect(ageToday("2008-12-10", new Date("2026-12-10"))).toBe(18);
    const blinded = { ...demoSession(), userId: "someone-else" };
    render(<EnrolPatient session={blinded} onDone={() => undefined} />);
    await waitFor(() => expect(screen.queryByLabelText("Study arm")).toBeNull());
    type(/Date of birth/, "2012-01-15");
    expect(await screen.findByLabelText(/Parent or guardian's name/)).toBeTruthy();
    type(/Name the patient uses/, "Kiran");
    type(/PIN/, "4729");
    type(/Parent or guardian's name/, "Lakshmi");
    type(/Relationship/, "mother");
    fireEvent.click(screen.getByText("Enrol"));   // consent not ticked
    expect((await screen.findByRole("alert")).textContent).toContain("under 18");
    cleanup();
    render(<EnrolPatient session={demoSession()} onDone={() => undefined} />);
    expect(await screen.findByLabelText("Study arm")).toBeTruthy();   // the demo admin is the coordinator
  });
});
