import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import Account, { lostPhone } from "./Account";
import { demoSession } from "../api/client";

afterEach(cleanup);

describe("My account while two-factor is still to set up", () => {
  it("shows only what works then, in words that fit the owner too", async () => {
    render(<Account session={{ ...demoSession("platform_admin"), needsTwoFactor: true }} onToken={() => undefined} />);
    expect(screen.getByRole("status").textContent).toContain("Two-factor sign-in is required for your account");
    expect(screen.queryByText(/Your clinic requires/)).toBeNull();
    expect(screen.getByRole("heading", { name: "Change password" })).toBeTruthy();
    expect(await screen.findByRole("heading", { name: "Two-factor sign-in" })).toBeTruthy();
    expect(screen.queryByText("Recent sign-ins")).toBeNull();
    expect(screen.queryByText(/Patients' names in the owner's view/)).toBeNull();
    expect(screen.getByText(/once two-factor sign-in is set up/)).toBeTruthy();
    expect(screen.getByText(/· Owner$/)).toBeTruthy();
  });

  it("shows everything once two-factor is set up", async () => {
    render(<Account session={demoSession("platform_admin")} onToken={() => undefined} />);
    expect(await screen.findByText("Recent sign-ins")).toBeTruthy();
  });
});

describe("Lost phone", () => {
  it("names someone who can actually reset two-factor", () => {
    expect(lostPhone("platform_admin")).toContain("reset-2fa");
    expect(lostPhone("clinic_admin")).toContain("another clinic admin or the Thelivu owner");
    expect(lostPhone("clinician")).toContain("clinic admin");
  });
});
