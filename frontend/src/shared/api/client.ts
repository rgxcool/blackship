/* import { getToken, login } from '@/shared/auth'; */

import { unwrapEnvelopeResponse } from '@/shared/api/envelope';

const BASE_URL = import.meta.env.VITE_API_URL ?? '';
const ENTERPRISE_ID = import.meta.env.VITE_ENTERPRISE_ID?.trim();

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  if (ENTERPRISE_ID && ENTERPRISE_ID.length > 16) {
    throw new Error('VITE_ENTERPRISE_ID must be 16 characters or fewer.');
  }
  const headers = new Headers(init?.headers);
  if (!headers.has('Content-Type')) headers.set('Content-Type', 'application/json');
  if (ENTERPRISE_ID && !headers.has('X-Enterprise-ID')) {
    headers.set('X-Enterprise-ID', ENTERPRISE_ID);
  }
  /*
  const token = getToken();
  if (token) headers.set('Authorization', `Bearer ${token}`);
  */

  const res = await unwrapEnvelopeResponse(await fetch(`${BASE_URL}${path}`, { ...init, headers }));
  /* if (res.status === 401) login(); */
  if (!res.ok) {
    const responseText = await res.text();
    let detail = responseText.trim();
    try {
      const payload: unknown = JSON.parse(responseText);
      if (payload && typeof payload === 'object') {
        const error = payload as { detail?: unknown; message?: unknown; errors?: unknown; details?: unknown };
        const messages = [error.detail, error.message]
          .filter((message): message is string => typeof message === 'string' && message.length > 0);
        for (const list of [error.errors, error.details]) {
          if (!Array.isArray(list)) continue;
          for (const item of list) {
            if (item && typeof item === 'object' && 'message' in item && typeof item.message === 'string') {
              messages.push(item.message);
            }
          }
        }
        if (messages.length > 0) detail = [...new Set(messages)].join('; ');
      }
    } catch {
      // Keep the response text when the server does not return JSON.
    }
    throw new Error(`Request failed: ${res.status}${detail ? ` — ${detail}` : ''}`);
  }
  return res.json() as Promise<T>;
}
