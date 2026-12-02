# Test Strategy — SPEC-2: kafka-connectivity

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7759 — MCP Kafka: tools de consulta de Apicurio Registry |
| Spec | SPEC-2 — kafka-connectivity |
| Nivel | SPEC |
| Versión de spec referenciada | v1 (delta MODIFIED) |
| Estado de resolución | Resuelto totalmente |
| Estado de habilitación | Habilitada |

Archivo `rqtctr-7759-spec2-strategy-v1.md`. Composición vigente: Strategy Global v1.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| — | — | — | Ninguno con impacto vigente sobre esta spec. | Todo el alcance. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Lista las tools expuestas. | Stdio |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-2-AC1 | ES_SPEC2_001 | happy_path | Las 6 tools de registry aparecen y ninguna escribe |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| ES_SPEC2_001 | happy_path | Funcional, Regresión |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Contrato de solo lectura del servidor. |
| Visual / Usabilidad | No aplica | Sin interfaz. |
| Integración API | No aplica | La lista de tools no consulta sistemas externos. |
| Integración BBDD | No aplica | No hay persistencia en esta spec. |
| Performance | No aplica | Sin umbral definido en Discovery. |
| Regresión | Requerido | Se amplía `TestRegisterToolsReadOnly` sobre tools existentes. |
| Smoke | No aplica | Cubierto por SPEC-1. |
| Concurrencia | No aplica | Sin estado compartido propio. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local | Requerido local | Disponible | Servidor iniciado |
| Regresión | Local | Requerido local | Disponible | Suite vigente |

---

## Habilitación SPEC (sin duplicar cierre GLOBAL)

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global v1 |
| AC locales cubiertos por escenarios planificados | ✅ | §2 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
