# Escenarios — SPEC-1: kafka-message-reading

Archivo `rqtctr-7755-spec1-scenarios-v1.md`. Deriva de `rqtctr-7755-spec1-strategy-v1.md`. Datos sintéticos (DISC-05).

## ES_SPEC1_001_lectura_por_offset

```yaml
id: ES_SPEC1_001_lectura_por_offset
descripcion: Leer mensajes de una partición desde un offset sin alterar offsets de grupos.
objetivo: Verificar lectura directa sin commit.
ac: SPEC-1-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-read
  - nombre: offset_inicial
    tipo: fijo
    valor: "0"
condiciones:
  - Topic test-read con 3 particiones y 10 mensajes en la partición 0.
pasos:
  - numero: 1
    accion: Invocar read_messages con topic, partición 0 y offset 0.
    datos: [topic, offset_inicial]
resultado_esperado: Devuelve los mensajes desde el offset 0 con key, offset, partición y timestamp; los offsets de grupos no cambian.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_002_offset_inexistente

```yaml
id: ES_SPEC1_002_offset_inexistente
descripcion: Leer con offset fuera de rango y con partición inexistente.
objetivo: Verificar error claro en valores límite.
ac: SPEC-1-AC2
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-read
  - nombre: particion_invalida
    tipo: fijo
    valor: "99"
condiciones:
  - Topic test-read con 3 particiones.
pasos:
  - numero: 1
    accion: Invocar read_messages con partición 99.
    datos: [topic, particion_invalida]
  - numero: 2
    accion: Invocar read_messages con offset menor al inicial de la partición.
    datos: [topic]
resultado_esperado: Ambas llamadas devuelven un error indicando partición u offset fuera de rango, sin lanzar excepción no controlada.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_003_topic_vacio

```yaml
id: ES_SPEC1_003_topic_vacio
descripcion: Leer un topic o rango sin mensajes.
objetivo: Verificar respuesta vacía válida.
ac: SPEC-1-AC3
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-empty
condiciones:
  - Topic test-empty creado sin mensajes.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-empty.
    datos: [topic]
resultado_esperado: Devuelve lista vacía sin error.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_004_busqueda_key_encontrada

```yaml
id: ES_SPEC1_004_busqueda_key_encontrada
descripcion: Buscar por key presente en varias particiones.
objetivo: Verificar que se devuelven todas las coincidencias.
ac: SPEC-1-AC4
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: key
    tipo: fijo
    valor: order-123
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - La key order-123 publicada en al menos 2 particiones (particionador custom).
pasos:
  - numero: 1
    accion: Invocar search_messages con key order-123.
    datos: [topic, key]
resultado_esperado: Devuelve todos los mensajes con esa key, de todas las particiones, con su partición y offset.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_005_key_inexistente

```yaml
id: ES_SPEC1_005_key_inexistente
descripcion: Buscar una key que no existe.
objetivo: Verificar resultado vacío con indicación de completitud.
ac: SPEC-1-AC5
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: key
    tipo: fijo
    valor: no-existe-xyz
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - Topic test-search sin esa key.
pasos:
  - numero: 1
    accion: Invocar search_messages con la key inexistente.
    datos: [topic, key]
resultado_esperado: Devuelve cero resultados y truncated=false.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_006_filtro_contiene

```yaml
id: ES_SPEC1_006_filtro_contiene
descripcion: Buscar mensajes cuyo payload contiene un texto.
objetivo: Verificar filtro sensible a mayúsculas.
ac: SPEC-1-AC6
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: texto
    tipo: fijo
    valor: ENTREGADO
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - Mensajes JSON con "ENTREGADO", con "entregado" y sin el texto.
pasos:
  - numero: 1
    accion: Invocar search_messages con contains=ENTREGADO.
    datos: [topic, texto]
resultado_esperado: Devuelve solo los mensajes que contienen exactamente ENTREGADO (case-sensitive).
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_007_filtro_no_contiene

```yaml
id: ES_SPEC1_007_filtro_no_contiene
descripcion: Buscar mensajes cuyo payload no contiene un texto.
objetivo: Verificar exclusión de no decodificados y tombstones.
ac: SPEC-1-AC7
canal: api
flujo: alternativo
tecnica: tabla_decision
datos_requeridos:
  - nombre: texto
    tipo: fijo
    valor: ENTREGADO
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - Mensajes con y sin el texto, un tombstone y un Avro no decodificable.
pasos:
  - numero: 1
    accion: Invocar search_messages con not_contains=ENTREGADO.
    datos: [topic, texto]
resultado_esperado: Devuelve solo mensajes decodificados sin el texto; no incluye tombstones ni no decodificados.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_008_busqueda_completa

```yaml
id: ES_SPEC1_008_busqueda_completa
descripcion: Recorrer la partición completa dentro de los límites.
objetivo: Verificar truncated=false al agotar los datos.
ac: SPEC-1-AC8
canal: api
flujo: happy_path
tecnica: valores_limite
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - Topic con volumen menor al máximo de resultados y al timeout.
pasos:
  - numero: 1
    accion: Invocar search_messages con un contenido presente en el último offset.
    datos: [topic]
