/**
 * Pinned folders: per-user shortcuts shown in the sidebar.
 * Stored in localStorage only, so they never touch the server.
 */

export interface Pin {
  /** Router path of the folder, e.g. "/files/Photos/2024/". */
  path: string;
  /** Display name (the folder's last path segment). */
  name: string;
}

export const MAX_PINS = 20;

type KV = Pick<Storage, "getItem" | "setItem">;

export function pinsKey(username: string): string {
  return `filebrowser.pins.${username}`;
}

/** "/files/a/b" → "/files/a/b/"; anything outside /files/ → null. */
export function normalizePinPath(path: string): string | null {
  if (typeof path !== "string" || !path.startsWith("/files/")) return null;
  const withSlash = path.endsWith("/") ? path : `${path}/`;
  return withSlash === "/files/" ? null : withSlash;
}

export function pinName(path: string): string {
  const segment = path.replace(/\/+$/, "").split("/").pop() ?? "";
  try {
    return decodeURIComponent(segment);
  } catch {
    return segment;
  }
}

export function loadPins(storage: KV, username: string): Pin[] {
  let raw: unknown;
  try {
    raw = JSON.parse(storage.getItem(pinsKey(username)) ?? "[]");
  } catch {
    return [];
  }
  if (!Array.isArray(raw)) return [];
  const seen = new Set<string>();
  const pins: Pin[] = [];
  for (const entry of raw) {
    const path = normalizePinPath(entry?.path);
    if (!path || seen.has(path)) continue;
    seen.add(path);
    pins.push({ path, name: pinName(path) });
    if (pins.length >= MAX_PINS) break;
  }
  return pins;
}

export function savePins(storage: KV, username: string, pins: Pin[]): void {
  try {
    storage.setItem(
      pinsKey(username),
      JSON.stringify(pins.map(({ path }) => ({ path })))
    );
  } catch {
    // Storage full or disabled (private mode): pins just won't persist.
  }
}

export function isPinned(pins: Pin[], path: string): boolean {
  const normalized = normalizePinPath(path);
  return normalized !== null && pins.some((pin) => pin.path === normalized);
}

/** Add the folder if it isn't pinned, remove it if it is. Newest pins go last. */
export function togglePin(pins: Pin[], path: string): Pin[] {
  const normalized = normalizePinPath(path);
  if (!normalized) return pins;
  if (pins.some((pin) => pin.path === normalized)) {
    return pins.filter((pin) => pin.path !== normalized);
  }
  if (pins.length >= MAX_PINS) return pins;
  return [...pins, { path: normalized, name: pinName(normalized) }];
}
