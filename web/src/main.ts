import './style.css';
import { encounter } from './encounter.js';
import { settleTrip } from './reward.js';
import { buyLight } from './upgrade.js';

const app = document.querySelector<HTMLElement>('#app')!;
const guest: { animo: number; sellos: number; rango: number; light: number; movements: number[] } = { animo: 12, sellos: 0, rango: 1, light: 0, movements: [] };
function showCover() {
  app.innerHTML = `<section class="cover" aria-labelledby="title">
    <p class="eyebrow">Una aventura entre mareas</p><h1 id="title">Las Islas de la Bruma</h1>
    <p>La niebla ha apagado los faros. Una pequeña luz basta para encontrar el camino de vuelta.</p>
    <button id="enter" type="button">Salir al muelle</button></section>`;
  document.querySelector<HTMLButtonElement>('#enter')!.addEventListener('click', showDock);
}
function showDock() {
  app.innerHTML = `<section class="cover"><p class="eyebrow">Tu aventura comienza aquí</p><h1>El muelle</h1><p>El faro espera tu regreso.</p><section aria-label="Ficha de invitado"><h2>Tu travesía</h2><p>Ánimo: ${guest.animo} · Sellos: ${guest.sellos} · Rango: ${guest.rango}</p><p>Luz: ${guest.light}</p><button id="upgrade" ${guest.sellos < 1 ? 'disabled' : ''}>Mejorar luz · 1 sello</button></section><section aria-labelledby="routes"><h2 id="routes">Elige un encargo</h2><div class="routes"><button type="button" data-route="farol">Rescatar un farol <span>Riesgo bajo</span></button><button type="button" data-route="boya">Perseguir una boya <span>Riesgo alto</span></button></div></section></section>`;
  app.querySelector<HTMLButtonElement>('#upgrade')!.addEventListener('click', () => { buyLight(guest); showDock(); });
  app.querySelectorAll<HTMLButtonElement>('[data-route]').forEach(button => button.addEventListener('click', () => showEncounter(button.dataset.route!)));
}
function showEncounter(route: string) {
  const result = encounter(route, Math.floor(Math.random() * 4294967296), guest.light);
  let visible = 1;
  const trip = { won: result.won, settled: false };
  function render() {
    const finished = visible >= result.events.length;
    if (finished) settleTrip(guest, trip);
    app.innerHTML = `<section class="cover"><p class="eyebrow">Bitácora de viaje</p><h1>En la bruma</h1><ol>${result.events.slice(0, visible).map(event => `<li>${event}</li>`).join('')}</ol>${finished ? `<h2>${result.won ? 'Victoria' : 'Derrota'}</h2><p>Sellos: ${guest.sellos}</p><button id="dock">Volver al muelle</button>` : '<button id="next">Siguiente</button> <button id="end">Ver final</button>'}</section>`;
    app.querySelector<HTMLButtonElement>('#next')?.addEventListener('click', () => { visible++; render(); });
    app.querySelector<HTMLButtonElement>('#end')?.addEventListener('click', () => { visible = result.events.length; render(); });
    app.querySelector<HTMLButtonElement>('#dock')?.addEventListener('click', showDock);
  }
  render();
}
showCover();
