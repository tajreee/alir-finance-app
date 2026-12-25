#!/bin/sh
# Prepares the settings of a new server. Safe to repeat: it never replaces a value or a key.
#   sh setup.sh money.example.com
set -eu
cd "$(dirname "$0")"
umask 077 # new files are for this user only

[ -f .env ] || cp .env.example .env
chmod 600 .env
if [ $# -eq 1 ]; then
  case "$1" in
    *[!a-z0-9.-]*) echo "Write the address like money.example.com: small letters, no https://" >&2; exit 1 ;;
  esac
  sed -i "s/^DOMAIN=.*/DOMAIN=$1/" .env
fi
if ! grep -q '^DOMAIN=.' .env; then
  echo "Which address does the app get? For example: sh setup.sh money.example.com" >&2
  exit 1
fi
for name in $(sed -n 's/^\([A-Z_]*_PASSWORD\)=$/\1/p' .env); do
  sed -i "s/^$name=$/$name=$(openssl rand -hex 24)/" .env
done

mkdir -p secrets
if [ ! -f secrets/jwt-private.pem ]; then
  openssl genpkey -quiet -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out secrets/jwt-private.pem
fi
# The service does not run as this user, so it must be allowed to read the file. Other users of the
# server still cannot: they may not open the folder.
chmod 700 secrets
chmod 644 secrets/jwt-private.pem
echo "Ready. Start everything with: docker compose up -d --build"
