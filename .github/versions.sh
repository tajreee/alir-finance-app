#!/bin/sh
# Gives every service a version: a fingerprint of the files it is made of. The same files always give
# the same version. If an image with that version exists, the service was tested and built before.
#   sh .github/versions.sh ghcr.io/you/alir arm64
# Prints the versions, and the services that have no image yet.
set -eu
images=$1 processor=$2
versions= changed=

service() { # name, folders and files
  name=$1
  shift
  # Every file with its content's hash. Not the guides and the script for Windows: they are not in the image.
  version=$({ echo "$processor"; git ls-files --stage -- "$@" ':(exclude)*.md' ':(exclude)*/dev.ps1'; } | sha256sum | cut -c1-16)
  versions="$versions $(echo "$name" | tr 'a-z-' 'A-Z_')_VERSION=$version"
  if [ "${EVERYTHING:-false}" = true ] || ! docker manifest inspect "$images-$name:$version" > /dev/null 2>&1; then
    changed="$changed $name"
  fi
}

# Contracts count too: whoever changes one must know that both sides still agree.
service web web contracts/openapi
service gateway gateway
service user-service user-service contracts/events
service ledger-service ledger-service contracts/events
service budget-service budget-service contracts/events
service report-service report-service contracts/events

echo "versions=${versions# }"
echo "changed=${changed# }"
