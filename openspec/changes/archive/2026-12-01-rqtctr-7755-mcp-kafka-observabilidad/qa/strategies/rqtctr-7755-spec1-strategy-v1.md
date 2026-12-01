# Test Strategy — SPEC-1: kafka-message-reading

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7755 — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio |
| Spec | SPEC-1 — `kafka-message-reading` |
| Nivel | SPEC |
| Versión de spec referenciada | delta spec v1 (`specs/kafka-message-reading/spec.md`) |
| Estado de resolución | Parcialmente resuelto |
| Estado de habilitación | Habilitada con observaciones |

Referencia global: `rqtctr-7755-strategy-global-v1.md`.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| DISC-05 | RIESGO | Todos los AC (payloads) | No usar payloads reales de producción sin revisión de Ciberseguridad. | Todo con datos sintéticos locales. |
| DISC-06 | RIESGO | Performance de búsqueda (NFR-S01 no formal) | Sin umbral; solo línea base. | Medición sin criterio de aprobación. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Cliente MCP | Invoca `read_messages`, `search_messages` y `wait_for_message`. | Lectura. |
| Productor de prueba | Publica mensajes que luego se leen. | Escritura en el Kafka local de test. |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-1-AC1 | Lectura exitosa por offset | happy_path | Verificar además offsets de grupos sin cambio. |
| SPEC-1-AC2 | Offset o partición inexistente | negativo | Valores límite: offset inicial−1, partición inexistente. |
| SPEC-1-AC3 | Topic vacío o rango sin mensajes | alternativo | Partición vacía y offset en el final. |
| SPEC-1-AC4 | Key encontrada en varias particiones | happy_path | Coincidencias en ≥2 particiones. |
| SPEC-1-AC5 | Key inexistente | negativo | Verifica `truncated`. |
| SPEC-1-AC6 | Filtro "contiene" | happy_path | Mayúsculas/minúsculas. |
| SPEC-1-AC7 | Filtro "no contiene" | alternativo | Excluye no decodificados y tombstones. |
| SPEC-1-AC8 | Búsqueda completa | happy_path | `truncated: false`. |
| SPEC-1-AC9 | Corte por timeout o cantidad | alternativo | Límite de resultados y timeout bajo. |
| SPEC-1-AC10 | Cancelación de la solicitud | negativo | Liberación de lecturas. |
| SPEC-1-AC11 | Verificación dentro del plazo | happy_path | Publicación durante la espera. |
| SPEC-1-AC12 | Timeout sin publicación | negativo | Sin error de infraestructura. |
| SPEC-1-AC13 | Timeout mayor al máximo | alternativo | Valor efectivo informado. |
| SPEC-1-AC14 | Value no Avro o tombstone | alternativo | Texto y nulo. |
| NFR-S01 | Línea base de rendimiento de búsqueda | no_funcional | Sin supuesto de Discovery que defina umbral (DISC-06); sin aprobación formal. |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| SPEC-1-AC1, AC4 | happy_path | Funcional, Integración API, Smoke, Regresión |
| SPEC-1-AC2, AC5, AC12 | negativo | Funcional, Integración API |
| SPEC-1-AC3, AC7, AC9, AC13, AC14 | alternativo | Funcional, Integración API |
| SPEC-1-AC6, AC8, AC11 | happy_path | Funcional, Integración API, Regresión |
| SPEC-1-AC10 | negativo | Funcional, Concurrencia |
| NFR-S01 | no_funcional | Performance |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Comportamiento observable de cada tool. |
| Visual / Usabilidad | No aplica | Servidor por stdio sin interfaz de usuario. |
| Integración API | Requerido | Las tools MCP son el contrato; se prueba contra Kafka real local. |
| Integración BBDD | No aplica | No hay base de datos propia; Kafka se cubre en Integración API. |
| Performance | Recomendado | Velocidad es motivo de la elección tecnológica; requiere volumen real (DISC-06). |
| Regresión | Requerido | Reemplaza `consume_messages`; debe asegurarse la no alteración de offsets. |
| Smoke | Recomendado | Verificación rápida tras despliegue en QA. |
| Concurrencia | Requerido | Lectura paralela por partición y cancelación; se simula en local. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka | Requerido local | Disponible | Topic de ≥3 particiones con mensajes de texto, vacíos y tombstones. |
| Integración API | Local con Kafka | Requerido local | Disponible | Idem; Apicurio local para valores Avro. |
| Regresión | Local con Kafka | Requerido local | Disponible | Grupo de consumo con offsets confirmados conocidos. |
| Concurrencia | Local con Kafka | Requerido local | Disponible | Topic con ≥3 particiones y volumen que permita cancelar a mitad. |
| Smoke | Cluster QA (AMQ Streams) | Opcional (QA) | Pendiente de provisión | Topic de QA acordado con el equipo. |
| Performance | Cluster QA (AMQ Streams) | Opcional (QA) | Pendiente de provisión | Topic con volumen real (cientos de miles de registros). |

## §3b — Detalle de Performance

| AC / escenario local | Métrica objetivo | Condiciones de medición | Observaciones |
|---|---|---|---|
| NFR-S01 | Línea base sin umbral propuesto, no hay supuesto de Discovery que lo respalde | Registros/segundo y tiempo total sobre un topic de volumen real | Pendiente de meta (DISC-06). |

---

## Habilitación SPEC

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global |
| AC locales cubiertos por escenarios planificados | ✅ | §2 / scenarios-spec |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
