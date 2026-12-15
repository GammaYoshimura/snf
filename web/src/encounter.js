// Simulación local: la semilla permite reproducir un encuentro.
export function encounter(route, seed, light = 0) {
  let value = seed >>> 0;
  let progress = 0;
  const target = route === 'farol' ? 8 : 10;
  const events = [];
  for (let turn = 1; turn <= 5 && progress < target; turn++) {
    value = (Math.imul(value, 1664525) + 1013904223) >>> 0;
    const gain = (value >>> 30) + light;
    progress += gain;
    events.push(`Intercambio ${turn}: avanzas ${gain}. Progreso ${progress}/${target}.`);
  }
  return { events, won: progress >= target };
}
