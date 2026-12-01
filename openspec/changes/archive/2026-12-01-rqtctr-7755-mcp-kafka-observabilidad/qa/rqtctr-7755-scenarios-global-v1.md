# Escenarios Globales (E2E) — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio

| Campo | Valor |
|---|---|
| **Requerimiento** | RQTCTR-7755 — MCP Kafka |
| **Nivel** | GLOBAL |
| **Specs de referencia** | SPEC-1 v1, SPEC-2 v1, SPEC-3 v1, SPEC-4 v1 |
| **Estado de habilitación** | Habilitada con observaciones |

Archivo `rqtctr-7755-scenarios-global-v1.md`. Deriva de `rqtctr-7755-strategy-global-v1.md` §2.

---

## Escenario 1

```yaml
id: SG-001
descripcion: >
  Buscar por key un mensaje Avro publicado con el estándar Confluent a través de una conexión TLS y obtenerlo decodificado en JSON.
objetivo: >
  Verificar la cadena conexión TLS, búsqueda por key y decodificación contra el registry.
canal: api
acs:
  - SPEC-1-AC4
  - SPEC-3-AC1
  - SPEC-4-AC1
flujos: happy_path
estado: activo
finding_ids: [DISC-02, DISC-03]
```

## Escenario 2

```yaml
id: SG-002
descripcion: >
  Verificar la publicación de un mensaje por key mientras el registry está inaccesible.
objetivo: >
  Verificar que la verificación devuelve el mensaje sin decodificar y con error de decodificación.
canal: api
acs:
  - SPEC-1-AC11
  - SPEC-3-AC2
flujos: alternativo
estado: activo
finding_ids: [DISC-03]
```

## Escenario 3

```yaml
id: SG-003
descripcion: >
  Medir el lag de un grupo, leer y buscar mensajes del mismo topic y volver a medir el lag.
objetivo: >
  Verificar que las lecturas no alteran los offsets confirmados ni el lag del grupo.
canal: api
acs:
  - SPEC-1-AC1
  - SPEC-2-AC1
flujos: happy_path
estado: activo
finding_ids: []
```

## Escenario 4

```yaml
id: SG-004
descripcion: >
  Listar las tools del servidor y usar las de lectura, lag y listado de grupos.
objetivo: >
  Verificar que el servidor expone solo tools de lectura y que estas operan.
canal: api
acs:
  - SPEC-4-AC4
  - SPEC-1-AC1
  - SPEC-2-AC5
flujos: happy_path
estado: activo
finding_ids: []
```

## Escenario 5

```yaml
id: SG-005
descripcion: >
  Ejecutar una búsqueda mientras el broker deja de responder.
objetivo: >
  Verificar que la búsqueda termina con error explícito dentro del tiempo límite y libera sus lecturas.
canal: api
acs:
  - SPEC-1-AC9
  - SPEC-4-AC7
flujos: negativo
estado: activo
finding_ids: []
```
