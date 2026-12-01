# Discovery

## Contexto consultado

### Skills corporativas consultadas vía MCP `atlas`

| Skill | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|
| `seguridad` | No informada (`skills_list` respondió sin resultados) | Ninguno | Skill aún no disponible. Sus insumos quedan PENDIENTES; no bloquea la fase. |
| `calidad` | No informada (`skills_list` respondió sin resultados) | Ninguno | Skill aún no disponible. Sus insumos quedan PENDIENTES; no bloquea la fase. |
| `ux-designer` | No consultada | Ninguno | No aplica: el cambio es exclusivamente backend (servidor MCP por stdio). |

### Aplicaciones y diseños existentes (MCP `overmind`)

| Aplicación / capability | Propósito | Cómo está diseñada | ¿Se relaciona con el pedido? |
|---|---|---|---|
| `mcp-kafka` (este repo, fork de `kanapuli/mcp-kafka`) | Servidor MCP por stdio con operaciones Kafka (crear/listar/describir/borrar topics, producir y consumir). | Go 1.24, `metoro-io/mcp-golang`, cliente Sarama. Seis tools registradas en `main.go`. `consume_messages` usa un grupo de consumo persistente con auto-commit de offsets. SASL_PLAINTEXT o PLAINTEXT únicamente. Sin tests ni specs. | Sí: es el objeto del cambio. |
| Apps `platform-mcp-server` (`audiencias-mcp`, `mcp-push`, `apidocs-mcp`, `mcp-manager`, entre otras) | MCP corporativos. | .NET sobre el template `platform-mcp-server`. | Referencia de estándar. El usuario decidió seguir en Go (ver trazabilidad). |
| Documentación `Apicurio Registry` (`github/architecture-it/docs/docs/Kafka/apicurio.md`) | Schema Registry de AMQ Streams. | Los schemas se publican cuando el producer publica el evento; compatibilidad configurable por schema. | Sí: fuente de los schemas a decodificar. |
| Documentación `Schema Registry` (`.../Kafka/schema.md`) | Formato de eventos. | Avro con IDL; el consumidor resuelve el schema por el identificador recibido. | Sí. |
| Documentación `AKHQ vs Kafka-UI` (`.../research/akhq.md`) | Comparativa de herramientas de observación. | AKHQ permite validar topics, mensajes, offsets y consumer groups. | Sí: es la referencia de uso actual. |
| Perfiles de apps (`trazas`, `pedido-ypf-recibido-worker`) | Dependencias de despliegue. | Hay un Apicurio por ambiente (`test`, `qa`, `prod`) junto a Kafka en `amq-streams-<ambiente>`. | Sí: URLs por ambiente. |

### Specs vigentes relacionadas

Sin specs relacionadas (`openspec list --specs`: "No specs found").

| Spec | Qué cubre hoy |
|---|---|
| — | — |

### ¿La necesidad ya está cubierta?

**EXISTE PARCIALMENTE.** El MCP ya lista y describe topics. Faltan consumer lag, lectura y búsqueda de mensajes sin alterar offsets, decodificación Avro con Apicurio y conectividad TLS. Además, el consumo actual muta el estado del grupo de consumo.

## Problema

Para revisar un flujo Kafka (¿se publicó el mensaje?, ¿cómo vienen los consumidores?, ¿tienen lag?, ¿qué mensaje hay en un topic?) hoy se usa una herramienta externa como AKHQ. El MCP de Kafka no permite hacerlo: no informa lag, su lectura depende de un grupo persistente que avanza offsets, no encuentra mensajes por key, offset o contenido, y no decodifica los mensajes Avro de Apicurio. Eso impide que Harness AI verifique flujos asíncronos con datos estructurados.

## Alcance

### Incluido

- Servidor MCP exclusivamente de **solo lectura**.
- Migración del cliente de Sarama a **franz-go** (admin, producer y consumer).
- Consumer lag: por grupo de consumo, topic y partición, con total.
- Lectura de mensajes por topic, partición y offset (acceso directo) sin grupo de consumo ni commit de offsets.
- Búsqueda de mensajes por key y por contenido del payload (contiene / no contiene) dentro de un rango acotado, con lectura paralela por partición.
- Espera y verificación de publicación de un mensaje (correlación por key) con timeout y punto de inicio explícito.
- Decodificación Avro con el estándar Confluent contra Apicurio (API compatible), sin autenticación.
- Detección de formato: mensajes sin el byte mágico se devuelven como texto.
- Respuestas JSON estructuradas (topic, partición, offset, key, value, headers, timestamp).
- Conectividad SASL_SSL/TLS.
- Corrección de la numeración de `list_topics`.
- Tests automatizados y un entorno de prueba (Kafka y Apicurio) en el `docker-compose`.
- Documentación del README.

### Excluido

