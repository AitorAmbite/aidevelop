---
name: new-adr
description: Crea un ADR (registro de decisión de arquitectura) numerado en docs/adr/. Úsala cuando se toma una decisión técnica relevante o cuando una decisión choca con el brief o con un ADR previo.
---

# Nuevo ADR

1. Lista `docs/adr/` y calcula el siguiente número de 4 cifras (`0001`, `0002`...). `0000` es la plantilla.
2. Copia `docs/adr/0000-plantilla.md` a `docs/adr/NNNN-titulo-en-kebab-case.md`.
3. Rellena: contexto, decisión (una o dos frases), alternativas reales con por qué se descartan, consecuencias (incluida la deuda aceptada).
4. Estado `Propuesto` hasta que la persona lo apruebe; entonces `Aceptado` con la fecha.
5. Si sustituye a otro ADR, marca el antiguo como `Sustituido por ADR NNNN` y enlázalos en ambos sentidos. No borres ADRs antiguos.
6. Si cambia algo que describe `docs/architecture/brief.md`, propón el cambio al brief en la respuesta.
7. Ajusta el título del front matter: `title: "ADR NNNN: Título"`.
