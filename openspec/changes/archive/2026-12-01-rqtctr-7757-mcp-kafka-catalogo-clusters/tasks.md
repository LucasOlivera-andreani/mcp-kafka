# Tasks

## Contexto remoto consultado

| Fase / grupo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| Proposal / tasks | `calidad` | — | — | PENDIENTE: no disponible en el MCP `atlas` (declarado en `proposal.md`). Los gates de coverage no están definidos; completar tareas no los acredita. |
| Proposal / tasks | `seguridad` | — | — | PENDIENTE: no disponible en el MCP `atlas` (declarado en `proposal.md`, DISC-06). |

## 1. Paquete de catálogo: defaults, validación y persistencia (SPEC-1)

- [x] 1.1 Crear el paquete `catalog` con `Registry`, entrada `Cluster`, defaults embebidos (`test`, `qa`, `prod-aks`, `prod-cce`, con `verified=false` en qa y prod, DISC-01) y validación (nombre, bootstrap vía `ParseBrokers`, registry http/https, sin credenciales)
      - Verificación: `go build ./...` y `go test ./catalog/...` en verde
- [x] 1.2 Persistencia en archivo JSON de usuario con overrides, escritura atómica, recarga previa a cada cambio, ruta por defecto en `UserConfigDir` y rechazo de archivo corrupto sin sobrescribir
      - Verificación: tests del paquete en verde
- [x] 1.3 Test Funcional: ES_SPEC1_001, ES_SPEC1_002 y ES_SPEC1_009 (defaults, verificación y listado)
      - Verificación: pasan en verde
- [x] 1.4 Test Funcional: ES_SPEC1_010 a ES_SPEC1_012 (alta válida, duplicado, datos inválidos; error_guessing, DISC-06)
      - Verificación: pasan en verde
- [x] 1.5 Test Funcional: ES_SPEC1_014 a ES_SPEC1_018 (override, actualización, baja, restauración, default no eliminable)
      - Verificación: pasan en verde
- [x] 1.6 Test Integración BBDD: ES_SPEC1_019 a ES_SPEC1_021 (ruta, archivo corrupto, escritura atómica)
      - Verificación: pasan en verde
- [x] 1.7 Control de seguridad: sin credenciales en el catálogo ni en logs (ES_SPEC1_023, DISC-06)
      - Verificación: test que confirma rechazo de usuario y contraseña

## 2. Pool de clientes y parámetro `cluster` (SPEC-1)

- [x] 2.1 Implementar `ClientPool` con mutex, creación bajo demanda, reutilización y cierre en `Update`/`Remove`; tests de concurrencia con ejecuciones repetidas (DISC-08)
      - Verificación: ES_SPEC1_006 a ES_SPEC1_008 en verde
- [x] 2.2 Agregar `Cluster` a `Request`, resolver con `clientFor(ctx, req.Cluster)` como primer paso de cada handler y emitir los errores de cluster ausente e inexistente
      - Verificación: `go build ./...`; ES_SPEC1_003 a ES_SPEC1_005 en verde
- [x] 2.3 Test Regresión: las 7 tools existentes con `cluster` contra el Kafka local
      - Verificación: pasan en verde
- [x] 2.4 Instrumentación: logs `catalog.*` y `cluster` en `tool.invoked`
      - Verificación: ES_SPEC1_022 visible en stderr

## 3. Tools de gestión (SPEC-1)

- [x] 3.1 Implementar y registrar `list_clusters`, `add_cluster`, `update_cluster` y `remove_cluster`
      - Verificación: `tools/list` las incluye; ES_SPEC1_009 a ES_SPEC1_018 en verde
- [x] 3.2 Actualizar `TestRegisterToolsReadOnly` para las tools de gestión
      - Verificación: `go test ./...` en verde

## 4. Conexión por entrada y retiro de flags (SPEC-2)

- [x] 4.1 Retirar `--bootstrap-servers`, `--schema-registry-url` y `--tls-ca-file`; agregar `--clusters-file`; construir el cliente desde la entrada del catálogo
      - Verificación: ES_SPEC2_004 en verde
- [x] 4.2 Test Integración API: ES_SPEC2_001 a ES_SPEC2_003 (TLS, sin TLS, certificado no confiable) usando entradas del catálogo
      - Verificación: pasan en verde contra el docker-compose

## 5. Documentación

- [x] 5.1 Actualizar `README.md`: catálogo, clusters por defecto, tools de gestión, `--clusters-file`, migración de flags y configuración del cliente MCP
      - Verificación: el comando documentado se ejecuta tal cual

## Seguimiento posterior

- Verificar hosts y versión ccompat de qa, prod-aks y prod-cce (DISC-01).
- Smoke contra el cluster `test` real: pendiente de provisión.
- Escenarios globales SG-001 a SG-004: no generan tareas de test en esta fase.
- Skills `calidad` y `seguridad`: pendientes de disponibilidad en el MCP `atlas`.

## Workflow follow-up

- Verificar (`/sdd-verify`), resolver hallazgos (`/sdd-fix`), archivar y publicar el PR.