- Operaciones de escritura habilitadas: `create_topic`, `delete_topic` y `produce_message` se **deshabilitan** (no se registran como tools). Su código se conserva y se migra a franz-go.
- Autenticación contra Apicurio (no está securizado).
- Registro, evolución o validación de compatibilidad de schemas.
- Serialización o escritura de mensajes Avro.
- Enmascarado de datos sensibles del payload.
- Reescritura del MCP en .NET (`platform-mcp-server`).
- Despliegue en producción y publicación del binario.

## Uso de ux-designer

**Clasificación:** No aplica (cambio exclusivamente backend: servidor MCP por stdio, sin UI).

## Usuarios y roles involucrados

| Rol | Qué necesita | Cómo lo resuelve hoy |
|---|---|---|
| Agente Harness AI y asistentes MCP | Consultar el estado de Kafka con datos estructurados. | `mcp-kafka` actual, con respuestas de texto y consumo que altera offsets. |
| QA | Verificar que un evento se publicó y cómo lo consumen. | AKHQ o consola Kafka, de forma manual. |
| Desarrolladores | Revisar mensajes, offsets y lag. | AKHQ o herramientas de consola. |

## Delta respecto de features anteriores

Capacidad existente sin specs en OpenSpec.

| Capability existente | Qué cambia | Impacto en lo que ya funciona |
|---|---|---|
| `list_topics`, `describe_topic` | Se mantienen y se migran a franz-go; se corrige la numeración. | Misma funcionalidad, respuesta corregida. |
| `consume_messages` | Se reemplaza por lectura y búsqueda sin grupo ni commit. | El comportamiento actual (grupo persistente) deja de exponerse. |
| `create_topic`, `delete_topic`, `produce_message` | Se deshabilitan; el código se conserva y se migra. | Dejan de estar disponibles para los clientes MCP. |
| Conectividad | Se agrega TLS/SASL_SSL. | Los flags actuales siguen funcionando. |
| Cliente Kafka | Sarama se reemplaza por franz-go. | Cambio interno; el contrato MCP de las tools que sobreviven se preserva. |

## Escenarios límite

1. **Offset o partición inexistente o fuera de rango** (offset purgado por retención): error claro, sin colgarse.
2. **Topic vacío o rango sin resultados:** respuesta explícita de "sin resultados" y sin demora innecesaria.
3. **Búsqueda que alcanza el tope** de mensajes o de rango: se corta y se informa que el recorrido fue parcial.
4. **Apicurio inaccesible o schema id desconocido:** el mensaje se devuelve con su valor sin decodificar y un error de decodificación, sin fallar toda la consulta.
5. **Mensaje que no es Avro** (sin byte mágico) o con value nulo (tombstone): se devuelve como texto o nulo.
6. **Grupo de consumo inexistente o sin offsets confirmados** al consultar lag: se informa el estado, no un lag inventado.
7. **Broker inaccesible o timeout:** error explícito dentro del tiempo configurado.
8. **Cancelación de la solicitud MCP** durante una búsqueda: se liberan las lecturas en curso.

## Criterios de éxito

- Las tools de lag, lectura, búsqueda y verificación de publicación están disponibles y se ejecutan contra un Kafka y un Apicurio de prueba.
- Una consulta no altera los offsets de ningún grupo de consumo.
- Un mensaje Avro publicado con el estándar Confluent se devuelve decodificado en JSON.
- `create_topic`, `delete_topic` y `produce_message` no aparecen en la lista de tools del servidor.
- Los tests automatizados pasan y cubren lag, lectura por offset, búsqueda y decodificación.
- `list_topics` numera cada topic con su número correcto.
- La conexión funciona con SASL_SSL/TLS contra un broker configurado para ello.

## Enfoques evaluados

| Enfoque | A favor | En contra | ¿Elegido? |
|---|---|---|---|
| A. Extender sobre Sarama | Sin migración; menor riesgo. | Cliente más lento y verboso; el lag se calcula a mano. | No |
| B. Migrar a franz-go | Más rápido; `kadm` calcula lag; API moderna. | Reescribe admin, producer y consumer. | **Sí** |
| C. Híbrido (Sarama más franz-go solo para búsqueda) | Velocidad donde importa. | Dos clientes y configuración duplicada. | No |

## Trazabilidad del brainstorming

