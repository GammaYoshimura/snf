# Operación de SNF en Ubuntu 26.04

## Estado y alcance

`install.sh` prepara Ubuntu Server 26.04 limpio con systemd, Nginx, Certbot, SQLite, Python 3, una cuenta de servicio sin login y `/swapfile` de 4 GiB. La aplicación se entrega por separado en W05. Mientras no existan el ejecutable Go y la web compilada, solo procede `prepare`. La prueba sobre un VPS real se registra en W05 y la de traslado en W31.

Se asume un servidor dedicado a SNF con 2 vCPU, 2 GB RAM, 30 GB de disco total, sistema raíz ext4 o XFS, repositorios de Ubuntu accesibles y permiso para activar swap. La preparación exige 9 GiB libres antes de crearla y deja 5 GiB de margen en ese momento. Rechaza una swap incompatible y no la elimina. Si el proveedor ya ha reservado otra, acordar cómo conservarla o sustituirla antes de continuar. Revisar espacio antes de cada despliegue y respaldo.

**Dominio fijo** · `snf.albertosolar.me`. En el proveedor, dirigir A al IPv4 del destino y publicar AAAA únicamente si IPv6 también llega al servidor. Permitir TCP 80 y 443, conservar el acceso administrativo restringido y mantener 8080 privado. El script no modifica DNS, SSH ni el cortafuegos del proveedor. Hace falta un correo real, autorización del titular para aceptar las condiciones de Let's Encrypt y control del dominio. No usar credenciales de GitHub en el VPS.

## Preparar sin aplicación

Transferir `ops/` desde un checkout revisado por SSH o el canal de administración autorizado. Los comandos de servidor se ejecutan desde la carpeta que contiene `ops/`. Antes de usar sudo revisar el código y confirmar que solo se administra este servidor.

```bash
sudo bash ops/install.sh prepare
sudo swapon --show --bytes
df -h /
sudo nginx -t
sudo systemctl status nginx certbot.timer --no-pager
```

El modo prepare instala dependencias con APT, reserva intercambio si falta, añade una sola línea en `/etc/fstab`, crea `/etc/snf/server.env` solo si falta y configura el servicio. Se puede repetir. Regenera los archivos gestionados `/etc/systemd/system/snf.service`, `/etc/nginx/conf.d/snf.conf` y el hook de renovación `50-snf-nginx`. No editar estos archivos a mano. Antes de tener certificado, HTTP sirve el desafío ACME y devuelve 503 para el resto del dominio. El sitio por defecto de Ubuntu se conserva para otros nombres.

El proceso Go corre como `snf`, con dos hilos de ejecución de Go configurados mediante GOMAXPROCS, objetivo de memoria Go de 512 MiB y límite systemd de 800 MiB. Son valores iniciales para medir. El fichero de configuración es privado de root. La cuenta de servicio escribe en `/var/lib/snf`. Los cambios de configuración requieren reiniciar snf. Nunca imprimir su contenido en incidencias.

## Crear una entrega desde W05

En una máquina de compilación Linux limpia, desde la raíz del código revisado, usar una carpeta `release` nueva. Verificar arquitectura en el destino con `uname -m`. Para aarch64 cambiar amd64 por arm64. La aplicación debe admitir CGO desactivado, migrar la base al iniciar y servir `/api/v1/healthz` solo cuando esté lista.

```bash
set -e
mkdir release
(cd web && npm ci && npm run build)
cp -R web/dist release/web
(cd server && go test ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../release/snf ./cmd/snf)
(cd release && find snf web -type f -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)
sha256sum release/SHA256SUMS
```

Transferir `ops/` y `release/` completas por SSH desde el mismo commit. Conservar el hash del manifiesto por un canal de confianza. En destino, usar un directorio de trabajo de acceso restringido, comparar el hash y comprobar que la entrega solo contiene los archivos previstos antes de ejecutarla.

```bash
sha256sum release/SHA256SUMS
(cd release && sha256sum -c SHA256SUMS)
read -r -p "Correo del titular para ACME: " CORREO
sudo bash ops/install.sh install "$PWD/release" "$CORREO"
```

`install` ejecuta en orden `prepare`, `deploy` y `https`. Para configurar invitaciones o secretos propios del juego, primero ejecutar `prepare` y editar las variables requeridas con `sudoedit /etc/snf/server.env` antes del primer arranque. Solo instalar entregas de confianza. Para una actualización, hacer una copia, anotar `readlink -f /opt/snf/current`, verificar el esquema y usar únicamente `sudo bash ops/install.sh deploy "$PWD/release"`.

El despliegue crea una carpeta nueva en `/opt/snf/releases`, cambia el enlace `current`, reinicia el proceso y consulta su salud. Si falla, revisar `sudo journalctl -u snf -n 80 --no-pager` localmente. El enlace puede haber cambiado. Con esquema compatible se puede volver a desplegar la carpeta anterior como entrada a `deploy`. Con esquema incompatible, mantener el servicio detenido y restaurar el conjunto anterior en un destino vacío. Evitar rotaciones automáticas que borren la única entrega recuperable. Vigilar el espacio de las versiones retenidas.

