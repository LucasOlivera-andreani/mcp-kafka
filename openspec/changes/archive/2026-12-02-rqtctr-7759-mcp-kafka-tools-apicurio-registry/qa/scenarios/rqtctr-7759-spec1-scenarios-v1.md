# Escenarios por SPEC — SPEC-1: schema-registry-queries

| Campo | Valor |
|---|---|
| **Spec** | SPEC-1 |
| **Requerimiento padre** | RQTCTR-7759 |
| **Spec referenciada** | SPEC-1 v1 |
| **Estado de habilitación** | Habilitada con observaciones |

Archivo `rqtctr-7759-spec1-scenarios-v1.md`. Deriva de `rqtctr-7759-spec1-strategy-v1.md`. Datos comunes: registry local con subjects `orders-value` (versiones 1 y 2), `orders-key` y `payments-value`; cluster `reg-local` en el catálogo apuntando a ese registry (`schema_registry_url` terminada en `/apis/ccompat/v7`).

## ES_SPEC1_001_cluster_ausente

```yaml
id: ES_SPEC1_001_cluster_ausente
descripcion: Invocar list_subjects sin cluster.
objetivo: Verificar el error exacto y la ausencia de consultas.
ac: SPEC-1-AC1
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: ""
condiciones:
  - tipo: precondicion
    descripcion: Servidor iniciado con catálogo que incluye reg-local.
pasos:
  - step: 1
    accion: Invocar list_subjects sin el parámetro cluster.
    datos: [cluster]
    esperado: Error "cluster es obligatorio; clusters disponibles: <lista>".
resultado_esperado: Error con la lista de clusters y ninguna petición recibida por el registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_002_cluster_inexistente

```yaml
id: ES_SPEC1_002_cluster_inexistente
descripcion: Invocar get_schema_by_id con un cluster que no existe.
objetivo: Verificar el error exacto.
ac: SPEC-1-AC2
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: x
condiciones:
  - tipo: precondicion
    descripcion: El catálogo no contiene un cluster x.
pasos:
  - step: 1
    accion: Invocar get_schema_by_id con cluster x e id 1.
    datos: [cluster]
    esperado: Error 'cluster "x" no existe; clusters disponibles: <lista>'.
resultado_esperado: Error con el nombre y la lista, sin consulta al registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_003_cluster_sin_registry

```yaml
id: ES_SPEC1_003_cluster_sin_registry
descripcion: Invocar list_subjects con un cluster sin URL de registry.
objetivo: Verificar el error que nombra el cluster y la ausencia de red.
ac: SPEC-1-AC3
canal: api
flujo: negativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: sin-registry
condiciones:
  - tipo: precondicion
    descripcion: Cluster sin-registry en el catálogo con bootstrap válido y sin schema_registry_url.
pasos:
  - step: 1
    accion: Invocar list_subjects con cluster sin-registry.
    datos: [cluster]
    esperado: Error que nombra sin-registry e indica que no tiene registry configurado.
resultado_esperado: Error inmediato, sin conexión de red.
estado: activo
finding_ids: []
```

## ES_SPEC1_004_listado_completo

```yaml
id: ES_SPEC1_004_listado_completo
descripcion: Listar todos los subjects del registry.
objetivo: Verificar subjects y cantidad.
ac: SPEC-1-AC4
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: reg-local
condiciones:
  - tipo: precondicion
    descripcion: Registry con orders-value, orders-key y payments-value.
pasos:
  - step: 1
    accion: Invocar list_subjects con cluster reg-local.
    datos: [cluster]
    esperado: Devuelve los tres subjects.
resultado_esperado: Lista los tres subjects e informa cantidad 3.
estado: activo
finding_ids: []
```

## ES_SPEC1_005_filtro_por_topic

```yaml
id: ES_SPEC1_005_filtro_por_topic
descripcion: Listar subjects filtrando por topic orders.
objetivo: Verificar coincidencia parcial y su aviso.
ac: SPEC-1-AC5
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: orders
condiciones:
  - tipo: precondicion
    descripcion: Mismo registry de datos comunes.
pasos:
  - step: 1
    accion: Invocar list_subjects con cluster reg-local y topic orders.
    datos: [topic]
    esperado: Devuelve orders-value y orders-key, no payments-value.
resultado_esperado: Dos subjects y aviso de que el filtro es por coincidencia parcial y puede incluir topics con prefijo común.
estado: activo
finding_ids: [DISC-03]
```

