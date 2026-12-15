import './style.css';
import { encounter } from './encounter.js';

document.querySelector<HTMLDivElement>('#app')!.innerHTML = `
  <section class="cover" aria-labelledby="title">
    <p class="eyebrow">Una aventura entre mareas</p>
    <h1 id="title">Las Islas de la Bruma</h1>
    <p>La niebla ha apagado los faros. Una pequeña luz basta para encontrar el camino de vuelta.</p>
  <button id="enter" type="button">Salir al muelle</button>
  </section>`;

const guest = { animo: 12, sellos: 0, rango: 1 };
function showDock() {
  document.querySelector<HTMLElement>('#app')!.innerHTML = `<section class="cover"><p class="eyebrow">Tu aventura comienza aquí</p><h1>El muelle</h1><p>El faro espera tu regreso.</p><section aria-label="Ficha de invitado"><h2>Tu travesía</h2><p>Ánimo: ${guest.animo} · Sellos: ${guest.sellos} · Rango: ${guest.rango}</p></section><section aria-labelledby="routes"><h2 id="routes">Elige un encargo</h2><div class="routes"><button type="button" data-route="farol">Rescatar un farol <span>Riesgo bajo</span></button><button type="button" data-route="boya">Perseguir una boya <span>Riesgo alto</span></button></div><p id="choice" aria-live="polite"></p></section></section>`;
  document.querySelectorAll<HTMLButtonElement>('[data-route]').forEach(button => button.addEventListener('click', () => {
    const result = encounter(button.dataset.route!, Math.floor(Math.random() * 4294967296));
    document.querySelector<HTMLElement>('#choice')!.textContent = `${result.events.join(' ')} ${result.won ? 'Victoria' : 'Derrota'}.`; 
  }));
}
document.querySelector<HTMLButtonElement>('#enter')!.addEventListener('click', showDock);
