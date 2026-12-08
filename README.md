# Repo template para desarrollo con IA

Base agnóstica de stack para iniciar proyectos con agentes, skills, arquitectura, specs y wiki viva listos.

## Crear un proyecto nuevo

1. En GitHub, **Use this template** (o clona este repo en una carpeta nueva).
2. Ejecuta `./install.sh` (comprueba requisitos, instala e inicializa **Spec Kit** y pasa `make check`). Puedes usar `./install.sh --check` para solo comprobar requisitos o `./install.sh --ai codex` para otro agente.
3. Ejecuta `/brief-arquitectura` para definir el proyecto y el stack en `docs/architecture/brief.md`.
4. Ejecuta `/init-stack` para propagar el stack a `AGENTS.md`, `Makefile`, `.gitignore`, preparar `/speckit.constitution` y buscar skills opcionales en `skills.sh`.
5. Empieza la primera funcionalidad con Spec Kit (`/speckit.specify` → `/speckit.plan` → `/speckit.tasks` → `/speckit.implement`).

## Qué incluye

| Ruta | Contenido |
|---|---|
| `AGENTS.md` / `CLAUDE.md` | Reglas del proyecto (fuente de verdad multi-herramienta) |
| `.claude/agents/` | `code-reviewer`, `security-reviewer`, `wiki-keeper`, `front-mock-builder`, `skill-creator`, `agent-creator` |
| `.claude/docs/` | `front-contract.md` (contrato `mock ↔ real` para frontends) |
| `.claude/skills/` (y `.agents/skills`) | `brief-arquitectura`, `init-stack`, `new-adr` |
| `.claude/settings.json` | Guardrails de permisos (`.env`, claves, comandos destructivos) y hook pre-commit (`make check`) |
| `.mcp.json` | MCP de Context7 para documentación actualizada de librerías |
| `docs/` | `architecture/brief.md`, `adr/`, `wiki/` y `lessons.md` |
| `tools/cmd/wikigen` | Generador del portal HTML (wiki + brief + ADRs + aprendizajes, Go stdlib) |
| `install.sh` | Comprobación determinista de requisitos e instalación/inicialización de Spec Kit |
| `Makefile` / `.editorconfig` | Comando único `make check` y estilo base |
| `.github/` | CI con `gitleaks` y Actions fijadas por SHA (`ci.yml`), Pages (`wiki-pages.yml`), `dependabot.yml` y plantilla de PR |

## Wiki en HTML

```bash
go run -C tools ./cmd/wikigen --out site
```

Genera navegación lateral, búsqueda, modo claro/oscuro, índice de la página, avisos (`> [!NOTE]`, `[!TIP]`, `[!WARNING]`) y diagramas Mermaid.
