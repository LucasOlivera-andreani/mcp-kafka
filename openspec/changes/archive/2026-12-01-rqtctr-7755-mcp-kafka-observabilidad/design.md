# Design

## Context

Estado actual: servidor MCP por stdio en Go 1.24 (`metoro-io/mcp-golang`), cliente Sarama, seis tools, `consume_messages` con grupo persistente y auto-commit. Sin tests ni specs. Motivación en proposal.md (Why); requisitos en `specs/`.

Restricciones: stdout está reservado al protocolo MCP (los logs van a stderr); lectura exclusivamente; registries sin autenticación y accesibles desde la máquina del dev; Avro con estándar Confluent contra Apicurio.

| Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Decisión / pendiente |
|---|---|---|---|
| `seguridad` | No informada (sin resultados) | Ninguno | Skill aún no disponible; controles corporativos PENDIENTES (ver proposal.md). |
| `calidad` | No informada (sin resultados) | Ninguno | Skill aún no disponible; umbrales PENDIENTES. |
| Arquitectura | — | Ninguno | No hay skill para este stack (Go sin template corporativo). |

## Goals / Non-Goals

**Goals:**
- Búsqueda rápida: lectura paralela por partición, cancelable y acotada por tiempo.
- Ninguna tool altera offsets ni datos del cluster.
- Código de escritura conservado, migrado y desconectado del registro de tools.

**Non-Goals:**
- Enmascarado de datos, autenticación contra el registry, serialización Avro, despliegue.

## Decisions

1. **franz-go + `kadm` en lugar de Sarama (enfoque B de Discovery).** Admin, producer y consumer sobre un único cliente. `kadm` resuelve lag y offsets finales/confirmados. Alternativas descartadas: seguir en Sarama (lag manual, más lento) e híbrido (doble configuración).
2. **Lectura sin grupo.** Se consume con asignación directa de partición y offset (`ConsumePartitions`), sin `ConsumerGroup` ni commit. Garantiza que consultar no mueve offsets (spec `kafka-message-reading`).
3. **Búsqueda por partición en paralelo.** Una goroutine por partición, con `context` de timeout y cancelación del request MCP; se recorre de `startOffset` (por defecto el inicio) al offset final capturado al comenzar. Se agrega con un tope de resultados; al cortar se informa `truncated` y el último offset por partición. No hay tope fijo de registros (decisión del usuario, DISC-01); el límite es el timeout (default 30 s, configurable por flag) y la cantidad de resultados (default 100, máximo 1000, decisión del analista).
4. **Verificación de publicación.** Captura los offsets finales al invocar (o usa offset/timestamp dado) y consume nuevos registros de todas las particiones hasta el timeout, con un máximo configurable por flag. Devuelve todas las coincidencias por key.
5. **Filtro por contenido.** Subcadena sensible a mayúsculas sobre el texto o el JSON decodificado; "no contiene" excluye mensajes no decodificados y tombstones (S-08).
6. **Decodificación Avro con puerto `SchemaResolver`.** Implementación HTTP contra la API compatible con Confluent del Apicurio (`--schema-registry-url`; la ruta v6/v7 se valida contra el Apicurio de test, DISC-03), caché por id durante la vida del proceso y degradación a "value sin decodificar + error" (spec `avro-schema-decoding`). Librería Avro: `hamba/avro`.
7. **TLS y SASL.** El esquema `ssl://` en los brokers activa TLS; SASL PLAIN y SCRAM configurables y CA por flag (`--tls-ca-file`). Mecanismos y broker de prueba pendientes (DISC-02); se diseñan configurables.
8. **Tools de solo lectura.** `main.go` registra: `list_topics`, `describe_topic`, `list_consumer_groups`, `get_consumer_lag`, `read_messages`, `search_messages`, `wait_for_message`. Las tools de escritura y `consume_messages` no se registran, pero su implementación permanece migrada a franz-go en `kafka/` con un test que verifica la ausencia de registro.
9. **Salidas.** Las tools nuevas devuelven JSON; `list_topics` y `describe_topic` conservan texto con numeración corregida (S-06).
10. **Pruebas.** Tests unitarios con fakes del cliente y del resolver; tests de integración contra Kafka y Apicurio del `docker-compose` (nuevo servicio Apicurio).

## Risks / Trade-offs

