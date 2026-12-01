import subprocess, json, sys, os, tempfile, time, glob, re

EXE = "D:/repos/Andreani/mcp-kafka/.qa/evidence/mcpk7757.exe"
CWD = "D:/repos/Andreani/mcp-kafka"
OUT = sys.argv[1]
os.makedirs(OUT, exist_ok=True)
R = {}
LOGS = {}


class S:
    def __init__(self, args):
        self.p = subprocess.Popen([EXE] + args, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.PIPE, text=True, cwd=CWD, encoding="utf-8", errors="replace")
        self.i = 1
        self.rpc("initialize", {"protocolVersion": "2024-11-05", "capabilities": {}, "clientInfo": {"name": "qa", "version": "1"}})
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}) + "\n"); self.p.stdin.flush()

    def rpc(self, m, params):
        self.i += 1
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": self.i, "method": m, "params": params}) + "\n"); self.p.stdin.flush()
        return json.loads(self.p.stdout.readline())

    def tool(self, _tool, **a):
        r = self.rpc("tools/call", {"name": _tool, "arguments": a})
        if "error" in r:
            return False, r["error"].get("message", str(r["error"]))
        res = r["result"]
        txt = "".join(c.get("text", "") for c in res.get("content", []))
        return (not res.get("isError", False)), txt

    def close(self):
        self.p.kill()
        try:
            return self.p.stderr.read()
        except Exception:
            return ""


def tmpfile(name="clusters.json"):
    d = tempfile.mkdtemp(prefix="c7757-")
    return os.path.join(d, name)


REG = "http://localhost:8081/apis/ccompat/v7"
LOCAL = dict(name="local", bootstrap_servers="PLAINTEXT://localhost:9092", schema_registry_url=REG)


def rec(case, ok, detail):
    R[case] = {"pass": bool(ok), "detail": detail[:600]}
    print(("PASS " if ok else "FAIL ") + case, "|", detail[:200].replace("\n", " "))


# 001, 002, 006
f = tmpfile()
s = S(["--clusters-file=" + f])
ok, t = s.tool("list_clusters")
cl = json.loads(t)
names = {c["name"]: c for c in cl}
rec("ES_SPEC1_001", set(names) == {"test", "qa", "prod-aks", "prod-cce"} and all(c["origin"] == "default" for c in cl), t)
rec("ES_SPEC1_002", names["qa"]["verified"] is False and names["prod-aks"]["verified"] is False and names["prod-cce"]["verified"] is False and names["test"]["verified"] is True, json.dumps({k: v["verified"] for k, v in names.items()}))
log = s.close()
rec("ES_SPEC1_006", "catalog.client.created" not in log, "stderr sin catalog.client.created: " + str("catalog.client.created" not in log))

# 003, 004, 005 (+ add local)
s = S(["--clusters-file=" + tmpfile()])
ok, t = s.tool("list_topics")
rec("ES_SPEC1_003", (not ok) and "cluster es obligatorio; clusters disponibles:" in t, t)
ok, t = s.tool("list_topics", cluster="x")
rec("ES_SPEC1_004", (not ok) and 'cluster "x" no existe; clusters disponibles:' in t, t)
s.tool("add_cluster", **LOCAL)
ok, t = s.tool("list_topics", cluster="local")
topics = re.findall(r"Name: (\S+)", t)
avro = "test-avro" if "test-avro" in t else (topics[0] if topics else "")
ok2, t2 = s.tool("read_messages", cluster="local", topic=avro, partition=0, offset=0, limit=2) if avro else (False, "sin topic")
rec("ES_SPEC1_005", ok2 and "value" in t2.lower(), t2)
s.close()

# 007 reutilización concurrente
f = tmpfile()
s = S(["--clusters-file=" + f])
s.tool("add_cluster", **LOCAL)
errs = []
for _ in range(5):
    a = s.tool("list_topics", cluster="local"); b = s.tool("list_consumer_groups", cluster="local")
    if not a[0] or not b[0]:
        errs.append((a, b))
