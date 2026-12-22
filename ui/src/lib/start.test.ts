import { afterEach, describe, expect, it, vi } from "vitest";
import { fromLocalInput, isAhead, toLocalInput } from "./start";

afterEach(() => vi.unstubAllEnvs());

describe("start times", () => {
  it.each([
    ["Europe/London", "2027-01-14T10:00", "2027-01-14T10:00:00.000Z"],
    ["Europe/London", "2027-07-14T10:00", "2027-07-14T09:00:00.000Z"],
    ["America/Los_Angeles", "2027-01-14T18:30", "2027-01-15T02:30:00.000Z"],
    ["Asia/Kolkata", "2027-01-14T03:00", "2027-01-13T21:30:00.000Z"],
  ])("in %s, %s is %s and back", (tz, local, utc) => {
    vi.stubEnv("TZ", tz);
    expect(fromLocalInput(local)).toBe(utc);
    expect(toLocalInput(utc)).toBe(local);
  });

  it("keeps no start time as nothing", () => {
    expect(fromLocalInput("")).toBe("");
    expect(toLocalInput("")).toBe("");
    expect(isAhead("")).toBe(false);
  });

  it("is ahead only until it starts", () => {
    const start = "2027-01-14T10:00:00Z";
    expect(isAhead(start, Date.parse(start) - 1)).toBe(true);
    expect(isAhead(start, Date.parse(start))).toBe(false);
  });
});
