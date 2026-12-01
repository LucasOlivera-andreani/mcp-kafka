# Escenarios Globales (E2E) — MCP Kafka: catálogo de clusters

| Campo | Valor |
|---|---|
| **Requerimiento** | RQTCTR-7757 — MCP Kafka: catálogo de clusters |
| **Nivel** | GLOBAL |
| **Specs de referencia** | SPEC-1 v1, SPEC-2 v1 |
| **Estado de habilitación** | Habilitada con observaciones |

Archivo `rqtctr-7757-scenarios-global-v1.md`. Deriva de `rqtctr-7757-strategy-global-v1.md` §2. Ejecución requerida en local.

## Escenario 1

```yaml
id: SG-001
descripcion: >
  Ejecutar una tool eligiendo por nombre un cluster del catálogo con URL ssl:// y obtener datos decodificados con su Apicurio.
objetivo: >
  Verificar la cadena resolución del cluster, conexión TLS y decodificación por el registry del mismo cluster.
canal: api
acs:
  - SPEC-1-AC5
  - SPEC-2-AC1
flujos: happy_path
estado: activo
finding_ids: [DISC-01]
```

## Escenario 2

```yaml
id: SG-002
descripcion: >
  Agregar con add_cluster un Kafka local sin TLS y consultarlo de inmediato sin reiniciar.
objetivo: >
  Verificar que el alta es utilizable en la misma sesión y conecta sin TLS.
canal: api
acs:
  - SPEC-1-AC10
  - SPEC-2-AC2
flujos: alternativo
estado: activo
finding_ids: [DISC-06]
```

## Escenario 3

```yaml
id: SG-003
descripcion: >
  Invocar una tool sobre un cluster caído y luego sobre otro sano del mismo catálogo.
objetivo: >
  Verificar que el fallo de un cluster no afecta a los demás.
canal: api
acs:
  - SPEC-1-AC8
  - SPEC-2-AC1
flujos: negativo
estado: activo
finding_ids: [DISC-08]
```

## Escenario 4

```yaml
id: SG-004
descripcion: >
  Invocar una tool sobre un cluster TLS del catálogo con una CA que no firma su certificado.
objetivo: >
  Verificar error de certificado explícito referido al cluster elegido.
canal: api
acs:
  - SPEC-1-AC5
  - SPEC-2-AC3
flujos: negativo
estado: activo
finding_ids: []
```