| # | Pregunta | Respuesta del usuario |
|---|---|---|
| 1 | ¿Seguir extendiendo el MCP en Go o rehacerlo como `platform-mcp-server` en .NET? | Seguir en Go por la velocidad de procesamiento en las búsquedas. |
| 2 | ¿Solo lectura o conservar escrituras? | Solo lectura por ahora; no borrar el código, deshabilitar las tools. |
| 3 | ¿Por qué dato se busca un mensaje? | Por key; también por topic, offset y partición para velocidad; también por contenido del payload (contiene o no el dato). |
| 4 | ¿Todos los topics usan Avro con Apicurio? | Todos los mensajes de los productos usan Apicurio. Se consultó cómo detectarlo. |
| 5 | ¿Apicurio exige autenticación y es accesible? | El estándar es Confluent; los registries no están securizados y son accesibles desde la máquina del dev. |
| 6 | ¿A, B o C? | B (franz-go). |
| 7 | ¿Se migra también el código de las tools deshabilitadas? | Sí, se migra también. |

## Análisis QA y hallazgos

Análisis realizado con `qa-discovery-analysis.md`. Técnicas aplicadas como lente: valores límite (offsets, topes), partición de equivalencia (formato del mensaje: Avro, texto, nulo), transición de estados (grupo sin offsets) y error guessing (Apicurio y TLS como dependencias externas).

| finding_id | Clasificación | Prioridad | Bloqueante | Requisito / AC / flujo afectado | Revisión de referencia | Descripción | Propuesta | Estado | Decisión del usuario |
|---|---|---|---|---|---|---|---|---|---|
| DISC-01 | B-AMB | Alta | Sí | Búsqueda por key y por contenido | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | No hay límites definidos para la búsqueda: máximo de mensajes devueltos, rango máximo de offsets o tiempo, timeout y valor por defecto cuando no se indica rango. Sin ellos no hay resultado esperable verificable. | Defaults propuestos: 100 mensajes devueltos por defecto (máximo 1000), timeout de 30 s. Responder siempre con `truncated: true/false`. | Resuelto | El usuario indicó que la búsqueda recorra la partición completa, todo lo que pueda, sin tope fijo de registros. Criterio de corte: timeout configurable y cantidad máxima de resultados; si se corta se informa `truncated: true` y hasta qué offset se recorrió por partición. |
| DISC-02 | B-TEC | Alta | Sí | Conectividad SASL_SSL/TLS | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | No se definió el mecanismo SASL (PLAIN, SCRAM-256/512), ni cómo se proveen el CA y los certificados, ni contra qué ambiente se probará TLS. | Soportar SASL PLAIN y SCRAM más CA por flag; probar contra un broker de test. El usuario debe confirmar mecanismos y ambiente. | Pendiente aceptado | El usuario confirmó que se usa TLS y que se activa por el esquema de la URL de brokers (`ssl://host:puerto`). Siguen sin definir mecanismo SASL, entrega del CA y broker de prueba TLS. |
| DISC-03 | B-TEC | Media | Sí | Decodificación Avro / Apicurio | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | Falta confirmar la ruta de la API compatible con Confluent del Apicurio (`/apis/ccompat/v6` o `v7`), y cómo se configura la URL por ambiente (hay tres registries). | Flag `--schema-registry-url`; la ruta de compatibilidad se valida contra el Apicurio de test. | Pendiente aceptado | Avanzar con pendiente aceptado (decisión del usuario, 2026-12-01). |
| DISC-04 | B-FUNC | Media | Sí | `consume_messages` | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | El alcance no dice qué pasa con `consume_messages`, que muta offsets del grupo. | Dejarla fuera de las tools registradas y reemplazarla por lectura y búsqueda sin grupo. | Resuelto | Se aprueba la propuesta: `consume_messages` queda fuera de las tools registradas y se reemplaza por lectura y búsqueda sin grupo. |
| DISC-05 | RIESGO | Alta | No | Lectura de payloads | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | Leer payloads en QA o producción puede exponer datos sensibles sin enmascarado; la skill `seguridad` no está publicada. | Registrar como riesgo; revisar con Ciberseguridad y considerar enmascarado en una iteración futura. | Pendiente aceptado | Avanzar con pendiente aceptado (decisión del usuario, 2026-12-01). |
| DISC-06 | RIESGO | Media | No | Rendimiento de la búsqueda | HU RQTCTR-7755 (updated 2026-12-01T15:51:03) | La velocidad es la razón de elegir Go y franz-go, pero no hay umbral numérico. | Definir una meta medible (por ejemplo, registros por segundo en un topic de prueba) durante Proposal. | Pendiente aceptado | Avanzar con pendiente aceptado (decisión del usuario, 2026-12-01). |
| DISC-07 | NB-PARCIAL | Baja | No | Trazabilidad Jira | HU RQTCTR-7238 (updated 2026-12-01T09:29:23) | La subtarea RQTCTR-7755 cuelga de RQTCTR-7238, que trata sobre la integración con GitHub, no sobre Kafka. | Mover la subtarea a una HU de Kafka cuando exista. | Pendiente aceptado | Avanzar con pendiente aceptado (decisión del usuario, 2026-12-01). |

## Restricciones vigentes para Proposal

