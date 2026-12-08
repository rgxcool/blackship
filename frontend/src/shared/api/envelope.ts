export interface ApiFieldError {
  location?: string;
  message: string;
  value?: unknown;
}

export interface ApiError {
  status: number;
  code: string;
  message: string;
  details?: ApiFieldError[];
}

export interface ApiEnvelope<T> {
  success: boolean;
  data: T | null;
  error?: ApiError;
}

// Backend always answers 200 with an envelope; restore the real status so fetch/react-query error paths still work.
export async function unwrapEnvelopeResponse(response: Response): Promise<Response> {
  if (!response.headers.get('content-type')?.includes('application/json')) return response;
  const body = (await response.clone().json()) as Partial<ApiEnvelope<unknown>> | null;
  if (typeof body?.success !== 'boolean') return response;

  const headers = new Headers(response.headers);
  if (body.success) return new Response(JSON.stringify(body.data ?? null), { status: 200, headers });

  const error: ApiError = body.error ?? { status: 500, code: 'UNKNOWN_ERROR', message: 'Request failed' };
  return new Response(JSON.stringify(error), { status: error.status >= 400 ? error.status : 500, headers });
}
