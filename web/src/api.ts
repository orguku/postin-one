import { useCallback, useEffect, useState } from 'react';

export type Me = { id: number; email: string; verified: boolean; used_bytes: number; quota_bytes: number };
export type Channel = { id: number; platform: string; name: string; avatar: string; account_id: string };
export type Media = { id: number; name: string; size: number; duration: number; created_at: string };
export type Status = 'scheduled' | 'publishing' | 'published' | 'inbox' | 'failed' | 'canceled';
export type Post = {
  id: number;
  channel_id: number | null;
  media_id: number | null;
  caption: string;
  settings: Record<string, unknown>;
  publish_at: string;
  status: Status;
  reason: string;
};

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const form = body instanceof FormData;
  const response = await fetch('/api' + path, {
    method,
    headers: body && !form ? { 'Content-Type': 'application/json' } : undefined,
    body: form ? body : body ? JSON.stringify(body) : undefined,
  });
  if (response.status === 204) return undefined as T;
  const data = await response.json().catch(() => null);
  if (!response.ok) throw new ApiError(response.status, data?.error ?? `HTTP ${response.status}`);
  return data as T;
}

// One request per hook. refreshMs keeps statuses current while posts are moving.
export function useApi<T>(path: string | null, refreshMs = 0) {
  const [data, setData] = useState<T>();
  const [error, setError] = useState<ApiError>();
  const [version, setVersion] = useState(0);
  useEffect(() => {
    if (!path) return;
    let current = true;
    const load = () =>
      api<T>(path).then(
        (value) => current && (setData(value), setError(undefined)),
        (reason) => current && setError(reason)
      );
    load();
    const timer = refreshMs ? setInterval(load, refreshMs) : undefined;
    return () => {
      current = false;
      clearInterval(timer);
    };
  }, [path, refreshMs, version]);
  useEffect(() => {
    setData(undefined);
    setError(undefined);
  }, [path]);
  const reload = useCallback(() => setVersion((v) => v + 1), []);
  return { data, error, reload };
}
