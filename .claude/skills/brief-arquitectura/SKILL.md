---
name: brief-arquitectura
description: Rellena docs/architecture/brief.md entrevistando a la persona sección por sección y entrega el .md completo. Úsalo con /brief-arquitectura o al definir la arquitectura de un proyecto.
---

# Rellenar el brief de arquitectura

Este skill rellena `docs/architecture/brief.md` conversando con el usuario. El resultado es un único fichero con la misma estructura que la plantilla, que luego leen los agentes antes de generar código.

## Cuándo se usa
- El usuario invoca `/brief-arquitectura` (con o sin una descripción del proyecto como argumento).
- El usuario pide definir, documentar o rellenar la arquitectura de un proyecto con este formato.

## Proceso

1. **Arranque.** Si el usuario ya describió el proyecto o pasó un argumento, úsalo como punto de partida y no se lo vuelvas a preguntar. Lee `AGENTS.md` (para aprovechar el stack ya aplicado si existe) y `docs/architecture/brief.md`: si ya tiene contenido real, pregunta si se actualiza ese o se empieza uno nuevo. Pide el nombre del proyecto si no lo tienes.

2. **Entrevista, una sección cada vez y en este orden:** Briefing, 1 Alcance, 2 Stack, 3 Arquitectura (con 3.1 estructura y 3.2 dependencias), 4 Tests, 5 Ejemplos de código, 6 Despliegue, 7 Seguridad. Cierra cada sección con un resumen de una línea por fila antes de pasar a la siguiente.

3. **Cómo preguntar.**
   - Haz pocas preguntas por turno (3-4 como máximo), concretas, y con opciones cuando el conjunto sea cerrado. Usa `AskUserQuestion` si está disponible.
   - Antes de pedir una decisión, propón una opción recomendada con la buena práctica habitual y una línea de motivo, más una o dos alternativas. El usuario acepta o cambia.
   - Que no quede nada al aire: toda fila de decisión termina con Decisión, Alternativas descartadas y Motivo, o con `N/A`. Si el usuario no sabe decidir, anótalo en "Decisiones pendientes" con quién decide y para cuándo; no inventes la respuesta.
   - Nada se da por supuesto: no propongas mensajería, caché, colas u otras piezas salvo que el proyecto las necesite. Lo que no aplique se marca `N/A` o se borra.
   - Deduce lo evidente y confírmalo en una línea en lugar de preguntarlo (por ejemplo, si el alcance es solo backend, el frontend es `N/A`).
   - Pregunta también las convenciones de nombres al tratar el stack y la arquitectura.
   - No hables de componentes concretos del sistema: el brief define decisiones y estructura, no el diseño de cada pieza.

4. **Sección 3.1 y 3.2.** A partir de las decisiones de arquitectura, redacta tú el árbol de carpetas y el diagrama mermaid de dependencias, y proponlos para que el usuario los corrija. Si las dependencias no hacen falta, marca `N/A`.

5. **Sección 5, ejemplos de código.** Por defecto se dejan vacíos, tal como están en la plantilla. Cuando el stack esté cerrado, pregunta: "¿Dejo los ejemplos vacíos o propongo código base para este stack?". Si el usuario quiere código base, propón primero las buenas prácticas del stack elegido y después un ejemplo mínimo por apartado, que el usuario aprueba o corrige uno a uno. Borra los apartados que no apliquen (por ejemplo 5.9 sin frontend).

6. **Cierre.** Muestra un resumen corto de las decisiones y la lista de pendientes, y pregunta si quiere ajustar algo antes de escribir el fichero.

7. **Entrega.** Escribe `docs/architecture/brief.md` con la plantilla rellena, sin cambiar el orden ni los títulos de las secciones y sin añadir secciones nuevas. Informa al usuario con una línea de contexto.

## Estilo
- Español, tono directo y sin relleno.
- Una decisión por fila, motivos de una línea.
- No repitas al usuario lo que ya ha dicho.

## Plantilla

Usa exactamente la estructura de `docs/architecture/brief.md`:
- `# Brief de arquitectura: <nombre del proyecto>`
- `## Briefing`
- `## 1. Alcance del proyecto`
- `## 2. Stack tecnológico`
- `## 3. Tipo de arquitectura` (`### 3.1 Estructura del proyecto`, `### 3.2 Dependencias`)
- `## 4. Tests`
- `## 5. Ejemplos de código para cosas comunes` (`5.1` a `5.10`)
- `## 6. Despliegue`
- `## 7. Seguridad`
- `## Decisiones pendientes`
