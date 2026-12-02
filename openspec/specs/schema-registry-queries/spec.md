# schema-registry-queries Specification

## Purpose
Define las consultas de solo lectura al Apicurio Registry de un cluster del catálogo (subjects, esquemas Avro, versiones, esquema por id, compatibilidad), para que un agente pueda diagnosticar errores de serialización y deserialización sin acceder manualmente al registry.

## Requirements

### Requirement: Cluster obligatorio en las tools de registry
Toda tool de registry SHALL exigir el parámetro `cluster` con el nombre de una entrada del catálogo y SHALL consultar únicamente el registry de ese cluster, sin cluster por defecto implícito.

#### Scenario: Cluster ausente
- **WHEN** se invoca una tool de registry sin `cluster`
- **THEN** devuelve el error `cluster es obligatorio; clusters disponibles: <lista>`
- **AND** no realiza ninguna consulta al registry

#### Scenario: Cluster inexistente
- **WHEN** se invoca una tool de registry con `cluster` igual a `x` que no está en el catálogo
- **THEN** devuelve el error `cluster "x" no existe; clusters disponibles: <lista>`
- **AND** no realiza ninguna consulta al registry

#### Scenario: Cluster sin registry configurado
- **GIVEN** un cluster del catálogo sin URL de registry
- **WHEN** se invoca cualquier tool de registry con ese cluster
- **THEN** devuelve un error que nombra el cluster e indica que no tiene registry configurado
- **AND** no realiza ninguna consulta de red

### Requirement: Listado de subjects
`list_subjects` SHALL devolver los subjects del registry del cluster y, cuando se indica `topic`, solo los que contienen ese nombre.

#### Scenario: Listado completo
- **GIVEN** un registry con los subjects `orders-value`, `orders-key` y `payments-value`
- **WHEN** se ejecuta `list_subjects` sin `topic`
- **THEN** devuelve los tres subjects y su cantidad

#### Scenario: Filtro por topic
- **GIVEN** un registry con los subjects `orders-value`, `orders-key` y `payments-value`
- **WHEN** se ejecuta `list_subjects` con `topic` igual a `orders`
- **THEN** devuelve `orders-value` y `orders-key`
- **AND** indica que el filtro es por coincidencia parcial del nombre y puede incluir topics con prefijo común

#### Scenario: Registry sin subjects o sin coincidencias
- **WHEN** el registry no tiene subjects o ninguno coincide con el `topic`
- **THEN** devuelve un resultado vacío explícito que nombra el cluster, sin error

### Requirement: Esquema por topic o por subject
`get_schema` SHALL devolver el esquema Avro, la versión y el `schema_id` de un `subject`, o del `<topic>-value` de un `topic` (y de `<topic>-key` cuando se pide la clave); la versión es opcional y por defecto es la última.

#### Scenario: Esquema por topic
- **GIVEN** un subject `orders-value` con versiones 1 y 2
- **WHEN** se ejecuta `get_schema` con `topic` igual a `orders`
- **THEN** devuelve el esquema, la versión 2 y el `schema_id` de `orders-value`

#### Scenario: Esquema de clave y valor
- **GIVEN** subjects `orders-value` y `orders-key`
- **WHEN** se ejecuta `get_schema` con `topic` igual a `orders` pidiendo también la clave
- **THEN** devuelve el esquema de `orders-value` y el de `orders-key`

#### Scenario: Versión específica
- **WHEN** se ejecuta `get_schema` con `subject` igual a `orders-value` y versión 1
- **THEN** devuelve el esquema de la versión 1 con su `schema_id`

#### Scenario: Topic sin subject
- **WHEN** se ejecuta `get_schema` con un `topic` sin subject en el registry
- **THEN** devuelve un error que nombra el topic, el subject buscado y el cluster
- **AND** sugiere usar `list_subjects` con ese `topic`

#### Scenario: Versión inexistente
- **WHEN** se ejecuta `get_schema` con una versión que el subject no tiene
- **THEN** devuelve un error que nombra el subject, la versión y el cluster

#### Scenario: Entrada inválida
- **WHEN** se ejecuta `get_schema` sin `topic` ni `subject`, con ambos, o con una versión que no es un entero positivo ni `latest`
- **THEN** devuelve un error de validación y no consulta el registry

### Requirement: Versiones de un subject
`list_schema_versions` SHALL devolver las versiones registradas de un subject, y por cada una su `schema_id`.

#### Scenario: Subject con versiones
- **GIVEN** un subject `orders-value` con versiones 1, 2 y 3
- **WHEN** se ejecuta `list_schema_versions` con `subject` igual a `orders-value`
- **THEN** devuelve las versiones 1, 2 y 3 con sus `schema_id`

#### Scenario: Subject inexistente
- **WHEN** se ejecuta `list_schema_versions` con un subject que no existe
- **THEN** devuelve un error que nombra el subject y el cluster

