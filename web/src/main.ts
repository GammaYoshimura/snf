import './style.css';
import { ApiError, api, type Outcome, type Profile } from './api';
import { encounter } from './encounter.js';
import { settleTrip } from './reward.js';
import { buyLight } from './upgrade.js';
import { loadGuest, saveGuest } from './storage.js';
import { serverAvailable } from './connection';
import { pendingAction, prepareAction, sendPending } from './pending';

const app = document.querySelector<HTMLElement>('#app')!;
const guest = loadGuest();
const announcement = document.querySelector<HTMLElement>('#announcement')!;
let profile: Profile | undefined;
let busy = false;
let lastOutcome: boolean | undefined;
let activeRoute: string | undefined;

async function connectedAction(action: () => Promise<void>) {
  if (busy) return;
  busy = true;
  const feedback = app.querySelector<HTMLElement>('#action-feedback')!;
  const message = document.createElement('p');
  message.setAttribute('role', 'status');
  message.textContent = 'Cargando…';
  feedback.replaceChildren(message);
  try {
    await action();
  } catch (error) {
    const conflict = error instanceof ApiError && error.status === 409;
    message.textContent = conflict
      ? 'Conflicto en la partida. Actualiza la ficha para continuar.'
      : 'Conexión interrumpida. Puedes volver a intentarlo.';
    const retry = document.createElement('button');
    retry.textContent = conflict ? 'Actualizar ficha' : 'Reintentar';
    retry.addEventListener('click', () => void connectedAction(conflict ? async () => {
      profile = await api<Profile>('me');
      showDock(true);
    } : action));
    feedback.append(retry);
    retry.focus();
  } finally {
    busy = false;
  }
}

function showCover() {
  app.innerHTML = `<section class="cover" aria-labelledby="title">
    <p class="eyebrow">Una aventura entre mareas</p><p class="demo">Demo local · partida independiente</p><h1 id="title">Las Islas de la Bruma</h1>
    <p>La niebla ha apagado los faros. Una pequeña luz basta para encontrar el camino de vuelta.</p>
    <p>Tu progreso se guarda en este navegador y sus sellos no se pueden transferir a una cuenta.</p>
    ${import.meta.env.DEV ? '<p id="connection" role="status">Comprobando conexión…</p>' : ''}
    <button id="enter" type="button">Salir al muelle</button>
    ${import.meta.env.DEV ? '<button id="connect" type="button">Jugar en el servidor</button>' : ''}
    <div id="action-feedback"></div></section>`;
  const status = app.querySelector('#connection');
  if (status) void serverAvailable().then(available => {
    status.textContent = available ? 'Servidor disponible' : 'Servidor no disponible · demo local disponible';
  });
  app.querySelector('#enter')!.addEventListener('click', () => {
    if (busy) return;
    profile = undefined;
    showDock();
  });
  app.querySelector('#connect')?.addEventListener('click', () => void connectedAction(async () => {
    const pending = pendingAction();
    if (pending) {
      profile = await api<Profile>('me');
      await finishPending(pending);
    } else {
      profile = await api<Profile>('guests', 'POST');
      showDock();
    }
  }));
}