## ES_SPEC1_006_sin_coincidencias

```yaml
id: ES_SPEC1_006_sin_coincidencias
descripcion: Listar subjects con un topic que no coincide con ninguno.
objetivo: Verificar resultado vacío explícito sin error.
ac: SPEC-1-AC6
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: zzz-inexistente
condiciones:
  - tipo: precondicion
    descripcion: Mismo registry de datos comunes.
pasos:
  - step: 1
    accion: Invocar list_subjects con topic zzz-inexistente.
    datos: [topic]
    esperado: Resultado vacío que nombra reg-local, sin error.
resultado_esperado: Mensaje vacío explícito con el cluster; isError falso.
estado: activo
finding_ids: []
```

## ES_SPEC1_007_esquema_por_topic

```yaml
id: ES_SPEC1_007_esquema_por_topic
descripcion: Obtener el esquema del topic orders, ejecutado también en paralelo.
objetivo: Verificar esquema, versión 2 y schema_id; verificar seguridad concurrente del pool.
ac: SPEC-1-AC7
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: orders
condiciones:
  - tipo: precondicion
    descripcion: orders-value con versiones 1 y 2.
pasos:
  - step: 1
    accion: Invocar get_schema con cluster reg-local y topic orders.
    datos: [topic]
    esperado: Devuelve el esquema, versión 2 y schema_id de orders-value.
  - step: 2
    accion: Repetir la invocación 20 veces en paralelo sobre el mismo cluster.
    datos: [topic]
    esperado: Todas devuelven el mismo resultado, sin errores ni condiciones de carrera.
resultado_esperado: Esquema de la versión 2 con su schema_id en todas las invocaciones.
estado: activo
finding_ids: []
```

## ES_SPEC1_008_clave_y_valor

```yaml
id: ES_SPEC1_008_clave_y_valor
descripcion: Obtener esquema de clave y valor de orders.
objetivo: Verificar include_key.
ac: SPEC-1-AC8
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: include_key
    tipo: fijo
    valor: "true"
condiciones:
  - tipo: precondicion
    descripcion: Existen orders-value y orders-key.
pasos:
  - step: 1
    accion: Invocar get_schema con topic orders e include_key true.
    datos: [include_key]
    esperado: Devuelve esquema de orders-value y de orders-key.
resultado_esperado: Dos esquemas, cada uno con su subject, versión y schema_id.
estado: activo
finding_ids: []
```

## ES_SPEC1_009_version_especifica

```yaml
id: ES_SPEC1_009_version_especifica
descripcion: Obtener la versión 1 de orders-value.
objetivo: Verificar versión explícita.
ac: SPEC-1-AC9
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: version
    tipo: fijo
    valor: "1"
condiciones:
  - tipo: precondicion
    descripcion: orders-value con versiones 1 y 2.
pasos:
  - step: 1
    accion: Invocar get_schema con subject orders-value y version 1.
    datos: [version]
    esperado: Devuelve el esquema de la versión 1 con su schema_id.
resultado_esperado: Versión 1 y su schema_id.
estado: activo
finding_ids: []
```

## ES_SPEC1_010_topic_sin_subject

```yaml
id: ES_SPEC1_010_topic_sin_subject
descripcion: Obtener esquema de un topic sin subject.
objetivo: Verificar error con topic, subject y cluster, y la sugerencia.
ac: SPEC-1-AC10
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: sin-esquema
condiciones:
  - tipo: precondicion
    descripcion: No existe el subject sin-esquema-value.
pasos:
  - step: 1
    accion: Invocar get_schema con topic sin-esquema.
    datos: [topic]
    esperado: Error con topic sin-esquema, subject sin-esquema-value y cluster reg-local.
resultado_esperado: El error sugiere usar list_subjects con ese topic.
estado: activo
finding_ids: []
```

## ES_SPEC1_011_version_inexistente

