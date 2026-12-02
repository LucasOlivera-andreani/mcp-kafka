# Discovery

## Contexto consultado

### Skills corporativas consultadas vía MCP `atlas`

| Skill | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|
| calidad | no disponible | ninguno | PENDIENTE: el MCP `atlas` no respondió (error de conexión, probable falta de VPN). Sin versión inventada. |
| seguridad | no disponible | ninguno | PENDIENTE: ídem. |

### Aplicaciones y diseños existentes (MCP `overmind`)

| Aplicación / capability | Propósito | Cómo está diseñada | ¿Se relaciona con el pedido? |
|---|---|---|---|
| mcp-kafka (este repositorio) | Servidor MCP de solo lectura sobre Kafka y Apicurio | `kafka/avro.go` ya consulta `GET /schemas/ids/{id}` en el registry (API ccompat, sin autenticación, timeout 10 s, tope de tamaño de respuesta); catálogo de clusters con `cluster` obligatorio (RQTCTR-7757) | Sí: es la base sobre la que se agregan las tools |

`overmind` no respondió (error de conexión). Por indicación del usuario ("este proyecto no tiene nada en overmind, avanzá con lo que ya conocés") no se consultó; el contexto proviene del repositorio.

### Specs vigentes relacionadas

| Spec | Qué cubre hoy |
|---|---|
| avro-schema-decoding | Decodificación de mensajes Avro con el schema del registry por id |
| cluster-catalog | Catálogo de clusters con nombre y parámetro `cluster` obligatorio |
| kafka-connectivity | Conexión TLS/SASL y herramientas expuestas, solo lectura |
| kafka-message-reading | Lectura, búsqueda y espera de mensajes |
| kafka-consumer-lag | Lag y grupos de consumidores |

### ¿La necesidad ya está cubierta?

**EXISTE PARCIALMENTE.** El MCP usa el registry solo de forma indirecta: decodifica mensajes y devuelve el `schema_id`. Falta consultar el registry directamente (subjects, esquema por topic, versiones, esquema por id, compatibilidad).

## Problema

Cuando falla la serialización o deserialización, el cliente suele dar un error vago ("error de serialización", "el id N no existe", "no se puede deserializar"). Hoy un agente que use el MCP no puede ver qué esquema ni qué versión tiene un topic, ni verificar si un id existe en el registry del cluster ni si un esquema candidato es compatible. El diagnóstico se hace a mano contra Apicurio.

## Alcance

### Incluido

- `list_subjects`: subjects del registry del cluster, con filtro opcional `topic` (devuelve los subjects que contienen el nombre del topic).
- `get_schema`: por `topic` o `subject`; con `topic` usa `<topic>-value` y, opcionalmente, `<topic>-key`. Devuelve esquema, versión y `schema_id`. Versión opcional (por defecto la última).
- `list_schema_versions`: versiones de un subject.
- `get_schema_by_id`: esquema por id; si no existe, error claro que nombra el cluster.
- `check_schema_compatibility`: subject y esquema candidato (texto JSON); devuelve compatible o no, versión de referencia y mensajes de incompatibilidad cuando el registry los entrega.
- `get_compatibility_config`: nivel de compatibilidad global y del subject.
- `cluster` obligatorio en todas; solo lectura; solo Avro.
- Errores del registry textuales, con 404 de subject, versión o id traducidos a mensajes en español que nombran el cluster; error explícito si el cluster no tiene registry configurado.
- Reutiliza el cliente HTTP de `avro.go` (timeout y tope de tamaño) y el pool por cluster.

### Excluido

- Escribir o registrar esquemas, borrar subjects, cambiar la compatibilidad.
- JSON Schema y Protobuf.
- Tool de diagnóstico `diagnose_topic_schema` (posible cambio posterior).
- Autenticación contra Apicurio.
- Cambios en las tools existentes de Kafka.

## Uso de ux-designer

**Clasificación:** No aplica (backend exclusivo, servidor MCP sin interfaz).

## Usuarios y roles involucrados

| Rol | Qué necesita | Cómo lo resuelve hoy |
|---|---|---|
| Desarrollador / QA que usa un agente con el MCP | Saber qué esquema y versión tiene un topic y por qué falla la (de)serialización | Consulta manual a Apicurio, fuera del agente |
| Agente de IA que usa el MCP | Piezas del registry para reconstruir el error sin adivinar | Solo ve `schema_id` y `DecodeError` en los mensajes |

## Delta respecto de features anteriores

| Capability existente | Qué cambia | Impacto en lo que ya funciona |
|---|---|---|
| avro-schema-decoding | Se agrega consulta directa al registry (nueva capability de consulta); la decodificación no cambia | Ninguno; se reutiliza el cliente HTTP |
| cluster-catalog | Las tools nuevas consumen `cluster` y el `schema_registry_url` del catálogo | Ninguno |
| kafka-connectivity | Aumenta el listado de tools expuestas (todas de solo lectura) | `TestRegisterToolsReadOnly` se amplía |

## Escenarios límite

1. Registry caído o con timeout: error claro, sin colgar el MCP.
2. Topic sin subject: mensaje que nombra el topic y el cluster.
3. Versión de subject inexistente.
4. `schema_id` inexistente en el registry del cluster elegido (causa típica: cluster equivocado).
5. Esquema candidato mal formado en `check_schema_compatibility`.
6. Respuesta del registry que excede el tamaño máximo permitido.
7. Cluster sin `schema_registry_url`.

## Criterios de éxito

- Desde el MCP se obtiene el esquema, la versión y el `schema_id` de un topic en un cluster dado.
- Dado un `schema_id` leído de un mensaje o de un error, se obtiene su esquema o un error claro de inexistencia.
- Se verifica la compatibilidad de un esquema candidato contra un subject y se consulta el nivel configurado.
- Ninguna tool modifica el registry (verificable por los métodos HTTP usados).
- Todas exigen `cluster`.

