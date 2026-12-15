# SNF · Las Islas de la Bruma

RPG de viajes cortos, duelos automáticos y faros cooperativos. El primer objetivo es completar un viaje, cobrar y mejorar la luz en menos de un minuto desde un navegador móvil.

| Para… | Abre… |
|---|---|
| Ver el alcance y las tareas completadas | [ROADMAP.md](ROADMAP.md) |
| Continuar en una sesión nueva de IA | [AI_HANDOFF.md](AI_HANDOFF.md) |
| Preparar Ubuntu, desplegar o cambiar de servidor | [ops/OPERACION.md](ops/OPERACION.md) |

## Consultar el avance

Desde la raíz, con Python 3, ejecuta `python3 tools/roadmap.py`. Lee directamente las casillas de la revisión actual y señala la primera abierta. Para verificar un cierre antes de confirmarlo, usa por ejemplo `python3 tools/roadmap.py --check W01.01`. Cada tarea tiene su propio commit y su propia publicación en GitHub.

La web responsive se construye primero. Go proporciona la API compartida y guarda las partidas en SQLite. El cliente Flutter para Android comienza tras validar la versión web. El instalador puede preparar Ubuntu antes de disponer de una entrega jugable. La disponibilidad real de la aplicación y del certificado se comprueba en W05.

## Jugar la demo local

Con Node 20 o posterior, ejecuta desde `web/`:

```sh
npm ci
npm run dev
```

Abre la dirección local indicada por Vite. El progreso es una demo independiente guardada en el navegador; sus sellos no se transfieren a cuentas. Para verificar: `npm run build`, `npm test` y `npx playwright test` (instala Chromium con `npx playwright install chromium` si aún no está disponible).

## Jugar la alfa conectada en local

Desde `server/`, ejecuta `go run ./cmd/snf` con Go 1.26 o posterior. El servidor escucha en `127.0.0.1:8080` y guarda la partida en `server/game.db`. Puedes cambiar la ruta mediante `SNF_DB`.

Arranca Vite desde `web/`, abre la dirección que indica y elige **Jugar en el servidor**. La sesión invitada conserva la ficha, los sellos y la luz al recargar o reiniciar Go. La demo y la partida conectada tienen saldos independientes.

Para verificar la alfa conectada, deja Go en ejecución y corre `npx playwright test` desde `web/` con `SNF_TEST_SERVER=1`. Usa una base de pruebas para esta comprobación, pues el recorrido crea invitados y realiza compras.