```yaml
id: ES_SPEC1_011_version_inexistente
descripcion: Obtener la versión 99 de orders-value.
objetivo: Verificar error de versión inexistente.
ac: SPEC-1-AC11
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: version
    tipo: fijo
    valor: "99"
condiciones:
  - tipo: precondicion
    descripcion: orders-value solo tiene versiones 1 y 2.
pasos:
  - step: 1
    accion: Invocar get_schema con subject orders-value y version 99.
    datos: [version]
    esperado: Error con subject, versión 99 y cluster.
resultado_esperado: Error que nombra subject, versión y cluster.
estado: activo
finding_ids: []
```

## ES_SPEC1_012_entrada_invalida_get_schema

```yaml
id: ES_SPEC1_012_entrada_invalida_get_schema
descripcion: Invocar get_schema con combinaciones inválidas.
objetivo: Verificar validación sin consulta al registry.
ac: SPEC-1-AC12
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: version_cero
    tipo: fijo
    valor: "0"
  - nombre: version_negativa
    tipo: fijo
    valor: "-1"
  - nombre: version_texto
    tipo: fijo
    valor: abc
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que cuenta las peticiones recibidas.
pasos:
  - step: 1
    accion: Invocar get_schema sin topic ni subject.
    datos: []
    esperado: Error de validación.
  - step: 2
    accion: Invocar get_schema con topic orders y subject orders-value a la vez.
    datos: []
    esperado: Error de validación.
  - step: 3
    accion: Invocar get_schema con subject orders-value y version 0, -1 y abc, uno por vez.
    datos: [version_cero, version_negativa, version_texto]
    esperado: Error de validación en cada uno.
resultado_esperado: Todos devuelven error de validación y el registry no recibe peticiones.
estado: activo
finding_ids: []
```

## ES_SPEC1_013_versiones_de_subject

```yaml
id: ES_SPEC1_013_versiones_de_subject
descripcion: Listar versiones de un subject con tres versiones.
objetivo: Verificar versiones y schema_id.
ac: SPEC-1-AC13
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: subject
    tipo: fijo
    valor: orders-value
condiciones:
  - tipo: precondicion
    descripcion: orders-value con versiones 1, 2 y 3 (registry simulado).
pasos:
  - step: 1
    accion: Invocar list_schema_versions con subject orders-value.
    datos: [subject]
    esperado: Devuelve las versiones 1, 2 y 3 con sus schema_id.
resultado_esperado: Tres versiones, cada una con su schema_id.
estado: activo
finding_ids: []
```

## ES_SPEC1_014_subject_inexistente_versiones

```yaml
id: ES_SPEC1_014_subject_inexistente_versiones
descripcion: Listar versiones de un subject inexistente.
objetivo: Verificar error con subject y cluster.
ac: SPEC-1-AC14
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: subject
    tipo: fijo
    valor: no-existe-value
condiciones:
  - tipo: precondicion
    descripcion: El subject no existe.
pasos:
  - step: 1
    accion: Invocar list_schema_versions con subject no-existe-value.
    datos: [subject]
    esperado: Error con subject y cluster.
resultado_esperado: Error que nombra no-existe-value y reg-local.
estado: activo
finding_ids: []
```

## ES_SPEC1_015_id_existente

```yaml
id: ES_SPEC1_015_id_existente
descripcion: Obtener el esquema del id 5.
objetivo: Verificar el esquema devuelto.
ac: SPEC-1-AC15
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: schema_id
    tipo: dinamico
    valor: id real de un esquema sembrado (5 en el registry simulado)
condiciones:
  - tipo: precondicion
    descripcion: Esquema registrado con ese id.
pasos:
  - step: 1
    accion: Invocar get_schema_by_id con el id.
    datos: [schema_id]
    esperado: Devuelve el esquema Avro.
resultado_esperado: Esquema Avro completo del id consultado.
estado: activo
finding_ids: []
```

## ES_SPEC1_016_id_inexistente