### Requirement: Esquema por id
`get_schema_by_id` SHALL devolver el esquema Avro asociado a un `schema_id`, y SHALL informar de forma accionable cuando el registry del cluster elegido no conoce ese id.

#### Scenario: Id existente
- **GIVEN** un esquema registrado con id 5
- **WHEN** se ejecuta `get_schema_by_id` con id 5
- **THEN** devuelve el esquema

#### Scenario: Id inexistente
- **WHEN** se ejecuta `get_schema_by_id` con un id que el registry del cluster no conoce
- **THEN** devuelve un error que nombra el id y el cluster
- **AND** indica que una causa frecuente es consultar el cluster equivocado

#### Scenario: Id inválido
- **WHEN** se ejecuta `get_schema_by_id` con un id no numérico, cero o negativo
- **THEN** devuelve un error de validación y no consulta el registry

### Requirement: Compatibilidad de un esquema candidato
`check_schema_compatibility` SHALL indicar si un esquema Avro candidato es compatible con una versión de un subject (por defecto la última), informando la versión de referencia y los motivos de incompatibilidad cuando el registry los entrega, sin registrar el esquema.

#### Scenario: Esquema compatible
- **GIVEN** un subject con un esquema vigente y un candidato compatible con su nivel de compatibilidad
- **WHEN** se ejecuta `check_schema_compatibility`
- **THEN** devuelve que es compatible y la versión contra la que se verificó

#### Scenario: Esquema incompatible
- **GIVEN** un subject con nivel de compatibilidad `BACKWARD` y un candidato que agrega un campo obligatorio sin valor por defecto
- **WHEN** se ejecuta `check_schema_compatibility`
- **THEN** devuelve que no es compatible
- **AND** incluye los motivos que informe el registry

#### Scenario: Esquema mal formado
- **WHEN** se ejecuta `check_schema_compatibility` con un candidato que no es JSON o no es un esquema Avro válido
- **THEN** devuelve un error de validación que lo indica y no consulta el registry

#### Scenario: No registra el esquema
- **WHEN** se ejecuta `check_schema_compatibility` con cualquier candidato
- **THEN** el registry queda sin versiones nuevas ni cambios en el subject

#### Scenario: Subject o versión inexistente
- **WHEN** se ejecuta `check_schema_compatibility` con un subject o una versión que no existe
- **THEN** devuelve un error que nombra el subject, la versión y el cluster

### Requirement: Configuración de compatibilidad
`get_compatibility_config` SHALL devolver el nivel de compatibilidad global del registry y, cuando se indica `subject`, el del subject y cuál aplica efectivamente.

#### Scenario: Nivel global
- **WHEN** se ejecuta `get_compatibility_config` sin `subject`
- **THEN** devuelve el nivel de compatibilidad global del registry del cluster

#### Scenario: Subject con nivel propio
- **GIVEN** un subject con un nivel de compatibilidad propio
- **WHEN** se ejecuta `get_compatibility_config` con ese `subject`
- **THEN** devuelve el nivel del subject y el global

#### Scenario: Subject sin nivel propio
- **GIVEN** un subject sin nivel propio
- **WHEN** se ejecuta `get_compatibility_config` con ese `subject`
- **THEN** devuelve el nivel global indicando que es el que aplica al subject

### Requirement: Solo lectura sobre el registry
Las tools de registry SHALL NOT crear, modificar ni borrar esquemas, subjects ni configuración del registry, y SHALL registrar en el log cada invocación con tool, cluster y resultado.

#### Scenario: Registry sin cambios
- **WHEN** se ejecuta cualquiera de las tools de registry
- **THEN** el registry no cambia: sin versiones nuevas, subjects borrados ni configuración modificada

#### Scenario: Registro de invocaciones
- **WHEN** se ejecuta una tool de registry
- **THEN** se registra en el log la tool, el cluster y si terminó con éxito o error

### Requirement: Errores y límites del registry
Las tools de registry SHALL responder con un error explícito que nombra el cluster cuando el registry no responde, supera el tiempo límite, devuelve un estado inesperado o una respuesta mayor al tamaño máximo permitido, sin quedarse colgadas.

#### Scenario: Registry caído
- **WHEN** el registry del cluster no responde
- **THEN** devuelve un error de conexión que nombra el cluster dentro del tiempo límite
- **AND** las consultas a los demás clusters siguen funcionando

#### Scenario: Respuesta demasiado grande
- **WHEN** la respuesta del registry supera el tamaño máximo permitido
- **THEN** devuelve un error que indica que la respuesta excede el máximo, sin devolver contenido parcial

#### Scenario: Estado inesperado
- **WHEN** el registry responde con un estado distinto de éxito o de no encontrado
- **THEN** devuelve un error con el estado y el cluster, sin ocultar el detalle que informe el registry

#### Scenario: Solo esquemas Avro
- **WHEN** el registry devuelve un esquema que no es Avro
- **THEN** devuelve un error indicando que solo se soportan esquemas Avro