function showDock(restoreRoute = false) {
  app.onkeydown = null;
  const state = profile ?? guest;
  app.innerHTML = `<section class="dock">
    <p class="eyebrow">${profile ? 'Partida conectada' : 'Demo local · partida independiente'}</p>
    <h1 tabindex="-1">El muelle</h1><p>El faro espera tu regreso.</p>
    <div class="dock-grid">
    <section aria-label="Ficha de invitado"><h2>Tu travesía</h2>
      <p>Ánimo: ${state.animo} · Sellos: ${state.sellos} · Rango: ${state.rango}</p>
      <p>Luz: ${state.light}</p>
      <button id="upgrade" ${state.sellos < 1 ? 'disabled' : ''}>Mejorar luz · 1 sello</button>
    </section>
    <section aria-labelledby="routes"><h2 id="routes">Cartas del muelle</h2>
      <div class="routes">
        <button type="button" data-route="farol"><i class="route-mark farol" aria-hidden="true"></i><strong>Rescatar un farol</strong><span>Riesgo bajo</span><small><b class="quest-name">Capitana Rizos de Aguamarina III</b> lo vio parpadear entre las rocas.</small></button>
        <button type="button" data-route="boya"><i class="route-mark boya" aria-hidden="true"></i><strong>Perseguir una boya</strong><span>Riesgo alto</span><small>La boya niega haberse fugado. Tiene dos gaviotas de coartada.</small></button>
      </div>
    </section>
    <section class="dock-log" aria-labelledby="last-travel">
      <h2 id="last-travel">Bitácora</h2>
      <p>${lastOutcome === undefined ? 'Todavía no has salido del muelle.' : lastOutcome ? 'Último viaje: victoria.' : 'Último viaje: derrota.'}</p>
    </section>
    </div>
    <div id="action-feedback"></div>
  </section>`;
  app.querySelector('#upgrade')!.addEventListener('click', () => {
    if (profile) {
      void connectedAction(() => finishPending(prepareAction({ kind: 'upgrade' })));
    } else {
      buyLight(guest);
      saveGuest(guest);
      showDock();
    }
  });
  const routes = Array.from(app.querySelectorAll<HTMLButtonElement>('[data-route]'));
  const target = restoreRoute ? routes.find(button => button.dataset.route === activeRoute) : null;
  (target ?? app.querySelector<HTMLElement>('h1'))?.focus();
  routes.forEach(button => button.addEventListener('click', () => {
    const route = button.dataset.route!;
    activeRoute = route;
    if (profile) {
      if (route === 'farol' || route === 'boya') {
        void connectedAction(() => finishPending(prepareAction({ kind: 'travel', route })));
      }
    } else {
      showEncounter(encounter(route, Math.floor(Math.random() * 4294967296), guest.light));
    }
  }));
}

async function finishPending(pending: Parameters<typeof sendPending>[0]) {
  const result = await sendPending(pending);
  if (!profile || result.profile.revision >= profile.revision) profile = result.profile;
  if (result.trip) {
    if (pending.kind === 'travel') activeRoute = pending.route;
    showEncounter(result.trip);
  } else {
    showDock();
  }
}

function showEncounter(result: Outcome) {
  announcement.textContent = '';
  let announced = false;
  const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;
  let visible = reduceMotion ? result.events.length : 1;
  const trip = { won: result.won, settled: false };
  function render() {
    const finished = visible >= result.events.length;
    if (finished) lastOutcome = result.won;
    if (finished && !profile && settleTrip(guest, trip)) saveGuest(guest);
    if (finished && !announced) {
      announced = true;
      const reward = result.reward ?? (result.won ? 3 : 1);
      const seals = reward === 1 ? 'sello' : 'sellos';
      announcement.textContent = `${result.won ? 'Victoria' : 'Derrota'}. Recibes ${reward} ${seals}. Saldo: ${(profile ?? guest).sellos}.`;
    }
    app.innerHTML = `<section class="cover encounter ${visible === 1 && !reduceMotion ? 'encounter-enter' : ''}"><p class="eyebrow">Bitácora de viaje</p><h1>En la bruma</h1>
      <ol></ol>
      ${finished ? `<h2>${result.won ? 'Victoria' : 'Derrota'}</h2><p>Sellos: ${(profile ?? guest).sellos}</p><button id="dock">Volver al muelle</button>` : '<button id="next">Siguiente</button> <button id="end">Ver final</button>'}
    </section>`;
    const log = app.querySelector('ol')!;
    for (const event of result.events.slice(0, visible)) {
      const item = document.createElement('li');
      item.textContent = event;
      log.append(item);
    }
    app.querySelector('#next')?.addEventListener('click', () => { visible++; render(); });
    app.querySelector('#end')?.addEventListener('click', () => { visible = result.events.length; render(); });
    app.querySelector('#dock')?.addEventListener('click', () => showDock(true));
    app.querySelector<HTMLElement>(finished ? '#dock' : '#next')?.focus();
    app.onkeydown = event => {
      if (event.key !== 'Escape') return;
      event.preventDefault();
      if (finished) showDock(true);
      else { visible = result.events.length; render(); }
    };
  }
  render();
}
showCover();
