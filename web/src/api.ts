export interface Profile {
  animo: number;
  sellos: number;
  rango: number;
  light: number;
  revision: number;
}
export interface Outcome {
  events: string[];
  won: boolean;
  reward?: number;
}
export interface Trip extends Outcome {
  profile: Profile;
}
export class ApiError extends Error {
  constructor(public readonly status: number) {
    super(`HTTP ${status}`);
  }
}
export async function api<T>(path: string, method = 'GET', body?: object, headers?: Record<string, string>): Promise<T> {
  const response = await fetch(`/api/v1/${path}`, {
    method,
    signal: AbortSignal.timeout(5000),
    headers: { ...(body && { 'Content-Type': 'application/json' }), ...headers },
    ...(body && { body: JSON.stringify(body) }),
  });
  if (!response.ok) throw new ApiError(response.status);
  return response.json();
}