## Enfoques evaluados

| Enfoque | A favor | En contra | ¿Elegido? |
|---|---|---|---|
| A. Tools finas, una por endpoint ccompat | Simple, predecible, reutiliza `avro.go`; base de cualquier diagnóstico | El agente encadena 3 o 4 llamadas | Sí |
| B. Una sola tool `diagnose_topic_schema` | Responde "por qué falla" de una vez | Mezcla Kafka y registry en una caja negra; no sirve para consultas puntuales | No |
| C. A más B | Cubre ambos usos | Más superficie por especificar y probar; cambio más largo | No (B queda como cambio posterior) |

## Trazabilidad del brainstorming

| # | Pregunta | Respuesta del usuario |
|---|---|---|
| 1 | ¿Cuándo falla la serialización: error al registrar o consumer que no decodifica? | "No te tiene que importar eso": el error es vago (serialización/deserialización, a veces "el id N no existe" o "no se puede deserializar") |
| 2 | ¿Solo Avro o también JSON Schema/Protobuf? | Solo Avro |
| 3 | ¿Enfoque A, B o C? | A |
| 4 | ¿Se confirma el diseño propuesto (tools, errores, exclusiones, escenarios)? | "okey" |
| 5 | Previo: ¿el MCP puede responder esquema y versión de un topic? | No; hoy solo decodifica Avro por id (origen del pedido) |

## Análisis QA y hallazgos

Análisis realizado con el recurso `qa-discovery-analysis.md` (partición de equivalencia sobre subject/versión/id, valores límite en versión e id, error guessing sobre la API del registry). Hubo limitaciones de contexto corporativo: `overmind` y `atlas` no respondieron.

| finding_id | Clasificación | Prioridad | Bloqueante | Requisito / AC / flujo afectado | Revisión de referencia | Descripción | Propuesta | Estado | Decisión del usuario |
|---|---|---|---|---|---|---|---|---|---|
| DISC-01 | RIESGO | Media | No | `check_schema_compatibility`, `get_compatibility_config` | RQTCTR-7759 (2026-12-02T07:38:24.910-0300) | El comportamiento real de los endpoints `/compatibility` y `/config` de la API ccompat de Apicurio (v6 en el cluster, otra versión local) no está verificado | Probar en Apicurio local y, si se puede, en `test`; priorizar `error_guessing` sobre estos endpoints en Proposal | Abierto | Aceptado (usuario, "okey") |
| DISC-02 | RIESGO | Baja | No | Contexto corporativo | RQTCTR-7759 (2026-12-02T07:38:24.910-0300) | `overmind` y `atlas` no respondieron; no se consultaron skills `calidad`/`seguridad` ni el conocimiento corporativo | Reintentar con VPN en fases posteriores si es necesario | Abierto | Aceptado (usuario indicó avanzar sin overmind) |
| DISC-03 | NB-PARCIAL | Baja | No | `list_subjects` con filtro `topic` | RQTCTR-7759 (2026-12-02T07:38:24.910-0300) | El filtro "contiene el nombre del topic" puede traer falsos positivos (topics con prefijo común) | Documentarlo en la descripción de la tool; el agente interpreta | Abierto | Aceptado (usuario, "okey") |

## Restricciones vigentes para Proposal

| finding_id | Alcance afectado | Restricción | Actividad que puede continuar | Condición para levantar la restricción | Revisión de referencia |
|---|---|---|---|---|---|
| DISC-01 | `check_schema_compatibility`, `get_compatibility_config` | La conformidad con Apicurio real no está confirmada; las pruebas deben cubrirla con error guessing | Planificación e implementación con registry local | Verificación contra Apicurio real | RQTCTR-7759 (2026-12-02T07:38:24.910-0300) |

## Aprobación y cierre de Discovery

- [x] El usuario revisó y aprobó el alcance y las definiciones disponibles.
- [x] Se realizó el análisis QA y se clasificaron los hallazgos.
- [x] Los hallazgos abiertos tienen una decisión explícita: resolver antes de avanzar o avanzar con pendiente aceptado.
- [x] Las restricciones de los pendientes aceptados están identificadas.
- [x] No quedan hallazgos sin decisión.

**Resultado del cierre:**
- HABILITADO_CON_PENDIENTES_ACEPTADOS

**Decisión del usuario:** avanzar con las definiciones presentadas ("okey") y sin consultar `overmind`. Pendientes aceptados: DISC-01, DISC-02 y DISC-03.

**Fecha:** 2026-12-02

**Referencias funcionales vigentes:** HU RQTCTR-7759 y specs vigentes del repositorio.

| Referencia | Fuente | Revisión (fecha `updated` en Jira) |
|---|---|---|
| RQTCTR-7759 | Jira vía MCP `atlassian` | 2026-12-02T07:38:24.910-0300 |
| avro-schema-decoding, cluster-catalog, kafka-connectivity | `openspec/specs` locales | no aplica |

Un cierre condicionado permite continuar a Proposal, pero no autoriza automáticamente las ejecuciones afectadas por hallazgos bloqueantes.

## Supuestos no confirmados

| Supuesto | Impacto | Decisión |
|---|---|---|
| Los registries de los clusters de la compañía no requieren autenticación (igual que hoy) | Medio: si la requieren, las tools fallarían | Aceptado; fuera del alcance (autenticación excluida) |
| Los subjects usan la convención `<topic>-value` / `<topic>-key` en la mayoría de los topics | Bajo: `list_subjects` con filtro cubre otras variantes | Aceptado |
