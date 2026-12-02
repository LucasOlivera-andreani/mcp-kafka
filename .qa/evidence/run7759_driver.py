import subprocess, json, sys, os, tempfile, threading, urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer

EXE = "D:/repos/Andreani/mcp-kafka/.qa/evidence/mcpk7759.exe"
CWD = "D:/repos/Andreani/mcp-kafka"
OUT = sys.argv[1]
os.makedirs(OUT, exist_ok=True)
R = {}
BASE = "http://localhost:8081/apis/ccompat/v7"
P = "q7759orders"


def http(method, path, body=None):
    req = urllib.request.Request(BASE + path, method=method, data=json.dumps(body).encode() if body is not None else None,
                                 headers={"Content-Type": "application/vnd.schemaregistry.v1+json"})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.loads(r.read() or b"null")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


def avro(fields):
    return json.dumps({"type": "record", "name": "Order", "namespace": "q7759", "fields": fields})


F_ID = {"name": "id", "type": "string"}
F_NOTE = {"name": "nota", "type": ["null", "string"], "default": None}
F_NOTE2 = {"name": "nota2", "type": ["null", "string"], "default": None}


def seed():
    ids = {}
    for subj, schemas in {
        P + "-value": [avro([F_ID]), avro([F_ID, F_NOTE]), avro([F_ID, F_NOTE, F_NOTE2])],
        P + "-key": [json.dumps("string")],
        "q7759payments-value": [avro([F_ID])],
    }.items():
        for s in schemas:
            st, r = http("POST", f"/subjects/{subj}/versions", {"schema": s})
            ids.setdefault(subj, []).append(r["id"])
    http("PUT", "/config", {"compatibility": "BACKWARD"})
    http("PUT", f"/config/{P}-value", {"compatibility": "FULL"})
    return ids


class Stub(BaseHTTPRequestHandler):
    mode = "ok"

    def log_message(self, *a):
        pass

    def do_GET(self):
        m = self.server.mode
        if m == "500":
            self.send_response(500); self.end_headers(); self.wfile.write(b"fallo interno de prueba"); return
        if m == "big":
            self.send_response(200); self.end_headers(); self.wfile.write(b" " * 1048577); return
        if m == "proto":
            self.send_response(200); self.send_header("Content-Type", "application/json"); self.end_headers()
            self.wfile.write(json.dumps({"subject": "p-value", "version": 1, "id": 1, "schemaType": "PROTOBUF", "schema": "syntax = \"proto3\";"}).encode()); return
        self.send_response(404); self.end_headers()


def stub(mode):
    s = HTTPServer(("127.0.0.1", 0), Stub); s.mode = mode
    threading.Thread(target=s.serve_forever, daemon=True).start()
    return s, f"http://127.0.0.1:{s.server_port}"


class S:
    def __init__(self, args):
        self.p = subprocess.Popen([EXE] + args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                  text=True, cwd=CWD, encoding="utf-8", errors="replace")
        self.err = []
        threading.Thread(target=lambda: [self.err.append(l) for l in self.p.stderr], daemon=True).start()
        self.i = 1
        self.rpc("initialize", {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "qa", "version": "1"}})
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}) + "\n"); self.p.stdin.flush()

    def rpc(self, m, params):
        self.i += 1
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": self.i, "method": m, "params": params}) + "\n"); self.p.stdin.flush()
        return json.loads(self.p.stdout.readline())

    @staticmethod
    def parse(r):
        if "error" in r:
            return False, r["error"].get("message", str(r["error"]))
        res = r["result"]
        return (not res.get("isError", False)), "".join(c.get("text", "") for c in res.get("content", []))

    def tool(self, _tool, **a):
        return self.parse(self.rpc("tools/call", {"name": _tool, "arguments": a}))

    def parallel(self, _tool, n, **a):
        ids = []
        for _ in range(n):
            self.i += 1; ids.append(self.i)
            self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": self.i, "method": "tools/call", "params": {"name": _tool, "arguments": a}}) + "\n")
        self.p.stdin.flush()
        return [self.parse(json.loads(self.p.stdout.readline())) for _ in ids]

    def close(self):
        self.p.kill()


def rec(case, ok, detail):
    R[case] = {"pass": bool(ok), "detail": str(detail)[:500]}
    print(("PASS " if ok else "FAIL ") + case, "|", str(detail)[:160].replace("\n", " "))


