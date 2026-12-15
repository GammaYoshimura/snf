import { api, ApiError, type Profile, type Trip } from './api';

const storageKey = 'snf-pending-action-v1';
type Intent = { kind: 'travel'; route: 'farol' | 'boya' } | { kind: 'upgrade' };
type Pending = Intent & { key: string };

export function pendingAction(): Pending | undefined {
  const raw = sessionStorage.getItem(storageKey);
  if (!raw) return;
  const pending = JSON.parse(raw) as Pending;
  if (typeof pending.key !== 'string' || (pending.kind !== 'upgrade' &&
      !(pending.kind === 'travel' && (pending.route === 'farol' || pending.route === 'boya')))) {
    throw new Error('Partida pendiente inválida');
  }
  return pending;
}

export function prepareAction(intent: Intent): Pending {
  const previous = pendingAction();
  if (previous) return previous;
  const pending = { ...intent, key: crypto.randomUUID() };
  sessionStorage.setItem(storageKey, JSON.stringify(pending));
  return pending;
}

export async function sendPending(action: Pending) {
  try {
    const headers = { 'Idempotency-Key': action.key };
    const trip = action.kind === 'travel'
      ? await api<Trip>('trips', 'POST', { route: action.route }, headers)
      : undefined;
    const profile = trip?.profile ?? await api<Profile>('upgrades', 'POST', undefined, headers);
    sessionStorage.removeItem(storageKey);
    return { trip, profile };
  } catch (error) {
    if (error instanceof ApiError && (error.status === 400 || error.status === 409)) {
      sessionStorage.removeItem(storageKey);
    }
    throw error;
  }
}
