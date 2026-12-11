import { describe, expect, it, vi, afterEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Errors, { errorsWarning } from "./Errors";
import { demoSession } from "../api/client";
import { placeNow, reportError, flush, _resetErrorReports, _pendingErrorReports } from "../lib/errorReport";
import type { ClientError } from "../api/types";

const e = (h: number, count: number): ClientError => ({ source: "app", app_version: "0.3.5", platform: "Android 14", place: "p", message: "m",
  count, first_at: new Date(Date.now() - h * 3600e3).toISOString(), last_at: new Date(Date.now() - h * 3600e3).toISOString() });

describe("App errors page", () => {
  it("lists reported errors for the owner", async () => {
    render(<MemoryRouter><Errors session={demoSession("platform_admin")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText(/Invalid access to property/)).toBeTruthy());
    expect(screen.getByText(/carry no names or IDs/)).toBeTruthy();
  });

  it("warns on the Overview only about errors of the last day", () => {
    expect(errorsWarning([])).toBeNull();
    expect(errorsWarning([e(30, 5)])).toBeNull();
    expect(errorsWarning([e(2, 3), e(5, 1), e(40, 9)])).toBe("4 errors reported by phones or browsers in the last day");
  });
});

describe("browser error reports", () => {
  afterEach(() => { _resetErrorReports(); vi.restoreAllMocks(); });

  it("names the page without its query, which can hold a set-password token", () => {
    expect(placeNow({ pathname: "/", hash: "#/reset?token=abc123secret" })).toBe("/reset");
    expect(placeNow({ pathname: "/", hash: "" })).toBe("/");
  });

  it("counts identical errors and sends them without a sign-in token", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(null, { status: 204 }));
    reportError(new TypeError("x is undefined"), "/patients");
    reportError(new TypeError("x is undefined"), "/patients");
    reportError("plain text", "/billing");
    expect(_pendingErrorReports()).toEqual([
      { message: "TypeError: x is undefined", place: "/patients", count: 2 },
      { message: "plain text", place: "/billing", count: 1 },
    ]);
    await flush();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toMatch(/\/v1\/client-errors$/);
    const headers = init.headers as Record<string, string>;
    expect(headers.Authorization).toBeUndefined();
    expect(headers["X-Thelivu-Portal"]).toMatch(/^\d+\.\d+\.\d+$/);
    expect(JSON.parse(String(init.body)).errors).toHaveLength(2);
    expect(_pendingErrorReports()).toHaveLength(0);
  });

  it("never throws when the server cannot be reached, and stops after 20 sends", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockRejectedValue(new Error("offline"));
    for (let i = 0; i < 25; i++) { reportError(`e${i}`, "/"); await flush(); }
    expect(fetchMock).toHaveBeenCalledTimes(20);
  });

  it("keeps at most 30 kinds waiting", () => {
    for (let i = 0; i < 40; i++) reportError(`error ${i}`, "/");
    expect(_pendingErrorReports()).toHaveLength(30);
  });
});
