# Discovery

## Contexto consultado

### Skills corporativas consultadas vía MCP `atlas`

| Skill | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|
| `calidad` | No informada (`skills_list(query: "calidad")` devolvió lista vacía) | Ninguno | Skill aún no disponible. Insumos PENDIENTE |
| `seguridad` | No informada (`skills_list(query: "seguridad")` devolvió lista vacía) | Ninguno | Skill aún no disponible. Insumos PENDIENTE |
| `ux-designer` | No consultada | Ninguno | No aplica: cambio exclusivamente backend |
| `platform-net` / `stylesystem` | No consultadas | Ninguno | No aplican: el proyecto es un servidor MCP en Go |

### Aplicaciones y diseños existentes (MCP `overmind`)

| Aplicación / capability | Propósito | Cómo está diseñada | ¿Se relaciona con el pedido? |
|---|---|---|---|
| Doc "Acceso a Kafka" (`architecture-it/docs`, `Kafka/urls.md`) | URLs de bootstrap y Apicurio por ambiente | Un cluster AMQ Streams por ambiente (test, qa, prod), acceso por `SSL://...:443` y registry Apicurio con API `ccompat` | Sí: fuente de los clusters precargados |
| Perfiles gitops de aplicaciones Andreani | Configuración `AMQStreams__BootstrapServer`, `AMQStreams__SchemaUrl`, `AMQStreams__Protocol: Ssl` | Hosts internos (`cluster-kafka-bootstrap.amq-streams-<env>:9092`, `apicurioregistry-service...:8080`), solo resolubles dentro del cluster | Sí: confirma el par Kafka + Apicurio por ambiente; los hosts internos no sirven desde la máquina del dev |
| Prod en dos plataformas (AKSPRODBR y CCEPROD) | Dos hosts de bootstrap de prod | `...-prod.apps.andreani.com.ar` y `...-prod.apps.ocpprod.andreani.com.ar`, mismo Apicurio | Sí: dos entradas de prod en el catálogo |

Las fuentes divergen entre sí (dominio `apps.andreani.com.ar` vs `apps.ocp<env>.andreani.com.ar`, `ccompat/v6` vs `v7`). Ver DISC-01.

### Specs vigentes relacionadas

| Spec | Qué cubre hoy |
|---|---|
| `kafka-connectivity` | Conexión a un único cluster configurado por flags (bootstrap, TLS `ssl://`, CA, SASL) |
| `kafka-message-reading` | Lectura y búsqueda de mensajes por key, topic/partición/offset y contenido |
| `kafka-consumer-lag` | Lag por grupo, topic y partición |
| `avro-schema-decoding` | Decodificación Avro con un único Schema Registry (Confluent `ccompat`) |

### ¿La necesidad ya está cubierta?

**EXISTE PARCIALMENTE.** El MCP ya conecta a Kafka (con TLS) y a un registry, pero solo a **un** par por proceso, definido por flags. Falta el catálogo de varios clusters con nombre, su configuración por defecto, el parámetro `cluster` en las tools y las tools para gestionar el catálogo.

## Problema

Hoy el desarrollador tiene que arrancar el MCP con los datos de un cluster por argumentos. Para consultar otro ambiente debe reconfigurar y reiniciar el MCP, y cada dev copia a mano las URLs de Kafka y Apicurio. No hay forma de que el agente elija el ambiente, ni de que el MCP conozca los clusters de la compañía sin configuración.

## Alcance

### Incluido

- Catálogo de clusters con nombre. Cada entrada es el par Kafka + Apicurio: `name`, `bootstrap_servers` (`SSL://...`), `schema_registry_url` y `tls_ca_file` opcional.
- Cuatro clusters precargados y embebidos en el binario: `test`, `qa`, `prod-aks` y `prod-cce`.
- Persistencia de los cambios en un archivo JSON de usuario (por defecto en el perfil del usuario, ruta configurable con `--clusters-file`) que se superpone a los defaults. *Propuesta del agente, no confirmada explícitamente.*
- Parámetro `cluster` **obligatorio** en las 7 tools de Kafka. El agente siempre declara el cluster; si falta o no existe, la tool devuelve un error con la lista de clusters válidos.
- Cuatro tools de gestión: `list_clusters`, `add_cluster`, `update_cluster` y `remove_cluster`. Los defaults de la compañía se pueden sobrescribir pero no borrar; `remove_cluster` sobre un override restaura el default.
- Clientes franz-go creados bajo demanda y cacheados por cluster; `update_cluster` y `remove_cluster` cierran el cliente cacheado.
- Eliminación de los flags `--bootstrap-servers`, `--schema-registry-url` y `--tls-ca-file`. Se mantienen los flags de timeouts y se agrega `--clusters-file`.
- Actualización de `README.md` y de las specs afectadas.

