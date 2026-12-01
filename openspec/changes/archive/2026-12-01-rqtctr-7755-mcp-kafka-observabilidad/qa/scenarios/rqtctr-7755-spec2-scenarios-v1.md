# Escenarios — SPEC-2: kafka-consumer-lag

Archivo `rqtctr-7755-spec2-scenarios-v1.md`. Deriva de `rqtctr-7755-spec2-strategy-v1.md`.

## ES_SPEC2_001_grupo_con_lag

```yaml
id: ES_SPEC2_001_grupo_con_lag
descripcion: Consultar el lag de un grupo con mensajes pendientes.
objetivo: Verificar lag por partición y total.
ac: SPEC-2-AC1
canal: api
flujo: happy_path
tecnica: recalculo
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-lag
  - nombre: topic
    tipo: fijo
    valor: test-lag
condiciones:
  - Grupo con offsets confirmados y 7 mensajes publicados después.
pasos:
  - numero: 1
    accion: Invocar get_consumer_lag con el grupo.
    datos: [grupo]
resultado_esperado: Devuelve current offset, end offset y lag por partición; el total es 7.
estado: activo
finding_ids: []
```

## ES_SPEC2_002_filtro_por_topic

```yaml
id: ES_SPEC2_002_filtro_por_topic
descripcion: Consultar lag filtrando un topic de un grupo con varios.
objetivo: Verificar que solo se informa el topic pedido.
ac: SPEC-2-AC2
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-multi
  - nombre: topic
    tipo: fijo
    valor: test-lag
condiciones:
  - Grupo que consume test-lag y test-lag-2.
pasos:
  - numero: 1
    accion: Invocar get_consumer_lag con grupo y topic test-lag.
    datos: [grupo, topic]
resultado_esperado: La respuesta incluye únicamente test-lag.
estado: activo
finding_ids: []
```

## ES_SPEC2_003_grupo_inexistente

```yaml
id: ES_SPEC2_003_grupo_inexistente
descripcion: Consultar un grupo que no existe.
objetivo: Verificar mensaje claro.
ac: SPEC-2-AC3
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-no-existe
condiciones:
  - Grupo inexistente.
pasos:
  - numero: 1
    accion: Invocar get_consumer_lag con el grupo.
    datos: [grupo]
resultado_esperado: Error o mensaje que indica que el grupo no existe.
estado: activo
finding_ids: []
```

## ES_SPEC2_004_sin_offsets

```yaml
id: ES_SPEC2_004_sin_offsets
descripcion: Consultar un grupo sin offsets confirmados.
objetivo: Verificar que no se inventa un lag.
ac: SPEC-2-AC4
canal: api
flujo: alternativo
tecnica: transicion_estados
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-nuevo
condiciones:
  - Grupo creado sin commits.
pasos:
  - numero: 1
    accion: Invocar get_consumer_lag con el grupo.
    datos: [grupo]
resultado_esperado: Indica que no hay offsets confirmados, sin valores de lag inventados.
estado: activo
finding_ids: []
```

## ES_SPEC2_005_listar_grupos

```yaml
id: ES_SPEC2_005_listar_grupos
descripcion: Listar los grupos de consumo.
objetivo: Verificar id y estado de cada grupo.
ac: SPEC-2-AC5
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-lag
condiciones:
  - Al menos un grupo activo y uno vacío.
pasos:
  - numero: 1
    accion: Invocar list_consumer_groups.
    datos: []
resultado_esperado: Lista cada grupo con su estado.
estado: activo
finding_ids: []
```

## ES_SPEC2_006_broker_inaccesible

```yaml
id: ES_SPEC2_006_broker_inaccesible
descripcion: Consultar lag con el broker caído.
objetivo: Verificar error explícito dentro del timeout.
ac: SPEC-2-AC6
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: grupo
    tipo: fijo
    valor: grp-lag
condiciones:
  - Servidor apuntando a un broker detenido.
pasos:
  - numero: 1
    accion: Invocar get_consumer_lag.
    datos: [grupo]
resultado_esperado: Error de conexión explícito dentro del tiempo límite, sin quedarse colgado.
estado: activo
finding_ids: []
```