```yaml
id: ES_SPEC1_016_id_inexistente
descripcion: Obtener un id que el registry no conoce.
objetivo: Verificar error con id, cluster y pista de cluster equivocado.
ac: SPEC-1-AC16
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: schema_id
    tipo: fijo
    valor: "99999999"
condiciones:
  - tipo: precondicion
    descripcion: El id no existe en reg-local.
pasos:
  - step: 1
    accion: Invocar get_schema_by_id con id 99999999.
    datos: [schema_id]
    esperado: Error con id 99999999 y cluster reg-local.
resultado_esperado: El error indica que una causa frecuente es consultar el cluster equivocado.
estado: activo
finding_ids: []
```

## ES_SPEC1_017_id_invalido

```yaml
id: ES_SPEC1_017_id_invalido
descripcion: Obtener esquema con ids inválidos.
objetivo: Verificar validación sin consulta.
ac: SPEC-1-AC17
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: id_cero
    tipo: fijo
    valor: "0"
  - nombre: id_negativo
    tipo: fijo
    valor: "-3"
  - nombre: id_texto
    tipo: fijo
    valor: abc
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que cuenta las peticiones.
pasos:
  - step: 1
    accion: Invocar get_schema_by_id con 0, -3 y abc, uno por vez.
    datos: [id_cero, id_negativo, id_texto]
    esperado: Error de validación en cada uno.
resultado_esperado: Tres errores de validación y cero peticiones al registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_018_candidato_compatible

```yaml
id: ES_SPEC1_018_candidato_compatible
descripcion: Verificar un candidato compatible contra la última versión de orders-value.
objetivo: Verificar resultado compatible y versión de referencia.
ac: SPEC-1-AC18
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: candidato
    tipo: fijo
    valor: '{"type":"record","name":"Order","fields":[{"name":"id","type":"string"},{"name":"nota","type":["null","string"],"default":null}]}'
condiciones:
  - tipo: precondicion
    descripcion: orders-value vigente con campo id string; nivel BACKWARD.
pasos:
  - step: 1
    accion: Invocar check_schema_compatibility con subject orders-value y el candidato.
    datos: [candidato]
    esperado: Resultado compatible.
resultado_esperado: Indica compatible y la versión contra la que se verificó.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_019_candidato_incompatible

```yaml
id: ES_SPEC1_019_candidato_incompatible
descripcion: Verificar un candidato que agrega un campo obligatorio sin default.
objetivo: Verificar incompatibilidad y motivos.
ac: SPEC-1-AC19
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: candidato
    tipo: fijo
    valor: '{"type":"record","name":"Order","fields":[{"name":"id","type":"string"},{"name":"total","type":"int"}]}'
condiciones:
  - tipo: precondicion
    descripcion: orders-value con nivel BACKWARD.
pasos:
  - step: 1
    accion: Invocar check_schema_compatibility con subject orders-value y el candidato.
    datos: [candidato]
    esperado: Resultado no compatible.
resultado_esperado: Indica no compatible e incluye los motivos que informe el registry (si no los informa, lo declara).
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_020_candidato_mal_formado

```yaml
id: ES_SPEC1_020_candidato_mal_formado
descripcion: Verificar candidatos que no son JSON ni Avro válido.
objetivo: Verificar validación sin consulta.
ac: SPEC-1-AC20
canal: api
flujo: negativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: no_json
    tipo: fijo
    valor: "{no es json"
  - nombre: no_avro
    tipo: fijo
    valor: '{"type":"record","name":"X"}'
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que cuenta las peticiones.
pasos:
  - step: 1
    accion: Invocar check_schema_compatibility con cada candidato.
    datos: [no_json, no_avro]
    esperado: Error de validación en ambos.
resultado_esperado: Dos errores de validación y cero peticiones al registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_021_no_registra

