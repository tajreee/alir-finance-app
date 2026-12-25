#!/bin/sh
# Brings the server to the given versions. GitHub runs this on the server when all tests have passed,
# see .github/workflows/pipeline.yml. Safe to repeat.
#   sh deploy.sh ghcr.io/you/alir money.example.com WEB_VERSION=... GATEWAY_VERSION=... < token
# The token must be allowed to read the images. It is not kept on the server.
set -eu
cd "$(dirname "$0")"
images=$1 domain=$2
shift 2

keep() { # name, value
  if grep -q "^$1=" .env; then sed -i "s|^$1=.*|$1=$2|" .env; else echo "$1=$2" >> .env; fi
}
versions() { grep '_VERSION=' .env | sort || true; }

# 1. Settings and passwords. On the first deployment this creates them.
sh setup.sh "$domain"
before=$(versions)

# 2. Get the images. If this fails, the old versions just keep running.
login=$(mktemp -d)
trap 'rm -rf "$login"' EXIT
# A login of its own, so that one you may have made yourself stays.
docker --config "$login" login "${images%%/*}" -u github --password-stdin
for image in $(env IMAGE_PREFIX="$images" "$@" docker compose config --images | grep "^$images-"); do
  docker --config "$login" pull --quiet "$image"
done
docker compose pull --quiet --ignore-buildable # PostgreSQL, Redis and Solace, which need no login

keep IMAGE_PREFIX "$images"
for version in "$@"; do
  keep "${version%%=*}" "${version#*=}"
done
after=$(versions)

# 3. A new version can change the databases, so save them first.
if [ "$before" != "$after" ] && [ -n "$(docker compose ps --quiet --status running postgres)" ]; then
  sh backup.sh
fi

# 4. Start what is new. Containers whose image did not change keep running.
docker compose up --detach --no-build --remove-orphans

# 5. Does it work? Asks every service from inside, for up to two minutes each.
for address in user-service:8001 ledger-service:8002 budget-service:8003 report-service:8004; do
  if ! docker compose run --rm --no-deps -T --entrypoint curl solace-setup \
    --silent --fail --output /dev/null --max-time 5 \
    --retry 40 --retry-delay 3 --retry-max-time 120 --retry-all-errors "http://$address/healthz" < /dev/null; then
    docker compose ps --all >&2
    printf '%s does not work. The versions before were:\n%s\n' "$address" "${before:-none}" >&2
    exit 1
  fi
done

# 6. Keep the images of these versions and the ones before, and remove older ones.
for image in $(docker image ls --format '{{.Repository}}:{{.Tag}}' | grep "^$images-"); do
  case "$before $after" in
    *"=${image##*:}"*) ;;
    *) docker image rm "$image" > /dev/null || true ;;
  esac
done
printf 'Running:\n%s\n' "$after"
