# Tasks

## Contexto remoto consultado

| Fase / grupo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| Proposal / tasks | `calidad` | — | — | PENDIENTE: no disponible en el MCP `atlas` (declarado en `proposal.md`). Los gates de coverage no están definidos; completar tareas no los acredita. |
| Proposal / tasks | `seguridad` | — | — | PENDIENTE: no disponible en el MCP `atlas` (declarado en `proposal.md`, DISC-05). |

## 1. Migración a franz-go, conexión TLS y tools de solo lectura (SPEC-4)

- [ ] 1.1 Reemplazar Sarama por franz-go + kadm en `kafka/` (cliente, admin) y actualizar `go.mod`
      - Verificación: `go build ./...` y `go vet ./...` sin errores
- [ ] 1.2 Soportar URL `ssl://`, flag `--tls-ca-file` y SASL PLAIN/SCRAM configurable
      - Verificación: `go test ./kafka/...` del parseo de brokers y configuración TLS en verde
- [ ] 1.3 Registrar solo `list_topics`, `describe_topic` y las nuevas tools; deshabilitar sin borrar `create_topic`, `delete_topic`, `produce_message` y `consume_messages`
      - Verificación: `tools/list` no incluye las cuatro tools retiradas y el código sigue compilando
- [ ] 1.4 Corregir la numeración de `list_topics`
      - Verificación: caso ES_SPEC4_005 en verde
- [ ] 1.5 Agregar al `docker-compose.yaml` un listener TLS con certificados de prueba (generados por script, sin secretos reales)
      - Verificación: `docker compose up` levanta el broker y acepta conexión `ssl://`
- [ ] 1.6 Test Integración API: ES_SPEC4_001_conexion_tls (valores_limite/partición, DISC-02)
      - Verificación: pasa en verde contra el broker TLS local
- [ ] 1.7 Test Funcional: ES_SPEC4_002_sin_tls_flags_actuales
      - Verificación: pasa en verde contra Kafka local
- [ ] 1.8 Test Integración API: ES_SPEC4_003_certificado_no_confiable (error_guessing, DISC-02)
      - Verificación: pasa en verde; el error menciona certificado
- [ ] 1.9 Test Funcional: ES_SPEC4_004_tools_solo_lectura
      - Verificación: pasa en verde
- [ ] 1.10 Test Funcional: ES_SPEC4_005_numeracion_list_topics (valores_limite)
      - Verificación: pasa en verde con 3 y 1 topics
- [ ] 1.11 Test Funcional: ES_SPEC4_006_topic_inexistente
      - Verificación: pasa en verde
- [ ] 1.12 Test Funcional: ES_SPEC4_007_broker_caido
      - Verificación: pasa en verde; error dentro del timeout
- [ ] 1.13 Control de seguridad: verificar certificados del servidor (sin `InsecureSkipVerify`) y no registrar credenciales ni certificados en logs
      - Verificación: revisión del código y test que confirma el rechazo del certificado no confiable
- [ ] 1.14 Instrumentación: logs zap a stderr `tool.invoked` y `kafka.connect_failed`
      - Verificación: aparecen en stderr al ejecutar ES_SPEC4_001 y ES_SPEC4_007
- [ ] 1.15 Documentar flags de TLS/SASL y tools vigentes en `README.md`
      - Verificación: el comando documentado se ejecuta tal cual

## 2. Consumer lag y grupos (SPEC-2)

- [ ] 2.1 Implementar `list_consumer_groups` y `get_consumer_lag` (offsets confirmados vs. end offsets, filtro por topic, sin offsets, grupo inexistente)
      - Verificación: `go build ./...` y los tests de este grupo en verde
- [ ] 2.2 Test Funcional: ES_SPEC2_001_grupo_con_lag (recalculo)
      - Verificación: pasa en verde; total de lag = 7
- [ ] 2.3 Test Funcional: ES_SPEC2_002_filtro_por_topic
      - Verificación: pasa en verde
- [ ] 2.4 Test Funcional: ES_SPEC2_003_grupo_inexistente
      - Verificación: pasa en verde
- [ ] 2.5 Test Funcional: ES_SPEC2_004_sin_offsets (transicion_estados)
      - Verificación: pasa en verde
- [ ] 2.6 Test Funcional: ES_SPEC2_005_listar_grupos
      - Verificación: pasa en verde
- [ ] 2.7 Test Integración API: ES_SPEC2_006_broker_inaccesible
      - Verificación: pasa en verde; error dentro del timeout
- [ ] 2.8 Control de seguridad: las tools solo usan APIs de consulta (sin commit ni modificación de grupos)
      - Verificación: test que confirma offsets de grupo sin cambios tras invocar las tools
- [ ] 2.9 Instrumentación: `tool.invoked` con duración y resultado
      - Verificación: visible en stderr
- [ ] 2.10 Documentar las tools de lag en `README.md`
      - Verificación: el ejemplo documentado funciona

## 3. Decodificación Avro con Apicurio (SPEC-3)

- [ ] 3.1 Implementar `SchemaResolver` sobre la API compatible con Confluent de Apicurio, flag `--schema-registry-url`, caché por proceso y decodificación con `hamba/avro` (DISC-03)
      - Verificación: `go build ./...` y tests de este grupo en verde
