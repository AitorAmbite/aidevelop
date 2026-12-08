#!/bin/sh
# Hook PreToolUse para Claude Code: bloquea `git commit` si `make check` falla.
# Lee por stdin el JSON de entrada de la herramienta Bash.
set -eu

input=$(cat)

if printf '%s' "$input" | grep -qE '"command"[[:space:]]*:[[:space:]]*"[^"]*git[[:space:]]+commit'; then
  if ! make check >&2; then
    echo "Bloqueado por hook: make check falló. Corrige los errores antes de hacer commit." >&2
    exit 2
  fi
fi
