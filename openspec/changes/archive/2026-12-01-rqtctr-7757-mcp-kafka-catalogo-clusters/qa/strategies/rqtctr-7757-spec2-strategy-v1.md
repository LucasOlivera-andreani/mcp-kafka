# Test Strategy — SPEC-2: kafka-connectivity

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7757 — MCP Kafka: catálogo de clusters |
| Spec | SPEC-2 — kafka-connectivity |
| Nivel | SPEC |
| Versión de spec referenciada | v1 (delta MODIFIED) |
| Estado de resolución | Resuelto totalmente |
| Estado de habilitación | Habilitada |

Archivo `rqtctr-7757-spec2-strategy-v1.md`. Composición vigente: Strategy Global v1.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| — | — | — | Ninguno con impacto vigente sobre esta spec. | Todo el alcance. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Usa clusters con y sin TLS. | Stdio |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-2-AC1 | ES_SPEC2_001 | happy_path | TLS con CA del sistema o de prueba |
| SPEC-2-AC2 | ES_SPEC2_002 | alternativo | Entrada sin TLS |
| SPEC-2-AC3 | ES_SPEC2_003 | negativo | Certificado no confiable |
| SPEC-2-AC4 | ES_SPEC2_004 | negativo | Flags retirados rechazados |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| ES_SPEC2_001 | happy_path | Funcional, Integración API |
| ES_SPEC2_002 | alternativo | Funcional, Regresión |
| ES_SPEC2_003 | negativo | Funcional, Integración API |
| ES_SPEC2_004 | negativo | Funcional, Regresión |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Conexión por entrada del catálogo. |
| Visual / Usabilidad | No aplica | Sin interfaz. |
| Integración API | Requerido | Handshake real con el broker local. |
| Integración BBDD | No aplica | No hay persistencia en esta spec. |
| Performance | No aplica | Sin umbral definido en Discovery. |
| Regresión | Requerido | Se retiran flags existentes. |
| Smoke | Recomendado | Conexión al cluster `test` real. |
| Concurrencia | No aplica | Sin estado compartido propio; se cubre en SPEC-1. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka y listener TLS | Requerido local | Disponible | CA de prueba y CA distinto |
| Integración API | Local con Kafka y listener TLS | Requerido local | Disponible | Broker `ssl://localhost:9093` |
| Regresión | Local con Kafka | Requerido local | Disponible | Invocación con flags retirados |
| Smoke | Cluster `test` real | Opcional | Pendiente de provisión | Acceso del usuario |

---

## Habilitación SPEC (sin duplicar cierre GLOBAL)

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global v1 |
| AC locales cubiertos por escenarios planificados | ✅ | §2 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
