# Escenarios — SPEC-2: kafka-connectivity

Archivo `rqtctr-7757-spec2-scenarios-v1.md`. Deriva de `rqtctr-7757-spec2-strategy-v1.md`.

## ES_SPEC2_001_conexion_tls

```yaml
id: ES_SPEC2_001_conexion_tls
descripcion: Conectar a un cluster del catálogo con bootstrap ssl:// y CA confiable.
objetivo: Verificar handshake TLS.
ac: SPEC-2-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: bootstrap
    tipo: fijo
    valor: ssl://localhost:9093
  - nombre: ca_file
    tipo: fijo
    valor: certs/test-ca.pem
condiciones:
  - Broker local con listener TLS firmado por test-ca; cluster tls-local en el catálogo con esos datos.
pasos:
  - numero: 1
    accion: Invocar list_topics con cluster tls-local.
    datos: [bootstrap, ca_file]
resultado_esperado: Conexión TLS establecida y se listan los topics.
estado: activo
finding_ids: []
```

## ES_SPEC2_002_sin_tls

```yaml
id: ES_SPEC2_002_sin_tls
descripcion: Conectar a un cluster del catálogo sin TLS.
objetivo: Verificar conexión sin cifrado cuando la entrada no usa ssl://.
ac: SPEC-2-AC2
canal: api
flujo: alternativo
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: bootstrap
    tipo: fijo
    valor: localhost:9092
condiciones:
  - Cluster local en el catálogo sin TLS.
pasos:
  - numero: 1
    accion: Invocar list_topics con cluster local.
    datos: [bootstrap]
resultado_esperado: Conecta sin TLS y lista los topics.
estado: activo
finding_ids: []
```

## ES_SPEC2_003_certificado_no_confiable

```yaml
id: ES_SPEC2_003_certificado_no_confiable
descripcion: Conectar a un cluster TLS con una CA que no lo firma.
objetivo: Verificar error de certificado explícito.
ac: SPEC-2-AC3
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: bootstrap
    tipo: fijo
    valor: ssl://localhost:9093
  - nombre: ca_file
    tipo: fijo
    valor: certs/otro-ca.pem
condiciones:
  - Cluster tls-malca en el catálogo con la CA distinta.
pasos:
  - numero: 1
    accion: Invocar list_topics con cluster tls-malca.
    datos: [bootstrap, ca_file]
resultado_esperado: Error que indica certificado no confiable; no se conecta.
estado: activo
finding_ids: []
```

## ES_SPEC2_004_flags_retirados

```yaml
id: ES_SPEC2_004_flags_retirados
descripcion: Iniciar el servidor con los flags retirados.
objetivo: Verificar rechazo de --bootstrap-servers, --schema-registry-url y --tls-ca-file.
ac: SPEC-2-AC4
canal: api
flujo: negativo
tecnica: error_guessing
datos_requeridos:
  - nombre: flag
    tipo: fijo
    valor: --bootstrap-servers localhost:9092
condiciones:
  - Binario compilado.
pasos:
  - numero: 1
    accion: Iniciar el servidor con cada flag retirado.
    datos: [flag]
resultado_esperado: El servidor rechaza el flag como desconocido y no arranca.
estado: activo
finding_ids: []
```
