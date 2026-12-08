# Contrato común de frontends (mock ↔ real)

Estructura común para construir frontends desacoplados del backend. Permite empezar con mocks realistas y pasar a la API real cambiando una variable de entorno, sin tocar vistas ni estado.

## Idea central

```text
Vistas/Componentes → Estado/Stores → PORTS (interfaces) → Adaptador (mock | http)
```

- Las vistas y la capa de estado **solo conocen los ports** (interfaces + DTOs).
- Hay dos adaptadores por port: `mock` (datos en memoria) y `http` (cliente real).
- Una variable de entorno de modo (`API_MODE=mock|http`, con el prefijo que exija el bundler del stack: `VITE_API_MODE`, `NEXT_PUBLIC_API_MODE`, etc.) decide qué adaptador se inyecta. Nada más cambia.

## Estructura base (adaptable al stack)

```text
src/
  api/
    contract/
      dtos.*             # tipos de request/response (espejo de OpenAPI o inferidos)
      ports.*            # interfaces por recurso/agregado (ej. UsersApi, OrdersApi)
      errors.*           # ApiError, ProblemDetails o formato acordado en el brief
    http/
      client.*           # wrapper HTTP (baseUrl, auth, mapeo de errores → ApiError)
      <recurso>.http.*   # implementación real del port
    mock/
      fixtures/          # datos de ejemplo realistas, tipados con los DTOs
      <recurso>.mock.*   # implementa el port: latencia, paginación, filtros, errores
      db.*               # almacenamiento en memoria (con persistencia opcional en localStorage)
    index.*              # factory: elige adaptador según la variable API_MODE
  domain/                # modelos de dominio y mappers DTO ↔ dominio (si aplica)
  state/ (o stores/)     # estado de aplicación; consume solo ports
  views/  components/  router/
docs/
  PENDIENTE-CONECTAR.md  # informe de lo que falta para pasar a API real
```

Adaptación por stack (prioridad: lo indicado por la persona en el prompt; si no, `docs/architecture/brief.md` / `AGENTS.md`):
- **Vue**: Pinia + composables en `stores/`.
- **React**: hooks + Zustand / TanStack Query.
- **Angular**: servicios inyectables con `InjectionToken` por entorno.
- **Svelte**: stores / runes.
- **Otros**: mantener siempre la separación `contract / http / mock / index`.

## Reglas del contrato

1. **Los DTOs son la fuente de verdad.** Si existe OpenAPI/esquema, se derivan de él (nombres y nulabilidad exactos). Si no, se infieren de la UI y cada tipo inferido se marca con `// INFERIDO: confirmar con backend`.
2. **Un port por recurso/agregado**, con nombres de caso de uso (`listar`, `obtener`, `crear`…), no de verbos HTTP.
3. **El mock debe comportarse como un backend real**: paginación, filtros, ordenación, validaciones básicas, generación de IDs, latencia configurable y un modo de fallo simulable (p. ej. `?fail=500` o flag) para probar estados de error.
4. **Estados de UI completos**: cargando, vacío, error y éxito. Si el diseño no los incluye, se crean mínimos respetando el mismo estilo.
5. **Cero lógica de negocio inventada en la vista.** Si algo parece regla de negocio, va a `domain/` o a la capa de estado y se anota en el informe.
6. **Sistema de diseño**: respetar el diseño recibido y usar exclusivamente el **sistema de diseño especificado** para el proyecto (indicado por la persona, en `docs/architecture/brief.md` o en las skills instaladas del proyecto). Si no se especifica ninguno, extraer tokens (colores, tipografía, espaciados) de los diseños de origen sin introducir librerías ni sistemas de diseño no acordados.

## Formato de `docs/PENDIENTE-CONECTAR.md`

```markdown
# Pendiente para conectar a la API real

## Endpoints necesarios
| Método | Ruta | Port.método | Estado (definido | inferido) |
|---|---|---|---|

## Tipos inferidos a confirmar
- Lista de DTOs/campos marcados `INFERIDO`.

## Reglas de negocio detectadas en el front
- Qué regla y en qué fichero vive.

## Decisiones tomadas / supuestos
- Lista breve de supuestos cuando el diseño era ambiguo.

## Cómo cambiar a real
- Variable de entorno (`*_API_MODE=http`), `baseUrl` y autenticación requerida.
```
