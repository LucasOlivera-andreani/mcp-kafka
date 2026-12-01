# Design

## Context

Hoy `main.go` construye **un** `kafka.Client` desde flags y lo inyecta en `KafkaHandler{Client, Logger}`; las 7 tools lo usan directamente. El cliente ya acepta, por opciones, brokers (`ParseBrokers`, con `ssl://` sin distinguir mayúsculas), CA de TLS, URL del registry y timeouts. Ver `proposal.md` (Why y What Changes) y las specs `cluster-catalog` y `kafka-connectivity`.

Restricciones: Go sin cgo (no hay `-race`), MCP por stdio, Apicurio sin autenticación, registries de qa y prod con URLs no verificadas (DISC-01).

| Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Decisión / pendiente |
|---|---|---|---|
| Arquitectura (`platform-net`, `stylesystem`) | No aplica | Ninguno | No hay skill para Go sin template; se sigue lo decidido en Discovery |
| `calidad` | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Umbrales PENDIENTES |
| `seguridad` | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Catálogo y controles corporativos PENDIENTES |
| `ux-designer` | No consultada | Ninguno | No aplica (backend) |

## Goals / Non-Goals

**Goals:**
- Resolver el cluster por nombre en cada tool sin cambiar la lógica de lectura, lag, búsqueda ni Avro.
- Aislar el catálogo y su persistencia en un paquete propio y testeable sin red.
- No abrir conexiones hasta el primer uso de un cluster.

**Non-Goals:**
- Tocar el comportamiento interno de `kafka.Client`.
- Autenticación, cifrado en reposo o sincronización del catálogo entre máquinas.
- Probar conectividad al dar de alta una entrada.

## Decisions

1. **Paquete `catalog` con tipo `Registry` (decisión del usuario: enfoque A).** Guarda los defaults embebidos (constante en código) y las entradas del archivo de usuario. Expone `List`, `Get(name)`, `Add`, `Update`, `Remove`. *Alternativas:* cliente por llamada (descartada: handshake TLS en cada tool, contra el requisito de velocidad); conectar todo al arrancar (descartada: conexiones a prod sin pedido y arranque dependiente de todos los clusters).

2. **Un `ClientPool` cacheado por nombre y creado bajo demanda.** `Get(ctx, name)` devuelve el cliente existente o lo crea con las opciones de la entrada y las opciones globales (timeouts). Un `sync.Mutex` protege el mapa; la creación se hace bajo el mismo candado por nombre para no duplicar clientes. `Update` y `Remove` cierran y eliminan el cliente de ese nombre. Una tool en curso con el cliente cerrado termina con error (escenario límite de Discovery); no se espera su finalización.

3. **Resolución en un solo punto.** `KafkaHandler` reemplaza `Client` por `Pool`. Cada handler hace `c, err := k.clientFor(ctx, req.Cluster)` como primer paso; ese método valida que `cluster` no esté vacío y exista (errores de DISC-03) y devuelve el cliente. `Request` incorpora `Cluster string` con tag `json:"cluster" jsonschema:"required,..."` para que el esquema MCP lo marque obligatorio. *Alternativa:* middleware global sobre `registerTools` (descartada: la librería MCP registra handlers tipados por tool y el wrapper exigiría reflexión).

4. **Defaults embebidos y superposición.** Los defaults viven en código (`defaults.go`) para que una nueva versión corrija URLs de la compañía sin tocar el archivo del usuario. El archivo guarda solo overrides y entradas de usuario: `{"clusters":[{...}]}`. El origen (`default`, `override`, `usuario`) se deduce de la combinación; `remove` sobre un override borra la entrada del archivo y restaura el default (DISC-05). Los defaults de qa, prod-aks y prod-cce llevan `verified: false`, y `list_clusters` lo informa (DISC-01).

5. **Persistencia atómica.** El archivo se escribe a `<ruta>.tmp` y se renombra sobre el destino. Ruta por defecto: `<UserConfigDir>/mcp-kafka/clusters.json` (equivale al perfil del usuario en Windows), configurable con `--clusters-file` (DISC-02). Cada operación de gestión recarga el archivo antes de aplicar el cambio, de modo que dos procesos no pierdan cambios ajenos salvo carrera exacta (gana el último). Un JSON ilegible produce un error con la ruta y **no** se sobrescribe.

6. **Validación de entrada** (DISC-04) en `catalog.Validate`: nombre `^[a-z0-9][a-z0-9-]*$`; bootstrap con `kafka.ParseBrokers` (reutiliza la regla de esquemas sin mezclar); registry con `url.Parse` y esquema `http`/`https`; sin prueba de conectividad. `add_cluster` y `update_cluster` no tienen parámetros de usuario/contraseña (el catálogo no guarda secretos).

7. **Flags.** Se eliminan `--bootstrap-servers`, `--schema-registry-url` y `--tls-ca-file` (y los de SASL que solo aplicaban al cliente único); el paquete `flag` ya rechaza flags desconocidos y el arranque falla. Se conservan los timeouts y se agrega `--clusters-file`. El mensaje de ayuda indica que la conexión se define en el catálogo. El código de SASL del cliente se conserva sin exposición.