## HTTPS y comprobaciones

Para activar TLS tras preparar y desplegar por separado, o reintentar tras corregir DNS, ejecutar `sudo bash ops/install.sh https "$CORREO"`. Este modo solicita un certificado real por HTTP-01 con webroot y acepta las condiciones de la autoridad. Una vez emitido, configura la redirección HTTP, el proxy `/api/`, los estáticos y la recarga tras renovación. No repetir solicitudes reales para depurar fallos de red.

```bash
sudo certbot certificates
sudo certbot renew --cert-name snf.albertosolar.me --dry-run --run-deploy-hooks
sudo systemctl is-active snf nginx certbot.timer
sudo ss -ltn
curl -fsS https://snf.albertosolar.me/api/v1/healthz
curl -I http://snf.albertosolar.me/
```

Repetir las dos últimas pruebas desde fuera del VPS. Comprobar el nombre y la cadena TLS, la redirección a HTTPS, el acceso a la web y el viaje completo. Tras un reinicio programado, comprobar que la swap sigue activa una sola vez, que el servicio está en loopback y que el perfil sigue disponible. El tamaño utilizable de la swap puede descontar una página de cabecera. Verificar el archivo con `sudo stat -c '%s %a' /swapfile`, que debe dar `4294967296 600`.

## Copias de la partida

Mantener juntos `data.sh` y `data.py`. Ejecutar `bash ops/data.sh self-test` sin sudo para ensayar sobre una base temporal con Python 3.11 o posterior. El ensayo comprueba una escritura en WAL, una modificación posterior a la instantánea, una huella errónea, datos corruptos y un intento de sobrescritura.

`sudo bash ops/data.sh backup` crea una instantánea en `/var/backups/snf/` e imprime su SHA-256 seguido de la ruta. Puede leerse una base activa. Para migrar sin perder movimientos, detener las escrituras antes de la copia final. La imagen queda sin cifrar, con acceso restringido a root. Protegerla en tránsito y en almacenamiento externo. Guardar y verificar la huella por separado. El script valida integridad y claves externas, pero la compatibilidad con el esquema del juego y el recuento funcional se prueban con la entrega correspondiente.

## Traslado a otro servidor

1. Bajar el TTL con antelación si se controla el DNS. Preparar el nuevo VPS con `prepare`, la misma arquitectura de entrega o una compilación del mismo commit para el nuevo destino. Reservar espacio para base, copia y validación. No arrancar Go en destino hasta restaurar.
2. Ensayar antes con una copia de prueba. En el corte autorizado, detener las escrituras con `sudo systemctl stop snf` en origen. Anotar versión, última operación confirmada y hora. Mantener el origen detenido durante el cambio, incluso si hay clientes con DNS antiguo.
3. Ejecutar `sudo bash ops/data.sh backup`. Transferir el archivo resultante por canal cifrado y comparar SHA-256 con el valor comunicado por separado. Trasladar las variables privadas necesarias a `/etc/snf/server.env` mediante el canal seguro. El respaldo abarca SQLite. Configuración, claves y futuros ficheros subidos se custodian y migran aparte.
4. En destino vacío ejecutar `sudo bash ops/data.sh restore /ruta/segura/copia.db SHA256_REAL`. Desplegar la misma versión mediante `deploy`. Comparar cuentas, saldos y viajes abiertos antes de abrir tráfico. Mantener el origen sin escrituras.
5. Cambiar A y, cuando corresponda, AAAA. Esperar la resolución pública correcta y ejecutar `https` en destino. Verificar las comprobaciones externas anteriores. Puede haber interrupción mientras cambia el DNS y se emite el certificado.
6. Si se aborta antes de admitir escrituras nuevas, detener el destino, devolver DNS al origen y reiniciar solo el origen. Si ya hay movimientos en destino, congelar las escrituras y reconciliar o trasladar la base más reciente antes de volver. No reactivar una base antigua a ciegas.
7. Guardar una copia externa cifrada y comprobar que puede recuperarse. No retirar el servidor anterior hasta validar el traslado. En W31 se automatizan la programación, rotación y alertas.

## Referencias de operación

La configuración sigue las guías de [Nginx en Ubuntu](https://ubuntu.com/server/docs/how-to/web-services/configure-nginx/) y [Certbot](https://eff-certbot.readthedocs.io/en/stable/using.html) con el [paquete de Ubuntu 26.04](https://packages.ubuntu.com/resolute/certbot). Para la validación del dominio consultar [HTTP-01](https://letsencrypt.org/docs/challenge-types/) y [soporte de IPv6](https://letsencrypt.org/docs/ipv6-support/). Las copias usan la [API de respaldo en línea de SQLite](https://www.sqlite.org/backup.html).