log = s.close()
created = len(re.findall(r"catalog\.client\.created.*local|local.*catalog\.client\.created", log))
rec("ES_SPEC1_007", not errs and created == 1, "clientes creados=%d errores=%d" % (created, len(errs)))
LOGS["007"] = log

# 008 cluster caído
s = S(["--clusters-file=" + tmpfile(), "--request-timeout=5s"])
s.tool("add_cluster", **LOCAL)
s.tool("add_cluster", name="caido", bootstrap_servers="PLAINTEXT://localhost:9999", schema_registry_url=REG)
t0 = time.time(); ok, t = s.tool("list_topics", cluster="caido"); el = time.time() - t0
ok2, _ = s.tool("list_topics", cluster="local")
rec("ES_SPEC1_008", (not ok) and el < 15 and ok2, "caido error en %.1fs: %s" % (el, t))
s.close()

# 009, 010, 019, 021 — con reinicio
f = tmpfile()
s = S(["--clusters-file=" + f])
ok, t = s.tool("add_cluster", **LOCAL)
ok2, _ = s.tool("list_topics", cluster="local")
ok3, tl = s.tool("list_clusters")
s.close()
rec("ES_SPEC1_019", os.path.exists(f) and "local" in open(f).read(), f)
tmps = glob.glob(os.path.dirname(f) + "/*.tmp")
try:
    json.load(open(f)); valid = True
except Exception:
    valid = False
rec("ES_SPEC1_021", valid and not tmps, "json válido=%s tmp=%s" % (valid, tmps))
s = S(["--clusters-file=" + f])
ok4, tl2 = s.tool("list_clusters")
c2 = {c["name"]: c for c in json.loads(tl2)}
s.close()
rec("ES_SPEC1_009", c2["local"]["origin"] == "usuario" and "test" in c2 and "password" not in tl2.lower(), tl2[:300])
rec("ES_SPEC1_010", ok and ok2 and "local" in c2, "alta=%s consulta=%s persiste=%s" % (ok, ok2, "local" in c2))

# 011, 012
s = S(["--clusters-file=" + tmpfile()])
ok, t = s.tool("add_cluster", name="test", bootstrap_servers="PLAINTEXT://x:1", schema_registry_url=REG)
rec("ES_SPEC1_011", (not ok) and "update_cluster" in t, t)
bad = [dict(name="", bootstrap_servers="PLAINTEXT://x:1", schema_registry_url=REG),
       dict(name="Mal Nombre!", bootstrap_servers="PLAINTEXT://x:1", schema_registry_url=REG),
       dict(name="a1", bootstrap_servers="ssl://a:1,plaintext://b:2", schema_registry_url=REG),
       dict(name="a2", bootstrap_servers="PLAINTEXT://x:1", schema_registry_url="ftp://x")]
res = [s.tool("add_cluster", **b) for b in bad]
ok2, tl = s.tool("list_clusters")
rec("ES_SPEC1_012", all(not r[0] for r in res) and not any(n in tl for n in ('"a1"', '"a2"', '"Mal Nombre!"')), json.dumps([r[1][:80] for r in res], ensure_ascii=False))
s.close()

# 013, 016, 015
s = S(["--clusters-file=" + tmpfile(), "--request-timeout=5s"])
s.tool("add_cluster", **LOCAL)
okA, _ = s.tool("list_topics", cluster="local")
s.tool("update_cluster", name="local", bootstrap_servers="PLAINTEXT://localhost:9999")
okB, tB = s.tool("list_topics", cluster="local")
rec("ES_SPEC1_013", okA and not okB, "antes=%s después=%s %s" % (okA, okB, tB))
ok, t = s.tool("update_cluster", name="no-existe", bootstrap_servers="PLAINTEXT://x:1")
rec("ES_SPEC1_015", (not ok) and "add_cluster" in t, t)
ok, _ = s.tool("remove_cluster", name="local")
ok2, t2 = s.tool("list_topics", cluster="local")
rec("ES_SPEC1_016", ok and (not ok2) and "no existe" in t2, t2)
s.close()

