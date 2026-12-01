# cluster-catalog Specification

## Purpose
Define el catálogo de clusters Kafka + Apicurio con nombre, sus defaults embebidos y su persistencia, cómo las tools de Kafka eligen el cluster y las tools para gestionar el catálogo.

## Requirements

### Requirement: Clusters por defecto
El servidor SHALL incluir embebidos los clusters `test`, `qa`, `prod-aks` y `prod-cce`, cada uno con su bootstrap `SSL://` y su Apicurio, disponibles sin argumentos de conexión.

#### Scenario: Arranque sin configuración
- **GIVEN** que no existe el archivo de catálogo del usuario
- **WHEN** se ejecuta `list_clusters`
- **THEN** devuelve `test`, `qa`, `prod-aks` y `prod-cce` con origen `default`

#### Scenario: Defaults de qa y prod sin verificar
- **WHEN** se ejecuta `list_clusters`
- **THEN** los clusters `qa`, `prod-aks` y `prod-cce` se indican como no verificados

### Requirement: Cluster obligatorio en las tools de Kafka
Toda tool de Kafka SHALL exigir el parámetro `cluster` con el nombre de una entrada del catálogo y SHALL usar solo ese cluster, sin cluster por defecto implícito.

#### Scenario: Cluster ausente
- **WHEN** se invoca una tool de Kafka sin `cluster`
- **THEN** devuelve el error `cluster es obligatorio; clusters disponibles: <lista>`
- **AND** no abre ninguna conexión

#### Scenario: Cluster inexistente
- **WHEN** se invoca una tool con `cluster` igual a `x` que no está en el catálogo
- **THEN** devuelve el error `cluster "x" no existe; clusters disponibles: <lista>`
- **AND** no abre ninguna conexión

#### Scenario: Cluster válido
- **WHEN** se invoca una tool con `cluster` igual a `test`
- **THEN** la consulta se ejecuta únicamente contra el Kafka de `test`
- **AND** los mensajes Avro se decodifican con el Apicurio de `test`

### Requirement: Clientes bajo demanda
El servidor SHALL crear el cliente de un cluster en el primer uso y reutilizarlo después, sin abrir conexiones al arrancar ni a clusters no consultados.

#### Scenario: Arranque sin conexiones
- **WHEN** el servidor arranca
- **THEN** no abre conexiones a ningún cluster

#### Scenario: Reutilización
- **GIVEN** una tool ya ejecutada contra `test`
- **WHEN** se ejecuta otra tool contra `test`
- **THEN** reutiliza el cliente existente sin una nueva conexión

#### Scenario: Cluster caído
- **WHEN** un cluster no responde
- **THEN** la tool devuelve un error de conexión de ese cluster dentro del tiempo límite
- **AND** las consultas a los demás clusters siguen funcionando

### Requirement: Listado de clusters
`list_clusters` SHALL devolver, por cada entrada, nombre, bootstrap, URL del registry, CA y origen (`default`, `override` o `usuario`), sin exponer credenciales.

#### Scenario: Listado con entradas de usuario
- **GIVEN** un cluster `local` agregado por el usuario
- **WHEN** se ejecuta `list_clusters`
- **THEN** `local` aparece con origen `usuario` junto a los defaults

### Requirement: Alta de clusters
`add_cluster` SHALL registrar una entrada nueva y persistirla, y SHALL rechazar nombres duplicados o datos inválidos sin guardar nada.

#### Scenario: Alta válida
- **WHEN** se ejecuta `add_cluster` con nombre `local`, bootstrap `localhost:9092` y registry `http://localhost:8081/apis/ccompat/v7`
- **THEN** `local` queda disponible para las tools
- **AND** sigue disponible tras reiniciar el servidor

#### Scenario: Nombre duplicado
- **WHEN** se ejecuta `add_cluster` con un nombre que ya existe
- **THEN** devuelve un error indicando usar `update_cluster`
- **AND** el catálogo no cambia

#### Scenario: Datos inválidos
- **WHEN** se ejecuta `add_cluster` con un nombre fuera de `^[a-z0-9][a-z0-9-]*$`, con bootstrap que mezcla `ssl://` y `plaintext://`, o con registry que no sea `http(s)`
- **THEN** devuelve un error claro y no guarda la entrada

### Requirement: Actualización de clusters
`update_cluster` SHALL modificar una entrada existente, persistir el cambio y cerrar el cliente cacheado de ese cluster.

#### Scenario: Actualizar una entrada de usuario
- **GIVEN** un cluster `local` con un cliente ya conectado
- **WHEN** se ejecuta `update_cluster` con un bootstrap nuevo
- **THEN** la siguiente tool contra `local` usa el bootstrap nuevo con un cliente nuevo

#### Scenario: Sobrescribir un default
- **WHEN** se ejecuta `update_cluster` sobre `qa` con un bootstrap nuevo
- **THEN** `qa` pasa a origen `override` con los datos nuevos

#### Scenario: Cluster inexistente
- **WHEN** se ejecuta `update_cluster` con un nombre que no existe
- **THEN** devuelve un error indicando usar `add_cluster`

### Requirement: Baja de clusters
`remove_cluster` SHALL quitar una entrada de usuario y SHALL restaurar el default cuando la entrada es un override, sin permitir borrar un default sin override.

#### Scenario: Baja de entrada de usuario
- **WHEN** se ejecuta `remove_cluster` sobre `local`
- **THEN** `local` deja de existir y su cliente cacheado se cierra

#### Scenario: Baja de un override
- **GIVEN** un override de `qa`
- **WHEN** se ejecuta `remove_cluster` sobre `qa`
- **THEN** `qa` vuelve a sus valores por defecto

#### Scenario: Baja de un default
- **WHEN** se ejecuta `remove_cluster` sobre `test` sin override
- **THEN** devuelve un error indicando que es un cluster de la compañía

### Requirement: Persistencia del catálogo
El servidor SHALL guardar los cambios del catálogo en un archivo JSON de usuario superpuesto a los defaults, con escritura atómica, y no sobrescribir un archivo ilegible.

#### Scenario: Ruta configurable
- **WHEN** se arranca con `--clusters-file <ruta>`
- **THEN** el catálogo lee y escribe en esa ruta

#### Scenario: Archivo corrupto
- **GIVEN** un archivo de catálogo con JSON inválido
- **WHEN** se carga el catálogo
- **THEN** devuelve un error que identifica el archivo
- **AND** no lo sobrescribe

#### Scenario: Escritura atómica
- **WHEN** se guarda un cambio del catálogo
- **THEN** el archivo se escribe por un archivo temporal y renombrado, sin quedar a medio escribir

### Requirement: Gestión de clusters no escribe en Kafka
Las tools de gestión del catálogo SHALL modificar solo la configuración local, SHALL registrar en el log cada alta, cambio y baja, y SHALL NOT aceptar credenciales.

#### Scenario: Registro de cambios
- **WHEN** se ejecuta `add_cluster`, `update_cluster` o `remove_cluster`
- **THEN** se registra en el log el nombre del cluster y la operación

#### Scenario: Credenciales
- **WHEN** se ejecuta `add_cluster` con usuario o contraseña
- **THEN** el servidor rechaza esos parámetros
