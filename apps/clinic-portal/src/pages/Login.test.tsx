import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import Login from "./Login";
import { demoSession } from "../api/client";
import { launchApi } from "../api/launch";

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

describe("Demo sign-in", () => {
  it("offers every role, so a visitor can see what each kind of account sees", () => {
    const onSignIn = vi.fn();
    render(<Login onSignIn={onSignIn} />);
    fireEvent.click(screen.getByText("Explore with synthetic demo data"));
    expect(onSignIn.mock.calls[0][0]).toMatchObject({ role: "clinic_admin", clinicId: "demo", demo: true });
    fireEvent.click(screen.getByText("Demo as platform admin (all clinics)"));
    expect(onSignIn.mock.calls[1][0]).toMatchObject({ role: "platform_admin", clinicId: "" });
    const pick = screen.getByLabelText(/Or see it as/);
    expect([...(pick as HTMLSelectElement).options].map((o) => o.value)).toEqual(["clinician", "clinic_viewer", "clinic_billing", "platform_support", "platform_billing"]);
    fireEvent.change(pick, { target: { value: "clinic_viewer" } });
    fireEvent.click(screen.getByText("Explore as Viewer (view only)"));
    expect(onSignIn.mock.calls[2][0]).toMatchObject({ role: "clinic_viewer", clinicId: "demo" });
    fireEvent.change(pick, { target: { value: "platform_support" } });
    fireEvent.click(screen.getByText(/Explore as Owner · support/));
    expect(onSignIn.mock.calls[3][0]).toMatchObject({ role: "platform_support", clinicId: "" });
  });
});

describe("Demo blinding", () => {
  it("shows study arms to the clinic admin, who assigns them, and hides them from other clinic roles", async () => {
    expect((await launchApi.access(demoSession("clinic_admin"))).study_arm).toBe(true);
    for (const r of ["clinician", "clinic_viewer", "clinic_billing", "platform_support"] as const) {
      expect((await launchApi.access(demoSession(r))).study_arm).toBe(false);
    }
  });
});
