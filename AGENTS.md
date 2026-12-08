# [Nombre del proyecto]

> Fuente de verdad para cualquier agente de IA (Claude Code, Codex, Cursor, etc.).
> `CLAUDE.md` solo importa este fichero. No dupliques reglas en otros sitios.

## Antes de tocar código

1. Lee `docs/architecture/brief.md`: contexto, stack, arquitectura y restricciones del proyecto.
2. Revisa `docs/adr/` (decisiones que no se reabren sin ADR nuevo) y `docs/lessons.md` (trampas y aprendizajes conocidos).
3. Si la tarea es una funcionalidad nueva, sigue el flujo de **Spec Kit** (`/speckit.specify` → `/speckit.plan` → `/speckit.tasks` → `/speckit.implement`). `docs/architecture/brief.md` y `docs/adr/` alimentan la constitución y los planes.

## Cómo trabajar

- Cambios pequeños y enfocados. Una tarea = un commit o una PR coherente.
- No inventes dependencias ni APIs: si falta una librería, propónla y justifica por qué. Antes de usar librerías o versiones recientes, consulta su documentación actualizada con **Context7** si está disponible.
- No toques `docs/adr/` existentes salvo para cambiar su estado (Aceptado, Sustituido).
- Tras cambiar comportamiento, API o arquitectura, **actualiza `docs/wiki/`** (agente `wiki-keeper`).
- Cuando resuelvas un bug no obvio o una trampa del entorno/librería, anótalo en una línea en `docs/lessons.md`.
- Antes de dar algo por terminado: ejecuta `make check` (build, lint, tests y wiki en verde) y pasa `code-reviewer`.
  Si el cambio toca autenticación, secretos, entradas de usuario, red o Docker, pasar también `security-reviewer`.

## Commits

Conventional Commits en español o inglés, coherente en todo el repo:
`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, `ci:`.
Cuerpo opcional con el porqué, no con el qué.

## Agentes disponibles (`.claude/agents/`)

| Agente | Para qué |
|---|---|
| `code-reviewer` | Revisión de calidad, arquitectura y tests. Solo lectura. |
| `security-reviewer` | Revisión de seguridad (OWASP, secretos, contenedores). Solo lectura. |
| `wiki-keeper` | Mantiene `docs/wiki/` al día según los cambios del repo. |
| `front-mock-builder` | Convierte diseños HTML en un frontend mock navegable desacoplado (`mock ↔ real`). |
| `skill-creator` | Crea o mejora skills en `.claude/skills/`. |
| `agent-creator` | Crea o mejora agentes en `.claude/agents/`. |

## Skills (`.claude/skills/`)

- `brief-arquitectura`: define el proyecto y el stack mediante entrevista guiada en `docs/architecture/brief.md`.
- `init-stack`: aplica el stack del brief al repo (`AGENTS.md`, `Makefile`, `.gitignore`, base de constitución y búsqueda revisada en `skills.sh`).
- `new-adr`: crea un ADR numerado en `docs/adr/`.

> Si usas otro agente distinto de Claude Code (Codex, Cursor, etc.), lee y sigue directamente el fichero correspondiente en `.claude/agents/` o `.claude/skills/`.

## Wiki y portal de documentación

- Fuente: `docs/wiki/*.md` más `docs/architecture/`, `docs/adr/` y `docs/lessons.md`. Se genera el portal completo con `go run -C tools ./cmd/wikigen` (salida en `site/`, ignorada por git).
- Front matter opcional: `title`, `order`.

## Stack

_Sin definir todavía. Ejecuta `/brief-arquitectura` y luego `/init-stack` para acordar y aplicar el stack._
