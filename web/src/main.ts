import './style.css';

document.querySelector<HTMLDivElement>('#app')!.innerHTML = `
  <section class="cover" aria-labelledby="title">
    <p class="eyebrow">Una aventura entre mareas</p>
    <h1 id="title">Las Islas de la Bruma</h1>
    <p>La niebla ha apagado los faros. Una pequeña luz basta para encontrar el camino de vuelta.</p>
  <button id="enter" type="button">Salir al muelle</button>
  </section>`;

const guest = { animo: 12, sellos: 0, rango: 1 };
function showDock() {
  document.querySelector<HTMLElement>('#app')!.innerHTML = `<section class="cover"><p class="eyebrow">Tu aventura comienza aquí</p><h1>El muelle</h1><p>El faro espera tu regreso.</p><section aria-label="Ficha de invitado"><h2>Tu travesía</h2><p>Ánimo: ${guest.animo} · Sellos: ${guest.sellos} · Rango: ${guest.rango}</p></section></section>`;
}
document.querySelector<HTMLButtonElement>('#enter')!.addEventListener('click', showDock);
