#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
script_dir=$(cd -- "$(dirname -- "$0")" && pwd)
if [[ ${1:-} == self-test ]]; then
    exec python3 -I "$script_dir/data.py" "$@"
fi
(( EUID == 0 )) || { echo 'Usa sudo.' >&2; exit 1; }
exec /usr/bin/flock -n /run/lock/snf-ops.lock /usr/bin/python3 -I "$script_dir/data.py" "$@"
