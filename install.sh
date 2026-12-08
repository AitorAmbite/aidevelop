#!/usr/bin/env bash
# install.sh — Comprueba requisitos e instala/inicializa Spec Kit de forma determinista.
set -euo pipefail

AI_AGENT="claude"
CHECK_ONLY=0
SKIP_INIT=0
SPEC_KIT_REPO="git+https://github.com/github/spec-kit.git@v1.4.8"
MIN_GO_MAJOR=1
MIN_GO_MINOR=24

usage() {
  cat <<'EOF'
Uso: ./install.sh [opciones]

Comprueba los requisitos del entorno, instala Spec Kit (specify-cli) si falta,
lo inicializa en este repositorio y verifica el proyecto con `make check`.

Opciones:
  --check           Solo comprueba requisitos; no instala ni modifica nada.
  --ai <agente>     Agente para `specify init --here --ai <agente>` (por defecto: claude).
  --no-init         Instala specify-cli si falta, pero no ejecuta `specify init`.
  -h, --help        Muestra esta ayuda.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --check)
      CHECK_ONLY=1
      shift
      ;;
    --ai)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        echo "error: --ai requiere un nombre de agente (ej. claude, codex, copilot, gemini)" >&2
        exit 2
      fi
      AI_AGENT="$2"
      shift 2
      ;;
    --no-init)
      SKIP_INIT=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: opción desconocida: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

ok()   { printf '  [OK]    %s\n' "$1"; }
warn() { printf '  [AVISO] %s\n' "$1"; }
fail() { printf '  [FALTA] %s\n' "$1"; }

missing=0

echo "==> Comprobando requisitos del entorno"

# 1. git (obligatorio)
if command -v git >/dev/null 2>&1; then
  ok "git ($(git --version | awk '{print $3}'))"
else
  fail "git — instálalo con el gestor de paquetes de tu sistema"
  missing=1
fi

# 2. go >= 1.24 (obligatorio para tools/cmd/wikigen y make check)
if command -v go >/dev/null 2>&1; then
  go_ver=$(go version | awk '{print $3}' | sed 's/^go//')
  go_maj=$(echo "$go_ver" | cut -d. -f1)
  go_min=$(echo "$go_ver" | cut -d. -f2 | sed 's/[^0-9].*//')
  if [[ "$go_maj" -gt "$MIN_GO_MAJOR" ]] || [[ "$go_maj" -eq "$MIN_GO_MAJOR" && "$go_min" -ge "$MIN_GO_MINOR" ]]; then
    ok "go ($go_ver)"
  else
    fail "go ($go_ver) — se requiere Go >= ${MIN_GO_MAJOR}.${MIN_GO_MINOR} (https://go.dev/dl/)"
    missing=1
  fi
else
  fail "go — se requiere Go >= ${MIN_GO_MAJOR}.${MIN_GO_MINOR} (https://go.dev/dl/)"
  missing=1
fi

# 3. make (obligatorio para make check)
if command -v make >/dev/null 2>&1; then
  ok "make"
else
  fail "make — instálalo con el gestor de paquetes de tu sistema"
  missing=1
fi

# 4. specify / uv (Spec Kit)
has_specify=0
if command -v specify >/dev/null 2>&1; then
  has_specify=1
  ok "specify ($(command -v specify))"
else
  warn "specify no está instalado todavía (se instalará con uv)"
fi

if command -v uv >/dev/null 2>&1; then
  ok "uv ($(uv --version | awk '{print $2}'))"
else
  if [[ "$has_specify" -eq 0 ]]; then
    fail "uv — necesario para instalar Spec Kit: https://docs.astral.sh/uv/getting-started/installation/"
    missing=1
  else
    warn "uv no está instalado (no es necesario porque specify ya existe)"
  fi
fi

# 5. Opcionales (informativos)
echo ""
echo "==> Herramientas opcionales"
if command -v gh >/dev/null 2>&1; then
  ok "gh (GitHub CLI)"
else
  warn "gh no encontrado (opcional: útil para crear repos/PRs desde terminal)"
fi

if command -v npx >/dev/null 2>&1; then
  ok "npx (disponible para buscar skills en skills.sh)"
else
  warn "npx no encontrado (opcional: necesario solo si buscas skills en skills.sh)"
fi

if [[ "$missing" -ne 0 ]]; then
  echo ""
  echo "Faltan requisitos obligatorios. Instálalos y vuelve a ejecutar ./install.sh." >&2
  exit 1
fi

if [[ "$CHECK_ONLY" -eq 1 ]]; then
  echo ""
  echo "Entorno listo para instalar/usar Spec Kit."
  exit 0
fi

# 6. Instalar specify-cli si falta
if [[ "$has_specify" -eq 0 ]]; then
  echo ""
  echo "==> Instalando Spec Kit (specify-cli) vía uv"
  uv tool install specify-cli --from "$SPEC_KIT_REPO"
  export PATH="$HOME/.local/bin:$PATH"
  if ! command -v specify >/dev/null 2>&1; then
    echo "error: specify se instaló pero no aparece en PATH. Añade \$HOME/.local/bin a tu PATH." >&2
    exit 1
  fi
  ok "specify instalado ($(command -v specify))"
fi

# 7. Inicializar Spec Kit en el repositorio (idempotente)
if [[ "$SKIP_INIT" -eq 0 ]]; then
  echo ""
  if [[ -d ".specify" ]]; then
    ok "Spec Kit ya inicializado (.specify/ existe); se omite specify init"
  else
    echo "==> Inicializando Spec Kit para agente '$AI_AGENT'"
    specify init --here --ai "$AI_AGENT"
  fi
fi

# 8. Verificación final del repositorio
echo ""
echo "==> Ejecutando make check"
make check

echo ""
echo "Listo. Siguientes pasos:"
echo "  1. Ejecuta /brief-arquitectura para definir el proyecto y el stack en docs/architecture/brief.md"
echo "  2. Ejecuta /init-stack para aplicarlo a AGENTS.md, Makefile, .gitignore y /speckit.constitution"
