# Test Strategy — SPEC-4: kafka-connectivity

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7755 — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio |
| Spec | SPEC-4 — `kafka-connectivity` |
| Nivel | SPEC |
| Versión de spec referenciada | delta spec v1 (`specs/kafka-connectivity/spec.md`) |
| Estado de resolución | Parcialmente resuelto |
| Estado de habilitación | Habilitada con observaciones |

Referencia global: `rqtctr-7755-strategy-global-v1.md`.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| DISC-02 | B-TEC | SPEC-4-AC1, AC3 | Mecanismo SASL, entrega del CA y broker TLS de prueba sin confirmar. | TLS contra un broker local de test con certificado de prueba; SASL real queda pendiente. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Cliente MCP | Lista tools, lista y describe topics. | Lectura. |
| Operador | Configura brokers, TLS y SASL por flags. | Línea de comandos del servidor. |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-4-AC1 | Conexión TLS | happy_path | `ssl://` con CA de prueba. |
| SPEC-4-AC2 | Conexión sin TLS con flags actuales | alternativo | Compatibilidad hacia atrás. |
| SPEC-4-AC3 | Certificado no confiable | negativo | CA distinto al del broker. |
| SPEC-4-AC4 | Lista de tools de solo lectura | happy_path | Ausencia de las 4 tools retiradas. |
| SPEC-4-AC5 | Numeración de `list_topics` | happy_path | Tres topics (1, 2, 3) y un topic (borde). |
| SPEC-4-AC6 | Topic inexistente | negativo | Mensaje claro. |
| SPEC-4-AC7 | Broker caído | negativo | Error dentro del tiempo límite. |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| SPEC-4-AC1, AC4, AC5 | happy_path | Funcional, Integración API, Smoke, Regresión |
| SPEC-4-AC2 | alternativo | Funcional, Regresión |
| SPEC-4-AC3, AC6, AC7 | negativo | Funcional, Integración API |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Conexión, tools expuestas y errores. |
| Visual / Usabilidad | No aplica | Sin interfaz de usuario. |
| Integración API | Requerido | Handshake TLS real contra el broker local. |
| Integración BBDD | No aplica | Sin base de datos propia. |
| Performance | No aplica | Sin requisito de carga en conexión ni topics. |
| Regresión | Requerido | Compatibilidad con flags actuales y retiro de tools. |
| Smoke | Recomendado | Conexión TLS en QA. |
| Concurrencia | No aplica | Sin estado compartido; la concurrencia de lectura está en SPEC-1. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka | Requerido local | Disponible | Kafka local sin TLS y con 1 y 3 topics. |
| Integración API | Local con Kafka y Kafka local con TLS | Requerido local | Pendiente de provisión (listener TLS) | Certificado y CA de prueba; un CA no coincidente. |
| Regresión | Local con Kafka | Requerido local | Disponible | Flags actuales de brokers. |
| Smoke | Cluster QA (AMQ Streams) | Opcional (QA) | Pendiente de provisión | Mecanismo SASL y CA reales (DISC-02). |

---

## Habilitación SPEC

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ (DISC-02 aceptado) | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global |
| AC locales cubiertos por escenarios planificados | ✅ | §2 / scenarios-spec |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
