import { load, save } from "./storage";
import type { State, Unit, UpRequest } from "./types";

const TOKEN_KEY = "devberth.token";

// The token arrives once in the address (#t=...) and is then remembered by the browser.
export function takeTokenFromHash(): void {
  const m = location.hash.match(/[#&]t=([^&]+)/);
  if (m) {
    save(TOKEN_KEY, decodeURIComponent(m[1]));
    history.replaceState(null, "", location.pathname);
  }
}

export class ApiError extends Error {}

/** Whether a newer devberth release exists, as the running devberth sees it. */
export interface UpdateInfo {
  current: string;
  latest?: string;
  newer: boolean;
  url?: string;
}

/** devberth did not answer at all: it was stopped, or the network is down. */
export class OfflineError extends ApiError {}

async function call<T>(
  path: string,
  body?: unknown,
  retried = false,
): Promise<T> {
  const headers: Record<string, string> = {};
  const token = load<string | null>(TOKEN_KEY, null);
  if (token) headers.Authorization = `Bearer ${token}`;
  const init: RequestInit = { headers };
  if (body !== undefined) {
    init.method = "POST";
    headers["Content-Type"] = "application/json";
    init.body = JSON.stringify(body);
  }
  let res: Response;
  try {
    res = await fetch(path, init);
  } catch {
    throw new OfflineError("devberth is not answering");
  }
  if (res.status === 401 && !retried) {
    const v = window.prompt("This devberth needs its access token:");
    if (v) {
      save(TOKEN_KEY, v.trim());
      return call<T>(path, body, true);
    }
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok)
    throw new ApiError((data as { error?: string }).error || res.statusText);
  return data as T;
}

export const api = {
  state: () => call<State>("/api/state"),
  rescan: () => call<unknown>("/api/rescan", {}),
  up: (r: UpRequest) => call<Unit>("/api/up", r),
  upGroup: (group: string) =>
    call<{ units: Unit[]; error?: string }>("/api/up-group", { group }),
  down: (id: string) => call<unknown>("/api/down", { id }),
  logs: (id: string, offset: number) =>
    call<{ text: string; offset: number; status: Unit["status"] }>(
      `/api/logs?id=${encodeURIComponent(id)}&offset=${offset}`,
    ),
  roots: (body: { add?: string; remove?: string }) =>
    call<{ roots: string[] }>("/api/roots", body),
  shutdown: () => call<unknown>("/api/shutdown", {}),
  update: () => call<UpdateInfo>("/api/update"),
  pickRoot: (title: string) =>
    call<{ roots: string[]; added?: string; cancelled?: boolean }>(
      "/api/roots/pick",
      { title },
    ),
};
