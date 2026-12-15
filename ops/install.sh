#!/usr/bin/env bash
# Ubuntu Server 26.04. Ejecutar desde una copia revisada, como root.
set -Eeuo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
umask 022
domain=snf.albertosolar.me
cert=/etc/letsencrypt/live/$domain
site=/etc/nginx/conf.d/snf.conf
swap=/swapfile
die() { printf 'SNF: %s\n' "$*" >&2; exit 1; }
usage() {
    echo 'Uso: install.sh prepare | deploy DIRECTORIO | https CORREO | install DIRECTORIO CORREO'
}
validate_email() {
    [[ $1 =~ ^[[:alnum:]_.%+-]+@[[:alnum:].-]+\.[[:alpha:]]{2,}$ ]] || die 'Indica un correo ACME válido.'
}
check_release() {
    [[ -s $1/snf && -s $1/web/index.html ]] || die 'Faltan snf o web/index.html.'
    [[ -f $1/snf && ! -L $1/snf && ! -L $1/web && -d $1/web ]] || die 'Entrega inválida.'
    [[ -z $(find "$1/web" ! -type d ! -type f -print -quit) ]] || die 'La web contiene enlaces o archivos especiales.'
}
configure_swap() {
    local active available
    active=$(swapon --noheadings --raw --show=NAME)
    [[ -z $active || $active == "$swap" ]] || die 'Hay otra swap activa. Revisar antes de reservar 4 GiB.'
    awk '$1 !~ /^#/ && $3=="swap" {if ($1!="/swapfile" || ++n>1) exit 1}
         $1=="/swapfile" && $3!="swap" {exit 1}' /etc/fstab || die 'Configuración de swap incompatible en fstab.'
    [[ ! -L $swap ]] || die 'No se admiten enlaces para swap.'
    if [[ -e $swap ]]; then
        [[ -f $swap && $(stat -c '%u:%s:%h' "$swap") == 0:4294967296:1 ]] || die 'Se conserva la swap existente. Revisar tamaño y dueño.'
        [[ $(blkid -p -s TYPE -o value "$swap") == swap ]] || die 'El archivo existente no es swap.'
    else
        available=$(df --output=avail -k / | tail -1)
        (( available >= 9*1024*1024 )) || die 'Se necesitan 9 GiB libres incluyendo 5 GiB de reserva.'
        [[ $(findmnt -no FSTYPE /) =~ ^(ext4|xfs)$ ]] || die 'Creación automática limitada a ext4 o XFS.'
        (umask 077; dd if=/dev/zero of="$swap" bs=1M count=4096 conv=excl,fsync status=none)
        mkswap "$swap"
    fi
    chmod 600 "$swap"
    if [[ -z $active ]]; then swapon "$swap"; fi
    if ! awk '$1=="/swapfile" && $3=="swap" {ok=1} END{exit !ok}' /etc/fstab; then
        cp -an /etc/fstab /etc/fstab.snf-before
        printf '\n/swapfile none swap sw 0 0\n' >> /etc/fstab
    fi
}
write_site() {
    local tmp ipv6='' ipv6tls='' fallback='return 503;'
    tmp=$(mktemp /etc/nginx/conf.d/.snf.XXXXXX)
    if [[ -s /proc/net/if_inet6 ]]; then
        ipv6='listen [::]:80;'
        ipv6tls='listen [::]:443 ssl;'
    fi
    if [[ -s $cert/fullchain.pem && -s $cert/privkey.pem ]]; then
        fallback="return 301 https://$domain\$request_uri;"
    fi
    cat > "$tmp" <<EOF
server {
    listen 80;
    $ipv6
    server_name $domain;
    location ^~ /.well-known/acme-challenge/ { root /var/www/snf-acme; try_files \$uri =404; }
    location / { $fallback }
}
EOF
    if [[ $fallback != 'return 503;' ]]; then
        cat >> "$tmp" <<EOF
server {
    listen 443 ssl;
    $ipv6tls
    server_name $domain;
    ssl_certificate $cert/fullchain.pem;
    ssl_certificate_key $cert/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    root /opt/snf/current/web;
    index index.html;
    client_max_body_size 1m;
    add_header X-Content-Type-Options nosniff always;
    add_header Referrer-Policy same-origin always;
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $domain;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$remote_addr;
        proxy_set_header X-Forwarded-Proto https;
        proxy_read_timeout 30s;
    }
    location ~ /\. { deny all; }
    location / { try_files \$uri \$uri/ /index.html; }
}
EOF
    fi
    if [[ -f $site ]]; then cp "$site" "$tmp.old"; fi
    mv -f "$tmp" "$site"
    if ! nginx -t; then
        if [[ -f $tmp.old ]]; then mv "$tmp.old" "$site"; else mv "$site" "$tmp.invalid"; fi
        die 'Configuración Nginx rechazada. Se conserva la anterior.'
    fi
    rm -f -- "$tmp.old"
    systemctl enable --now nginx
    systemctl reload nginx
}
prepare() {
    export DEBIAN_FRONTEND=noninteractive
    apt-get update
    if ! apt-cache show certbot >/dev/null 2>&1; then
        apt-get install -y software-properties-common
        add-apt-repository -y universe
        apt-get update
    fi
    apt-get install -y --no-install-recommends nginx certbot sqlite3 python3 ca-certificates curl util-linux
    configure_swap
    if ! id snf >/dev/null 2>&1; then
        useradd --system --user-group --home-dir /var/lib/snf --shell /usr/sbin/nologin snf
    fi
    [[ $(id -gn snf) == snf && $(getent passwd snf | cut -d: -f7) == /usr/sbin/nologin ]] || die 'Revisar el usuario snf existente.'
    install -d -m 0755 /opt/snf /opt/snf/releases /var/www/snf-acme
    install -d -m 0700 -o snf -g snf /var/lib/snf
    install -d -m 0700 /etc/snf /var/backups/snf
    if [[ ! -e /etc/snf/server.env ]]; then
        (umask 077; printf 'SNF_ADDR=127.0.0.1:8080\nSNF_DB=/var/lib/snf/game.db\n' > /etc/snf/server.env)
    fi
    cat > /etc/systemd/system/snf.service <<'UNIT'
[Unit]
Description=SNF Go API
After=network.target

[Service]
User=snf
Group=snf
WorkingDirectory=/var/lib/snf
EnvironmentFile=/etc/snf/server.env
Environment=GOMEMLIMIT=512MiB
Environment=GOMAXPROCS=2
ExecStart=/opt/snf/current/snf
Restart=on-failure
RestartSec=5
TimeoutStopSec=30
MemoryHigh=640M
MemoryMax=800M
NoNewPrivileges=true
PrivateTmp=true
ProtectHome=true
ProtectSystem=strict
ReadWritePaths=/var/lib/snf
UMask=0077

[Install]
WantedBy=multi-user.target
UNIT
    systemctl daemon-reload
    install -d /etc/letsencrypt/renewal-hooks/deploy
    cat > /etc/letsencrypt/renewal-hooks/deploy/50-snf-nginx <<'HOOK'
#!/bin/sh
set -eu
/usr/sbin/nginx -t
/usr/bin/systemctl reload nginx
HOOK
    chmod 0755 /etc/letsencrypt/renewal-hooks/deploy/50-snf-nginx
    systemctl enable --now certbot.timer
    write_site
    echo 'Base preparada. El servicio Go se activa al desplegar la entrega.'
}
deploy() {
    local release
    [[ -f /etc/systemd/system/snf.service ]] || die 'Ejecuta prepare primero.'
    check_release "$1"
    release=$(mktemp -d /opt/snf/releases/r.XXXXXXXX)
    install -m 0755 "$1/snf" "$release/snf"
    cp -R -- "$1/web" "$release/web"
    chmod -R u=rwX,go=rX "$release/web"
    chmod 0755 "$release"
    ln -s "$release" "$release.next"
    mv -Tf "$release.next" /opt/snf/current
    systemctl restart snf.service
    if ! curl --retry 10 --retry-connrefused --retry-delay 1 --max-time 3 -fsS http://127.0.0.1:8080/api/v1/healthz; then
        systemctl stop snf.service
        die 'Falló healthz. Revisar journalctl -u snf y compatibilidad del esquema antes de volver atrás.'
    fi
    systemctl enable snf.service
    echo "Entrega activa: $release"
}
https() {
    [[ -f $site && -d /var/www/snf-acme ]] || die 'Ejecuta prepare primero.'
    validate_email "$1"
    getent ahosts "$domain" >/dev/null || die 'Revisar DNS.'
    certbot certonly --webroot -w /var/www/snf-acme --non-interactive --agree-tos \
        --email "$1" --keep-until-expiring --cert-name "$domain" -d "$domain"
    write_site
    curl -fsS --resolve "$domain:443:127.0.0.1" "https://$domain/api/v1/healthz"
    echo 'HTTPS local verificado. Comprueba también el acceso externo.'
}
case ${1:-} in
    prepare) [[ $# == 1 ]] || die 'Uso: prepare' ;;
    deploy) [[ $# == 2 ]] || die 'Uso: deploy DIRECTORIO'; check_release "$2" ;;
    https) [[ $# == 2 ]] || die 'Uso: https CORREO'; validate_email "$2" ;;
    install) [[ $# == 3 ]] || die 'Uso: install DIRECTORIO CORREO'; check_release "$2"; validate_email "$3" ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
esac
(( EUID == 0 )) || die 'Usa sudo.'
# shellcheck source=/dev/null
. /etc/os-release
[[ $ID == ubuntu && $VERSION_ID == 26.04 && -d /run/systemd/system ]] || die 'Requiere Ubuntu Server 26.04 con systemd.'
exec 9>/run/lock/snf-ops.lock
flock -n 9 || die 'Otra operación SNF está en curso.'
case $1 in
    prepare) prepare ;;
    deploy) deploy "$2" ;;
    https) https "$2" ;;
    install) prepare; deploy "$2"; https "$3" ;;
esac
