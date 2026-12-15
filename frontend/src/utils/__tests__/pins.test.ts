import { describe, it, expect } from "vitest";
import {
  MAX_PINS,
  isPinned,
  loadPins,
  normalizePinPath,
  pinName,
  pinsKey,
  savePins,
  togglePin,
} from "@/utils/pins";

function memoryStorage(initial: Record<string, string> = {}) {
  const data = new Map(Object.entries(initial));
  return {
    data,
    getItem: (key: string) => data.get(key) ?? null,
    setItem: (key: string, value: string) => void data.set(key, value),
  };
}

describe("pinned folders", () => {
  it("normalizes folder paths and rejects non-folder routes", () => {
    expect(normalizePinPath("/files/Photos")).toBe("/files/Photos/");
    expect(normalizePinPath("/files/Photos/")).toBe("/files/Photos/");
    expect(normalizePinPath("/files/")).toBeNull();
    expect(normalizePinPath("/settings/profile")).toBeNull();
    expect(normalizePinPath(undefined as unknown as string)).toBeNull();
  });

  it("names pins after the decoded last segment", () => {
    expect(pinName("/files/My%20Docs/2024%20%C3%A9t%C3%A9/")).toBe("2024 été");
    expect(pinName("/files/bad%E0%A4%A/")).toBe("bad%E0%A4%A");
  });

  it("toggles pins on and off", () => {
    let pins = togglePin([], "/files/a");
    pins = togglePin(pins, "/files/b/");
    expect(pins.map((p) => p.path)).toEqual(["/files/a/", "/files/b/"]);
    expect(isPinned(pins, "/files/a")).toBe(true);
    pins = togglePin(pins, "/files/a/");
    expect(pins.map((p) => p.path)).toEqual(["/files/b/"]);
    expect(togglePin(pins, "/files/")).toBe(pins);
  });

  it("caps the number of pins", () => {
    let pins = Array.from({ length: MAX_PINS }, (_, i) => `/files/${i}`).reduce(
      (acc, path) => togglePin(acc, path),
      [] as ReturnType<typeof togglePin>
    );
    expect(pins).toHaveLength(MAX_PINS);
    pins = togglePin(pins, "/files/one-more");
    expect(pins).toHaveLength(MAX_PINS);
  });

  it("keeps pins per user and survives a round trip", () => {
    const storage = memoryStorage();
    savePins(storage, "alice", togglePin([], "/files/Work"));
    expect(loadPins(storage, "alice")).toEqual([
      { path: "/files/Work/", name: "Work" },
    ]);
    expect(loadPins(storage, "bob")).toEqual([]);
    expect(storage.data.get(pinsKey("alice"))).toBe(
      '[{"path":"/files/Work/"}]'
    );
  });

  it("ignores corrupt or hostile stored data", () => {
    const storage = memoryStorage({
      [pinsKey("alice")]: JSON.stringify([
        { path: "/files/ok" },
        { path: "/files/ok/" },
        { path: "javascript:alert(1)" },
        { path: "/settings/global" },
        "nope",
        null,
      ]),
      [pinsKey("bob")]: "{not json",
    });
    expect(loadPins(storage, "alice")).toEqual([
      { path: "/files/ok/", name: "ok" },
    ]);
    expect(loadPins(storage, "bob")).toEqual([]);
  });

  it("does not throw when storage is unavailable", () => {
    const broken = {
      getItem: () => null,
      setItem: () => {
        throw new Error("QuotaExceededError");
      },
    };
    expect(() => savePins(broken, "alice", [])).not.toThrow();
  });
});