| finding_id | Alcance afectado | Restricción | Actividad que puede continuar | Condición para levantar la restricción | Revisión de referencia |
|---|---|---|---|---|---|
| DISC-02 | Conectividad SASL_SSL/TLS | No fijar mecanismo SASL ni entrega del CA como definitivos; diseñarlos configurables (PLAIN y SCRAM, CA por flag). | Resto del diseño e implementación. | El usuario confirma mecanismos, CA y broker de prueba TLS. | HU RQTCTR-7755 (2026-12-01T15:51:03) |
| DISC-03 | Decodificación Avro | No dar por confirmada la ruta ccompat (v6/v7); validarla contra el Apicurio de test. | Resto del diseño e implementación. | Prueba real contra Apicurio de test. | HU RQTCTR-7755 (2026-12-01T15:51:03) |
| DISC-05 | Lectura de payloads | Sin enmascarado en esta iteración; revisar con Ciberseguridad antes de uso en producción. | Todo el desarrollo. | Skill `seguridad` o revisión de Ciberseguridad. | HU RQTCTR-7755 (2026-12-01T15:51:03) |
| DISC-06 | Rendimiento | Definir una meta medible en Proposal. | Todo el desarrollo. | Meta numérica acordada. | HU RQTCTR-7755 (2026-12-01T15:51:03) |
| DISC-07 | Trazabilidad Jira | Ninguna técnica. | Todo. | Mover la subtarea a una HU de Kafka. | HU RQTCTR-7238 (2026-12-01T09:29:23) |

## Aprobación y cierre de Discovery

- [x] El usuario revisó y aprobó el alcance y las definiciones disponibles.
- [x] Se realizó el análisis QA y se clasificaron los hallazgos.
- [x] Los hallazgos abiertos tienen una decisión explícita: resolver antes de avanzar o avanzar con pendiente aceptado.
- [x] Las restricciones de los pendientes aceptados están identificadas.
- [x] No quedan hallazgos sin decisión.

**Resultado del cierre:**
- HABILITADO_CON_PENDIENTES_ACEPTADOS (DISC-02, DISC-03, DISC-05, DISC-06, DISC-07)

**Decisión del usuario:** aprobó el alcance y pidió avanzar ("avanza") con los pendientes aceptados.

**Fecha:** 2026-12-01

**Referencias funcionales vigentes:** HU RQTCTR-7755 y su HU padre RQTCTR-7238.

| Referencia | Fuente | Revisión (fecha `updated` en Jira) |
|---|---|---|
| RQTCTR-7755 | Jira vía MCP `atlassian` | 2026-12-01T15:51:03.044-0300 |
| RQTCTR-7238 | Jira vía MCP `atlassian` | 2026-12-01T09:29:23.626-0300 |
| RQTCTR-7237 (épica) | Jira vía MCP `atlassian` | 2026-10-06T14:40:30.834-0300 |

## Supuestos no confirmados

| # | Supuesto | Impacto | Decisión |
|---|---|---|---|
| S-01 | El estándar Confluent implica formato de cable `0x00` más id de schema de 4 bytes, y la API de compatibilidad de Apicurio lo resuelve. | Alto: sin esto no se decodifica. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-02 | Todos los mensajes de los productos están en Avro; los que no, se muestran como texto. | Medio. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-03 | Una búsqueda por contenido sobre Avro se aplica al JSON ya decodificado. | Medio. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-04 | Los límites de búsqueda propuestos en DISC-01 son adecuados. | Alto. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-10 | Decisión del diseño (a criterio del analista, el usuario indicó "lo mejor que se pueda"): la verificación de publicación parte de "ahora" capturado al llamar (o de un offset/timestamp opcional), escanea todas las particiones, devuelve todas las coincidencias por key y limita el timeout a un máximo configurable. | Medio. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-05 | El `docker-compose` se amplía con un Apicurio local para pruebas. | Bajo. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-06 | Decisión del diseño (propuesta del analista): `list_topics` y `describe_topic` conservan su formato de texto y solo corrigen la numeración; las tools nuevas responden JSON. | Medio. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-07 | Decisión del diseño (propuesta del analista): la URL del registry es un único flag por ejecución y los schemas se cachean por id durante la vida del proceso. | Bajo. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-08 | Decisión del diseño (propuesta del analista): el filtro por contenido es una búsqueda de subcadena sensible a mayúsculas sobre el JSON decodificado (o el texto); "no contiene" no devuelve mensajes que no se pudieron decodificar. | Medio. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
| S-09 | Decisión del diseño (propuesta del analista): se asume un broker Kafka moderno (AMQ Streams) compatible con las APIs de offsets y de grupos que usa franz-go; no se soportan versiones antiguas. | Bajo. | Aceptado con la propuesta del analista (2026-12-01); S-01 se valida con un mensaje real de test. |