- [ ] 3.2 Agregar Apicurio al `docker-compose.yaml` y script de carga de schemas y mensajes Avro de prueba
      - Verificación: el registry responde y los mensajes quedan publicados
- [ ] 3.3 Test Integración API: ES_SPEC3_001_avro_decodificado (DISC-03)
      - Verificación: pasa en verde contra Apicurio local
- [ ] 3.4 Test Integración API: ES_SPEC3_002_registry_inaccesible (error_guessing, DISC-03)
      - Verificación: pasa en verde
- [ ] 3.5 Test Integración API: ES_SPEC3_003_schema_id_desconocido (valores_limite, DISC-03)
      - Verificación: pasa en verde
- [ ] 3.6 Test Funcional: ES_SPEC3_004_registry_no_configurado
      - Verificación: pasa en verde
- [ ] 3.7 Test Funcional: ES_SPEC3_005_sin_byte_magico (valores_limite)
      - Verificación: pasa en verde
- [ ] 3.8 Test Concurrencia: lecturas paralelas que piden el mismo schema usan una sola consulta
      - Verificación: `go test -race ./...` en verde
- [ ] 3.9 Control de seguridad: limitar tamaño de respuesta del registry y timeout HTTP; no registrar payloads (DISC-05)
      - Verificación: test con respuesta excesiva y timeout
- [ ] 3.10 Instrumentación: log `schema.decode_failed` sin payload
      - Verificación: visible en stderr en ES_SPEC3_002
- [ ] 3.11 Documentar `--schema-registry-url` y ruta ccompat en `README.md`
      - Verificación: el comando documentado funciona contra Apicurio local

## 4. Lectura, búsqueda y espera de mensajes (SPEC-1)

- [ ] 4.1 Implementar `read_messages` por topic/partición/offset sin grupo ni commit
      - Verificación: tests ES_SPEC1_001 a 003 en verde
- [ ] 4.2 Implementar `search_messages` (key, contains, not_contains) con lectura paralela por partición, `max_results`, timeout y `truncated`
      - Verificación: tests ES_SPEC1_004 a 010 en verde
- [ ] 4.3 Implementar `wait_for_message` con timeout máximo configurable
      - Verificación: tests ES_SPEC1_011 a 013 en verde
- [ ] 4.4 Test Funcional: ES_SPEC1_001_lectura_por_offset
      - Verificación: pasa en verde; offsets de grupos sin cambio
- [ ] 4.5 Test Funcional: ES_SPEC1_002_offset_inexistente (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.6 Test Funcional: ES_SPEC1_003_topic_vacio (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.7 Test Integración API: ES_SPEC1_004_busqueda_key_encontrada
      - Verificación: pasa en verde
- [ ] 4.8 Test Funcional: ES_SPEC1_005_key_inexistente (error_guessing)
      - Verificación: pasa en verde
- [ ] 4.9 Test Funcional: ES_SPEC1_006_filtro_contiene
      - Verificación: pasa en verde
- [ ] 4.10 Test Funcional: ES_SPEC1_007_filtro_no_contiene (tabla_decision)
      - Verificación: pasa en verde
- [ ] 4.11 Test Funcional: ES_SPEC1_008_busqueda_completa (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.12 Test Funcional: ES_SPEC1_009_corte_por_limite (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.13 Test Concurrencia: ES_SPEC1_010_cancelacion (error_guessing)
      - Verificación: pasa en verde con `go test -race`
- [ ] 4.14 Test Integración API: ES_SPEC1_011_publicado_en_plazo
      - Verificación: pasa en verde
- [ ] 4.15 Test Funcional: ES_SPEC1_012_timeout_sin_publicacion (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.16 Test Funcional: ES_SPEC1_013_timeout_excede_maximo (valores_limite)
      - Verificación: pasa en verde
- [ ] 4.17 Test Funcional: ES_SPEC1_014_value_no_avro_o_tombstone
      - Verificación: pasa en verde
- [ ] 4.18 Test Regresión: lecturas y búsquedas no alteran offsets de grupos
      - Verificación: pasa en verde (equivale a SG-003 sin ser tarea E2E)
- [ ] 4.19 Control de seguridad: topes de resultados, de tamaño de respuesta y de timeout; datos sintéticos en pruebas (DISC-05)
      - Verificación: tests de topes en verde
- [ ] 4.20 Instrumentación: logs `search.partition_done` con partición, offsets y duración
      - Verificación: visible en stderr al ejecutar ES_SPEC1_008
- [ ] 4.21 Documentar `read_messages`, `search_messages` y `wait_for_message` en `README.md`
      - Verificación: los ejemplos documentados funcionan

## Seguimiento posterior

- Performance de búsqueda (SPEC-1, NFR-S01): línea base sobre topic de volumen real; requiere cluster QA (AMQ Streams), pendiente de provisión. Sin umbral (DISC-06).
- Smoke en QA para SPEC-1, SPEC-2, SPEC-3 y SPEC-4: requiere cluster QA y Apicurio QA, pendiente de provisión; valida DISC-02 (SASL/CA reales) y DISC-03 (ruta ccompat).
- Escenarios globales SG-001 a SG-005: no generan tareas de test en esta fase.
- Skills `calidad` y `seguridad`: pendientes de disponibilidad en el MCP `atlas`.

## Workflow follow-up

- Verificar (`/sdd-verify`), resolver hallazgos (`/sdd-fix`), archivar y publicar el PR.
