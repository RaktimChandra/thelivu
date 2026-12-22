import { describe, expect, it } from "vitest";
import { can, home, rolesToGive, ROLE_LABEL } from "./roles";
import type { Role } from "../api/types";

const ALL: Role[] = ["platform_admin", "platform_support", "platform_billing", "clinic_admin", "clinician", "clinic_viewer", "clinic_billing"];

describe("roles", () => {
  it("never shows patients to billing staff", () => {
    expect(can("clinic_billing").patients).toBe(false);
    expect(can("platform_billing").patients).toBe(false);
    expect(can("clinic_billing").alerts).toBe(false);
  });
  it("marks support and viewers as view only, and only them", () => {
    expect(ALL.filter((r) => can(r).readOnly)).toEqual(["platform_support", "clinic_viewer"]);
  });
  it("lets only the owner and the owner's billing staff change billing", () => {
    expect(ALL.filter((r) => can(r).billingWrite)).toEqual(["platform_admin", "platform_billing"]);
  });
  it("keeps support out of billing", () => {
    expect(can("platform_support").billing).toBe(false);
    expect(can("platform_support").service).toBe(true);
  });
  it("starts each role on a page it may open", () => {
    expect(home("clinic_billing")).toBe("/billing");
    expect(home("platform_billing")).toBe("/billing");
    expect(home("platform_support")).toBe("/overview");
    expect(home("clinician")).toBe("/patients");
  });
  it("lets only the owner give owner-side roles", () => {
    expect(rolesToGive("clinic_admin")).not.toContain("platform_support");
    expect(rolesToGive("platform_admin")).toContain("platform_billing");
  });
  it("names every role", () => {
    for (const r of ALL) expect(ROLE_LABEL[r].length).toBeGreaterThan(3);
  });
});