- Búsqueda sobre topics enormes es lenta o costosa → timeout, límite de resultados, rango opcional por partición/offset y `truncated`.
- La ruta ccompat de Apicurio podría diferir (DISC-03) → configurable y validada contra el registry de test.
- Reescritura de admin/producer/consumer puede introducir regresiones → tests por tool y por código desactivado.
- Retirar `consume_messages` rompe clientes que dependan de él (**BREAKING**) → documentado en el README.
- Payloads sensibles expuestos (DISC-05) → pendiente aceptado; usar solo con ambientes autorizados.

## Alineación con el template de arquitectura

| | |
|---|---|
| Aplicación | `mcp-kafka` (no registrada en Overmind) |
| Template corporativo (de `overmind`) | No disponible (la aplicación no consta) |
| Estándar que implementa, y su estado | No aplicable |
| Skill de arquitectura aplicada | Ninguna (no hay skill para este stack) |
| Desvíos respecto del template | Se mantiene Go en lugar del `platform-mcp-server` .NET habitual |
| Justificación de cada desvío | Decisión del usuario en Discovery: velocidad de procesamiento en las búsquedas. |

## Seguridad

**Catálogo de referencia:** skill `seguridad` aún no disponible; catálogo y controles corporativos PENDIENTES.

### Controles que este cambio toca

| Control | Cómo se resuelve en este cambio |
|---|---|
| Mínimo privilegio | Solo se registran tools de lectura; las de escritura quedan desconectadas del servidor. |
| Cifrado en tránsito | TLS con `ssl://` y CA configurable hacia Kafka. |
| Credenciales | SASL por flags de ejecución; nunca se registran en logs. |
| Validación de entrada | Se valida topic, partición, offsets, límites y timeouts antes de consultar; se aplican topes máximos. |
| Disponibilidad | Timeouts, límite de resultados y cancelación por contexto en toda lectura. |

### Controles del catálogo que NO aplican, y por qué

| Control | Por qué no aplica |
|---|---|
| Autenticación contra Apicurio | Los registries no están securizados (decisión de Discovery). |
| Enmascarado de payload | Excluido del alcance; riesgo DISC-05 aceptado. |

**Declaración de cierre:** PENDIENTE (catálogo `seguridad` no disponible).

### Amenazas consideradas

| Amenaza | Vector | Mitigación |
|---|---|---|
| Exposición de datos sensibles | Lectura de payloads en QA/producción | Pendiente de revisión con Ciberseguridad (DISC-05); solo lectura. |
| Agotamiento de recursos | Búsqueda sobre un topic enorme | Timeout, límite de resultados y cancelación. |
| Alteración del cluster | Uso de tools de escritura | No se registran. |
| Man-in-the-middle | Conexión sin TLS | TLS soportado y verificación contra CA. |

## Observabilidad

### Qué se instrumenta en este cambio

Logs estructurados (zap) a stderr; no hay métricas ni trazas externas porque el servidor corre por stdio.

| Señal | Nombre concreto | Para qué sirve |
|---|---|---|
| Log info | `tool.invoked` (campos: `tool`, `topic`, `duration_ms`, `result_count`, `truncated`) | Ver qué tool se ejecutó, cuánto tardó y si se cortó. |
| Log warn | `schema.decode_failed` (campos: `schema_id`, `error`) | Detectar fallas de Apicurio o schemas desconocidos. |
| Log error | `kafka.connect_failed` (campos: `brokers`, `tls`, `error`) | Diagnosticar conectividad, TLS o SASL. |
| Log info | `search.partition_done` (campos: `partition`, `scanned`, `last_offset`) | Ver el avance y los cortes por partición. |

### Diagnóstico de una falla en producción

1. Revisar stderr del proceso MCP: buscar `kafka.connect_failed`; si existe, validar brokers, `ssl://`, CA y credenciales SASL.
2. Si las tools responden pero los values aparecen sin decodificar, buscar `schema.decode_failed`: confirmar `--schema-registry-url` y el schema id en Apicurio.
3. Si una búsqueda devuelve poco o `truncated: true`, revisar `tool.invoked` (`duration_ms`) y `search.partition_done` para ver qué partición no completó; ampliar el timeout o acotar rango.
4. Si el lag parece incorrecto, comparar con AKHQ para el mismo grupo y topic.

## UX/UI

No aplica — sin superficie de usuario.
