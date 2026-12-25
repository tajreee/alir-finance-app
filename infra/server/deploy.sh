#!/bin/sh
# Starts one version of the app. GitHub runs this on the server when all tests have passed, see
# .github/workflows/pipeline.yml. Safe to repeat.
#   sh deploy.sh ghcr.io/you/alir VERSION money.example.com < token
# The token must be allowed to read the images. It is not kept on the server.
set -eu
cd "$(dirname "$0")"
images=$1 version=$2 domain=$3

setting() { sed -n "s/^$1=//p" .env; }
keep() { # name, value
  if grep -q "^$1=" .env; then sed -i "s|^$1=.*|$1=$2|" .env; else echo "$1=$2" >> .env; fi
}

# 1. Settings and passwords. On the first deployment this creates them.
sh setup.sh "$domain"
before=$(setting IMAGE_TAG)

# 2. Get the images. If this fails, the old version just keeps running.
login=$(mktemp -d)
trap 'rm -rf "$login"' EXIT
# A login of its own, so that one you may have made yourself stays.
docker --config "$login" login "${images%%/*}" -u github --password-stdin
for image in $(IMAGE_PREFIX=$images IMAGE_TAG=$version docker compose config --images | grep "^$images-"); do
  docker --config "$login" pull --quiet "$image"
done
docker compose pull --quiet --ignore-buildable # PostgreSQL, Redis and Solace, which need no login

# 3. A new version can change the databases, so save them first.
if [ -n "$(docker compose ps --quiet --status running postgres)" ]; then
  sh backup.sh
fi

# 4. Start it. Containers that did not change keep running.
keep IMAGE_PREFIX "$images"
keep IMAGE_TAG "$version"
docker compose up --detach --no-build --remove-orphans

# 5. Does it work? Asks every service from inside, for up to two minutes each.
for address in user-service:8001 ledger-service:8002 budget-service:8003 report-service:8004; do
  if ! docker compose run --rm --no-deps -T --entrypoint curl solace-setup \
    --silent --fail --output /dev/null --max-time 5 \
    --retry 40 --retry-delay 3 --retry-max-time 120 --retry-all-errors "http://$address/healthz" < /dev/null; then
    docker compose ps --all >&2
    echo "$address does not work. The version before this one was: ${before:-none}" >&2
    exit 1
  fi
done

# 6. Keep the images of this version and the one before, and remove older ones.
docker image ls --format '{{.Repository}}:{{.Tag}}' | grep "^$images-" | grep -v -e ":$version\$" -e ":${before:-$version}\$" | xargs -r docker image rm > /dev/null || true
echo "Version $version is running."