```yaml
id: ES_SPEC1_021_no_registra
descripcion: Verificar compatibilidad y comprobar que no se registró nada.
objetivo: Verificar solo lectura en compatibilidad.
ac: SPEC-1-AC21
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: candidato
    tipo: fijo
    valor: '{"type":"record","name":"Order","fields":[{"name":"id","type":"string"}]}'
condiciones:
  - tipo: precondicion
    descripcion: Registrar las versiones de orders-value antes de ejecutar.
pasos:
  - step: 1
    accion: Invocar check_schema_compatibility con el candidato.
    datos: [candidato]
    esperado: Devuelve un resultado.
  - step: 2
    accion: Listar versiones de orders-value directamente en el registry.
    datos: []
    esperado: Mismas versiones que antes.
resultado_esperado: Sin versiones nuevas ni cambios en el subject.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_022_compat_subject_inexistente

```yaml
id: ES_SPEC1_022_compat_subject_inexistente
descripcion: Verificar compatibilidad contra subject y versión inexistentes.
objetivo: Verificar error con subject, versión y cluster.
ac: SPEC-1-AC22
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: subject
    tipo: fijo
    valor: no-existe-value
  - nombre: version
    tipo: fijo
    valor: "99"
condiciones:
  - tipo: precondicion
    descripcion: El subject no existe; orders-value no tiene versión 99.
pasos:
  - step: 1
    accion: Invocar check_schema_compatibility con subject no-existe-value.
    datos: [subject]
    esperado: Error que nombra subject y cluster.
  - step: 2
    accion: Invocar check_schema_compatibility con subject orders-value y version 99.
    datos: [version]
    esperado: Error que nombra subject, versión y cluster.
resultado_esperado: Ambos errores nombran subject, versión y cluster.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_023_config_global

```yaml
id: ES_SPEC1_023_config_global
descripcion: Obtener el nivel de compatibilidad global.
objetivo: Verificar nivel global.
ac: SPEC-1-AC23
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: nivel_global
    tipo: fijo
    valor: BACKWARD
condiciones:
  - tipo: precondicion
    descripcion: Registry con nivel global BACKWARD.
pasos:
  - step: 1
    accion: Invocar get_compatibility_config sin subject.
    datos: [nivel_global]
    esperado: Devuelve BACKWARD.
resultado_esperado: Nivel global BACKWARD del registry de reg-local.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_024_config_subject_propio

```yaml
id: ES_SPEC1_024_config_subject_propio
descripcion: Obtener la configuración de un subject con nivel propio.
objetivo: Verificar nivel del subject y global.
ac: SPEC-1-AC24
canal: api
flujo: alternativo
tecnica: tabla_decision
datos_requeridos:
  - nombre: nivel_subject
    tipo: fijo
    valor: FULL
condiciones:
  - tipo: precondicion
    descripcion: orders-value con nivel propio FULL; global BACKWARD.
pasos:
  - step: 1
    accion: Invocar get_compatibility_config con subject orders-value.
    datos: [nivel_subject]
    esperado: Devuelve FULL del subject y BACKWARD global.
resultado_esperado: Ambos niveles, indicando que aplica FULL.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_025_config_subject_sin_nivel

```yaml
id: ES_SPEC1_025_config_subject_sin_nivel
descripcion: Obtener la configuración de un subject sin nivel propio.
objetivo: Verificar que se informa el global como efectivo.
ac: SPEC-1-AC25
canal: api
flujo: alternativo
tecnica: tabla_decision
datos_requeridos:
  - nombre: subject
    tipo: fijo
    valor: payments-value
condiciones:
  - tipo: precondicion
    descripcion: payments-value sin configuración propia; global BACKWARD.
pasos:
  - step: 1
    accion: Invocar get_compatibility_config con subject payments-value.
    datos: [subject]
    esperado: Devuelve BACKWARD indicando que es el global y aplica al subject.
resultado_esperado: Nivel global informado como el efectivo.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_026_registry_sin_cambios

```yaml
id: ES_SPEC1_026_registry_sin_cambios
descripcion: Ejecutar las 6 tools y comprobar que el registry no cambia.
objetivo: Verificar solo lectura.
ac: SPEC-1-AC26
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: subject
    tipo: fijo
    valor: orders-value
condiciones:
  - tipo: precondicion
    descripcion: Registro previo de subjects, versiones y configuración; registry simulado que registra los métodos HTTP recibidos.
pasos:
  - step: 1
    accion: Invocar las 6 tools de registry con datos válidos.
    datos: [subject]
    esperado: Respuestas correctas.
  - step: 2
    accion: Comparar el estado del registry y los métodos HTTP recibidos.
    datos: []
    esperado: Solo GET, y POST únicamente a /compatibility.
