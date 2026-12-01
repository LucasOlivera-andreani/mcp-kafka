# Escenarios — SPEC-1: cluster-catalog

Archivo `rqtctr-7757-spec1-scenarios-v1.md`. Deriva de `rqtctr-7757-spec1-strategy-v1.md`. Ejecución requerida en local; los defaults qa/prod sujetos a DISC-01.

## ES_SPEC1_001_arranque_sin_configuracion

```yaml
id: ES_SPEC1_001_arranque_sin_configuracion
descripcion: Listar clusters sin archivo de catálogo.
objetivo: Verificar los cuatro defaults.
ac: SPEC-1-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: clusters_file
    tipo: fijo
    valor: ruta temporal inexistente
condiciones:
  - El archivo no existe.
pasos:
  - numero: 1
    accion: Iniciar con --clusters-file apuntando a la ruta inexistente e invocar list_clusters.
    datos: [clusters_file]
resultado_esperado: Devuelve test, qa, prod-aks y prod-cce con origen default.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_002_defaults_sin_verificar

```yaml
id: ES_SPEC1_002_defaults_sin_verificar
descripcion: Revisar la marca de verificación de los defaults.
objetivo: Verificar que qa, prod-aks y prod-cce se indican no verificados.
ac: SPEC-1-AC2
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: clusters_file
    tipo: fijo
    valor: ruta temporal inexistente
condiciones:
  - Sin archivo de catálogo.
pasos:
  - numero: 1
    accion: Invocar list_clusters.
    datos: [clusters_file]
resultado_esperado: qa, prod-aks y prod-cce figuran como no verificados.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_003_cluster_ausente

```yaml
id: ES_SPEC1_003_cluster_ausente
descripcion: Invocar list_topics sin cluster.
objetivo: Verificar el error exacto y la ausencia de conexión.
ac: SPEC-1-AC3
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: ""
condiciones:
  - Servidor iniciado.
pasos:
  - numero: 1
    accion: Invocar list_topics sin el parámetro cluster.
    datos: [cluster]
resultado_esperado: Error "cluster es obligatorio; clusters disponibles: <lista>" y sin conexión abierta.
estado: activo
finding_ids: []
```

## ES_SPEC1_004_cluster_inexistente

```yaml
id: ES_SPEC1_004_cluster_inexistente
descripcion: Invocar list_topics con un cluster desconocido.
objetivo: Verificar el error exacto.
ac: SPEC-1-AC4
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: x
condiciones:
  - El cluster x no existe.
pasos:
  - numero: 1
    accion: Invocar list_topics con cluster x.
    datos: [cluster]
resultado_esperado: Error "cluster \"x\" no existe; clusters disponibles: <lista>" y sin conexión abierta.
estado: activo
finding_ids: []
```

## ES_SPEC1_005_cluster_valido

```yaml
id: ES_SPEC1_005_cluster_valido
descripcion: Consultar un cluster del catálogo con Apicurio propio.
objetivo: Verificar que se usa solo el cluster elegido.
ac: SPEC-1-AC5
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: local
  - nombre: bootstrap
    tipo: fijo
    valor: localhost:9092
condiciones:
  - Cluster local agregado al catálogo con su Apicurio y un topic con mensajes Avro.
pasos:
  - numero: 1
    accion: Invocar read_messages con cluster local sobre el topic.
    datos: [cluster]
resultado_esperado: Devuelve los mensajes del Kafka local decodificados con su registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_006_arranque_sin_conexiones

```yaml
id: ES_SPEC1_006_arranque_sin_conexiones
descripcion: Arrancar el servidor y observar conexiones.
objetivo: Verificar que no se abren conexiones al arrancar.
ac: SPEC-1-AC6
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: log_level
    tipo: fijo
    valor: debug
condiciones:
  - Servidor iniciado con log en debug.
pasos:
  - numero: 1
    accion: Iniciar el servidor y revisar el log y las conexiones al broker local.
    datos: [log_level]
resultado_esperado: No hay conexiones ni logs de creación de cliente.
estado: activo
finding_ids: [DISC-08]
```

## ES_SPEC1_007_reutilizacion

```yaml
id: ES_SPEC1_007_reutilizacion
descripcion: Ejecutar dos tools seguidas contra el mismo cluster.
objetivo: Verificar un único cliente.
ac: SPEC-1-AC7
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: local
condiciones:
  - Cluster local en el catálogo.
pasos:
  - numero: 1
    accion: Invocar list_topics y luego list_consumer_groups, ambas con cluster local, repetidas en paralelo varias veces.
    datos: [cluster]
resultado_esperado: Se crea un único cliente y no hay errores.
estado: activo
finding_ids: [DISC-08]
```

## ES_SPEC1_008_cluster_caido

```yaml
id: ES_SPEC1_008_cluster_caido
descripcion: Consultar un cluster caído y otro sano.
objetivo: Verificar el aislamiento.
ac: SPEC-1-AC8
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: bootstrap_caido
    tipo: fijo
    valor: localhost:9999
condiciones:
  - Cluster caido apuntando a un puerto sin servicio y cluster local sano.
