# Design

## Context

Hoy el registry se usa solo de forma indirecta: `kafka/avro.go` contiene `HTTPSchemaResolver` (`GET {base}/schemas/ids/{id}`, timeout de 10 s, tope de 1 MiB, sin autenticación) y el `kafka.Client` lo crea si la entrada del catálogo tiene `schema_registry_url`. El `ClientPool` (RQTCTR-7757) resuelve el cluster con `catalog.Registry.Resolve(name)` y cachea un `kafka.Client` por nombre; `update_cluster` y `remove_cluster` lo invalidan. Ver `proposal.md` (Why y What Changes) y la spec `schema-registry-queries`.

Restricciones: Go sin cgo, MCP por stdio, registries sin autenticación, endpoints `/compatibility` y `/config` de la API ccompat sin verificar contra el Apicurio real (DISC-01: v6 en el cluster, otra versión local).

| Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Decisión / pendiente |
|---|---|---|---|
| Arquitectura (`platform-net`, `stylesystem`) | No aplica | Ninguno | No hay skill para Go sin template; se sigue lo decidido en Discovery |
| `calidad` | No disponible (MCP `atlas` sin respuesta) | Ninguno | PENDIENTE. Umbrales sin definir |
| `seguridad` | No disponible (MCP `atlas` sin respuesta) | Ninguno | PENDIENTE. Catálogo y controles corporativos sin verificar |
| `ux-designer` | No consultada | Ninguno | No aplica (backend) |

## Goals / Non-Goals

**Goals:**
- Exponer seis consultas de registry con errores accionables que nombran el cluster.
- Reutilizar timeout, tope de tamaño y cliente HTTP del registry sin cambiar la decodificación de mensajes.
- No depender de la conexión a Kafka para consultar el registry de un cluster.

**Non-Goals:**
- Escribir en el registry, soportar JSON Schema o Protobuf, autenticar contra Apicurio, o una tool `diagnose_topic_schema`.
- Cachear respuestas del registry (los esquemas se consultan puntualmente y el cache podría ocultar versiones nuevas).

## Decisions

1. **`kafka.RegistryClient` nuevo, independiente de `kafka.Client` (enfoque A de Discovery).** Vive en `kafka/registry.go`, se crea con la URL ccompat del cluster y expone `Subjects`, `Versions`, `Schema(subject, version)`, `SchemaByID`, `CheckCompatibility` y `CompatibilityConfig`. Comparte con `HTTPSchemaResolver` las constantes `registryHTTPTimeout` y `maxSchemaResponseBytes` y un helper `doGet` que aplica timeout, tope de tamaño y traducción de estados. *Alternativas:* colgar los métodos de `kafka.Client` (descartada: crearía el cliente de Kafka y heredaría sus fallos de conexión para una consulta que solo necesita HTTP); extender `HTTPSchemaResolver` (descartada: mezcla el cache de decodificación con consultas sin cache).

2. **Cliente de registry por cluster en el `ClientPool`.** Nuevo mapa `registries` y método `Registry(name)`: resuelve la entrada del catálogo (mismos errores de cluster ausente o inexistente), exige `SchemaRegistryURL` no vacío ("cluster X no tiene registry configurado") y crea el cliente en el primer uso bajo el mismo candado. `Invalidate` y `Close` también descartan el cliente de registry. *Alternativa:* crear un cliente por llamada (descartada: pierde el `http.Client` y su reutilización de conexiones).

3. **Handlers en `handler_registry.go`** con una `Request` propia por tool y `Cluster` marcado `required` en el esquema MCP. Cada handler llama `k.Pool.Registry(ctx, req.Cluster)`, ejecuta, y registra con `logInvocation(tool, cluster, topic|subject, ...)` (mismo evento `tool.invoked`). La salida es texto con estructura estable (clave: valor y esquema en JSON) como las demás tools.

4. **Mapeo de endpoints ccompat** (todos relativos a la URL base): `GET /subjects`; `GET /subjects/{subject}/versions`; `GET /subjects/{subject}/versions/{version}` (acepta `latest`; devuelve `id`, `version`, `schema`, `schemaType`); `GET /schemas/ids/{id}`; `POST /compatibility/subjects/{subject}/versions/{version}` con `{"schema": "<json>"}` y `?verbose=true` para obtener motivos; `GET /config` y `GET /config/{subject}`. El `POST` de compatibilidad es la única llamada no `GET` y no persiste nada; está cubierta por una prueba que verifica los métodos HTTP usados.

5. **Traducción de errores.** 404 de subject o versión, 404 de id (`ErrSchemaNotFound`), timeout, tope de tamaño y estado inesperado se convierten en errores en español que incluyen el cluster; para estado inesperado se incluye el cuerpo (acotado) que informe el registry. El 404 de topic sin subject sugiere `list_subjects` con el `topic`. El 404 de id agrega que una causa frecuente es consultar el cluster equivocado.

6. **Validación previa, sin red.** `get_schema` exige exactamente uno entre `topic` y `subject`, y versión entera positiva o `latest`; `get_schema_by_id` exige id entero positivo; `check_schema_compatibility` parsea el candidato con `avro.Parse` y falla antes de consultar al registry. Los segmentos de subject y versión se escapan con `url.PathEscape` para evitar que un subject con `/` o `?` altere la ruta.

7. **Solo Avro.** Si `schemaType` del registry no es vacío ni `AVRO` (Apicurio ccompat omite el campo para Avro), el cliente devuelve el error "solo se soportan esquemas Avro".

8. **`get_schema` por topic.** Con `topic` consulta `<topic>-value` y, si `include_key` es verdadero, también `<topic>-key`; un `<topic>-key` ausente se informa como "sin esquema de clave" y no como error cuando el `value` existe. `list_subjects` filtra en el cliente con coincidencia parcial; la descripción de la tool advierte los falsos positivos (DISC-03).

