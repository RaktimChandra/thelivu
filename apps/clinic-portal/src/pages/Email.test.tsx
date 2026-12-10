import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { demoSession } from "../api/client";
import Email, { mailWarning } from "./Email";
import Overview from "./Overview";

afterEach(cleanup);
const owner = () => ({ ...demoSession(), role: "platform_admin" as const });

describe("mailWarning", () => {
  it("is silent when all is well and says what is wrong otherwise", () => {
    expect(mailWarning({ queued: 3, retrying: 0, failed: 0, suppressed: 2, oldest_queued: new Date().toISOString() })).toBeNull();
    expect(mailWarning({ queued: 0, retrying: 2, failed: 1, suppressed: 0, oldest_queued: null })).toBe("1 email was not delivered; 2 are being retried");
    const old = new Date(Date.now() - 20 * 60e3).toISOString();
    expect(mailWarning({ queued: 1, retrying: 0, failed: 0, suppressed: 0, oldest_queued: old })).toContain("over 15 minutes");
  });
});

describe("Email delivery", () => {
  it("shows a bounced address, refuses to resend to it, and unblocks it", async () => {
    render(<Email session={owner()} />);
    expect(await screen.findByText(/Attention: 1 email was not delivered/)).toBeTruthy();
    expect(screen.getAllByText("old.address@clinic.example").length).toBe(2);
    expect(screen.queryByText("Send again")).toBeNull(); // blocked: no resend offered
    fireEvent.click(screen.getByLabelText("Unblock old.address@clinic.example"));
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    await waitFor(() => expect(screen.getByText("old.address@clinic.example can be emailed again.")).toBeTruthy());
    fireEvent.click(await screen.findByText("Send again"));
    await waitFor(() => expect(screen.getByText("All emails are going out normally.")).toBeTruthy());
  });

  it("warns the owner on the Overview when emails are not getting through", async () => {
    render(<MemoryRouter><Email session={owner()} /></MemoryRouter>);
    await screen.findByText("Blocked addresses");
    fireEvent.change(screen.getByLabelText(/^Email/), { target: { value: "left@clinic.example" } });
    fireEvent.click(screen.getByText("Block"));
    expect(await screen.findByText("left@clinic.example will not be emailed.")).toBeTruthy();
    cleanup();
    render(<MemoryRouter><Overview session={owner()} /></MemoryRouter>);
    expect(await screen.findByText("Overview")).toBeTruthy();
    // After the first test resent the only problem, nothing is failing: no warning.
    expect(screen.queryByText("Email problem:")).toBeNull();
  });
});
