import json, os, subprocess

C = "rqtctr-7759-mcp-kafka-tools-apicurio-registry"
D = rf"openspec\changes\{C}\qa\execution"
H = open(r".qa\evidence\run-7759-verify\commit.txt").read().strip()
res = json.load(open(r".qa\evidence\run-7759-verify\results.json", encoding="utf-8"))["results"]


def ok(k):
    if k == "ES_SPEC1_007":
        return res["ES_SPEC1_007_a"]["pass"] and res["ES_SPEC1_007_b"]["pass"]
    return res[k]["pass"]


cases = ["ES_SPEC1_%03d" % i for i in range(1, 32)] + ["ES_SPEC2_001"]
fail = [k for k in cases if not ok(k)]
EV = ".qa/evidence/run-7759-verify/results.json, .qa/evidence/run-7759-verify/go-test-v.txt"
for f in os.listdir(D):
    os.remove(os.path.join(D, f))


def w(name, text):
    open(os.path.join(D, name), "w", encoding="utf-8", newline="\n").write(text)


w("execution-cycle.md", f"""# ExecutionCycle — RQTCTR-7759

## 1. Identificación del ciclo

- **execution_cycle_id:** `EC-RQTCTR-7759-001`
- **change_id:** `{C}`
- **execution_type:** `inicial`
- **previous_execution_cycle_id:** `no aplica`

## 2. Contexto de ejecución

- **environment:** `local`
- **environment_reference:** `docker compose: Apicurio 8081 (ccompat/v7) + registries simulados para 028-031`
- **build_reference:** `{H}`
- **executor_reference:** `ejecucion_directa, driver MCP stdio .qa/evidence/run7759_driver.py`

## 3. Planificación utilizada (referencias exactas)

- **strategy_specs:** `qa/strategies/rqtctr-7759-spec{{1,2}}-strategy-v1.md (v1)`
- **scenarios_global:** `qa/rqtctr-7759-scenarios-global-v1.md (v1)`
- **scenarios_specs:** `qa/scenarios/rqtctr-7759-spec{{1,2}}-scenarios-v1.md (v1)`

## 4. Alcance de esta corrida

- **included_specs:** `spec1, spec2 (v1)`
- **included_e2e_scenarios:** `ninguno`
- **discovery_restrictions:** `DISC-01 (comportamiento real de /compatibility y /config en Apicurio v6 del cluster test, sin VPN; se probó v7 local)`

## 5. Estado del ciclo

- **status:** `finalizado`

## 6. Resultados consolidados

- **planned_cases:** `32`
- **executed_cases:** `32`
- **passed_cases:** `{32 - len(fail)}`
- **failed_cases:** `{len(fail)} ({', '.join(fail)})`
- **blocked_cases:** `0`
- **result:** `parcial`

## 7. Referencias

- **spec_executions:** `SPE-RQTCTR-7759-spec1-001, SPE-RQTCTR-7759-spec2-001`
- **consolidated_report_reference:** `.qa/evidence/run-7759-verify/results.json`

## 8. Conclusión del ciclo

- **conclusion:** `{32 - len(fail)} de 32 pasaron; ES_SPEC1_022 falló (QA-01). ES_SPEC1_026 se verificó además con go test (TestCompatibilityToolsAndReadOnly). Escenarios globales no ejecutados (QA-03).`
""")


def spec(sid, cs):
    w(f"spec-execution-{sid}.md", f"""# SpecExecution — {sid}

- **spec_execution_id:** `SPE-RQTCTR-7759-{sid}-001`
- **execution_cycle_id:** `EC-RQTCTR-7759-001`
- **spec_version:** `v1`
- **included_cases:** `{cs[0]}..{cs[-1]}`
- **status:** `finalizado`
- **scope_cases:** `{len(cs)}`
- **executed_this_cycle:** `{len(cs)}`
- **reused_results:** `0`
- **pending_without_valid_coverage:** `0`
- **passed_cases:** `{sum(ok(k) for k in cs)}`
- **failed_cases:** `{sum(not ok(k) for k in cs)}`
- **scenario_executions:** `{', '.join('SE-' + k + '-001' for k in cs)}`
- **evidence_reference:** `{EV}`
- **validez_frente_a_cambios:** `vigente`
""")


spec("spec1", cases[:31])
spec("spec2", ["ES_SPEC2_001"])
for k in cases:
    sid = "spec1" if "SPEC1" in k else "spec2"
    p = ok(k)
    w(f"scenario-execution-{k}.md", f"""# ScenarioExecution — {k}

- **scenario_execution_id:** `SE-{k}-001`
- **execution_cycle_id:** `EC-RQTCTR-7759-001`
- **spec_execution_id:** `SPE-RQTCTR-7759-{sid}-001`
- **case_id:** `{k}`
- **test_type:** `funcional`
- **result:** `{'passed' if p else 'failed'}`
- **result_reason:** `{'no aplica' if p else 'QA-01'}`
- **evidence_reference:** `{EV}`
- **execution_context_reference:** `local; build {H}`
- **validez_frente_a_cambios:** `vigente`
""")

rows = "\n".join(f"| {k} | activo | {'Pasó' if ok(k) else 'Falló'} | {'QA-01' if not ok(k) else ('DISC-01' if k in ('ES_SPEC1_018','ES_SPEC1_019','ES_SPEC1_021','ES_SPEC1_022','ES_SPEC1_023','ES_SPEC1_024','ES_SPEC1_025','ES_SPEC1_026') else '')} |" for k in cases)
w("_rows.tmp", rows)
print(len(os.listdir(D)), fail)
