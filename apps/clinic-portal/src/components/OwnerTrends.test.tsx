import { describe, expect, it } from "vitest";
import { monthLabel, retention } from "./OwnerTrends";
import type { MonthTrend } from "../api/types";

const t = (retained: number, last: number): MonthTrend => ({ month: "2026-12", clinics: 1, enrolled: 0, patients: 0, active: 0,
  retained, last_month_active: last, withdrawn: 0, invoiced_paise: 0, collected_paise: 0, collected_clinics: 0 });

describe("owner trends", () => {
  it("labels months briefly", () => {
    expect(monthLabel("2026-12")).toBe("Dec 26");
    expect(monthLabel("2027-01")).toBe("Jan 27");
  });
  it("gives retention as a share of last month's active patients", () => {
    expect(retention(t(42, 50))).toBe(84);
    expect(retention(t(0, 0))).toBeNull();
  });
});
