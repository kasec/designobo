#!/bin/sh
# Starts as root only long enough to ensure the persistent data volume
# (e.g. /mnt/data/designobo host bind mount) is owned by UID/GID 1000,
# then drops privileges to the unprivileged designobo user.
set -eu

DATA_DIR="${DESIGNOBO_DATA_DIR:-/data}"

if [ "$(id -u)" = "0" ]; then
  mkdir -p "$DATA_DIR"
  if [ "$(stat -c %u "$DATA_DIR")" != "1000" ]; then
    chown -R 1000:1000 "$DATA_DIR"
  fi
  exec su-exec designobo:designobo "$@"
fi

exec "$@"
