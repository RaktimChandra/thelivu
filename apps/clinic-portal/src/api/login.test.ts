import { afterEach, describe, expect, it, vi } from "vitest";
import { login } from "./client";

afterEach(() => vi.unstubAllGlobals());

const answer = (body: Record<string, unknown>) =>
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } })));

describe("sign-in", () => {
  it("keeps the clinic's name and the sign-in email, to show them", async () => {
    answer({ access_token: "a.b.c", role: "clinic_admin", clinic_id: "c1", clinic_name: "Madurai Mind Care", name: "Dr. Lakshmi", two_factor: true, two_factor_required: false });
    const s = await login(" Lakshmi.Head@Madurai.example ", "a long password here");
    expect(s.clinicName).toBe("Madurai Mind Care");
    expect(s.email).toBe("lakshmi.head@madurai.example");
  });

  it("has no clinic name for the owner's team", async () => {
    answer({ access_token: "a.b.c", role: "platform_admin", clinic_id: "", clinic_name: "", name: "Owner", two_factor: true });
    expect((await login("owner@example.in", "a long password here")).clinicName).toBeUndefined();
  });
});
