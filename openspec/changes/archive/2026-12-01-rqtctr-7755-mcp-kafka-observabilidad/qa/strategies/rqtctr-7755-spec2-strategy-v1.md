# Test Strategy — SPEC-2: kafka-consumer-lag

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7755 — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio |
| Spec | SPEC-2 — `kafka-consumer-lag` |
| Nivel | SPEC |
| Versión de spec referenciada | delta spec v1 (`specs/kafka-consumer-lag/spec.md`) |
| Estado de resolución | Resuelto totalmente |
| Estado de habilitación | Habilitada |

Referencia global: `rqtctr-7755-strategy-global-v1.md`.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| — | — | Ninguno | Ninguna | Todo el alcance. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Cliente MCP | Consulta lag y grupos. | Lectura. |
| Consumidor de prueba | Mantiene un grupo con offsets confirmados. | Kafka local. |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-2-AC1 | Grupo con lag | happy_path | Lag por partición y total. |
| SPEC-2-AC2 | Filtro por topic | alternativo | Grupo con ≥2 topics. |
| SPEC-2-AC3 | Grupo inexistente | negativo | Mensaje claro. |
| SPEC-2-AC4 | Grupo sin offsets confirmados | alternativo | No inventar lag (transición de estados). |
| SPEC-2-AC5 | Listado de grupos | happy_path | Estado de cada grupo. |
| SPEC-2-AC6 | Broker inaccesible | negativo | Error dentro del timeout. |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| SPEC-2-AC1, AC5 | happy_path | Funcional, Integración API, Smoke, Regresión |
| SPEC-2-AC2, AC4 | alternativo | Funcional, Integración API |
| SPEC-2-AC3, AC6 | negativo | Funcional, Integración API |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Cálculo y estados del lag. |
| Visual / Usabilidad | No aplica | Sin interfaz de usuario. |
| Integración API | Requerido | Se valida contra Kafka real. |
| Integración BBDD | No aplica | Sin base de datos propia. |
| Performance | No aplica | Consulta de metadatos; sin requisito de carga ni umbral definido. |
| Regresión | Recomendado | Estabilidad del cálculo tras cambios. |
| Smoke | Recomendado | Verificación rápida en QA. |
| Concurrencia | No aplica | Operación de solo consulta sin estado compartido propio. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka | Requerido local | Disponible | Grupo con offsets confirmados y producción posterior para generar lag conocido. |
| Integración API | Local con Kafka | Requerido local | Disponible | Idem; un grupo sin offsets y un id inexistente. |
| Regresión | Local con Kafka | Requerido local | Disponible | Mismos datos. |
| Smoke | Cluster QA | Opcional (QA) | Pendiente de provisión | Grupo existente en QA. |

---

## Habilitación SPEC

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global |
| AC locales cubiertos por escenarios planificados | ✅ | §2 / scenarios-spec |
| Pendientes aceptados con restricción registrada | ✅ | No hay pendientes para esta spec |