8. **Tools de gestión.** `list_clusters`, `add_cluster`, `update_cluster` y `remove_cluster` se registran junto a las 7 tools de Kafka, con respuestas JSON como las demás tools. Como modifican configuración local, no se declaran solo-lectura en su metadata (DISC-06).

## Risks / Trade-offs

- [DISC-01] Hosts de qa y prod no verificados → marcados `verified: false`, corregibles con `update_cluster`; se verifica conectividad antes de declararlos válidos.
- [DISC-06] Un agente podría registrar un host arbitrario → sin credenciales en el catálogo, log de cada operación y confirmación del cliente MCP; revisión de seguridad PENDIENTE.
- [DISC-07] Cambio incompatible por los flags eliminados → documentado en el README y declarado como `BREAKING CHANGE` en el commit.
- [DISC-08] Concurrencia entre creación, cierre y uso de clientes → un solo candado, cierre bajo candado, tests de alta/baja/uso simultáneos; sin `-race` por no haber cgo, la verificación es por pruebas de estrés con `go test -count`.
- Cache creciente: máximo el tamaño del catálogo, sin expiración (aceptable: pocos clusters).

## Alineación con el template de arquitectura

| | |
|---|---|
| Aplicación | `mcp-kafka` (no registrada en Overmind) |
| Template corporativo (de `overmind`) | Ninguno: Go, sin `a.template` |
| Estándar que implementa, y su estado | Ninguno registrado |
| Skill de arquitectura aplicada | No hay skill para este stack |
| Desvíos respecto del template | No aplica; los MCP corporativos son .NET `platform-mcp-server` y este proyecto sigue en Go por decisión del usuario (RQTCTR-7755) |
| Justificación de cada desvío | Velocidad de procesamiento en la búsqueda de mensajes (requisito del usuario) |

## Seguridad

**Catálogo de referencia:** skill `seguridad` aún no disponible; catálogo y controles corporativos PENDIENTES (ver `proposal.md`).

### Controles que este cambio toca

| Control | Cómo se resuelve en este cambio |
|---|---|
| Validación de entrada | `catalog.Validate` valida nombre, bootstrap y registry en `add_cluster` y `update_cluster` antes de persistir |
| Manejo de secretos | El catálogo no tiene campos de usuario ni contraseña; los parámetros de credenciales se rechazan |
| Integridad del archivo | Escritura atómica por archivo temporal y renombrado; un JSON ilegible no se sobrescribe |
| Trazabilidad | Log `catalog.changed` con operación y nombre del cluster en cada alta, cambio y baja |
| Solo lectura sobre brokers | El registro de tools no incorpora escrituras en brokers |

### Controles del catálogo que NO aplican, y por qué

| Control | Por qué no aplica |
|---|---|
| Autenticación y autorización de los usuarios del MCP | El MCP corre por stdio en la máquina del dev; no hay endpoint de red |
| Cifrado del archivo en reposo | Contiene solo URLs, sin secretos |

**Declaración de cierre:** PENDIENTE; sin catálogo corporativo disponible no se declara cumplimiento.

### Amenazas consideradas

| Amenaza | Vector | Mitigación |
|---|---|---|
| Redirección de consultas a un host arbitrario | Un agente, o una instrucción inyectada en un mensaje leído, ejecuta `add_cluster` o `update_cluster` | Sin credenciales en el catálogo, confirmación del cliente MCP, log de cada cambio |
| Consulta al ambiente equivocado | `cluster` omitido o mal elegido | `cluster` obligatorio y sin default implícito; el agente declara el cluster usado |
| Corrupción del catálogo | Dos procesos escriben a la vez o se corta la escritura | Escritura atómica; recarga previa a cada cambio |

## Observabilidad

### Qué se instrumenta en este cambio

| Señal | Nombre concreto | Para qué sirve |
|---|---|---|
| Log existente ampliado | `tool.invoked` (zap) con el campo `cluster` | Saber contra qué cluster se ejecutó cada tool |
| Log nuevo | `catalog.changed` con `op` (`add`, `update`, `remove`) y `cluster` | Auditar cambios del catálogo |
| Log nuevo | `catalog.client.created` / `catalog.client.closed` con `cluster` | Ver cuándo se abre y cierra una conexión por cluster |
| Log nuevo | `catalog.load.error` con la ruta del archivo | Diagnosticar un archivo de catálogo ilegible |

### Diagnóstico de una falla en producción

1. Si una tool devuelve `cluster ... no existe`, ejecutar `list_clusters` y comparar nombres; revisar si hay un override en el archivo de catálogo.
2. Si hay error de conexión, buscar en el log `tool.invoked` el `cluster` y el error; confirmar con `catalog.client.created` si el cliente llegó a crearse.
3. Si el error es de certificado, verificar el CA del cluster (`tls_ca_file`) y el esquema `SSL://` del bootstrap.
4. Si falla la decodificación Avro, probar la URL del registry y su versión `ccompat` (v6 o v7) con `list_clusters`.
5. Si el catálogo no carga, buscar `catalog.load.error`, corregir el JSON o borrarlo para volver a los defaults.

## UX/UI

No aplica — sin superficie de usuario.