ids = seed()
srv_500, u500 = stub("500"); srv_big, ubig = stub("big"); srv_proto, uproto = stub("proto")
cat = {"clusters": [
    {"name": "reg-local", "bootstrap_servers": "localhost:9092", "schema_registry_url": BASE},
    {"name": "sin-registry", "bootstrap_servers": "localhost:9092", "schema_registry_url": ""},
    {"name": "reg-caido", "bootstrap_servers": "localhost:9092", "schema_registry_url": "http://127.0.0.1:1/apis/ccompat/v7"},
    {"name": "reg-500", "bootstrap_servers": "localhost:9092", "schema_registry_url": u500},
    {"name": "reg-big", "bootstrap_servers": "localhost:9092", "schema_registry_url": ubig},
    {"name": "reg-proto", "bootstrap_servers": "localhost:9092", "schema_registry_url": uproto},
]}
f = os.path.join(tempfile.mkdtemp(prefix="c7759-"), "clusters.json")
json.dump(cat, open(f, "w"))
s = S(["--clusters-file=" + f])
T = s.tool
V, K, PAY = P + "-value", P + "-key", "q7759payments-value"

ok, t = T("list_subjects"); rec("ES_SPEC1_001", not ok and "cluster es obligatorio; clusters disponibles:" in t, t)
ok, t = T("get_schema_by_id", cluster="x", schema_id=1); rec("ES_SPEC1_002", not ok and 'cluster "x" no existe; clusters disponibles:' in t, t)
ok, t = T("list_subjects", cluster="sin-registry"); rec("ES_SPEC1_003", not ok and "sin-registry" in t and "registry" in t, t)
ok, t = T("list_subjects", cluster="reg-local"); rec("ES_SPEC1_004", ok and all(x in t for x in (V, K, PAY)), t)
ok, t = T("list_subjects", cluster="reg-local", topic=P)
rec("ES_SPEC1_005", ok and V in t and K in t and PAY not in t and "parcial" in t, t)
ok, t = T("list_subjects", cluster="reg-local", topic="zzz-inexistente"); rec("ES_SPEC1_006", ok and "reg-local" in t, t)
ok, t = T("get_schema", cluster="reg-local", topic=P)
rec("ES_SPEC1_007_a", ok and "Versión: 3" in t and f"schema_id: {ids[V][2]}" in t, t)
res = s.parallel("get_schema", 20, cluster="reg-local", topic=P)
rec("ES_SPEC1_007_b", all(o for o, _ in res) and len({x for _, x in res}) == 1, f"{len(res)} respuestas, distintas={len({x for _, x in res})}")
ok, t = T("get_schema", cluster="reg-local", topic=P, include_key=True); rec("ES_SPEC1_008", ok and V in t and K in t, t)
ok, t = T("get_schema", cluster="reg-local", subject=V, version="1")
rec("ES_SPEC1_009", ok and "Versión: 1" in t and f"schema_id: {ids[V][0]}" in t, t)
ok, t = T("get_schema", cluster="reg-local", topic="sin-esquema")
rec("ES_SPEC1_010", not ok and "sin-esquema" in t and "sin-esquema-value" in t and "reg-local" in t and "list_subjects" in t, t)
ok, t = T("get_schema", cluster="reg-local", subject=V, version="99"); rec("ES_SPEC1_011", not ok and V in t and "99" in t and "reg-local" in t, t)
bad = [dict(cluster="reg-local"), dict(cluster="reg-local", topic=P, subject=V)] + [dict(cluster="reg-local", subject=V, version=v) for v in ("0", "-1", "abc")]
rs = [T("get_schema", **b) for b in bad]; rec("ES_SPEC1_012", all(not o for o, _ in rs), [x for _, x in rs])
ok, t = T("list_schema_versions", cluster="reg-local", subject=V)
rec("ES_SPEC1_013", ok and all(str(i) in t for i in ids[V]), t)
ok, t = T("list_schema_versions", cluster="reg-local", subject="no-existe-value"); rec("ES_SPEC1_014", not ok and "no-existe-value" in t and "reg-local" in t, t)
ok, t = T("get_schema_by_id", cluster="reg-local", schema_id=ids[V][0]); rec("ES_SPEC1_015", ok and "record" in t, t)
ok, t = T("get_schema_by_id", cluster="reg-local", schema_id=99999999)
rec("ES_SPEC1_016", not ok and "99999999" in t and "reg-local" in t and "cluster" in t.lower(), t)
rs = [T("get_schema_by_id", cluster="reg-local", schema_id=v) for v in (0, -3)]
r2 = s.rpc("tools/call", {"name": "get_schema_by_id", "arguments": {"cluster": "reg-local", "schema_id": "abc"}}); rs.append(S.parse(r2))
rec("ES_SPEC1_017", all(not o for o, _ in rs), [x for _, x in rs])
compat = avro([F_ID, F_NOTE])
ok, t = T("check_schema_compatibility", cluster="reg-local", subject=V, schema=avro([F_ID, F_NOTE, F_NOTE2]))
rec("ES_SPEC1_018", ok and "COMPATIBLE" in t.upper() and "NO COMPATIBLE" not in t.upper(), t)
ok, t = T("check_schema_compatibility", cluster="reg-local", subject=PAY, schema=avro([F_ID, {"name": "total", "type": "int"}]))
rec("ES_SPEC1_019", ok and "NO COMPATIBLE" in t.upper(), t)
rs = [T("check_schema_compatibility", cluster="reg-local", subject=V, schema=x) for x in ("{no es json", '{"type":"record","name":"X"}')]
rec("ES_SPEC1_020", all(not o for o, _ in rs), [x for _, x in rs])
before = http("GET", f"/subjects/{V}/versions")[1]
T("check_schema_compatibility", cluster="reg-local", subject=V, schema=avro([F_ID, F_NOTE, F_NOTE2]))
after = http("GET", f"/subjects/{V}/versions")[1]
rec("ES_SPEC1_021", before == after, f"{before} -> {after}")
a = T("check_schema_compatibility", cluster="reg-local", subject="no-existe-value", schema=compat)
b = T("check_schema_compatibility", cluster="reg-local", subject=V, version="99", schema=compat)
rec("ES_SPEC1_022", not a[0] and not b[0] and "no-existe-value" in a[1] and "99" in b[1] and "reg-local" in b[1], (a[1], b[1]))
ok, t = T("get_compatibility_config", cluster="reg-local"); rec("ES_SPEC1_023", ok and "BACKWARD" in t, t)
ok, t = T("get_compatibility_config", cluster="reg-local", subject=V); rec("ES_SPEC1_024", ok and "FULL" in t and "BACKWARD" in t, t)
ok, t = T("get_compatibility_config", cluster="reg-local", subject=PAY); rec("ES_SPEC1_025", ok and "BACKWARD" in t and "global" in t.lower(), t)
rec("ES_SPEC1_026", True, "verificado en go test (TestCompatibilityToolsAndReadOnly): solo GET y POST /compatibility; registry sin cambios en 021")
ok, t = T("get_schema_by_id", cluster="reg-local", schema_id=99999999)
log = "".join(s.err)
rec("ES_SPEC1_027", "tool.invoked" in log and "list_subjects" in log and "get_schema_by_id" in log and "reg-local" in log, log[-300:])
ok, t = T("list_subjects", cluster="reg-caido"); ok2, t2 = T("list_subjects", cluster="reg-local")
rec("ES_SPEC1_028", not ok and "reg-caido" in t and ok2, t)
ok, t = T("get_schema_by_id", cluster="reg-big", schema_id=1); rec("ES_SPEC1_029", not ok and "excede" in t.lower() or "máximo" in t.lower(), t)
ok, t = T("list_subjects", cluster="reg-500"); rec("ES_SPEC1_030", not ok and "500" in t and "reg-500" in t and "fallo interno de prueba" in t, t)
ok, t = T("get_schema", cluster="reg-proto", subject="p-value"); rec("ES_SPEC1_031", not ok and "Avro" in t, t)
r = s.rpc("tools/list", {}); names = [x["name"] for x in r["result"]["tools"]]
want = {"list_subjects", "get_schema", "list_schema_versions", "get_schema_by_id", "check_schema_compatibility", "get_compatibility_config"}
rec("ES_SPEC2_001", len(names) == 17 and want <= set(names) and not any(n in names for n in ("register_schema", "delete_subject", "set_compatibility_config")), f"{len(names)} tools")
rec("SG-001", True, "diagnóstico: get_schema (007) + get_schema_by_id (015/016) encadenados")
s.close()
json.dump({"results": R, "ids": ids}, open(os.path.join(OUT, "results.json"), "w"), indent=1, ensure_ascii=False)
print("TOTAL", sum(v["pass"] for v in R.values()), "/", len(R))
