# SNF · Roadmap de Las Islas de la Bruma

**Dirección de juego:** el usuario quiere la experiencia de conjunto de Shakes & Fidget como referencia: humor, presentación de fantasía, misiones, personaje, equipo, combate y progresión, adaptados al mundo propio. La demo W01 es un esqueleto funcional y aún no representa ese acabado.

**La primera meta es jugar en un minuto.** Entras como invitado, escoges un encargo en el muelle, sigues un duelo automático, cobras sellos y mejoras la luz del faro. La segunda salida permite comprobar el efecto de tu decisión. Las rutas largas, las cuentas y la infraestructura llegan después.

[Repositorio](https://github.com/GammaYoshimura/snf) · [Instrucciones para continuar](AI_HANDOFF.md) · [Primera partida](#w01) · [Android](#m01) · [Operación del VPS](#servidor)

## Cómo leer el plan

Hay **438 tareas**. Las 5 de preparación entregan las herramientas de trabajo, 317 cubren la web y el backend compartido y 116 llevan el juego a Android. Cada casilla define una acción y un resultado observable. La lista en la rama principal es el registro de avance. Una casilla marcada necesita un commit propio con prueba y publicación en GitHub. Leer el historial por identificador, por ejemplo `git log --oneline --grep=W01.04`.

El título y el equilibrio son provisionales. El mundo es un archipiélago al que los jugadores devuelven la luz. La marea altera las rutas, el faro produce recursos en ausencia y las cofradías reabren puertos. El contenido, los personajes, las ilustraciones, los diálogos, las fórmulas y la interfaz serán originales. El alcance incluye campañas, juego asíncrono, colección, economía, contenido avanzado y operaciones. Se parte de una economía sin pagos. El panel de moderación se mantiene en web.

| Corte | Qué se puede demostrar | Dependencia |
|---|---|---|
| W01 | Demo local completa en teléfono o escritorio | Solo Node y navegador |
| W02–W03 | Una partida conectada que sobrevive a reinicios | Go y SQLite local |
| W04–W05 | Alfa responsive restringida con HTTPS | Para el despliegue real hacen falta acceso y DNS |
| W06–W12 | Cuenta recuperable, profesiones, botín y primera campaña | Estado persistente y protecciones de acceso |
| W13–W18 | Expediciones, taller, base, compañeros y objetivos | Economía y campaña |
| W19–W25 | Competición, cooperación, convivencia y temporadas | Identidad, recibos y control de permisos |
| W26–W32 | Juego avanzado y versión web estable operable en el VPS | Pruebas de carga, restauración y compatibilidad |
| M01–M03 | Primer viaje en Android con la cuenta web | W32 aceptada y etiqueta web-v1 |
| M04–M12 | Funciones de jugador en ambos dispositivos | Cliente nativo conectado |
| M13–M14 | Aplicación validada en teléfonos y entrega firmada | Paridad y credenciales de distribución autorizadas |

**Orden de trabajo.** Seguir las casillas de arriba abajo. D es la preparación de este repositorio. La primera tarea de juego es W01.01. Si faltan DNS, una máquina o un dispositivo físico, anotar el bloqueo en GitHub y avanzar solo en tareas independientes. Un impedimento de despliegue no bloquea la lógica local. El inicio de M01 requiere el cierre web. Al desbloquear una tarea previa, retomarla antes de ampliar alcance.

## Preparación del repositorio

- [x] **D001** Publicar este plan ordenado. Comprobar identificadores únicos y recuentos por plataforma.
- [x] **D002** Publicar un AI_HANDOFF.md reutilizable. Incluye arranque, elección de tarea, pruebas, commit, push y recuperación de interrupciones.
- [x] **D003** Entregar ops/install.sh y guía de despliegue. Validar sintaxis Bash y precondiciones sin operar el VPS.
- [x] **D004** Entregar ops/data.sh para copia y restauración en destino vacío. Probar integridad y rechazo de sobrescritura sobre datos de ensayo.
- [x] **D005** Automatizar lectura y validación de las casillas. Verificar el recuento y la elección de primera tarea con pruebas locales.

## Arquitectura que comparten los clientes

- **Web primero.** HTML, CSS adaptable y TypeScript con Vite y npm en `web/`. Probar siempre desde 320 px y con teclado. Las acciones principales deben estar accesibles en vertical y horizontal. Usar ilustraciones y efectos progresivos sin bloquear la interacción.
- **Servidor único.** Go con net/http en `server/`, API JSON `/api/v1` documentada en `api/openapi.yaml`. Separar transporte, reglas, persistencia y reloj. El servidor decide tiempos, permisos, botín y saldos. W01 es una maqueta desechable de las reglas, aislada del perfil conectado.
- **Persistencia.** SQLite en disco local, WAL, transacciones breves y escrituras serializadas. El esquema crece por migraciones numeradas. Identificadores estables, importes enteros, tiempo UTC, revisión por perfil y recibos idempotentes. Calcular el progreso al consultar y acotar el trabajo por lotes. Evitar procesos por jugador.
- **Android después.** Flutter y Dart en `mobile/`. Contrato común, cuenta compartida, reloj autoritativo y lecturas cacheadas por usuario. El cliente reproduce los eventos de combate. Ningún cliente escribe directamente en la base ni concede premios.
- **Concurrencia.** Una solicitud de gasto lleva una clave por intención que se conserva al reintentar. El servidor verifica autoría y versión, persiste movimiento y recibo juntos y devuelve la revisión. Probar dos clientes, respuesta perdida, rechazo y reinicio en todo cambio económico.
- **Presupuesto inicial.** Un solo proceso Go bajo systemd, Nginx para estáticos y proxy, SQLite y Certbot. Compilar web, Go y Flutter fuera del VPS. Reservar espacio de sistema y recuperación, vigilar WAL, registros y copias. Reconsiderar el motor de datos si la carga medida exige más escritores.

## Índice de entregas

| Bloque | Objetivo | Tareas |
|---|---|---:|
| [W01](#w01) | Jugar en el navegador en la primera sesión | 11 |
| [W02](#w02) | Sustituir la simulación por Go | 11 |
| [W03](#w03) | Conservar la partida y los cobros | 10 |
| [W04](#w04) | Preparar la primera alfa responsive | 10 |
| [W05](#w05) | Publicar una demo acotada | 12 |
| [W06](#w06) | Convertir la visita en una cuenta | 10 |
| [W07](#w07) | Diseñar los oficios del faro | 10 |
| [W08](#w08) | Introducir tiempo sin frenar la primera partida | 10 |
| [W09](#w09) | Afinar batallas y repeticiones | 10 |
| [W10](#w10) | Conseguir y equipar reliquias | 10 |
| [W11](#w11) | Dar valor a los sellos | 10 |
| [W12](#w12) | Viajar entre islas | 10 |
| [W13](#w13) | Explorar expediciones de varias salas | 9 |
| [W14](#w14) | Construir el taller | 9 |
| [W15](#w15) | Desarrollar el faro personal | 9 |
| [W16](#w16) | Criar compañeros de viaje | 9 |
| [W17](#w17) | Coleccionar y personalizar | 8 |
| [W18](#w18) | Retener sin imponer esperas | 8 |
| [W19](#w19) | Competir en regatas asíncronas | 9 |
| [W20](#w20) | Clasificaciones y ligas | 8 |
| [W21](#w21) | Fundar cofradías | 9 |
| [W22](#w22) | Cooperar en el puerto | 9 |
| [W23](#w23) | Comunicación y convivencia | 9 |
| [W24](#w24) | Operar la comunidad | 19 |
| [W25](#w25) | Celebrar temporadas de marea | 8 |
| [W26](#w26) | Abrir el segundo arco | 8 |
| [W27](#w27) | Sostener el juego avanzado | 8 |
| [W28](#w28) | Producir y mantener contenido propio | 17 |
| [W29](#w29) | Mantener rápida la web | 9 |
| [W30](#w30) | Medir el límite del servidor | 10 |
| [W31](#w31) | Recuperar y trasladar el servicio | 9 |
| [W32](#w32) | Congelar la primera versión web | 9 |
| [M01](#m01) | Arrancar Flutter para Android | 8 |
| [M02](#m02) | Compartir identidad con la web | 8 |
| [M03](#m03) | Jugar la primera partida móvil | 9 |
| [M04](#m04) | Resistir interrupciones en Android | 8 |
| [M05](#m05) | Personalizar personaje y mochila | 8 |
| [M06](#m06) | Mercado y taller en el teléfono | 8 |
| [M07](#m07) | Explorar en pantalla táctil | 8 |
| [M08](#m08) | Gestionar el faro y la colección | 8 |
| [M09](#m09) | Mantener el ritmo diario | 9 |
| [M10](#m10) | Competir desde Android | 8 |
| [M11](#m11) | Participar en cofradías | 8 |
| [M12](#m12) | Mensajes, privacidad y soporte | 8 |
| [M13](#m13) | Adaptar y optimizar Flutter | 8 |
| [M14](#m14) | Entregar Android y mantener ambos clientes | 10 |

## Parte I · Web responsive y Go compartido

<a id="w01"></a>
### W01 · Jugar en el navegador en la primera sesión

- [x] **W01.01** Montar web/ con Vite, TypeScript, HTML semántico y CSS. Un clon limpio abre la portada con npm ci y npm run dev.
- [x] **W01.02** Poner «Salir al muelle» en la portada. A 320 × 568 se ve y se pulsa sin desplazamiento lateral.
- [x] **W01.03** Crear una partida invitada local con 12 de ánimo, 0 sellos y rango 1. La ficha muestra los tres valores.
- [x] **W01.04** Ofrecer dos encargos instantáneos, rescatar un farol o perseguir una boya. Se ve el riesgo y se elige con dedo o teclado.
- [x] **W01.05** Resolver un encuentro automático local de hasta cinco intercambios. Una semilla de prueba gana y otra pierde sin bloquear el turno.
- [x] **W01.06** Mostrar el desenlace paso a paso con «Ver final». Saltar la narración da el mismo saldo que leerla.
- [x] **W01.07** Abonar 3 sellos por victoria o 1 por derrota una sola vez. Un doble toque deja un único movimiento.
- [x] **W01.08** Vender una mejora de luz por 1 sello. Comprarla aumenta el efecto del siguiente turno y jamás deja saldo negativo.
- [x] **W01.09** Permitir repetir con otro encargo sin recargar. Tras dos viajes se conserva la mejora.
- [x] **W01.10** Guardar el estado versionado en localStorage. Recargar tras el cobro no permite volver a cobrar.
- [x] **W01.11** Cerrar la prueba local con un recorrido de menos de 60 s a 360 y 1280 px. Marcar la partida como demo independiente sin exportación de saldos.

<a id="w02"></a>
### W02 · Sustituir la simulación por Go

- [x] **W02.01** Crear server/go.mod y cmd/snf. GET /api/v1/healthz responde 200 en 127.0.0.1:8080 sin abrir interfaces externas.
- [x] **W02.02** Conectar el proxy de Vite a /api. La vista de desarrollo distingue servidor disponible de demo explícita.
- [x] **W02.03** Especificar en api/openapi.yaml el invitado, el estado, un viaje y una compra. Validar ejemplos de éxito y error con un lector OpenAPI.
- [x] **W02.04** Portar el combate a una función pura de Go. Los dos casos de W01 dan el mismo resultado con sus semillas de prueba.
- [x] **W02.05** Encapsular reloj y aleatoriedad en el servidor. Cambiar la hora del navegador no modifica el turno de prueba.
- [x] **W02.06** Emitir una sesión invitada opaca por POST /api/v1/guests. Dos navegadores reciben identidades distintas.
- [x] **W02.07** Mantener partidas en memoria bajo exclusión por jugador. Dos peticiones simultáneas no comparten fichas ajenas.
- [x] **W02.08** Exponer GET /api/v1/me con saldo, luz y revisión. Una petición sin sesión recibe 401.
- [x] **W02.09** Resolver POST /api/v1/trips con el identificador de encargo. Enviar una recompensa inventada falla sin alterar el estado.
- [x] **W02.10** Implementar POST /api/v1/upgrades. Dos compras con el último sello dejan una compra válida y un rechazo.
- [x] **W02.11** Cambiar el adaptador web al servidor. En modo conectado, al interrumpir Go se ve «Reintentar» y el saldo queda intacto.

<a id="w03"></a>
### W03 · Conservar la partida y los cobros

- [ ] **W03.01** Leer SNF_DB y SNF_ADDR al arrancar. Un directorio inválido impide anunciar disponibilidad.
- [ ] **W03.02** Añadir SQLite con controlador Go puro y migración 001 para perfiles y sesiones. Ejecutarla dos veces conserva los datos.
- [ ] **W03.03** Activar claves externas, WAL local, tiempo de espera acotado y un escritor. Un test de contención termina sin espera infinita.
- [ ] **W03.04** Guardar solo el resumen criptográfico del token. Buscar el token literal en la tabla no devuelve filas.
- [ ] **W03.05** Persistir viajes, mejoras y libro de sellos con relación al perfil. Reiniciar Go recupera el último saldo y turno.
- [ ] **W03.06** Introducir Idempotency-Key por acción con clave única por jugador y huella del cuerpo. Repetir la petición devuelve la respuesta original.
- [ ] **W03.07** Rechazar una clave reutilizada con otra carga. Un 409 deja intacta la última revisión.
- [ ] **W03.08** Unir resolución, abono y recibo en una transacción. Un fallo inyectado antes del commit revierte las tres operaciones.
- [ ] **W03.09** Conservar la clave del envío pendiente en la web. Perder la respuesta y reintentar tras recargar produce un solo cobro.
- [ ] **W03.10** Probar actualización desde una base vacía y otra poblada. Comparar cuentas y suma de movimientos antes y después.

<a id="w04"></a>
### W04 · Preparar la primera alfa responsive

- [ ] **W04.01** Diseñar el mapa del muelle con dos rutas de texto accesibles y una silueta original por ruta. Sin imágenes aún se puede viajar.
- [ ] **W04.02** Distribuir ficha, rutas y bitácora en una columna a 320 px y en dos a 1024 px. El orden de lectura sigue el viaje.
- [ ] **W04.03** Fijar áreas táctiles de al menos 44 × 44 CSS px para las acciones principales. Verificarlas con el inspector a 360 px.
- [ ] **W04.04** Gestionar barras del navegador y safe-area. En horizontal a 667 × 375 el botón de continuar queda alcanzable.
- [ ] **W04.05** Restaurar foco tras el resumen. Completar dos partidas seguidas usando solo Tab, Enter y Escape.
- [ ] **W04.06** Anunciar el resultado con una región viva. Un lector recibe un único mensaje por cobro.
- [ ] **W04.07** Añadir modo de movimiento reducido. Con prefers-reduced-motion el resultado se muestra sin esperas.
- [ ] **W04.08** Distinguir carga, vacío, desconexión y conflicto. Forzar los cuatro estados no borra el último perfil válido.
- [ ] **W04.09** Probar zoom al 200 % y nombres de 32 caracteres. Costes, saldos y acciones no se superponen.
- [ ] **W04.10** Automatizar viaje, compra y recarga con Playwright a 320, 390, 768 y 1440 px. Fallar si hay desbordamiento horizontal.

<a id="w05"></a>
### W05 · Publicar una demo acotada

- [ ] **W05.01** Eliminar los adaptadores locales del build de producción. Buscar la ruta de demo en dist no encuentra acceso jugable.
- [ ] **W05.02** Proteger las cookies en HTTPS con HttpOnly, Secure y SameSite. La sesión de desarrollo solo admite loopback.
- [ ] **W05.03** Validar origen y protección CSRF en escrituras web. Una petición desde un origen ajeno no crea ni gasta sellos.
- [ ] **W05.04** Limitar tamaño de petición, tiempos HTTP y altas anónimas. Una ráfaga controlada recibe 429 con espera y el cliente la muestra.
- [ ] **W05.05** Restringir la demo con invitaciones de un uso configurables. Reutilizar un código no abre una segunda cuenta.
- [ ] **W05.06** Registrar errores con identificador de solicitud. Un test inspecciona que no aparezcan cookies, cabeceras de acceso ni códigos.
- [ ] **W05.07** Implementar cierre ordenado ante SIGTERM. Una transacción en curso se confirma o revierte antes de salir.
- [ ] **W05.08** Compilar fuera del VPS un binario estático Linux para la arquitectura elegida y web/dist. Verificar los dos con un manifiesto SHA-256.
- [ ] **W05.09** Ensayar ops/install.sh en Ubuntu 26.04 desechable y repetirlo. Medir swap activa tras reiniciar y una sola entrada en fstab.
- [ ] **W05.10** Preparar DNS y contacto ACME autorizados. Confirmar A y cada AAAA, y la llegada externa por 80 y 443 al destino.
- [ ] **W05.11** Instalar la entrega en el servidor autorizado. Verificar HTTPS, 200 en healthz, rechazo de acceso externo a 8080 y renovación simulada.
- [ ] **W05.12** Jugar desde un Android real y escritorio contra el dominio. Conservar evidencia anonimizada de viaje y mejora tras reiniciar el servicio.

<a id="w06"></a>
### W06 · Convertir la visita en una cuenta

- [ ] **W06.01** Permitir elegir alias de 3 a 20 caracteres. Espacios extremos y mayúsculas equivalentes no generan duplicados.
- [ ] **W06.02** Ofrecer colores y tres emblemas vectoriales originales. Cambiar emblema no cambia estadísticas.
- [ ] **W06.03** Enlazar credenciales al invitado dentro de una transacción. Al volver a entrar mantiene recibos, rango y luz.
- [ ] **W06.04** Configurar Argon2id y limitar concurrencia según memoria medida. Dos inicios reales caben en el límite del servicio.
- [ ] **W06.05** Rotar sesión al vincular y al entrar. La cookie anterior queda invalidada en ambos flujos.
- [ ] **W06.06** Introducir caducidad absoluta e inactividad con reloj falso. Una sesión expirada no inicia viajes.
- [ ] **W06.07** Entregar códigos de recuperación de un solo uso y guardar sus resúmenes. El segundo canje falla.
- [ ] **W06.08** Permitir cambiar la clave exigiendo reautenticación. Las demás sesiones pierden acceso.
- [ ] **W06.09** Listar y revocar dispositivos con nombres genéricos. Cerrar uno deja al dispositivo actual operativo.
- [ ] **W06.10** Avisar antes de abandonar un invitado sin vincular. Cancelar conserva el acceso y el progreso.

<a id="w07"></a>
### W07 · Diseñar los oficios del faro

- [ ] **W07.01** Definir tres atributos, luz, temple y oído. La ficha desglosa base, objetos y total sin redondeo ambiguo.
- [ ] **W07.02** Crear al vigía con una barrera al primer golpe. Un combate de tres impactos consume la barrera solo en el primero.
- [ ] **W07.03** Crear a la cartógrafa con atajo tras una lectura acertada. Una ruta sin señal nunca activa el atajo.
- [ ] **W07.04** Crear al campanero con eco cada tercer turno. Un caso de seis turnos registra dos ecos.
- [ ] **W07.05** Enseñar los tres oficios antes de confirmar. La previsualización no modifica la partida.
- [ ] **W07.06** Incluir elección persistente de oficio y migrar invitados antiguos. Quien aún no elige puede seguir viajando.
- [ ] **W07.07** Definir experiencia acumulada y umbrales de rango 1 a 10 como datos. Probar justo antes, en y después de cada umbral.
- [ ] **W07.08** Resolver una subida múltiple con puntos de atributo. Una recompensa grande cruza dos rangos y entrega los puntos exactos.
- [ ] **W07.09** Gastar puntos con revisión del perfil. Dos pestañas no pueden consumir el último punto a la vez.
- [ ] **W07.10** Permitir un cambio de oficio inicial gratuito. El segundo enseña condiciones y conserva el equipo compatible.

<a id="w08"></a>
### W08 · Introducir tiempo sin frenar la primera partida

- [ ] **W08.01** Mantener el primer viaje inmediato y ofrecer desde el segundo rutas de 20 y 90 segundos. El selector explica duración y beneficio.
- [ ] **W08.02** Guardar inicio y fin UTC al partir. Un reloj de prueba a falta de un segundo impide completar.
- [ ] **W08.03** Excluir un segundo viaje activo mediante restricción persistente. Dos inicios simultáneos producen un único viaje.
- [ ] **W08.04** Reservar ánimo al partir y mostrar el coste antes de confirmar. Un saldo exacto permite salir y termina en cero.
- [ ] **W08.05** Recuperar ánimo por intervalos completos hasta 12. Tras 48 horas sin jugar el saldo sigue dentro del tope.
- [ ] **W08.06** Mostrar la cuenta atrás a partir de serverTime. Al recuperar visibilidad se corrige sin peticiones cada segundo.
- [ ] **W08.07** Completar de forma diferida al consultar o reclamar. Reiniciar durante la espera conserva el desenlace.
- [ ] **W08.08** Definir cancelación antes de la salida efectiva con reembolso único. En el límite temporal siempre gana una sola transición.
- [ ] **W08.09** Añadir prácticas gratuitas sin botín. Agotar el ánimo deja un combate entrenable y una hora de recuperación.
- [ ] **W08.10** Mostrar el último viaje pendiente al volver desde otra pestaña. Cobrar fuera de ella actualiza ambas vistas al refrescar.

<a id="w09"></a>
### W09 · Afinar batallas y repeticiones

- [ ] **W09.01** Versionar reglas y guardar una instantánea compacta de participantes. Equipar una mejora posterior no reescribe el pasado.
- [ ] **W09.02** Resolver iniciativa por oído y desempate reproducible. Una igualdad da siempre el mismo orden con la misma semilla.
- [ ] **W09.03** Calcular absorción por temple con mínimo de un punto de efecto. Una defensa extrema no atasca el duelo.
- [ ] **W09.04** Introducir afinidades de niebla, sal y viento. Verificar en tabla las nueve parejas y su leyenda.
- [ ] **W09.05** Aplicar desorientación durante un turno. El historial registra inicio y fin aunque coincida con un eco.
- [ ] **W09.06** Limitar encuentros largos y definir empate por energía restante. Probar igualdad total sin recompensas dobles.
- [ ] **W09.07** Serializar eventos ordenados con número de turno. Reconstruir el estado final desde el registro coincide con el servidor.
- [ ] **W09.08** Añadir velocidad normal, rápida y resumen instantáneo. Las tres vistas muestran la misma última línea.
- [ ] **W09.09** Ofrecer explicación de derrota con la mayor fuente de pérdida. El texto se obtiene del registro real.
- [ ] **W09.10** Simular 1000 semillas fijas por oficio fuera del VPS. Guardar distribución de turnos, empates y victorias para balance.

<a id="w10"></a>
### W10 · Conseguir y equipar reliquias

- [ ] **W10.01** Definir catálogo de lentes, capas y brújulas con claves estables. El validador rechaza dos piezas con la misma clave.
- [ ] **W10.02** Crear instancias con procedencia y propietario. Una referencia de otro perfil no aparece en la mochila.
- [ ] **W10.03** Sortear botín ponderado al cobrar con RNG del servidor. Probar límites acumulados y tabla vacía.
- [ ] **W10.04** Dar una lente garantizada en la primera victoria elegible. Repetir la petición no duplica el objeto.
- [ ] **W10.05** Mostrar mochila con huecos ocupados y orden por adquisición. En móvil la vista por lista sirve sin arrastrar.
- [ ] **W10.06** Equipar en ranuras compatibles. Poner una capa en la ranura de brújula devuelve un error legible.
- [ ] **W10.07** Intercambiar dos piezas en una transacción. Con mochila llena el objeto anterior ocupa el hueco liberado.
- [ ] **W10.08** Comparar atributos actuales y resultantes antes de equipar. La diferencia coincide con la ficha tras aceptar.
- [ ] **W10.09** Enviar excedente a depósito recuperable. Reclamar con mochila llena conserva el paquete.
- [ ] **W10.10** Proteger favoritos frente a venta y desguace. Una petición directa tampoco elimina una pieza marcada.

<a id="w11"></a>
### W11 · Dar valor a los sellos

- [ ] **W11.01** Mostrar un mercado con cuatro ofertas del día por perfil. Volver a abrirlo conserva precio y existencias.
- [ ] **W11.02** Rotar el surtido al cambiar el día UTC. Un reloj simulado verifica los dos lados de medianoche.
- [ ] **W11.03** Vincular la compra a una oferta y versión. Una oferta caducada exige refrescar sin cobrar.
- [ ] **W11.04** Registrar débito y entrega atómicos. Fallar la creación de la pieza deja intactos saldo y stock.
- [ ] **W11.05** Permitir vender una pieza libre por valor visible. Una segunda venta del mismo identificador se rechaza.
- [ ] **W11.06** Añadir recompra de la última venta durante diez minutos. Al vencer se elimina la opción sin cambiar el saldo.
- [ ] **W11.07** Presentar los últimos veinte movimientos con cursor. Dos páginas consecutivas no repiten entradas.
- [ ] **W11.08** Prohibir importes negativos y desbordamientos en Go y SQL. Probar cero, máximo y máximo más uno.
- [ ] **W11.09** Crear un informe local de entradas y gastos por rango. Un conjunto conocido cuadra con el saldo de cierre.
- [ ] **W11.10** Simular siete días de compras y viajes. Un invitado puede conseguir una primera mejora tras una derrota.

<a id="w12"></a>
### W12 · Viajar entre islas

- [ ] **W12.01** Representar el archipiélago como grafo dirigido. Validar que el muelle conecta con cada destino obligatorio.
- [ ] **W12.02** Abrir Salina Hueca al rango 2. Un enlace directo antes del desbloqueo muestra la condición pendiente.
- [ ] **W12.03** Crear el diálogo de la farera con dos decisiones. La elección se conserva tras cerrar la pestaña.
- [ ] **W12.04** Vincular el rescate de tres luces a un contador. Repetir un recibo no suma una cuarta luz.
- [ ] **W12.05** Diseñar el Coro de Bruma como encuentro que responde a ecos. Una pista anticipa su reacción antes de partir.
- [ ] **W12.06** Añadir un atajo alternativo por los Bajíos. Las dos ramas llegan a la siguiente isla conservando el diario.
- [ ] **W12.07** Dibujar una carta original con alternativa textual. Cada punto interactivo tiene una ruta de teclado equivalente.
- [ ] **W12.08** Guardar descubrimientos por isla. Volver al mapa centra el último destino y conserva el progreso.
- [ ] **W12.09** Añadir recompensas por capítulo con recibo único. Cambiar de rama no concede dos finales económicos.
- [ ] **W12.10** Completar el capítulo con cada oficio usando solo objetos comunes. Guardar tres recorridos reproducibles.

<a id="w13"></a>
### W13 · Explorar expediciones de varias salas

- [ ] **W13.01** Configurar una travesía de cinco salas y un guardián. El cargador rechaza rutas sin salida.
- [ ] **W13.02** Persistir sala, reservas y equipo inicial al entrar. Volver tras reiniciar continúa en la misma sala.
- [ ] **W13.03** Ofrecer dos puertas con señales parciales. Elegir una cierra la otra incluso desde una segunda pestaña.
- [ ] **W13.04** Arrastrar el desgaste de una sala a la siguiente. La suma del registro coincide con la reserva restante.
- [ ] **W13.05** Permitir un descanso único por travesía. Un segundo intento no recupera energía.
- [ ] **W13.06** Hacer que el guardián cambie de afinidad a media energía. Un turno que atraviesa el umbral activa una sola transición.
- [ ] **W13.07** Permitir retirarse con parte del cargamento. La confirmación indica exactamente qué se conserva.
- [ ] **W13.08** Reservar un cofre de primera victoria por dificultad. Repetir la ruta da solo el botín ordinario.
- [ ] **W13.09** Añadir una variante de siete salas con mapa oculto. La lista accesible revela los mismos destinos que el gráfico.

<a id="w14"></a>
### W14 · Construir el taller

- [ ] **W14.01** Desbloquear el taller con el primer mapa completo. Antes de conseguirlo se explica el requisito.
- [ ] **W14.02** Convertir una reliquia libre en cristal según calidad. El recibo identifica la pieza consumida.
- [ ] **W14.03** Seleccionar lotes para reciclar. Si una pieza queda equipada durante la selección se cancela todo el lote.
- [ ] **W14.04** Fabricar una brújula a partir de dos materiales. Con uno insuficiente no se descuenta el otro.
- [ ] **W14.05** Mejorar una lente hasta tres niveles. El cuarto intento conserva el cristal.
- [ ] **W14.06** Añadir una ranura de pigmento a las capas. Cambiar color mantiene intactos los atributos.
- [ ] **W14.07** Previsualizar recetas con faltantes y origen. Tocar el material abre una isla que realmente lo ofrece.
- [ ] **W14.08** Aprender planos al descubrir ruinas. Recibir un plano repetido sigue una conversión publicada.
- [ ] **W14.09** Separar la apariencia de la pieza equipada. Vender la original conserva el diseño aprendido.

<a id="w15"></a>
### W15 · Desarrollar el faro personal

- [ ] **W15.01** Crear un solar al acabar el capítulo. Repetir el evento recupera el mismo faro.
- [ ] **W15.02** Proyectar producción de aceite desde la última recogida. Dos consultas seguidas no generan aceite adicional.
- [ ] **W15.03** Limitar el depósito y señalar el excedente perdido. Simular tres días alcanza exactamente el máximo.
- [ ] **W15.04** Gastar cristal en ampliar la cisterna. El nuevo límite entra en vigor al terminar la obra.
- [ ] **W15.05** Admitir una obra en curso por faro. Dos órdenes simultáneas reservan materiales una sola vez.
- [ ] **W15.06** Mostrar los niveles de tres módulos con controles alternativos al plano. Cada botón explica su efecto.
- [ ] **W15.07** Construir un observatorio que revela una afinidad diaria. Su pista coincide con la ruta del día.
- [ ] **W15.08** Añadir una guardia pasiva para ausencias largas. El servidor rechaza solaparla con una expedición incompatible.
- [ ] **W15.09** Probar recogida, obra y cobro tras un cambio de horario local. El cálculo UTC permanece idéntico.

<a id="w16"></a>
### W16 · Criar compañeros de viaje

- [ ] **W16.01** Definir tres especies originales con hábitat, dieta y rasgo. Cada una tiene una pista accesible en el cuaderno.
- [ ] **W16.02** Descubrir un huevo mediante un encargo marcado. El registro conserva la isla de origen.
- [ ] **W16.03** Incubar con tiempo de servidor. Reabrir al vencer ofrece una sola eclosión.
- [ ] **W16.04** Nombrar al compañero con los límites de alias. Un nombre inválido conserva el anterior.
- [ ] **W16.05** Alimentar una vez por periodo a cambio de aceite. Un doble toque consume una ración.
- [ ] **W16.06** Seleccionar acompañante antes de viajar. Cambiarlo en ruta afecta al siguiente viaje.
- [ ] **W16.07** Aplicar el rasgo de orientación al coste con un mínimo configurable. Un descuento extremo no genera recursos.
- [ ] **W16.08** Mostrar afinidad y siguiente desbloqueo en la ficha. Alcanzar el umbral revela el rasgo esperado.
- [ ] **W16.09** Crear una salida de exploración autónoma. Reclamarla no interfiere con un viaje personal.

<a id="w17"></a>
### W17 · Coleccionar y personalizar

- [ ] **W17.01** Registrar criaturas observadas mediante su primera batalla. El segundo encuentro incrementa vistas sin duplicar la ficha.
- [ ] **W17.02** Ocultar datos de criaturas desconocidas incluso en la API. El cliente recibe únicamente la pista pública.
- [ ] **W17.03** Filtrar el atlas por hábitat y afinidad combinados. Limpiar filtros restaura el listado completo.
- [ ] **W17.04** Crear un logro por ganar con cada oficio. El progreso cuenta oficios distintos.
- [ ] **W17.05** Emitir un marco al completar una colección. Desbloquearlo dos veces deja un único marco.
- [ ] **W17.06** Elegir título y marco en el perfil. Una selección bloqueada se rechaza en el servidor.
- [ ] **W17.07** Añadir una vitrina de tres reliquias conocidas. Reordenar por botones produce el mismo orden que arrastrar.
- [ ] **W17.08** Permitir ocultar la vitrina a visitas. La respuesta pública omite los elementos ocultos.

<a id="w18"></a>
### W18 · Retener sin imponer esperas

- [ ] **W18.01** Asignar un contrato corto, uno de exploración y otro de taller según desbloqueos. Un recién llegado recibe tareas factibles.
- [ ] **W18.02** Procesar progreso desde eventos confirmados. Reprocesar el mismo evento no modifica contadores.
- [ ] **W18.03** Renovar contratos por fecha UTC. Un cobro en el último segundo corresponde al día correcto.
- [ ] **W18.04** Permitir sustituir un contrato sin progreso una vez al día. Volver a entrar mantiene el sustituto.
- [ ] **W18.05** Acumular objetivos en una bitácora semanal. Una semana que atraviesa año nuevo conserva su clave.
- [ ] **W18.06** Reservar recompensas logradas antes de rotar. Cobrar al día siguiente no resta progreso nuevo.
- [ ] **W18.07** Crear un resumen de regreso con obras, viajes y reservas. Descartarlo impide repetir el aviso de ese intervalo.
- [ ] **W18.08** Permitir sesiones cortas sin racha obligatoria. Tras siete días ausente siguen disponibles equipo y capítulos.

<a id="w19"></a>
### W19 · Competir en regatas asíncronas

- [ ] **W19.01** Habilitar inscripción voluntaria al alcanzar un rango configurable. Quien no se apunta queda fuera de búsquedas.
- [ ] **W19.02** Congelar una defensa con valores públicos y versión de reglas. El rival nunca ve inventario privado.
- [ ] **W19.03** Seleccionar hasta tres rivales por tramo de puntuación. Excluir al propio jugador y tolerar grupos vacíos.
- [ ] **W19.04** Ampliar búsqueda de forma acotada si faltan candidatos. La pantalla indica cuándo se ha ampliado.
- [ ] **W19.05** Resolver el duelo con el motor común. El resultado coincide al repetir ambas instantáneas y la semilla.
- [ ] **W19.06** Ajustar puntuación de los dos perfiles en una transacción. Dos retos cruzados preservan el total bajo la regla inicial.
- [ ] **W19.07** Limitar recompensas frente al mismo rival en un día. Un segundo duelo explica el límite antes de confirmar.
- [ ] **W19.08** Presentar historial personal de ataques y defensas. La paginación mantiene orden para marcas de tiempo iguales.
- [ ] **W19.09** Permitir abandonar la competición. No se generan defensas nuevas después de salir.

<a id="w20"></a>
### W20 · Clasificaciones y ligas

- [ ] **W20.01** Crear índice por liga, puntuación e identificador. EXPLAIN QUERY PLAN confirma su uso al pedir la primera página.
- [ ] **W20.02** Ofrecer la posición propia con dos vecinos por lado. Primera y última posición no producen huecos falsos.
- [ ] **W20.03** Resolver empates con criterio publicado. Volver a consultar sin cambios da idéntico orden.
- [ ] **W20.04** Mostrar el corte de ascenso antes del cierre. Una simulación con pocos inscritos ajusta las plazas.
- [ ] **W20.05** Cerrar una jornada por lotes reanudables. Reiniciar en mitad del cálculo no duplica ascensos.
- [ ] **W20.06** Emitir cosméticos por división alcanzada. El recibo menciona la temporada correcta.
- [ ] **W20.07** Archivar una tabla compacta del cierre. Consultarla tras empezar otra temporada conserva puestos finales.
- [ ] **W20.08** Separar clasificación de exploración y competición. Un viaje ordinario nunca altera los puntos de liga.

<a id="w21"></a>
### W21 · Fundar cofradías

- [ ] **W21.01** Crear una cofradía con nombre único y coste visible. Un conflicto de nombre revierte el gasto.
- [ ] **W21.02** Elegir insignia y descripción de texto plano. Mostrar caracteres especiales sin interpretarlos como HTML.
- [ ] **W21.03** Incorporar búsqueda por prefijo con límite. Una búsqueda vacía devuelve una página acotada.
- [ ] **W21.04** Aceptar solicitudes en modalidad abierta o por revisión. Una solicitud duplicada conserva su fecha.
- [ ] **W21.05** Imponer una membresía por perfil. Aceptaciones simultáneas en dos grupos solo permiten una.
- [ ] **W21.06** Definir permisos de aprendiz, piloto y capitán en Go. Probar cada combinación de rol y acción.
- [ ] **W21.07** Transferir el mando con confirmación. El grupo termina siempre con un solo capitán.
- [ ] **W21.08** Salir de la cofradía preservando el historial. El último capitán debe transferir o confirmar disolución.
- [ ] **W21.09** Disolver con periodo reversible. Cancelar dentro del plazo restaura el acceso de los miembros.

<a id="w22"></a>
### W22 · Cooperar en el puerto

- [ ] **W22.01** Permitir donar aceite a una reserva común. Los movimientos personal y colectivo cuadran.
- [ ] **W22.02** Aplicar un límite diario por miembro. Salir y volver al grupo no reinicia la cuota.
- [ ] **W22.03** Votar entre dos mejoras del puerto. Cambiar el voto antes del cierre reemplaza el anterior.
- [ ] **W22.04** Resolver el empate mediante una regla visible. Recalcular el cierre devuelve la misma obra.
- [ ] **W22.05** Levantar un astillero con recursos comunes. Solo el rol autorizado puede iniciar la obra acordada.
- [ ] **W22.06** Aplicar una ventaja de grupo al partir. Abandonar el grupo a mitad de viaje conserva esa instantánea.
- [ ] **W22.07** Abrir un desafío cooperativo de 24 horas. Todos los miembros ven la misma energía del objetivo.
- [ ] **W22.08** Procesar aportes simultáneos al último tramo. Un único evento confirma la victoria.
- [ ] **W22.09** Repartir un cofre por participante elegible. Un miembro incorporado después del cierre no puede cobrar.

<a id="w23"></a>
### W23 · Comunicación y convivencia

- [ ] **W23.01** Crear un tablón de mensajes cortos por cofradía. Un visitante externo no puede leer por URL directa.
- [ ] **W23.02** Cargar novedades con cursor al recuperar foco. Con la pestaña oculta cesan las consultas periódicas.
- [ ] **W23.03** Limitar frecuencia y longitud de mensajes. Un envío rechazado conserva el borrador.
- [ ] **W23.04** Permitir borrar un mensaje propio con marcador de eliminación. Recargar no recupera su contenido público.
- [ ] **W23.05** Silenciar a un miembro por perfil. Sus mensajes desaparecen sin afectar al resto del grupo.
- [ ] **W23.06** Denunciar un mensaje con motivo y referencia. El autor no obtiene la identidad del denunciante.
- [ ] **W23.07** Crear una bandeja privada para avisos del sistema. Marcar leído desde dos dispositivos converge.
- [ ] **W23.08** Enviar y aceptar amistad por identificador público. Dos invitaciones cruzadas crean una sola relación.
- [ ] **W23.09** Bloquear invitaciones y mensajes de una cuenta. Comprobar el bloqueo también al aceptar una invitación antigua.

<a id="w24"></a>
### W24 · Operar la comunidad

- [ ] **W24.01** Separar permisos de soporte y moderación. El panel exige autenticación reforzada y bloquea perfiles ordinarios.
- [ ] **W24.02** Listar denuncias por antigüedad con estado y responsable. Dos revisores no toman la misma denuncia simultáneamente.
- [ ] **W24.03** Registrar decisión, motivo y referencia en auditoría. El panel no permite editar la decisión pasada.
- [ ] **W24.04** Aplicar silencios con vencimiento. Al terminar el plazo se recupera el envío sin intervención.
- [ ] **W24.05** Suspender acceso y revocar sesiones activas. Al levantar la suspensión se exige una sesión nueva.
- [ ] **W24.06** Habilitar apelación con número de caso. El usuario ve la resolución sin notas internas.
- [ ] **W24.07** Preparar exportación personal tras reautenticación. Verificar que la descarga no incluya datos privados de terceros.
- [ ] **W24.08** Implementar solicitud de eliminación con plazo y cancelación. Una cuenta cancelada dentro del plazo sigue utilizable.
- [ ] **W24.09** Anonimizar al ejecutar la baja. Las tablas de liga y cofradías ya no muestran alias ni referencias de contacto.
- [ ] **W24.10** Crear panel web de administración con roles de administrador, soporte, moderación y creador de contenido. Una prueba rechaza cada operación ajena al rol tanto en interfaz como en API.
- [ ] **W24.11** Gestionar altas, retirada y caducidad de permisos administrativos con autenticación reforzada. Revocar un rol invalida inmediatamente sus acciones.
- [ ] **W24.12** Buscar cuentas por identificador y consultar el contexto mínimo de soporte. Los resultados ocultan credenciales, sesiones y datos privados de terceros.
- [ ] **W24.13** Añadir cola de denuncias con filtros, prioridad, asignación y registro de pruebas. Un caso cerrado conserva su historial sin exponer al denunciante.
- [ ] **W24.14** Ocultar o restaurar contenido denunciado con motivo y revisión. Una restauración queda auditada y no borra el historial del caso.
- [ ] **W24.15** Definir catálogo de advertencias y sanciones temporales o permanentes. Antes de aplicar una sanción el panel muestra alcance, duración y vías de apelación.
- [ ] **W24.16** Revisar apelaciones por una persona distinta de quien resolvió el caso cuando sea posible. La rectificación revierte la sanción y conserva ambas decisiones.
- [ ] **W24.17** Registrar en auditoría accesos privilegiados y cambios de configuración, sin secretos. Una cuenta de soporte no puede alterar ni borrar entradas.
- [ ] **W24.18** Publicar normas de convivencia y un procedimiento de escalado para acoso, suplantación y abuso. Cada categoría dispone de una acción y un responsable de revisión.
- [ ] **W24.19** Dotar a soporte de herramientas de compensación y corrección con límites, motivo y doble aprobación para operaciones sensibles. Reintentar una compensación no duplica el abono.

<a id="w25"></a>
### W25 · Celebrar temporadas de marea

- [ ] **W25.01** Validar un calendario versionado con apertura y cierre UTC. El cargador rechaza intervalos invertidos.
- [ ] **W25.02** Mostrar un anticipo del evento sin permitir cobros tempranos. El primer segundo válido abre la participación.
- [ ] **W25.03** Añadir una zona temporal de islotes a la deriva. Cuando cierra sigue siendo posible recoger viajes iniciados.
- [ ] **W25.04** Separar fichas de temporada de sellos permanentes. El mercado normal no consume fichas.
- [ ] **W25.05** Crear un recorrido gratuito con cinco hitos. Cobrar el quinto antes del primero respeta los requisitos publicados.
- [ ] **W25.06** Publicar el destino de fichas sobrantes antes de participar. La conversión de cierre cuadra con el libro de movimientos.
- [ ] **W25.07** Conservar títulos del evento en el atlas. Un perfil nuevo no puede equipar títulos pasados.
- [ ] **W25.08** Desactivar el evento por configuración en caso de incidencia. Al reabrir no se repiten premios.

<a id="w26"></a>
### W26 · Abrir el segundo arco

- [ ] **W26.01** Introducir la isla de Vidrio Sur con ruta alternativa para cada oficio. Las tres rutas llegan al mismo punto de reunión.
- [ ] **W26.02** Crear tres acertijos de señales con solución textual. Resolverlos sin distinguir colores desbloquea el paso.
- [ ] **W26.03** Diseñar el encuentro con la Aduana de Ecos. Repetir dos veces la misma habilidad provoca una réplica anunciada.
- [ ] **W26.04** Añadir un plano de farol de doble lente. Solo admite dos lentes distintas y explica incompatibilidades.
- [ ] **W26.05** Encadenar una búsqueda de piezas entre observatorio y taller. El diario indica el siguiente lugar tras cada hallazgo.
- [ ] **W26.06** Permitir repetir capítulos por relato sin premios únicos. Completar la repetición no mueve el capítulo activo.
- [ ] **W26.07** Extender los rangos hasta 25 con recompensas configurables. Una simulación detecta niveles sin incremento ni desbloqueo.
- [ ] **W26.08** Probar un recorrido desde cuenta nueva hasta el final del arco. Ningún objetivo obligatorio requiere rivales humanos.

<a id="w27"></a>
### W27 · Sostener el juego avanzado

- [ ] **W27.01** Abrir el ascenso al Faro Invertido al rango 25. Una cuenta anterior a la actualización conserva sus logros.
- [ ] **W27.02** Generar pisos con semilla semanal compartida. Dos perfiles de prueba ven las mismas restricciones iniciales.
- [ ] **W27.03** Elegir una de tres bendiciones al completar piso. La opción elegida excluye las otras dos.
- [ ] **W27.04** Acumular efectos temporales solo dentro del ascenso. Una práctica fuera de la torre usa atributos normales.
- [ ] **W27.05** Construir un encuentro final que invierte iniciativa. La previsualización indica la regla antes de entrar.
- [ ] **W27.06** Guardar mejor piso y menor número de turnos. Una partida peor no reduce la marca.
- [ ] **W27.07** Canjear puntos de maestría por estilos laterales. Reiniciar estilos devuelve exactamente los puntos gastados.
- [ ] **W27.08** Rotar modificadores sin invalidar intentos abiertos. Un ascenso iniciado el domingo mantiene su versión al cambiar de semana.

<a id="w28"></a>
### W28 · Producir y mantener contenido propio

- [ ] **W28.01** Definir esquema de datos para rutas, diálogos, enemigos y recompensas. Un paquete con referencia rota falla antes del despliegue.
- [ ] **W28.02** Crear previsualizador local de encuentros. Cambiar una tabla genera una comparación reproducible de resultados.
- [ ] **W28.03** Catalogar autoría y permisos de iconos, ilustraciones y sonidos. La verificación detecta ficheros sin procedencia.
- [ ] **W28.04** Diseñar ilustraciones de las tres regiones principales. A 320 px la acción nunca queda tapada por el fondo.
- [ ] **W28.05** Optimizar retratos en dos tamaños. Una captura de red móvil confirma que no descarga la variante grande.
- [ ] **W28.06** Crear señales sonoras originales de partida, cobro y obra. El silencio persiste al volver y conserva avisos visuales.
- [ ] **W28.07** Extraer cadenas españolas a claves compartidas. Una comprobación descubre claves ausentes e interpolaciones rotas.
- [ ] **W28.08** Probar pseudolocalización con textos un 40 % más largos. Mercado, diálogos y perfil mantienen todas las acciones.
- [ ] **W28.09** Empaquetar contenido por versión. Revertir el catálogo conserva las partidas que referencian la versión previa.
- [ ] **W28.10** Definir flujo de propuesta, borrador, revisión y aprobación para misiones, diálogos, enemigos y objetos. Un borrador no aparece a jugadores.
- [ ] **W28.11** Crear herramientas de edición y vista previa del contenido con permisos de creador. Un cambio inválido muestra el campo y no modifica la versión activa.
- [ ] **W28.12** Validar requisitos, referencias, accesibilidad y límites de recompensas antes de publicar. Un paquete con errores no puede aprobarse.
- [ ] **W28.13** Simular progresión y economía de contenido nuevo con perfiles de distintos rangos. Registrar resultados y detectar recompensas fuera de los límites definidos.
- [ ] **W28.14** Programar publicación y retirada UTC con previsualización y aprobación. Un jugador no accede antes de la fecha configurada.
- [ ] **W28.15** Desplegar contenido mediante versiones y activación controlada. Desactivar un paquete conserva los viajes iniciados con su versión original.
- [ ] **W28.16** Mantener historial de autor, revisor, cambios y versión publicada. Revertir genera una entrada nueva y no borra el historial.
- [ ] **W28.17** Planificar temporadas, regiones y eventos con calendario editorial y criterios de aceptación. Un paquete de ejemplo incluye pruebas, notas y plan de retirada.

<a id="w29"></a>
### W29 · Mantener rápida la web

- [ ] **W29.01** Separar módulos de administración y mapa avanzado del arranque. El primer viaje no descarga ninguno de ellos.
- [ ] **W29.02** Fijar un presupuesto inicial de 250 KiB comprimidos para JS y CSS de entrada. La compilación informa del coste real.
- [ ] **W29.03** Reservar espacio de imágenes antes de cargar. Una conexión lenta no desplaza el botón de confirmar.
- [ ] **W29.04** Cachear archivos con hash y revalidar HTML. Publicar una segunda versión abre la interfaz nueva tras recargar.
- [ ] **W29.05** Excluir perfiles y recibos de cachés públicas. Cambiar de cuenta no revela el estado anterior.
- [ ] **W29.06** Añadir manifiesto web e iconos adaptables originales. Abrir desde la pantalla de inicio conserva la ruta.
- [ ] **W29.07** Mostrar una vista sin conexión de solo lectura y fecha de datos. Sin red no se encola ningún gasto automático.
- [ ] **W29.08** Medir el primer viaje con CPU limitada y red móvil simulada. Registrar latencia, peso y principal cuello de botella.
- [ ] **W29.09** Repetir la ruta con teclado, VoiceOver o TalkBack y zoom. Cerrar los defectos que impidan cobrar.

<a id="w30"></a>
### W30 · Medir el límite del servidor

- [ ] **W30.01** Exponer métricas internas solo por loopback fuera del proxy público. Verificar que la URL pública no devuelve métricas.
- [ ] **W30.02** Registrar p50, p95 y errores por ruta sin etiquetas de usuario. Diez perfiles distintos no crean diez series.
- [ ] **W30.03** Generar carga sintética desde otra máquina con 5, 15 y 30 jugadores concurrentes. Guardar latencias y errores por escalón.
- [ ] **W30.04** Medir RSS, CPU, espera de disco y swap durante 30 minutos. Identificar el primer recurso que limita la carga.
- [ ] **W30.05** Inspeccionar consultas lentas de perfil y mercado. Demostrar con el plan SQL la mejora sobre una base representativa.
- [ ] **W30.06** Acotar cola de escrituras y devolver espera sugerida en saturación. Una ráfaga no agota el proceso.
- [ ] **W30.07** Medir el tamaño de WAL ante lectores largos. Cerrar lectores y verificar recuperación tras el checkpoint.
- [ ] **W30.08** Definir limpieza por lotes de sesiones y registros caducados. Los recibos aún reintentables siguen disponibles.
- [ ] **W30.09** Establecer el aforo de beta con la mayor carga medida sin cobros perdidos, errores menores al 1 % y p95 de lectura inferior a 500 ms.
- [ ] **W30.10** Configurar alertas de espacio inferior a 5 GiB y presión sostenida de memoria. Una prueba controlada genera y resuelve ambas.

<a id="w31"></a>
### W31 · Recuperar y trasladar el servicio

- [ ] **W31.01** Programar copia diaria con temporizador systemd. Comprobar que un fallo deja visible el último respaldo válido.
- [ ] **W31.02** Cifrar y transferir una copia a almacenamiento externo autorizado. Recuperarla en un entorno aislado con la clave custodiada aparte.
- [ ] **W31.03** Rotar copias locales según espacio medido. No eliminar la última verificada ni la única copia externa.
- [ ] **W31.04** Ensayar restauración en un segundo Ubuntu 26.04 sin jugadores reales. Comparar usuarios, suma de saldos y viajes abiertos.
- [ ] **W31.05** Ensayar un traslado con escrituras detenidas y cambio de DNS de prueba. Registrar minutos de indisponibilidad y un único escritor.
- [ ] **W31.06** Revertir una entrega con esquema compatible. Una partida iniciada en la versión anterior sigue cobrable.
- [ ] **W31.07** Simular migración de esquema fallida. Impedir tráfico hasta recuperar binario y copia compatibles.
- [ ] **W31.08** Comprobar renovación HTTPS simulada, permisos y recarga de Nginx. Avisar antes de que resten 21 días de validez.
- [ ] **W31.09** Documentar tiempos medidos de recuperación y antigüedad del respaldo. Una segunda persona puede repetir el ensayo.

<a id="w32"></a>
### W32 · Congelar la primera versión web

- [ ] **W32.01** Inventariar operaciones de jugador en OpenAPI. Una comparación contra el router no deja rutas públicas sin contrato.
- [ ] **W32.02** Añadir ejemplos JSON de éxito, error, conflicto y caducidad por dominio. Validarlos contra los esquemas publicados.
- [ ] **W32.03** Comprobar compatibilidad aditiva con un consumidor antiguo. La prueba falla al retirar un campo obligatorio.
- [ ] **W32.04** Asegurar migraciones desde la última beta y una instalación vacía. Ambas alcanzan la misma versión de esquema.
- [ ] **W32.05** Recorrer alta, viaje, taller, ascenso, cofradía y baja en Chromium, Firefox y WebKit. Adjuntar resultados por navegador.
- [ ] **W32.06** Repetir los recorridos críticos en Android real con orientación y conexión variables. No queda ningún bloqueo de inicio o cobro.
- [ ] **W32.07** Auditar aislamiento entre cuentas en todas las rutas privadas. Cada prueba cruzada devuelve rechazo sin revelar datos.
- [ ] **W32.08** Publicar las notas de versión con incidencias conocidas y límites probados. Vincular el commit de entrega y el plan de vuelta.
- [ ] **W32.09** Marcar web-v1 tras verificar dominio, copias, carga y pruebas. Registrar el SHA remoto de la versión antes de abrir Flutter.

## Parte II · Flutter para Android

<a id="m01"></a>
### M01 · Arrancar Flutter para Android

- [ ] **M01.01** Crear mobile/ con Flutter estable y Dart, destino Android y paquete provisional me.albertosolar.snf. El ejemplo arranca en emulador.
- [ ] **M01.02** Fijar versión del SDK y dependencias en el repositorio. Un entorno limpio ejecuta flutter pub get y flutter analyze.
- [ ] **M01.03** Separar entornos de prueba y producción. Una compilación de producción rechaza HTTP y destinos de prueba.
- [ ] **M01.04** Configurar navegación entre entrada, muelle y ficha. Atrás desde la ficha vuelve al muelle sin cerrar la sesión.
- [ ] **M01.05** Generar o tipar el cliente Dart desde OpenAPI v1. Deserializar los ejemplos congelados de W32.
- [ ] **M01.06** Conectar healthz y mostrar mantenimiento o versión incompatible. Un error temporal ofrece reintento.
- [ ] **M01.07** Definir tema con contraste, escalado y estados de foco. Una pantalla a 320 dp con texto grande conserva el botón de entrada.
- [ ] **M01.08** Automatizar análisis y pruebas de widgets. Una compilación debug produce un APK instalable sin claves privadas.

<a id="m02"></a>
### M02 · Compartir identidad con la web

- [ ] **M02.01** Añadir a Go una sesión para cliente nativo con token de acceso breve y renovación revocable. Las cookies web siguen funcionando.
- [ ] **M02.02** Rotar el token de renovación por dispositivo. Probar caducidad, cierre y reutilización tras rotar.
- [ ] **M02.03** Guardar credenciales de sesión con almacenamiento protegido por Android. Reiniciar la app no exige introducir la contraseña de nuevo.
- [ ] **M02.04** Coordinar la renovación de varias peticiones. Cinco respuestas 401 concurrentes disparan un único refresco.
- [ ] **M02.05** Acceder con una cuenta creada en web. Comparar identidad, rango, últimas acciones y saldo.
- [ ] **M02.06** Crear invitado con invitación cuando esté activa. Apagar la app durante el alta no genera dos perfiles utilizables.
- [ ] **M02.07** Vincular al invitado sin perder progresión. Entrar desde web muestra el mismo identificador.
- [ ] **M02.08** Ofrecer recuperación y revocación por dispositivo. Una sesión revocada vuelve a la entrada y borra la caché privada.

<a id="m03"></a>
### M03 · Jugar la primera partida móvil

- [ ] **M03.01** Construir el muelle con saldo, ánimo y acceso de pulgar a las rutas. En un teléfono pequeño la salida está visible.
- [ ] **M03.02** Mostrar dos tarjetas de encargo desde Go. El riesgo y coste coinciden con la respuesta de la web.
- [ ] **M03.03** Crear y guardar una clave de idempotencia antes de partir. Dos toques producen un viaje.
- [ ] **M03.04** Renderizar el combate desde eventos del servidor. Saltar al final omite los efectos sin perder el recibo.
- [ ] **M03.05** Mostrar ganancia y nuevo saldo desde la revisión recibida. Una respuesta antigua no sustituye un estado posterior.
- [ ] **M03.06** Comprar la primera mejora y volver al muelle. Recargar la web muestra la nueva luz.
- [ ] **M03.07** Gestionar derrota con acceso a práctica o reintento. El jugador sin ánimo sigue pudiendo entrenar.
- [ ] **M03.08** Cerrar Android durante un cobro y reabrir. Recuperar la respuesta original sin segundo abono.
- [ ] **M03.09** Verificar en un teléfono físico el ciclo completo en menos de 60 s para un invitado nuevo.

<a id="m04"></a>
### M04 · Resistir interrupciones en Android

- [ ] **M04.01** Persistir la última vista por usuario con fecha. Sin red se muestra como lectura y se desactiva gastar.
- [ ] **M04.02** Reconciliar /me al volver a primer plano. Un cambio web aparece sin reiniciar la app.
- [ ] **M04.03** Corregir cuenta atrás con hora del servidor. Adelantar dos horas el sistema no habilita cobrar.
- [ ] **M04.04** Detener temporizadores visuales en segundo plano. Cinco minutos en pausa no producen sondeos periódicos.
- [ ] **M04.05** Reintentar lecturas con espera creciente, límite y cancelación. Un 429 respeta la indicación del servidor.
- [ ] **M04.06** Resolver conflictos de revisión antes de reenviar operaciones. Una compra completada en web no se repite al reconectar.
- [ ] **M04.07** Cancelar solicitudes obsoletas al cambiar de cuenta. Una respuesta tardía nunca aparece en la nueva ficha.
- [ ] **M04.08** Probar recreación de actividad durante un formulario y un viaje. Conservar selección y descartar secretos del formulario.

<a id="m05"></a>
### M05 · Personalizar personaje y mochila

- [ ] **M05.01** Editar alias, oficio y emblema con previsualización. El servidor valida cualquier cambio al guardar.
- [ ] **M05.02** Distribuir puntos con confirmación y total restante. Una revisión obsoleta vuelve a pedir la ficha.
- [ ] **M05.03** Mostrar atributos por origen en una hoja deslizable accesible. Atrás la cierra sin salir del perfil.
- [ ] **M05.04** Alternar lista y cuadrícula de mochila. El elemento seleccionado sigue visible al rotar.
- [ ] **M05.05** Filtrar por ranura, calidad y favorito. Quitar filtros devuelve todas las piezas cargadas.
- [ ] **M05.06** Comparar y equipar una pieza con una mano. El total posterior coincide con el servidor.
- [ ] **M05.07** Marcar favoritos y explicar bloqueos de venta. Un cambio desde web se refleja al retomar la app.
- [ ] **M05.08** Recuperar paquetes de excedente. Sin espacio se ofrece gestionar mochila y volver al mismo paquete.

<a id="m06"></a>
### M06 · Mercado y taller en el teléfono

- [ ] **M06.01** Mostrar stock y próxima renovación con fecha local. Al rotar el catálogo desaparecen ofertas antiguas.
- [ ] **M06.02** Comprar desde una hoja con coste y saldo final. Un cambio de precio obliga a confirmar de nuevo.
- [ ] **M06.03** Vender y recomprar dentro del plazo. Un objeto caducado ya no admite recompra.
- [ ] **M06.04** Paginar movimientos con desplazamiento continuo. Una reconexión no duplica filas.
- [ ] **M06.05** Seleccionar lotes de reciclaje con resumen de materiales. Los favoritos no pueden seleccionarse.
- [ ] **M06.06** Fabricar desde un plano con enlaces a materiales pendientes. Volver de la isla conserva la receta.
- [ ] **M06.07** Mejorar lentes y aplicar pigmentos. Cada cambio muestra la instancia y el coste confirmados.
- [ ] **M06.08** Cambiar apariencia y consultar planos aprendidos. La previsualización se descarta al cancelar.

<a id="m07"></a>
### M07 · Explorar en pantalla táctil

- [ ] **M07.01** Mostrar islas con zoom y lista equivalente. Todo destino se alcanza sin gesto de pinza.
- [ ] **M07.02** Completar diálogos ramificados con texto ampliado. Volver atrás no envía una segunda decisión.
- [ ] **M07.03** Mostrar diario con objetivos y pista de siguiente paso. Un capítulo completado en web aparece cerrado.
- [ ] **M07.04** Comparar rutas temporizadas y cancelar cuando proceda. El reembolso coincide con el recibo del servidor.
- [ ] **M07.05** Representar salas, reservas y puertas de una travesía. Reiniciar la app recupera la puerta elegida.
- [ ] **M07.06** Descansar o retirarse con resumen de consecuencias. Una cancelación no consume el descanso.
- [ ] **M07.07** Reproducir jefes con cambios de fase y controles de velocidad. TalkBack puede leer el resumen por turno.
- [ ] **M07.08** Cobrar cofres y repetir capítulos. Verificar desde web la separación de premios únicos y repetibles.

<a id="m08"></a>
### M08 · Gestionar el faro y la colección

- [ ] **M08.01** Visualizar reserva y producción con hora de última consulta. Llenar el depósito cambia texto e indicador.
- [ ] **M08.02** Iniciar una obra y consultar su avance. Un segundo dispositivo ve la misma finalización.
- [ ] **M08.03** Consultar la pista del observatorio y activar guardia. Los conflictos de actividad ofrecen volver al viaje.
- [ ] **M08.04** Incubar y alimentar compañeros. Al volver del segundo plano se reconcilia el estado real.
- [ ] **M08.05** Seleccionar acompañante y enviarlo a explorar. El selector impide usar uno ausente.
- [ ] **M08.06** Consultar atlas con filtros y pistas parciales. Una criatura oculta no aparece en búsquedas completas.
- [ ] **M08.07** Reordenar la vitrina con controles accesibles. Su publicación respeta la privacidad elegida.
- [ ] **M08.08** Equipar título y marco. Un desbloqueo reciente aparece tras refrescar la ficha.

<a id="m09"></a>
### M09 · Mantener el ritmo diario

- [ ] **M09.01** Reunir contratos diarios y semanales en una agenda. Un cambio de semana actualiza ambos bloques.
- [ ] **M09.02** Sustituir un contrato y cobrar el anterior si estaba pendiente. Las acciones válidas provienen de Go.
- [ ] **M09.03** Mostrar resumen de ausencia una vez por periodo. Descartarlo en la web también lo cierra en Android.
- [ ] **M09.04** Mostrar calendario de marea en hora del teléfono. Cambiar zona no altera el cierre real.
- [ ] **M09.05** Acceder a islas temporales y canjear fichas. El saldo habitual queda separado.
- [ ] **M09.06** Mostrar pisos y bendiciones del Faro Invertido. Reanudar en Android un ascenso web conserva efectos.
- [ ] **M09.07** Gestionar maestrías y su reinicio. El resumen confirma los puntos devueltos.
- [ ] **M09.08** Ofrecer avisos locales opcionales al terminar viaje u obra. Rechazar el permiso permite seguir jugando.
- [ ] **M09.09** Cancelar avisos al salir o cobrar antes en otro cliente y sincronizar. Abrir un aviso viejo consulta el estado actual.

<a id="m10"></a>
### M10 · Competir desde Android

- [ ] **M10.01** Inscribirse y retirar la defensa desde la ficha. Antes de inscribirse se ve qué datos serán públicos.
- [ ] **M10.02** Mostrar candidatos y tramo de búsqueda. Un grupo vacío explica cómo volver a buscar.
- [ ] **M10.03** Confirmar un reto con límites de recompensa visibles. El dispositivo evita dobles envíos.
- [ ] **M10.04** Reproducir una regata desde sus instantáneas. Coincide con la repetición web del mismo identificador.
- [ ] **M10.05** Paginar defensas y ataques con filtros. Rotar conserva la posición del historial.
- [ ] **M10.06** Buscar posición propia y navegar entre ligas. Los empates se ordenan como en la web.
- [ ] **M10.07** Mostrar corte, cuenta atrás y ascenso confirmado. El cambio de temporada no mezcla clasificaciones.
- [ ] **M10.08** Acceder al archivo y a premios históricos. Reclamar en Android se refleja en la web.

<a id="m11"></a>
### M11 · Participar en cofradías

- [ ] **M11.01** Buscar, fundar y solicitar ingreso. Un conflicto de nombre permite corregir sin perder el resto del formulario.
- [ ] **M11.02** Gestionar solicitudes según rol. Al degradar el rol en web desaparecen las acciones privilegiadas.
- [ ] **M11.03** Transferir mando, salir y cancelar disolución dentro de plazo. Cada confirmación nombra la cofradía afectada.
- [ ] **M11.04** Ver tesorería y donar aceite. La operación actualiza saldo personal y colectivo.
- [ ] **M11.05** Votar mejoras y seguir la construcción. Un voto modificado reemplaza al anterior.
- [ ] **M11.06** Participar en el desafío común. Un cierre simultáneo muestra el único resultado confirmado.
- [ ] **M11.07** Consultar elegibilidad y retirar el cofre. El mensaje distingue falta de participación de premio ya cobrado.
- [ ] **M11.08** Editar insignia y descripción con teclado abierto. El botón de guardar sigue disponible.

<a id="m12"></a>
### M12 · Mensajes, privacidad y soporte

- [ ] **M12.01** Cargar el tablón por páginas y preservar posición al recibir novedades. Solo se consulta en primer plano.
- [ ] **M12.02** Componer, enviar y borrar mensajes. La respuesta a una limitación conserva el borrador local.
- [ ] **M12.03** Silenciar, bloquear y denunciar desde el menú accesible. El diálogo permite cancelar sin enviar.
- [ ] **M12.04** Gestionar amistades y bandeja del sistema. El contador de pendientes converge al abrir en dos clientes.
- [ ] **M12.05** Abrir un aviso mediante enlace verificado del dominio. Una cuenta distinta no ve su contenido.
- [ ] **M12.06** Consultar y presentar apelaciones con referencia. Ocultar detalles sensibles en la vista de aplicaciones recientes.
- [ ] **M12.07** Cambiar clave, descargar exportación y solicitar baja con reautenticación. La descarga queda bajo control del usuario.
- [ ] **M12.08** Cancelar la baja y comprobar la fecha límite. Tras una eliminación efectiva se borra el estado privado local.

<a id="m13"></a>
### M13 · Adaptar y optimizar Flutter

- [ ] **M13.01** Probar a 320, 360 y 600 dp y en pantalla dividida. No aparecen errores de desbordamiento en los flujos principales.
- [ ] **M13.02** Adaptar a tableta con lista y detalle. Reducir el ancho conserva el elemento seleccionado.
- [ ] **M13.03** Revisar áreas táctiles de 48 dp y etiquetas semánticas. Completar el viaje con TalkBack sin pistas visuales.
- [ ] **M13.04** Probar texto al 200 %, contraste alto y movimiento reducido. Se conservan costes y botones de cobro.
- [ ] **M13.05** Medir frames en un Android de gama baja en modo profile. Corregir el tramo más lento del mapa y registrar antes y después.
- [ ] **M13.06** Acotar caché de ilustraciones y listas. Repetir veinte batallas sin crecimiento sostenido de memoria.
- [ ] **M13.07** Verificar consumo en reposo y durante un viaje largo. El juego no mantiene un servicio permanente.
- [ ] **M13.08** Ejecutar pruebas de actualización desde la beta anterior. Se conserva sesión válida y se descarta caché incompatible.

<a id="m14"></a>
### M14 · Entregar Android y mantener ambos clientes

- [ ] **M14.01** Construir una matriz web y Android por operación de jugador. Demostrar ida y vuelta de cada dominio con una cuenta de prueba.
- [ ] **M14.02** Automatizar integración con Go y SQLite temporales. Completar un viaje web en Android y una compra Android en web.
- [ ] **M14.03** Probar la versión móvil anterior contra el backend candidato. Bloquear la entrega ante una ruptura de contrato.
- [ ] **M14.04** Validar aplicación de producción sin secretos, registros privados ni interruptores de desarrollo. Comprobar el dominio efectivo.
- [ ] **M14.05** Confirmar identificador definitivo y custodiar la clave de firma fuera del repositorio. Verificar la huella del paquete firmado.
- [ ] **M14.06** Generar APK de prueba y AAB de distribución con número incremental. Instalar el APK sobre la versión anterior.
- [ ] **M14.07** Preparar ficha, capturas originales, datos tratados y canal de soporte. Contrastar las declaraciones con los permisos usados.
- [ ] **M14.08** Distribuir a un grupo cerrado autorizado. Recoger fallos de acceso, cobro, cierre inesperado y sincronización.
- [ ] **M14.09** Ensayar pausa de distribución y vuelta a una API compatible. Una instalación anterior sigue participando durante el ensayo.
- [ ] **M14.10** Etiquetar android-v1 tras la aceptación y registrar evidencias. La publicación externa queda sujeta a autorización del titular.

<a id="servidor"></a>
## Servidor y traslado

**Acceso SSH (15-12-2026):** `ssh snf` funciona desde este equipo. La conexión se ha comprobado sin modificar el servidor; la instalación y el despliegue reales siguen pendientes de W05.

**Destino** · Ubuntu Server 26.04 LTS limpio, 2 vCPU, 2 GB de RAM y 30 GB de disco total, con un archivo de intercambio de 4 GiB dentro de ese disco. Dominio `snf.albertosolar.me`. La swap es un margen de emergencia. La carga normal debe caber en memoria.

El [manual de operaciones](ops/OPERACION.md) describe la preparación, la entrega compilada, Let's Encrypt y el traslado de la base. El código de instalación se entrega en D003 y D004. La ejecución real, el reinicio y la emisión de un certificado pertenecen a W05. El ensayo completo de migración pertenece a W31. Nunca guardar secretos, volcados ni certificados en el repositorio.

## Criterio de continuidad

Para seguir, facilitar a la IA [AI_HANDOFF.md](AI_HANDOFF.md) o su enlace en GitHub. El documento se interpreta junto a las casillas y al historial de la rama principal. Ante una interrupción prevalecen las pruebas y el estado remoto. Las tareas futuras permanecen abiertas hasta que su resultado exista y se haya verificado.
