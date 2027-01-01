export type Entry = {
  schemaVersion: 1;
  id: string;
  term: string;
  translation: string;
  examples?: { text: string; translation?: string }[];
  source: { collection: string; topic?: string; license?: string };
};

export type EntryView = { entry: Entry; shared: boolean };

export class ApiError extends Error {
  constructor(
    message: string,
    public fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

export async function api<T = void>(path: string, method = "GET", body?: unknown): Promise<T> {
  const headers: Record<string, string> = {};
  if (method !== "GET") {
    headers["X-CSRF-Token"] = (await api<{ token: string }>("/csrf")).token;
  }
  const res = await fetch(`/api${path}`, { method, headers, body: JSON.stringify(body) });
  // Full page load on purpose: it discards page state kept from the previous user.
  // eslint-disable-next-line @next/next/no-location-assign-relative-destination
  if (res.status === 401) location.assign("/login");
  const data = res.status === 204 ? undefined : await res.json().catch(() => undefined);
  if (!res.ok) throw new ApiError(data?.error ?? "Không kết nối được máy chủ", data?.fields);
  return data as T;
}