### Excluido

- Escrituras en los brokers: el MCP sigue en solo lectura; las tools de escritura y `consume_messages` siguen deshabilitadas, con su código conservado.
- SASL y credenciales dentro del catálogo (los clusters de la compañía usan solo TLS).
- Un cluster por defecto implícito o autodetección del ambiente.
- Conectar a todos los clusters al arrancar.
- Prueba de conectividad automática al agregar o actualizar una entrada.
- Autenticación o enmascarado de datos (ya decidido en RQTCTR-7755).
- Tests E2E automatizados (QA-03 de RQTCTR-7755, omitido con riesgo aceptado).

## Uso de ux-designer

**Clasificación:** No aplica. El cambio es exclusivamente backend (servidor MCP en Go, sin UI).

## Usuarios y roles involucrados

| Rol | Qué necesita | Cómo lo resuelve hoy |
|---|---|---|
| Desarrollador / QA de Andreani | Revisar mensajes, lag y esquemas en test, qa y prod sin reconfigurar el MCP | Reinicia el MCP con flags distintos por ambiente |
| Agente de IA que usa el MCP | Elegir explícitamente el cluster en cada consulta | No puede: el cluster está fijado al arrancar |
| Quien administra la configuración | Incorporar un cluster nuevo (por ejemplo, un Kafka local) | Edita la configuración del MCP y lo reinicia |

## Delta respecto de features anteriores

| Capability existente | Qué cambia | Impacto en lo que ya funciona |
|---|---|---|
| `kafka-connectivity` | La conexión se resuelve por nombre de cluster desde el catálogo, no por flags | **Cambio incompatible:** los flags de conexión desaparecen |
| `kafka-message-reading` | Todas las tools reciben `cluster` obligatorio | Las llamadas sin `cluster` fallan con error explícito |
| `kafka-consumer-lag` | Ídem | Ídem |
| `avro-schema-decoding` | El registry es el del cluster elegido | Cada cluster puede tener su propia versión de `ccompat` (v6/v7), porque va en la URL |
| Capability nueva: catálogo de clusters | Registro, persistencia, defaults y tools de gestión | Sin precedentes |

## Escenarios límite

1. **Cluster inexistente o ausente:** la tool devuelve un error que nombra el cluster pedido y lista los válidos; no se abre ninguna conexión.
2. **Cluster caído o inalcanzable:** el error es del cluster consultado y no afecta a los demás ni al arranque del MCP; el siguiente llamado reintenta.
3. **Archivo de catálogo ausente, vacío o con JSON inválido:** si no existe, el MCP usa solo los defaults. Si está corrupto, informa el error y **no lo sobrescribe**.
4. **Alta duplicada:** `add_cluster` con un nombre existente falla; para modificarlo se usa `update_cluster`.
5. **Baja de un default sin override:** `remove_cluster` falla indicando que es un cluster de la compañía; sobre un override restaura el default.
6. **Actualizar o quitar un cluster con una búsqueda en curso:** el cliente cacheado se cierra y la operación en curso termina con error, sin dejar el cache inconsistente.
7. **Dos procesos del MCP con el mismo archivo:** la escritura es atómica (archivo temporal y renombrado) y gana la última; no se corrompe el archivo.
8. **Datos inválidos en `add_cluster`/`update_cluster`:** nombre fuera del formato, bootstrap con esquema mezclado o sin esquema, URL de registry no `http(s)`: se rechazan con mensaje claro y no se guardan.
9. **Registry no disponible en un cluster:** los mensajes Avro de ese cluster se informan como no decodificados, sin romper el resto de las tools.

## Criterios de éxito

- Con el MCP recién instalado, sin argumentos de conexión, `list_clusters` devuelve `test`, `qa`, `prod-aks` y `prod-cce`.
- Cada una de las 7 tools de Kafka acepta `cluster` y rechaza su ausencia o un nombre inexistente con la lista de clusters válidos.
- `add_cluster` persiste una entrada nueva, que sigue disponible tras reiniciar el MCP; `update_cluster` y `remove_cluster` respetan la regla de defaults.
- Una consulta al cluster `test` real devuelve datos del cluster de test, y otra a un Kafka local agregado con `add_cluster` devuelve datos del local, en el mismo proceso, sin reiniciar.
- Ninguna conexión se abre hasta la primera tool que usa ese cluster.
- Los tests existentes y los nuevos pasan; el MCP sigue sin exponer escrituras en brokers.