9. **Respuesta de `check_schema_compatibility` según DISC-01.** Se interpreta `{"is_compatible": bool, "messages": [...]}`; si el registry no entrega mensajes, se informa sin motivos. Un cuerpo no interpretable produce un error con estado y cuerpo acotado. Las pruebas cubren las variantes de forma de respuesta mediante un registry simulado y se verifican contra el Apicurio local.

## Risks / Trade-offs

- [DISC-01] La forma real de `/compatibility` y `/config` puede variar entre la versión local y la del cluster → interpretación tolerante (campos opcionales), error con cuerpo acotado ante lo inesperado, pruebas de error guessing, verificación contra Apicurio real antes de levantar la restricción.
- [DISC-03] Falsos positivos del filtro por topic → descripción de la tool y resultado que muestra el subject completo.
- Subjects con estrategia de nombres distinta a `<topic>-value` → `list_subjects` con filtro y `get_schema` por `subject` cubren esos casos.
- Un registry con muchos subjects supera el tope de 1 MiB → error explícito de tamaño; no hay paginación en ccompat.
- Sin cache, cada consulta es una llamada HTTP → aceptable: son consultas puntuales de diagnóstico.

## Alineación con el template de arquitectura

| | |
|---|---|
| Aplicación | `mcp-kafka` (no consultada en Overmind; sin respuesta del MCP) |
| Template corporativo (de `overmind`) | Ninguno conocido: Go, sin `a.template` |
| Estándar que implementa, y su estado | Ninguno registrado |
| Skill de arquitectura aplicada | No hay skill para este stack |
| Desvíos respecto del template | No aplica; el proyecto sigue en Go por decisión del usuario (RQTCTR-7755) |
| Justificación de cada desvío | Velocidad de procesamiento en la búsqueda de mensajes (requisito del usuario) |

## Seguridad

**Catálogo de referencia:** skill `seguridad` aún no disponible; catálogo y controles corporativos PENDIENTES (ver `proposal.md`, DISC-02).

### Controles que este cambio toca

| Control | Cómo se resuelve en este cambio |
|---|---|
| Validación de entrada | Los handlers validan topic/subject, versión, id y esquema candidato antes de consultar; los segmentos de ruta se escapan con `url.PathEscape` |
| Solo lectura | Solo `GET` y el `POST` de verificación de compatibilidad, que no persiste; una prueba verifica los métodos HTTP |
| Límites de recursos | Timeout de 10 s y tope de 1 MiB por respuesta, compartidos con `avro.go` |
| Cluster explícito | `cluster` obligatorio y sin default; el mensaje de error lista los clusters válidos |
| Trazabilidad | `tool.invoked` con tool, cluster, subject o topic y resultado |
| Exposición de datos | Los esquemas Avro describen estructura, no contienen mensajes; el cuerpo de error del registry se acota |

### Controles del catálogo que NO aplican, y por qué

| Control | Por qué no aplica |
|---|---|
| Autenticación contra el registry | Los registries no la requieren y está excluida del alcance |
| Manejo de secretos | No se agregan credenciales ni campos sensibles |

**Declaración de cierre:** PENDIENTE; sin catálogo corporativo disponible no se declara cumplimiento.

### Amenazas consideradas

| Amenaza | Vector | Mitigación |
|---|---|---|
| Alteración de la ruta consultada | `subject` con `/`, `?`, `..` o `%` | `url.PathEscape` y pruebas con subjects hostiles |
| Respuesta enorme o registry lento | Registry degradado o malicioso | Timeout y tope de tamaño; error explícito sin contenido parcial |
| Consultar el cluster equivocado y concluir mal | `cluster` omitido o mal elegido | `cluster` obligatorio; los errores nombran el cluster |
| Escritura accidental en el registry | Futuros cambios que agreguen métodos de escritura | Prueba que falla ante métodos distintos de `GET` y del `POST` de compatibilidad |

## Observabilidad

### Qué se instrumenta en este cambio

| Señal | Nombre concreto | Para qué sirve |
|---|---|---|
| Log existente reutilizado | `tool.invoked` con `tool` (`list_subjects`, `get_schema`, `list_schema_versions`, `get_schema_by_id`, `check_schema_compatibility`, `get_compatibility_config`), `cluster`, `topic`, `duration_ms`, `result_count` y `error` | Ver qué consulta se hizo, contra qué cluster, cuánto tardó y cómo terminó |
| Log nuevo | `registry.request` con `cluster`, `method`, `path`, `status` y `duration_ms` | Ver la llamada HTTP real al registry y su estado |
| Log existente | `catalog.client.closed` con `cluster` | Confirmar que un `update_cluster` descartó el cliente |

### Diagnóstico de una falla en producción

1. Ejecutar `list_clusters` y confirmar que el cluster existe y tiene `schema_registry_url`; si no, el error es "no tiene registry configurado".
2. Buscar `tool.invoked` de la tool y el `cluster`; si trae `error`, leerlo: nombra cluster, subject, versión o id.
3. Buscar `registry.request` del mismo momento: el `status` distingue 404 (el recurso no existe en ese cluster), 5xx (registry degradado) y la ausencia de línea (el registry no respondió o falló antes de salir).
4. Si el registry no responde, probar la URL con `curl <url>/subjects` y comparar la versión `ccompat` (v6 o v7) con la de `list_clusters`.
5. Si `check_schema_compatibility` o `get_compatibility_config` devuelven un error de formato, copiar el cuerpo acotado del error: indica la forma que responde ese Apicurio (DISC-01).

## UX/UI

No aplica — sin superficie de usuario.