pasos:
  - numero: 1
    accion: Invocar list_topics con cluster caido.
    datos: [bootstrap_caido]
  - numero: 2
    accion: Invocar list_topics con cluster local.
    datos: []
resultado_esperado: Error de conexión de caido dentro del tiempo límite y la consulta a local responde.
estado: activo
finding_ids: [DISC-08]
```

## ES_SPEC1_009_listado_con_usuario

```yaml
id: ES_SPEC1_009_listado_con_usuario
descripcion: Listar con una entrada de usuario.
objetivo: Verificar el origen usuario y la ausencia de credenciales.
ac: SPEC-1-AC9
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: local
condiciones:
  - Cluster local agregado.
pasos:
  - numero: 1
    accion: Invocar list_clusters.
    datos: [cluster]
resultado_esperado: local con origen usuario junto a los defaults; sin credenciales.
estado: activo
finding_ids: []
```

## ES_SPEC1_010_alta_valida

```yaml
id: ES_SPEC1_010_alta_valida
descripcion: Agregar el cluster local.
objetivo: Verificar disponibilidad inmediata y persistencia.
ac: SPEC-1-AC10
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: local
  - nombre: bootstrap
    tipo: fijo
    valor: localhost:9092
  - nombre: registry
    tipo: fijo
    valor: http://localhost:8081/apis/ccompat/v7
condiciones:
  - Archivo de catálogo temporal vacío.
pasos:
  - numero: 1
    accion: Invocar add_cluster con los datos.
    datos: [nombre, bootstrap, registry]
  - numero: 2
    accion: Invocar list_topics con cluster local; reiniciar el servidor e invocar list_clusters.
    datos: [nombre]
resultado_esperado: local responde en la misma sesión y sigue presente tras reiniciar.
estado: activo
finding_ids: [DISC-06]
```

## ES_SPEC1_011_nombre_duplicado

```yaml
id: ES_SPEC1_011_nombre_duplicado
descripcion: Agregar un nombre existente.
objetivo: Verificar rechazo sin cambios.
ac: SPEC-1-AC11
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: test
condiciones:
  - Catálogo con test.
pasos:
  - numero: 1
    accion: Invocar add_cluster con nombre test.
    datos: [nombre]
resultado_esperado: Error que indica usar update_cluster; el catálogo no cambia.
estado: activo
finding_ids: []
```

## ES_SPEC1_012_datos_invalidos

```yaml
id: ES_SPEC1_012_datos_invalidos
descripcion: Agregar clusters con datos inválidos.
objetivo: Verificar rechazo por nombre, bootstrap mixto y registry no http.
ac: SPEC-1-AC12
canal: api
flujo: negativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: nombre_invalido
    tipo: fijo
    valor: Mal_Nombre
  - nombre: bootstrap_mixto
    tipo: fijo
    valor: ssl://a:443,plaintext://b:9092
  - nombre: registry_invalido
    tipo: fijo
    valor: ftp://registry
condiciones:
  - Archivo de catálogo temporal vacío.
pasos:
  - numero: 1
    accion: Invocar add_cluster con cada dato inválido (una por vez, resto válido).
    datos: [nombre_invalido, bootstrap_mixto, registry_invalido]
resultado_esperado: Cada intento devuelve un error claro y no se guarda nada.
estado: activo
finding_ids: [DISC-06]
```

## ES_SPEC1_013_actualizar_usuario

```yaml
id: ES_SPEC1_013_actualizar_usuario
descripcion: Actualizar el bootstrap de un cluster ya conectado.
objetivo: Verificar cierre del cliente cacheado y uso del bootstrap nuevo.
ac: SPEC-1-AC13
canal: api
flujo: alternativo
tecnica: transicion_estados
datos_requeridos:
  - nombre: bootstrap_nuevo
    tipo: fijo
    valor: localhost:9999
condiciones:
  - Cluster local conectado.
pasos:
  - numero: 1
    accion: Invocar update_cluster sobre local con el bootstrap nuevo.
    datos: [bootstrap_nuevo]
  - numero: 2
    accion: Invocar list_topics con cluster local.
    datos: []
resultado_esperado: La consulta usa el bootstrap nuevo (error de conexión a 9999), no el cliente anterior.
estado: activo
finding_ids: [DISC-06]
```

## ES_SPEC1_014_sobrescribir_default

```yaml
id: ES_SPEC1_014_sobrescribir_default
descripcion: Sobrescribir qa.
objetivo: Verificar origen override.
ac: SPEC-1-AC14
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: bootstrap_nuevo
    tipo: fijo
    valor: localhost:9092
condiciones:
  - Sin override previo.
pasos:
  - numero: 1
    accion: Invocar update_cluster sobre qa con el bootstrap nuevo y luego list_clusters.
    datos: [bootstrap_nuevo]
resultado_esperado: qa figura con origen override y los datos nuevos.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_015_actualizar_inexistente

```yaml
id: ES_SPEC1_015_actualizar_inexistente
descripcion: Actualizar un nombre inexistente.
objetivo: Verificar el error que sugiere add_cluster.
ac: SPEC-1-AC15
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: no-existe
condiciones:
  - El nombre no está en el catálogo.
pasos:
  - numero: 1
    accion: Invocar update_cluster con nombre no-existe.
    datos: [nombre]
resultado_esperado: Error que indica usar add_cluster.
estado: activo
finding_ids: []
```

