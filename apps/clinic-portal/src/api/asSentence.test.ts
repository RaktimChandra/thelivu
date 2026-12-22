import { describe, expect, it } from "vitest";
import { ApiError, asSentence } from "./client";

describe("server messages on screen", () => {
  it("read as sentences", () => {
    expect(asSentence("this reset link is incomplete, used or expired; ask for a new one")).toBe("This reset link is incomplete, used or expired; ask for a new one.");
    expect(asSentence("Already a sentence.")).toBe("Already a sentence.");
    expect(asSentence("")).toBe("");
    expect(new ApiError(400, "password is too common").message).toBe("Password is too common.");
  });
});
