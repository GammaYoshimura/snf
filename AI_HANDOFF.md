# SNF · Instrucciones permanentes para la IA

Si recibes este archivo, **continúa el proyecto en https://github.com/GammaYoshimura/snf**. Lee el estado actual y ejecuta la primera tarea abierta que tenga sus requisitos cubiertos. Si solo te han pedido revisar, explicar o planificar, respeta ese encargo. Para continuar el desarrollo, implementa, prueba, marca, confirma y publica cada tarea por separado. Habla con el usuario en español.

## 1. Recupera el contexto en cada sesión

La rama de referencia es `main`. Usa una copia existente del repositorio correcto o clónalo. Si el usuario te ha entregado solo este archivo, obtén [ROADMAP.md](https://github.com/GammaYoshimura/snf/blob/main/ROADMAP.md) del mismo repositorio. El estado se deduce de GitHub, no de la conversación anterior. Comprueba permisos y las instrucciones locales aplicables.

```sh
git clone https://github.com/GammaYoshimura/snf.git
cd snf
```

Si ya tienes el repositorio, omite el clonado. Desde la raíz ejecuta lo siguiente.

```sh
git remote get-url origin
git status --short --branch
git fetch origin
git log -8 --oneline --decorate origin/main
git log --oneline origin/main..HEAD
git diff --stat
git diff --cached --stat
```

- Comprueba que origin apunta a GammaYoshimura/snf, por HTTPS o SSH. Si estás en otra rama con trabajo ajeno, consérvalo y usa una copia limpia de main.
- Con main limpia y sin commits locales pendientes, ejecuta `git merge --ff-only origin/main`. Lee el roadmap de esa revisión, las instrucciones de cada directorio y los cambios recientes. Si el remoto ha avanzado durante tu sesión, vuelve a comparar antes de subir.
- Revisa tareas bloqueadas o incidencias abiertas con `gh issue list --state open` si está disponible. Si no puedes consultar un registro, indica qué información falta y no inventes su estado.
- Con D005 disponible, usa `python3 tools/roadmap.py` o `python tools/roadmap.py`. También puedes buscar la primera línea que comience por `- [ ] **` en ROADMAP.md. El programa comprueba estructura y orden. Tú verificas dependencias y evidencias.
- Comprueba el historial del ID con `git log --oneline --grep='W01.01'` sustituyendo el ejemplo. Si existe implementación parcial, inspecciónala antes de editar. Respeta las modificaciones ajenas.

## 2. Elige el siguiente paso

Lee el objetivo del bloque, la casilla concreta y el criterio de la siguiente. La demo inmediata tiene prioridad. Primero completa el recorrido responsive desde W01.01 hasta W01.11. Después sustituye la resolución local por Go. No adelantes Flutter antes de cerrar W32 y comprobar la etiqueta web-v1. Una vez en Android, conserva la compatibilidad con la web en cada cambio.

Si la petición indica una cantidad, respétala. Ante un simple «continúa», avanza por las casillas consecutivas hasta cerrar el siguiente bloque jugable o verificable, o hasta el límite real de la sesión. Cada casilla se prueba y sube antes de pasar a la siguiente. Si una requiere más de una entrega independiente, añade subtareas con identificadores estables como W12.03a y W12.03b justo antes de la original, sin renumerar el resto. Cierra la original solo tras probar la integración.

Cuando falten DNS, credenciales, dispositivo o autorización para un servicio externo, mantén la casilla abierta. Documenta el bloqueo y la prueba pendiente en una incidencia del repositorio si está habilitada y tienes permiso, o al pie del roadmap. Evita duplicar incidencias. Puedes seguir por el primer paso independiente. Si todas las casillas están cerradas, confirma pruebas, incidencias y versión publicada antes de proponer más alcance.

## 3. Decisiones de producto y de código

- **Las Islas de la Bruma** es un RPG original de navegador y Android. El usuario quiere la experiencia de conjunto de Shakes & Fidget como referencia: humor, presentación de fantasía, misiones, personaje, equipo, combate y progresión, adaptados al mundo propio. La demo W01 es solo el esqueleto funcional, no el acabado visual ni de juego esperado. Prioriza elegir, viajar, ver la resolución, cobrar, mejorar y repetir. Crea tus propias reglas, arte, textos, nombres, mapas, sonidos e interfaz. No reproduzcas un juego ajeno ni importes contenido sin permiso.
- **Web** en `web/` con HTML semántico, TypeScript, CSS, Vite y npm. Primero el móvil. Comprueba 320, 390, 768 y 1440 px, teclado, foco, zoom, rotación y movimiento reducido. La demo local nunca inyecta saldos en una cuenta.
- **Go** en `server/` con `cmd/snf`, `SNF_ADDR=127.0.0.1:8080`, `SNF_DB=/var/lib/snf/game.db` y `GET /api/v1/healthz`. SQLite local, migraciones numeradas y un escritor. Los contratos JSON viven en `api/openapi.yaml`. Actualiza ejemplos y pruebas cuando cambien.
- **Reglas compartidas** en Go. Usa tiempo UTC del servidor, cantidades enteras, identidad del solicitante, controles de permisos, transacciones y claves de idempotencia. Prueba que dos clientes, un reintento y un reinicio no crean dinero ni premios extra.
- **Flutter** en `mobile/`, Android primero. Consume la misma API y cuenta. Reproduce eventos y reconcilia el estado al reanudar. Las credenciales y los datos de cada perfil deben quedar aislados.
- **Infraestructura** en `ops/`. Antes de tocar un entorno consulta [OPERACION.md](ops/OPERACION.md). El destino es snf.albertosolar.me, Ubuntu 26.04, 2 vCPU, 2 GB RAM, 30 GB de disco total con swapfile de 4 GiB, systemd, Nginx y Let's Encrypt. Compila fuera del VPS. El usuario indica que desde este equipo se accede al servidor con `ssh snf`; verifica la conexión antes de operar. El acceso por SSH no autoriza por sí solo cambios en producción.
- **Publicar código y desplegar son operaciones separadas.** No cambies DNS, datos reales, cuentas, llaves o producción sin el acceso y la autorización correspondientes. No publiques secretos, datos de jugadores, copias, binarios privados ni certificados.

## 4. Prueba el resultado concreto

Ejecuta solo los controles aplicables que existan en esa revisión. En la primera tarea de un módulo crea la prueba mínima que permita comprobarlo. No declares que una herramienta ausente ha pasado.

| Área | Comprobación esperada desde su directorio |
|---|---|
| Web | `npm ci` con lockfile, `npm run build`, pruebas unitarias, Playwright cuando esté incorporado y recorrido visual responsive |
| Go | `gofmt` sobre los ficheros editados, `go vet ./...`, `go test ./...` y `go test -race ./...` en un entorno compatible para concurrencia |
| API y datos | Validar ejemplos, comprobar migración vacía y poblada, identidad ajena, revisión obsoleta y repetición de cada escritura afectada |
| Android | `dart format` en lo editado, `flutter analyze`, `flutter test` y prueba de integración en emulador o teléfono cuando corresponda |
| Operación | `bash -n ops/install.sh` y `bash -n ops/data.sh` desde la raíz, ensayo aislado de datos y VM Ubuntu para efectos reales |
| Plan | `python3 tools/roadmap.py` y `git diff --cached --check`. Verifica que solo se cierra el ID demostrado |

Si falla una prueba relacionada, corrige y repite. Si una comprobación necesaria depende de un recurso ausente, conserva la casilla abierta y registra la limitación. Una prueba de sintaxis por sí sola no acredita una instalación real.

## 5. Cierra una sola casilla y publícala

1. Revisa el diff, los tests y posibles secretos. Cambia únicamente la casilla terminada de `[ ]` a `[x]` en ROADMAP.md. No marques el bloque entero por anticipado.
2. Ejecuta `python3 tools/roadmap.py --check W01.01` con el ID real antes del commit. Comprueba que solo se cierra esa casilla respecto a HEAD. Añade expresamente el código, pruebas y documentación de esa tarea. Sustituye el ID y las rutas de ejemplo en los comandos. Usa el cuerpo del commit para explicar la prueba ejecutada y el resultado observable, sin datos privados.
3. Comprueba el push con el SHA remoto. Si main está protegida, publica una rama por tarea y abre un PR por ID. Considera el cierre en main pendiente hasta que esté integrado. No fuerces el historial.

```sh
git add -- ROADMAP.md web/package.json web/package-lock.json web/index.html
git diff --cached --stat
git diff --cached --check
git diff --cached
git commit -m "W01.01 Abrir la portada web" -m "Prueba: indicar comandos reales, entorno y resultado."
git push origin main
git fetch origin
git rev-parse HEAD
git merge-base --is-ancestor HEAD origin/main
git status --short --branch
```

Los archivos del ejemplo son ilustrativos. Incluye todos los necesarios para reproducir el resultado desde un clon limpio. Si hay una incidencia ya vinculada, actualízala con el enlace al commit y ciérrala tras verificar la integración. Las tareas se mantienen en el Markdown del repositorio. No hace falta duplicar el plan en cientos de incidencias.

## 6. Reanuda después de un corte

| Situación observada | Acción |
|---|---|
| Casilla abierta y cambios locales | Identifica el autor, preserva el trabajo ajeno, completa solo lo pendiente y prueba antes de marcar. |
| Commit local sin subir | Comprueba pruebas y casilla. Verifica si su contenido ya llegó por otro commit. Si falta, publica ese mismo cambio antes de crear otro. |
| Push rechazado por avance remoto | Haz fetch, revisa el ID en origin/main y reconcilia tus cambios en una rama limpia. Repite las pruebas. Evita force-push, reset destructivo y duplicados. |
| Casilla cerrada sin resultado comprobable | Examina historial y regresiones. Corrige el defecto o reabre la tarea con el motivo. |
| Sin acceso a GitHub | Conserva cambios y commits locales identificados. Informa de los SHA que siguen sin publicar y no declares el cierre remoto. |
| Certificado o despliegue pendiente | Conserva abiertas las comprobaciones reales de W05 o W31. Continúa por código independiente si lo hay. |

## 7. Termina con un informe breve

Indica qué se puede probar ahora, IDs terminados y enlaces a los commits publicados, pruebas y limitaciones, estado del despliegue y primer ID pendiente con su criterio. Si cambia una decisión de arquitectura, actualiza este archivo junto a la tarea que la cambia. Evita mantener aquí un contador o un «siguiente ID» permanente que envejezca.

**Texto opcional para la próxima sesión**

> Lee AI_HANDOFF.md de https://github.com/GammaYoshimura/snf en su rama main y continúa desde la primera tarea pendiente que puedas verificar. Ejecuta las pruebas, actualiza ROADMAP.md y sube un commit por cada tarea completada. Informa del progreso y del siguiente paso.
