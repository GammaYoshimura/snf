export async function serverAvailable() {
  try {
    const response = await fetch('/api/v1/healthz', { signal: AbortSignal.timeout(2500) });
    return response.ok && (await response.json()).status === 'ok';
  } catch {
    return false;
  }
}
