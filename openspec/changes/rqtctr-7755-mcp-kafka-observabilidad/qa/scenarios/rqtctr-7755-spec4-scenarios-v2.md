# Escenarios — SPEC-4: kafka-connectivity

Archivo `rqtctr-7755-spec4-scenarios-v2.md` (v2: corrige el flag `--brokers` por `--bootstrap-servers`, QA-01). Deriva de `rqtctr-7755-spec4-strategy-v1.md`. TLS/SASL sujetos a DISC-02.

## ES_SPEC4_001_conexion_tls

```yaml
id: ES_SPEC4_001_conexion_tls
descripcion: Conectar a un broker con URL ssl:// y CA confiable.
objetivo: Verificar handshake TLS.
ac: SPEC-4-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: brokers
    tipo: fijo
    valor: ssl://localhost:9093
  - nombre: ca_file
    tipo: fijo
    valor: certs/test-ca.pem
condiciones:
  - Broker local con listener TLS y certificado firmado por test-ca.
pasos:
  - numero: 1
    accion: Iniciar el servidor con --bootstrap-servers ssl://localhost:9093 y --tls-ca-file; invocar list_topics.
    datos: [brokers, ca_file]
resultado_esperado: Conexión establecida con TLS y list_topics devuelve los topics.
estado: activo
finding_ids: [DISC-02]
```

## ES_SPEC4_002_sin_tls_flags_actuales

```yaml
id: ES_SPEC4_002_sin_tls_flags_actuales
descripcion: Conectar sin TLS con los flags previos.
objetivo: Verificar compatibilidad hacia atrás.
ac: SPEC-4-AC2
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: brokers
    tipo: fijo
    valor: localhost:9092
condiciones:
  - Kafka local sin TLS.
pasos:
  - numero: 1
    accion: Iniciar con --bootstrap-servers localhost:9092 e invocar list_topics.
    datos: [brokers]
resultado_esperado: Funciona sin cambios en la configuración.
estado: activo
finding_ids: []
```

## ES_SPEC4_003_certificado_no_confiable

```yaml
id: ES_SPEC4_003_certificado_no_confiable
descripcion: Conectar a un broker TLS con un CA que no lo firma.
objetivo: Verificar error de certificado explícito.
ac: SPEC-4-AC3
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: brokers
    tipo: fijo
    valor: ssl://localhost:9093
  - nombre: ca_file
    tipo: fijo
    valor: certs/otro-ca.pem
condiciones:
  - Broker TLS local y CA distinto.
pasos:
  - numero: 1
    accion: Iniciar con el CA incorrecto e invocar list_topics.
    datos: [brokers, ca_file]
resultado_esperado: Error indicando que el certificado no es confiable; no se conecta.
estado: activo
finding_ids: [DISC-02]
```

## ES_SPEC4_004_tools_solo_lectura

```yaml
id: ES_SPEC4_004_tools_solo_lectura
descripcion: Listar las tools expuestas.
objetivo: Verificar que solo hay tools de lectura.
ac: SPEC-4-AC4
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: brokers
    tipo: fijo
    valor: localhost:9092
condiciones:
  - Servidor iniciado.
pasos:
  - numero: 1
    accion: Solicitar tools/list al servidor MCP.
    datos: [brokers]
resultado_esperado: Expone list_topics, describe_topic, list_consumer_groups, get_consumer_lag, read_messages, search_messages y wait_for_message; no expone create_topic, delete_topic, produce_message ni consume_messages.
estado: activo
finding_ids: []
```

## ES_SPEC4_005_numeracion_list_topics

```yaml
id: ES_SPEC4_005_numeracion_list_topics
descripcion: Listar topics verificando la numeración.
objetivo: Verificar correlación correcta con 1 y 3 topics.
ac: SPEC-4-AC5
canal: api
flujo: happy_path
tecnica: valores_limite
datos_requeridos:
  - nombre: cantidad_topics
    tipo: fijo
    valor: "3"
condiciones:
  - Kafka con 3 topics y luego con 1.
pasos:
  - numero: 1
    accion: Invocar list_topics con 3 topics.
    datos: [cantidad_topics]
  - numero: 2
    accion: Invocar list_topics con 1 topic.
    datos: []
resultado_esperado: La numeración es 1, 2, 3 y luego 1, sin saltos ni duplicados.
estado: activo
finding_ids: []
```

## ES_SPEC4_006_topic_inexistente

```yaml
id: ES_SPEC4_006_topic_inexistente
descripcion: Describir un topic que no existe.
objetivo: Verificar mensaje claro.
ac: SPEC-4-AC6
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: topic
    tipo: fijo
    valor: topic-no-existe
condiciones:
  - Topic inexistente.
pasos:
  - numero: 1
    accion: Invocar describe_topic.
    datos: [topic]
resultado_esperado: Error que indica que el topic no existe.
estado: activo
finding_ids: []
```

## ES_SPEC4_007_broker_caido

```yaml
id: ES_SPEC4_007_broker_caido
descripcion: Invocar una tool con el broker caído.
objetivo: Verificar error dentro del tiempo límite.
ac: SPEC-4-AC7
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: brokers
    tipo: fijo
    valor: localhost:9999
condiciones:
  - Ningún broker escuchando en el puerto.
pasos:
  - numero: 1
    accion: Invocar list_topics.
    datos: [brokers]
resultado_esperado: Error de conexión explícito dentro del tiempo límite configurado.
estado: activo
finding_ids: []
```
