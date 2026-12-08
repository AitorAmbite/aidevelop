---
title: Aprendizajes
order: 1
---

# Aprendizajes y trampas conocidas

Registro corto de errores no obvios, comportamientos raros de librerías o trampas del entorno que **no** son decisiones de arquitectura (eso va en `docs/adr/`), pero que conviene no repetir.

> Formato: una línea por aprendizaje con fecha, qué evitar y qué hacer en su lugar.

## Herramientas y entorno

- _Ejemplo: `go build ./...` en un módulo con un único paquete `main` genera un binario en la carpeta actual; usar `go build -o /dev/null ./...` para comprobar compilación sin dejar binarios._

## Código y dependencias

- _Añade aquí aprendizajes concretos cuando resuelvas un bug no obvio._