resultado_esperado: Sin versiones nuevas, subjects borrados ni configuración modificada.
estado: activo
finding_ids: [DISC-01]
```

## ES_SPEC1_027_log_invocaciones

```yaml
id: ES_SPEC1_027_log_invocaciones
descripcion: Ejecutar una tool de registry y revisar el log.
objetivo: Verificar tool, cluster y resultado.
ac: SPEC-1-AC27
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: cluster
    tipo: fijo
    valor: reg-local
condiciones:
  - tipo: precondicion
    descripcion: Servidor con stderr capturado.
pasos:
  - step: 1
    accion: Invocar list_subjects con éxito y get_schema_by_id con id inexistente.
    datos: [cluster]
    esperado: Una respuesta correcta y una con error.
  - step: 2
    accion: Revisar stderr.
    datos: []
    esperado: Eventos tool.invoked con tool, cluster y resultado ok y error.
resultado_esperado: Un registro por invocación con tool, cluster y resultado.
estado: activo
finding_ids: []
```

## ES_SPEC1_028_registry_caido

```yaml
id: ES_SPEC1_028_registry_caido
descripcion: Consultar un cluster cuyo registry no responde.
objetivo: Verificar error de conexión con el cluster y aislamiento entre clusters.
ac: SPEC-1-AC28
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: cluster_caido
    tipo: fijo
    valor: reg-caido
condiciones:
  - tipo: precondicion
    descripcion: reg-caido apunta a un puerto sin servicio; reg-local operativo.
pasos:
  - step: 1
    accion: Invocar list_subjects con cluster reg-caido.
    datos: [cluster_caido]
    esperado: Error de conexión que nombra reg-caido dentro del tiempo límite.
  - step: 2
    accion: Invocar list_subjects con cluster reg-local.
    datos: []
    esperado: Respuesta correcta.
resultado_esperado: Error nombrando el cluster caído y consultas normales sobre el otro.
estado: activo
finding_ids: []
```

## ES_SPEC1_029_respuesta_grande

```yaml
id: ES_SPEC1_029_respuesta_grande
descripcion: Consultar un registry que devuelve más de 1 MiB.
objetivo: Verificar error por tamaño sin contenido parcial.
ac: SPEC-1-AC29
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: tamano
    tipo: fijo
    valor: "1048577 bytes"
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que responde 1048577 bytes.
pasos:
  - step: 1
    accion: Invocar get_schema_by_id.
    datos: [tamano]
    esperado: Error que indica que la respuesta excede el máximo.
resultado_esperado: Error sin contenido parcial.
estado: activo
finding_ids: []
```

## ES_SPEC1_030_estado_inesperado

```yaml
id: ES_SPEC1_030_estado_inesperado
descripcion: Consultar un registry que responde 500.
objetivo: Verificar error con estado y cluster, con el detalle del registry.
ac: SPEC-1-AC30
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: estado
    tipo: fijo
    valor: "500 con cuerpo: fallo interno de prueba"
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que responde 500.
pasos:
  - step: 1
    accion: Invocar list_subjects.
    datos: [estado]
    esperado: Error con estado 500, cluster y el texto fallo interno de prueba.
resultado_esperado: Error que conserva el detalle informado por el registry.
estado: activo
finding_ids: []
```

## ES_SPEC1_031_esquema_no_avro

```yaml
id: ES_SPEC1_031_esquema_no_avro
descripcion: Consultar un subject cuyo schemaType es JSON o PROTOBUF.
objetivo: Verificar rechazo explícito.
ac: SPEC-1-AC31
canal: api
flujo: negativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: schemaType
    tipo: fijo
    valor: PROTOBUF
condiciones:
  - tipo: precondicion
    descripcion: Registry simulado que devuelve schemaType PROTOBUF.
pasos:
  - step: 1
    accion: Invocar get_schema con subject de ese tipo.
    datos: [schemaType]
    esperado: Error indicando que solo se soportan esquemas Avro.
resultado_esperado: Error de tipo no soportado, sin devolver el esquema.
estado: activo
finding_ids: []
```
