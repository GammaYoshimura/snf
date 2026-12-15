const key = 'snf-demo-v1';
export function loadGuest() {
  try {
    const data = JSON.parse(localStorage.getItem(key) || 'null');
    const g = data?.guest;
    if (data?.version === 1 && g && [g.animo, g.sellos, g.rango, g.light].every(Number.isSafeInteger) && g.animo >= 0 && g.sellos >= 0 && g.rango >= 1 && g.light >= 0 && Array.isArray(g.movements) && g.movements.every(x => x === 1 || x === 3)) return g;
  } catch { /* almacenamiento no disponible o contenido inválido */ }
  return { animo: 12, sellos: 0, rango: 1, light: 0, movements: [] };
}
export function saveGuest(guest) {
  try { localStorage.setItem(key, JSON.stringify({ version: 1, guest })); return true; }
  catch { return false; }
}
