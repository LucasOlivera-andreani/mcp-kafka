# Tasks

## Contexto remoto consultado

| Fase / grupo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| Proposal / tasks | `calidad` | — | — | PENDIENTE: MCP `atlas` no disponible (declarado en `proposal.md`, DISC-02). Los gates de coverage no están definidos; completar tareas no los acredita. |
| Proposal / tasks | `seguridad` | — | — | PENDIENTE: MCP `atlas` no disponible (declarado en `proposal.md`, DISC-02). |

## 1. Cliente de registry y pool (SPEC-1)

- [ ] 1.1 Crear `kafka/registry.go` con `RegistryClient`, `doGet` compartido (timeout 10 s, tope 1 MiB), `url.PathEscape` en segmentos, traducción de errores nombrando el cluster y rechazo de esquemas no Avro
      - Verificación: `go build ./...` y tests con `httptest` en verde
- [ ] 1.2 Agregar `registries` a `ClientPool` con `Registry(name)`, error si el cluster no tiene URL, e invalidación y cierre junto al cliente Kafka
      - Verificación: tests del pool en verde; ES_SPEC1_003
- [ ] 1.3 Test Funcional e Integración API del cliente: ES_SPEC1_028 a ES_SPEC1_031 (registry caído, respuesta grande, estado inesperado, no Avro)
      - Verificación: pasan en verde
- [ ] 1.4 Test Concurrencia: ES_SPEC1_007 paso 2 (20 invocaciones paralelas al mismo cluster, ejecuciones repetidas)
      - Verificación: pasa en verde sin fallos intermitentes
- [ ] 1.5 Control de seguridad: validación de entradas antes de la red y sin credenciales en logs (design: Security)
      - Verificación: test que confirma cero peticiones con entrada inválida (ES_SPEC1_012, ES_SPEC1_017, ES_SPEC1_020)

## 2. Tools de consulta (SPEC-1)

- [ ] 2.1 Crear `handler_registry.go` con `list_subjects`, `get_schema` y `list_schema_versions`, `cluster` obligatorio y `logInvocation`
      - Verificación: `go build ./...`
- [ ] 2.2 Test Funcional: ES_SPEC1_001 a ES_SPEC1_006 (cluster ausente, inexistente, sin registry, listado, filtro, vacío)
      - Verificación: pasan en verde
- [ ] 2.3 Test Funcional: ES_SPEC1_007 a ES_SPEC1_014 (esquema por topic, clave y valor, versión, errores, versiones)
      - Verificación: pasan en verde
- [ ] 2.4 Agregar `get_schema_by_id` y test Funcional ES_SPEC1_015 a ES_SPEC1_017
      - Verificación: pasan en verde
- [ ] 2.5 Agregar `check_schema_compatibility` y `get_compatibility_config` con interpretación tolerante (DISC-01); tests ES_SPEC1_018 a ES_SPEC1_025
      - Verificación: pasan en verde con registry simulado
- [ ] 2.6 Test: ES_SPEC1_026 (solo GET, y POST solo a `/compatibility`) y ES_SPEC1_027 (log `tool.invoked`)
      - Verificación: pasan en verde
- [ ] 2.7 Test Integración API contra el Apicurio local `ccompat/v7` con esquema sembrado (ES_SPEC1_004, 007, 015, 018)
      - Verificación: pasan en verde con el docker-compose

## 3. Registro de tools y documentación (SPEC-2)

- [ ] 3.1 Registrar las 6 tools en `registerTools` y ampliar `TestRegisterToolsReadOnly` (ES_SPEC2_001)
      - Verificación: `go test ./...` en verde y `tools/list` devuelve 17 tools
- [ ] 3.2 Actualizar `README.md` con las 6 tools, el registry por cluster y ejemplos de diagnóstico de serialización
      - Verificación: el ejemplo documentado se ejecuta tal cual

## Seguimiento posterior

- Verificar `/compatibility` y `/config` contra el Apicurio real de `test`, `qa` y producción (DISC-01); requiere VPN, pendiente de provisión.
- Smoke contra el registry del cluster `test` real: pendiente de provisión.
- Escenarios globales SG-001 a SG-003: no generan tareas de test en esta fase.
- Skills `calidad` y `seguridad`: pendientes de disponibilidad en el MCP `atlas`.

## Workflow follow-up

- Verificar (`/sdd-verify`), resolver hallazgos (`/sdd-fix`), archivar y publicar el PR.
