# Escenarios — SPEC-3: avro-schema-decoding

Archivo `rqtctr-7755-spec3-scenarios-v1.md`. Deriva de `rqtctr-7755-spec3-strategy-v1.md`. Ruta ccompat sujeta a DISC-03.

## ES_SPEC3_001_avro_decodificado

```yaml
id: ES_SPEC3_001_avro_decodificado
descripcion: Leer un mensaje Avro con formato Confluent y schema en Apicurio.
objetivo: Verificar decodificación a JSON.
ac: SPEC-3-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-avro
  - nombre: registry_url
    tipo: fijo
    valor: http://localhost:8081
condiciones:
  - Schema registrado en Apicurio local y mensaje con byte mágico 0x00 y schema id válido.
pasos:
  - numero: 1
    accion: Invocar read_messages con --schema-registry-url configurado.
    datos: [topic, registry_url]
resultado_esperado: El value se devuelve como JSON decodificado con los campos del schema.
estado: activo
finding_ids: [DISC-03]
```

## ES_SPEC3_002_registry_inaccesible

```yaml
id: ES_SPEC3_002_registry_inaccesible
descripcion: Leer mensajes Avro con el registry detenido.
objetivo: Verificar degradación sin perder mensajes.
ac: SPEC-3-AC2
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-avro
condiciones:
  - Apicurio local detenido y caché vacía.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-avro.
    datos: [topic]
resultado_esperado: Los mensajes se devuelven sin decodificar con error de decodificación por mensaje; la llamada no falla.
estado: activo
finding_ids: [DISC-03]
```

## ES_SPEC3_003_schema_id_desconocido

```yaml
id: ES_SPEC3_003_schema_id_desconocido
descripcion: Leer un mensaje cuyo schema id no existe en el registry.
objetivo: Verificar error por mensaje sin afectar a los demás.
ac: SPEC-3-AC3
canal: api
flujo: negativo
tecnica: valores_limite
datos_requeridos:
  - nombre: schema_id
    tipo: fijo
    valor: "2147483647"
  - nombre: topic
    tipo: fijo
    valor: test-avro
condiciones:
  - Mensaje con ese schema id junto a otros válidos.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-avro.
    datos: [topic, schema_id]
resultado_esperado: Ese mensaje informa schema desconocido; los demás se decodifican.
estado: activo
finding_ids: [DISC-03]
```

## ES_SPEC3_004_registry_no_configurado

```yaml
id: ES_SPEC3_004_registry_no_configurado
descripcion: Leer mensajes Avro sin configurar registry.
objetivo: Verificar advertencia y valor sin decodificar.
ac: SPEC-3-AC4
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-avro
condiciones:
  - Servidor iniciado sin --schema-registry-url.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-avro.
    datos: [topic]
resultado_esperado: Devuelve el value sin decodificar con advertencia de registry no configurado.
estado: activo
finding_ids: []
```

## ES_SPEC3_005_sin_byte_magico

```yaml
id: ES_SPEC3_005_sin_byte_magico
descripcion: Leer un value cuyo primer byte no es 0x00.
objetivo: Verificar que se trata como texto o binario sin consultar el registry.
ac: SPEC-3-AC5
canal: api
flujo: alternativo
tecnica: valores_limite
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: test-mixed
condiciones:
  - Mensaje de texto plano con registry configurado.
pasos:
  - numero: 1
    accion: Invocar read_messages sobre test-mixed.
    datos: [topic]
resultado_esperado: El value se devuelve como texto y no se hace ninguna consulta al registry.
estado: activo
finding_ids: []
```