## Enfoques evaluados

| Enfoque | A favor | En contra | ¿Elegido? |
|---|---|---|---|
| A. Registro con clientes bajo demanda y cacheados | Arranque instantáneo; no abre conexiones a prod sin pedido; reutiliza la conexión en búsquedas largas | Requiere sincronizar el cache y cerrar clientes al modificar | **Sí** |
| B. Un cliente nuevo por llamada | Sin estado, el más simple | Paga handshake TLS y metadata en cada tool; va contra el requisito de velocidad | No |
| C. Conectar todos los clusters al arrancar | Primera consulta más rápida | Cuatro conexiones TLS al inicio; el MCP depende de que todos respondan; abre conexiones a prod sin pedido | No |

## Trazabilidad del brainstorming

| # | Pregunta | Respuesta del usuario |
|---|---|---|
| 1 | ¿Qué clusters se precargan por defecto? | Los cuatro: test, qa, prod-aks y prod-cce |
| 2 | ¿Dónde vive el catálogo: defaults embebidos más archivo de usuario? | No respondió de forma explícita; el agente lo toma como propuesta |
| 3 | ¿`cluster` es obligatorio o hay un default? | Obligatorio; el agente siempre tiene que declarar el cluster que usa |
| 4 | ¿Tools `list/add/update/remove_cluster` y defaults sobrescribibles pero no borrables? | Sí a todo |
| 5 | ¿Se eliminan los flags de conexión y SASL queda fuera del catálogo? | Sí |
| 6 | ¿Cuál enfoque de ciclo de vida de conexiones? | A: clientes bajo demanda y cacheados |

## Análisis QA y hallazgos

| finding_id | Clasificación | Prioridad | Bloqueante | Requisito / AC / flujo afectado | Revisión de referencia | Descripción | Propuesta | Estado | Decisión del usuario |
|---|---|---|---|---|---|---|---|---|---|
| DISC-01 | B-TEC | Alta | Sí | Clusters precargados qa, prod-aks y prod-cce | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Las fuentes de Overmind divergen en dominios (`apps.andreani.com.ar` vs `apps.ocp<env>.andreani.com.ar`) y en la versión `ccompat` (v6 vs v7). Solo el host de test fue confirmado por el usuario. | Embeber los valores de Overmind y marcar qa y prod como "no verificados". Verificar la conectividad antes de declararlos válidos; el usuario puede corregirlos con `update_cluster`. | Abierto | Pendiente aceptado: avanzar y verificar conectividad después (2026-12-01) |
| DISC-02 | B-AMB | Media | Sí | Persistencia del catálogo | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | No está definido dónde se guarda el archivo ni qué pasa si hay dos procesos del MCP o si el JSON está corrupto. | Ruta por defecto en el perfil del usuario, configurable con `--clusters-file`; escritura atómica; si el JSON es inválido, error explícito sin sobrescribir. | Resuelto | Aprobada la propuesta (2026-12-01) |
| DISC-03 | B-FUNC | Alta | Sí | Parámetro `cluster` obligatorio | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Falta el texto definitivo del error cuando `cluster` falta o no existe. | `cluster es obligatorio; clusters disponibles: a, b` y `cluster "x" no existe; clusters disponibles: a, b`. | Resuelto | Aprobada la propuesta (2026-12-01) |
| DISC-04 | B-FUNC | Media | Sí | `add_cluster` / `update_cluster` | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | No están definidas las reglas de validación de entrada. | Nombre `^[a-z0-9][a-z0-9-]*$`; bootstrap validado con `ParseBrokers` (`ssl://` o `plaintext://`, sin mezclar, case-insensitive); registry `http(s)` con URL válida; sin prueba de conectividad. | Resuelto | Aprobada la propuesta (2026-12-01) |
| DISC-05 | B-AMB | Media | Sí | Regla de defaults en `update_cluster` / `remove_cluster` | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Cómo se combinan defaults y overrides, y qué hacen las bajas, no están completos. | Un override con el nombre de un default lo reemplaza; `remove_cluster` sobre override restaura el default; sobre default puro falla; `list_clusters` indica el origen (`default`, `override`, `usuario`). | Resuelto | Aprobada la propuesta (2026-12-01) |
| DISC-06 | RIESGO | Alta | No | `add_cluster` / `update_cluster` | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Un agente (o una instrucción inyectada en un dato leído) podría registrar un host arbitrario y dirigir consultas o contenido hacia él; los registries no tienen autenticación. | Las tools de gestión se anotan como no solo-lectura para que el cliente MCP pida confirmación; no se aceptan credenciales; registrar en el log cada alta, cambio y baja. Revisión de seguridad PENDIENTE (skill `seguridad` no disponible). | Abierto | Riesgo informado y aceptado (2026-12-01) |
| DISC-07 | RIESGO | Alta | No | Eliminación de flags de conexión | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Es un cambio incompatible: las configuraciones MCP existentes con `--bootstrap-servers` dejan de funcionar. | Declarar el cambio incompatible en el commit (`BREAKING CHANGE`) y documentar la migración en el README. | Abierto | Riesgo informado y aceptado (2026-12-01) |
| DISC-08 | RIESGO | Media | No | Concurrencia del cache de clientes | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | Creación y cierre concurrentes de clientes por cluster pueden dejar clientes colgados o cerrar uno en uso. | Acceso protegido por exclusión mutua; priorizar `error_guessing` sobre alta, baja y uso simultáneos. Verificación de carreras limitada porque el proyecto no usa cgo (sin `-race`). | Abierto | Riesgo informado y aceptado (2026-12-01) |
| DISC-09 | NB-PARCIAL | Baja | No | SASL | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) | El código SASL sigue en el cliente pero queda inalcanzable desde el catálogo. | Se conserva el código y se documenta como no expuesto. | Abierto | Aceptado (2026-12-01) |

