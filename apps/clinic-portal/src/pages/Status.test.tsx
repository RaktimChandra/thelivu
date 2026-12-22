import { describe, expect, it } from "vitest";
import { checkService } from "./Status";

const res = (ok: boolean, body: unknown = {}) => ({ ok, json: async () => body }) as Response;

describe("status page", () => {
  it("says up when the service is ready", async () => {
    const f = (async (u: string) => (u.endsWith("/readyz") ? res(true) : res(true, { api_version: "2.20.0" }))) as typeof fetch;
    const r = await checkService(f);
    expect(r.api).toBe("ok");
    expect(r.version).toBe("2.20.0");
  });
  it("says down when the database is not ready", async () => {
    expect((await checkService((async () => res(false)) as typeof fetch)).api).toBe("down");
  });
  it("says down when the service cannot be reached", async () => {
    expect((await checkService((async () => { throw new TypeError("network"); }) as typeof fetch)).api).toBe("down");
  });
});
