#!/bin/sh
# Lançador do 492 Treino: compila (só stdlib) e repassa os argumentos.
set -e
cd "$(dirname "$0")"
exec go run . "$@"
