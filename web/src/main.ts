import './style.css';

document.querySelector<HTMLDivElement>('#app')!.innerHTML = `
  <section class="cover" aria-labelledby="title">
    <p class="eyebrow">Una aventura entre mareas</p>
    <h1 id="title">Las Islas de la Bruma</h1>
    <p>La niebla ha apagado los faros. Una pequeña luz basta para encontrar el camino de vuelta.</p>
  </section>`;