## Restricciones vigentes para Proposal

| finding_id | Alcance afectado | Restricción | Actividad que puede continuar | Condición para levantar la restricción | Revisión de referencia |
|---|---|---|---|---|---|
| DISC-01 | Defaults de qa, prod-aks y prod-cce | No se declaran validados contra los endpoints reales hasta verificar conectividad | Diseño e implementación del catálogo y del default de test | Conectar desde la máquina del dev a cada cluster y confirmar bootstrap y registry | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) |

## Aprobación y cierre de Discovery

- [x] El usuario revisó y aprobó el alcance y las definiciones disponibles.
- [x] Se realizó el análisis QA y se clasificaron los hallazgos.
- [x] Los hallazgos abiertos tienen una decisión explícita: resolver antes de avanzar o avanzar con pendiente aceptado.
- [x] Las restricciones de los pendientes aceptados están identificadas.
- [x] No quedan hallazgos sin decisión.

**Resultado del cierre:** HABILITADO_CON_PENDIENTES_ACEPTADOS

**Decisión del usuario:** "si avancemos". Aprobó el diseño y las propuestas tal como estaban redactadas: DISC-02 a DISC-05 resueltos, DISC-01 aceptado como pendiente (con restricción) y DISC-06 a DISC-09 aceptados como riesgos informados. Los supuestos S-01 a S-05 quedan aceptados como pendientes sin restricción adicional.

**Fecha:** 2026-12-01

**Referencias funcionales vigentes:** HU RQTCTR-7757, specs vigentes `kafka-connectivity`, `kafka-message-reading`, `kafka-consumer-lag` y `avro-schema-decoding`.

| Referencia | Fuente | Revisión (fecha `updated` en Jira) |
|---|---|---|
| HU RQTCTR-7757 | Jira vía MCP `atlassian` | HU RQTCTR-7757 (2026-12-01T18:22:38.473-0300) |

## Supuestos no confirmados

| # | Supuesto | Impacto | Estado |
|---|---|---|---|
| S-01 | Defaults embebidos más archivo JSON de usuario como forma de persistencia | Medio: cambia dónde se guarda y cómo se actualizan los defaults | Pendiente |
| S-02 | Ruta por defecto del archivo en el perfil del usuario (`%USERPROFILE%\.mcp-kafka\clusters.json`) | Bajo | Pendiente |
| S-03 | Nombres de los clusters: `test`, `qa`, `prod-aks`, `prod-cce` | Bajo | Pendiente |
| S-04 | Hosts y versión `ccompat` de qa y prod tomados de Overmind | Alto (ver DISC-01) | Pendiente |
| S-05 | Las tools de gestión se marcan como no solo-lectura | Medio (ver DISC-06) | Pendiente |
