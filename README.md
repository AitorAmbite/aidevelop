# Repo template para desarrollo con IA

Base agnóstica de stack para iniciar proyectos con agentes, skills, arquitectura, specs y wiki viva listos.

## Crear un proyecto nuevo

1. En GitHub, **Use this template** (o clona este repo en una carpeta nueva).
2. Inicializa **Spec Kit** para tu agente (`specify init . --ai claude` o el agente que uses).
3. Ejecuta `/brief-arquitectura` para definir el proyecto y el stack en `docs/architecture/brief.md`.
4. Ejecuta `/init-stack` para propagar el stack a `AGENTS.md`, `Makefile`, `.gitignore`, preparar `/speckit.constitution` y buscar skills opcionales en `skills.sh`.
5. Empieza la primera funcionalidad con Spec Kit (`/speckit.specify` → `/speckit.plan` → `/speckit.tasks` → `/speckit.implement`).

## Qué incluye

| Ruta | Contenido |
|---|---|
| `AGENTS.md` / `CLAUDE.md` | Reglas del proyecto (fuente de verdad multi-herramienta) |
| `.claude/agents/` | `code-reviewer`, `security-reviewer`, `wiki-keeper`, `skill-creator`, `agent-creator` |
| `.claude/skills/` (y `.agents/skills`) | `brief-arquitectura`, `init-stack`, `new-adr` |
| `.claude/settings.json` | Guardrails de permisos (protección de `.env`, claves y comandos destructivos) |
| `.mcp.json` | MCP de Context7 para documentación actualizada de librerías |
| `docs/` | `architecture/brief.md`, `adr/`, `wiki/` en Markdown |
| `tools/cmd/wikigen` | Generador de wiki HTML estática desde `docs/wiki/` (Go stdlib) |
| `Makefile` / `.editorconfig` | Comando único `make check` y estilo base |
| `.github/` | CI (`ci.yml`), publicación de wiki (`wiki-pages.yml`) y plantilla de PR |

## Wiki en HTML

```bash
go run -C tools ./cmd/wikigen --out site
```

Genera navegación lateral, búsqueda, modo claro/oscuro, índice de la página, avisos (`> [!NOTE]`, `[!TIP]`, `[!WARNING]`) y diagramas Mermaid.
