---
title: Brief de arquitectura
order: 1
---

# Brief de arquitectura: [Nombre del proyecto]

> Rellena este documento usando la skill `/brief-arquitectura`.
> Los agentes lo leen antes de generar código, así que sé concreto. Las decisiones técnicas relevantes posteriores van en `docs/adr/`.

## Briefing
- **Qué persigue:** <objetivo en 1-2 frases>
- **Aplicación:** <qué hace y para quién>
- **Origen:** [ ] Greenfield (se crea desde cero) [ ] Brownfield (se moderniza una existente)
- **Si es brownfield:** <qué existe hoy, qué se conserva y estrategia: reescritura / por partes / refactor>
- **Criterios de éxito:** <1-3 resultados medibles>
- **Restricciones:** <plazo, presupuesto, equipo, normativa> (opcional)

## 1. Alcance del proyecto

| Aspecto | Decisión | Alternativas descartadas | Motivo |
| --- | --- | --- | --- |
| Tipo de proyecto | <solo backend / solo frontend / backend y frontend / otro> | | |
| Relación con otros sistemas | <consumidores o APIs externas> | | |
| Plataformas objetivo | <web / escritorio / móvil / terminal / N/A> | | |

## 2. Stack tecnológico

| Área | Decisión | Alternativas descartadas | Motivo |
| --- | --- | --- | --- |
| Backend (lenguaje y framework) | <ver `AGENTS.md`> | | |
| Frontend | <SPA / SSR / plantillas de servidor / N/A> | | |
| Motor de datos | <PostgreSQL / SQL Server / MySQL / SQLite / NoSQL / N/A> | | |
| Acceso a datos | <ORM / micro-ORM / query builder / SQL a mano / N/A> | | |
| Migraciones de esquema | <por código / scripts SQL / N/A> | | |
| Otras tecnologías clave | <solo si se necesitan: mensajería, caché, búsqueda...> | | |
| Convenciones de código | <linter, formateador, nombres> | | |

## 3. Tipo de arquitectura

| Aspecto | Decisión | Alternativas descartadas | Motivo |
| --- | --- | --- | --- |
| Estilo | <monolito modular / Clean / Hexagonal / N capas / Vertical Slice> | | |
| Prácticas de diseño | <DDD / CQRS / eventos de dominio / ninguna> | | |
| Contrato con los clientes | <REST / GraphQL / gRPC / N/A> | | |
| Estructura del repositorio | <monorepo / varios repos> y organización de carpetas | | |
| Reglas que no se rompen | <por ejemplo: el dominio no depende de la infraestructura> | | |

### 3.1 Estructura del proyecto
Árbol de carpetas hasta el nivel que importe, con una línea por carpeta que explique qué va dentro.

```text
<raíz>/
├── <carpeta>/          # <qué va dentro>
└── <fichero>           # <...>
```

### 3.2 Dependencias (N/A si no hacen falta)
Qué puede depender de qué: la flecha apunta hacia lo que se usa.

```mermaid
flowchart LR
    A[Transporte / API] --> B[Aplicación]
    B --> C[Dominio]
```

- **Dependencias externas clave:** <paquetes principales y para qué se usan, solo si importan>

## 4. Tests

| Qué se testea | Cómo se testea | Herramientas y cuándo se ejecuta | Alternativas descartadas | Motivo |
| --- | --- | --- | --- | --- |
| Lógica de negocio | <unitarios, sin acceso externo> | <herramienta; local / CI en cada PR> | | |
| Acceso a datos | <integración con BD real efímera / mocks> | | | |
| API o contratos | <...> | | | |
| Interfaz | <componentes / E2E / N/A> | | | |
| Flujos críticos | <E2E / manual documentado> | | | |
| Qué no se testea | <código generado, configuración trivial> | | | |
| Cobertura mínima | <% o "sin umbral"> | <herramienta de cobertura> | | |
| Datos de prueba | <fixtures / builders / BD efímera> | | | |

## 5. Ejemplos de código para cosas comunes

Un ejemplo mínimo de cómo se hace cada cosa en este proyecto, para que un agente lo copie como convención. Borra los que no apliquen.

### 5.1 Endpoint o handler completo
### 5.2 Acceso a datos (consulta y escritura)
### 5.3 Validación de entrada
### 5.4 Errores y respuestas de error
### 5.5 Logging
### 5.6 Configuración y secretos
### 5.7 Test unitario tipo
### 5.8 Test de integración tipo
### 5.9 Componente de interfaz (N/A sin frontend)
### 5.10 Recetas de tareas repetitivas
- **Añadir un endpoint nuevo:** <pasos en orden: ficheros que se crean o tocan>
- **Añadir una migración:** <pasos>

## 6. Despliegue

| Aspecto | Decisión | Alternativas descartadas | Motivo |
| --- | --- | --- | --- |
| Entorno | <servidor propio / VPS / nube / PaaS / máquina del usuario> | | |
| Empaquetado | <contenedores / servicio del sistema / N/A> | | |
| Orquestación | <Docker Compose / Kubernetes / ninguna> | | |
| CI/CD | <GitHub Actions y qué automatiza> | | |
| Entornos | <dev / staging / producción> | | |
| Observabilidad | <logs / métricas / trazas / alertas / mínima> | | |
| Copias y rollback | <cómo se vuelve atrás si falla> | | |

## 7. Seguridad

| Aspecto | Decisión | Alternativas descartadas | Motivo |
| --- | --- | --- | --- |
| Autenticación | <propia / OIDC / API keys / ninguna> | | |
| Autorización | <roles / permisos o claims / por propietario / ninguna> | | |
| Secretos | <variables de entorno / gestor de secretos / otro> | | |
| Protección de entradas y comunicaciones | <HTTPS, CORS, validación, límite de peticiones> | | |
| Datos personales | <RGPD / otra normativa / no aplica> | | |
| Dependencias | <herramienta de análisis de vulnerabilidades o ninguna> | | |

## Decisiones pendientes
- <decisión sin cerrar, quién la toma y para cuándo>