## ES_SPEC1_016_baja_usuario

```yaml
id: ES_SPEC1_016_baja_usuario
descripcion: Quitar un cluster de usuario.
objetivo: Verificar baja y cierre del cliente.
ac: SPEC-1-AC16
canal: api
flujo: happy_path
tecnica: transicion_estados
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: local
condiciones:
  - Cluster local conectado.
pasos:
  - numero: 1
    accion: Invocar remove_cluster sobre local y luego list_topics con cluster local.
    datos: [nombre]
resultado_esperado: local deja de existir (error cluster inexistente) y su cliente se cierra.
estado: activo
finding_ids: []
```

## ES_SPEC1_017_baja_override

```yaml
id: ES_SPEC1_017_baja_override
descripcion: Quitar el override de qa.
objetivo: Verificar la restauración del default.
ac: SPEC-1-AC17
canal: api
flujo: alternativo
tecnica: transicion_estados
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: qa
condiciones:
  - Override de qa existente.
pasos:
  - numero: 1
    accion: Invocar remove_cluster sobre qa y luego list_clusters.
    datos: [nombre]
resultado_esperado: qa vuelve a origen default con sus valores originales.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_018_baja_default

```yaml
id: ES_SPEC1_018_baja_default
descripcion: Quitar un default sin override.
objetivo: Verificar que no se puede borrar.
ac: SPEC-1-AC18
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: test
condiciones:
  - Sin override de test.
pasos:
  - numero: 1
    accion: Invocar remove_cluster sobre test.
    datos: [nombre]
resultado_esperado: Error que indica que es un cluster de la compañía; test sigue en el catálogo.
estado: activo
finding_ids: []
```

## ES_SPEC1_019_ruta_configurable

```yaml
id: ES_SPEC1_019_ruta_configurable
descripcion: Usar --clusters-file.
objetivo: Verificar lectura y escritura en la ruta indicada.
ac: SPEC-1-AC19
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: clusters_file
    tipo: fijo
    valor: ruta temporal clusters.json
condiciones:
  - Directorio temporal escribible.
pasos:
  - numero: 1
    accion: Iniciar con --clusters-file e invocar add_cluster para local.
    datos: [clusters_file]
resultado_esperado: El archivo se crea en esa ruta con la entrada local.
estado: activo
finding_ids: []
```

## ES_SPEC1_020_archivo_corrupto

```yaml
id: ES_SPEC1_020_archivo_corrupto
descripcion: Cargar un archivo de catálogo con JSON inválido.
objetivo: Verificar error identificable y no sobrescritura.
ac: SPEC-1-AC20
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: contenido
    tipo: fijo
    valor: "{no es json"
condiciones:
  - Archivo temporal con ese contenido.
pasos:
  - numero: 1
    accion: Iniciar con --clusters-file apuntando al archivo e invocar list_clusters y add_cluster.
    datos: [contenido]
resultado_esperado: Error que nombra el archivo y el contenido original queda intacto.
estado: activo
finding_ids: []
```

## ES_SPEC1_021_escritura_atomica

```yaml
id: ES_SPEC1_021_escritura_atomica
descripcion: Guardar un cambio y revisar el directorio.
objetivo: Verificar escritura por temporal y renombrado.
ac: SPEC-1-AC21
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: local
condiciones:
  - Directorio temporal escribible.
pasos:
  - numero: 1
    accion: Invocar add_cluster y verificar que el archivo es JSON válido y no quedan temporales.
    datos: [nombre]
resultado_esperado: El archivo final es válido y no quedan archivos temporales.
estado: activo
finding_ids: []
```

## ES_SPEC1_022_registro_cambios

```yaml
id: ES_SPEC1_022_registro_cambios
descripcion: Revisar el log tras alta, cambio y baja.
objetivo: Verificar eventos catalog.* con nombre y operación.
ac: SPEC-1-AC22
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: nombre
    tipo: fijo
    valor: local
condiciones:
  - Servidor con log accesible.
pasos:
  - numero: 1
    accion: Invocar add_cluster, update_cluster y remove_cluster sobre local y leer el log.
    datos: [nombre]
resultado_esperado: Cada operación queda registrada con el nombre del cluster y sin credenciales.
estado: activo
finding_ids: []
```

## ES_SPEC1_023_credenciales

```yaml
id: ES_SPEC1_023_credenciales
descripcion: Agregar un cluster con usuario y contraseña.
objetivo: Verificar rechazo de credenciales.
ac: SPEC-1-AC23
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: username
    tipo: fijo
    valor: usuario-prueba
  - nombre: password
    tipo: fijo
    valor: no-real
condiciones:
  - Servidor iniciado.
pasos:
  - numero: 1
    accion: Invocar add_cluster con los parámetros username y password.
    datos: [username, password]
resultado_esperado: El servidor rechaza esos parámetros y no guarda la entrada.
estado: activo
finding_ids: [DISC-06]
```