resultado_esperado: Encuentra el mensaje del final de la partición y truncated=false.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_009_corte_por_limite

```yaml
id: ES_SPEC1_009_corte_por_limite
descripcion: Búsqueda que alcanza el máximo de resultados o el timeout.
objetivo: Verificar corte controlado con último offset por partición.
ac: SPEC-1-AC9
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: max_results
    tipo: fijo
    valor: "5"
  - nombre: topic
    tipo: fijo
    valor: test-search
condiciones:
  - Más de 5 coincidencias disponibles.
pasos:
  - numero: 1
    accion: Invocar search_messages con max_results=5.
    datos: [topic, max_results]
  - numero: 2
    accion: Invocar con timeout bajo (1 s) sobre un topic grande.
    datos: [topic]
resultado_esperado: Devuelve resultados parciales con truncated=true y el último offset leído por partición.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_010_cancelacion

```yaml
id: ES_SPEC1_010_cancelacion
descripcion: Cancelar una búsqueda en curso.
objetivo: Verificar liberación de lecturas por partición.
ac: SPEC-1-AC10
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-big
condiciones:
  - Topic grande que haga durar la búsqueda varios segundos.
pasos:
  - numero: 1
    accion: Iniciar search_messages y cancelar la solicitud a mitad.
    datos: [topic]
resultado_esperado: La búsqueda termina rápido, sin lecturas colgadas ni conexiones abiertas.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_011_publicado_en_plazo

```yaml
id: ES_SPEC1_011_publicado_en_plazo
descripcion: Esperar un mensaje por key que se publica durante la espera.
objetivo: Verificar wait_for_message exitoso.
ac: SPEC-1-AC11
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: key
    tipo: generado
    condiciones: UUID único por ejecución.
  - nombre: topic
    tipo: fijo
    valor: test-wait
condiciones:
  - Topic test-wait existente.
pasos:
  - numero: 1
    accion: Invocar wait_for_message con key y timeout 30 s.
    datos: [topic, key]
  - numero: 2
    accion: Publicar un mensaje con esa key a los 5 s.
    datos: [topic, key]
resultado_esperado: Devuelve el mensaje con partición y offset antes del timeout.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_012_timeout_sin_publicacion

```yaml
id: ES_SPEC1_012_timeout_sin_publicacion
descripcion: Esperar un mensaje que nunca se publica.
objetivo: Verificar resultado "no publicado" sin error de infraestructura.
ac: SPEC-1-AC12
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: key
    tipo: generado
    condiciones: UUID único sin publicar.
  - nombre: topic
    tipo: fijo
    valor: test-wait
condiciones:
  - Topic test-wait existente.
pasos:
  - numero: 1
    accion: Invocar wait_for_message con timeout 3 s.
    datos: [topic, key]
resultado_esperado: Devuelve "no publicado en el plazo" tras ~3 s, sin error.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_013_timeout_excede_maximo

```yaml
id: ES_SPEC1_013_timeout_excede_maximo
descripcion: Pedir un timeout mayor al máximo configurado.
objetivo: Verificar ajuste e informe del valor efectivo.
ac: SPEC-1-AC13
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: timeout_solicitado
    tipo: fijo
    valor: "99999"
  - nombre: topic
    tipo: fijo
    valor: test-wait
condiciones:
  - Máximo configurado conocido.
pasos:
  - numero: 1
    accion: Invocar wait_for_message con timeout 99999 s.
    datos: [topic, timeout_solicitado]
resultado_esperado: El servidor limita el timeout al máximo y lo informa en la respuesta.
estado: activo
finding_ids: [DISC-05]
```

## ES_SPEC1_014_value_no_avro_o_tombstone

```yaml
id: ES_SPEC1_014_value_no_avro_o_tombstone
descripcion: Leer mensajes con value de texto plano y con value nulo.
objetivo: Verificar degradación sin error.
ac: SPEC-1-AC14
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-mixed
condiciones:
  - Topic con un mensaje de texto plano y un tombstone.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-mixed.
    datos: [topic]
resultado_esperado: El texto se devuelve tal cual y el tombstone con value nulo, sin error de decodificación.
estado: activo
finding_ids: [DISC-05]
```