# 014, 017, 018
s = S(["--clusters-file=" + tmpfile()])
s.tool("update_cluster", name="qa", bootstrap_servers="PLAINTEXT://localhost:9092")
_, tl = s.tool("list_clusters"); qa = {c["name"]: c for c in json.loads(tl)}["qa"]
rec("ES_SPEC1_014", qa["origin"] == "override" and "localhost:9092" in qa["bootstrap_servers"], json.dumps(qa))
s.tool("remove_cluster", name="qa")
_, tl = s.tool("list_clusters"); qa = {c["name"]: c for c in json.loads(tl)}["qa"]
rec("ES_SPEC1_017", qa["origin"] == "default" and "localhost" not in qa["bootstrap_servers"], json.dumps(qa))
ok, t = s.tool("remove_cluster", name="test")
_, tl = s.tool("list_clusters")
rec("ES_SPEC1_018", (not ok) and '"test"' in tl, t)
s.close()

# 020 archivo corrupto
f = tmpfile(); open(f, "w").write("{no es json")
s = S(["--clusters-file=" + f])
ok1, t1 = s.tool("list_clusters"); ok2, t2 = s.tool("add_cluster", **LOCAL)
s.close()
rec("ES_SPEC1_020", (not ok1) and (not ok2) and os.path.basename(f) in t1 and open(f).read() == "{no es json", t1)

# 022 logs, 023 credenciales
f = tmpfile()
s = S(["--clusters-file=" + f])
s.tool("add_cluster", **LOCAL)
s.tool("update_cluster", name="local", bootstrap_servers="PLAINTEXT://localhost:9092")
s.tool("remove_cluster", name="local")
log = s.close()
ops = re.findall(r"catalog\.changed.*", log)
rec("ES_SPEC1_022", len(ops) >= 3 and "password" not in log.lower(), "%d registros catalog.changed" % len(ops))
LOGS["022"] = log
s = S(["--clusters-file=" + tmpfile()])
r = s.rpc("tools/call", {"name": "add_cluster", "arguments": dict(LOCAL, username="u", password="p")})
_, tl = s.tool("list_clusters")
schema = json.dumps(s.rpc("tools/list", {}))
rejected = ("error" in r) or r["result"].get("isError") or ('"local"' not in tl)
rec("ES_SPEC1_023", rejected and '"password"' not in schema and "username" not in schema, json.dumps(r)[:300])
s.close()

# SPEC2
CA = "certs/test-ca.pem"
s = S(["--clusters-file=" + tmpfile(), "--request-timeout=8s"])
s.tool("add_cluster", name="tls-local", bootstrap_servers="ssl://localhost:9093", schema_registry_url=REG, tls_ca_file=os.path.abspath(CWD + "/" + CA))
ok, t = s.tool("list_topics", cluster="tls-local")
rec("ES_SPEC2_001", ok, t)
s.tool("add_cluster", name="plano", bootstrap_servers="localhost:9092", schema_registry_url=REG)
ok, t = s.tool("list_topics", cluster="plano")
rec("ES_SPEC2_002", ok, t)
s.tool("add_cluster", name="tls-malca", bootstrap_servers="ssl://localhost:9093", schema_registry_url=REG, tls_ca_file=os.path.abspath(CWD + "/certs/otro-ca.pem"))
ok, t = s.tool("list_topics", cluster="tls-malca")
rec("ES_SPEC2_003", (not ok) and ("certificate" in t.lower() or "x509" in t.lower()), t)
s.close()
fl = []
for flag in ["--bootstrap-servers=localhost:9092", "--schema-registry-url=http://x", "--tls-ca-file=x.pem"]:
    p = subprocess.run([EXE, flag], capture_output=True, text=True, cwd=CWD, timeout=15)
    fl.append((flag, p.returncode, "not defined" in p.stderr))
rec("ES_SPEC2_004", all(rc != 0 and nd for _, rc, nd in fl), json.dumps(fl))

json.dump(R, open(os.path.join(OUT, "results.json"), "w", encoding="utf-8"), indent=1, ensure_ascii=False)
for k, v in LOGS.items():
    open(os.path.join(OUT, "stderr-%s.log" % k), "w", encoding="utf-8").write(v)
print("TOTAL", len(R), "PASS", sum(1 for v in R.values() if v["pass"]))
