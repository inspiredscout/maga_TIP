from pathlib import Path
import concurrent.futures
import os
import subprocess
import threading
import time
import urllib.request

root = Path(__file__).resolve().parent
os.chdir(root)
art = root / "artifacts"
art.mkdir(exist_ok=True)
(root / "bin").mkdir(exist_ok=True)

def run(args, target=None):
    p = subprocess.run(args, text=True, capture_output=True, check=True)
    if target:
        (art / target).write_text(p.stdout + p.stderr, encoding="utf-8")
    else:
        print(p.stdout, p.stderr)

run(["go", "build", "-o", "bin/api.exe", "./cmd/api"])
log = (art / "timers.log").open("w", encoding="utf-8")
env = dict(os.environ, ADDR="127.0.0.1:18083")
server = subprocess.Popen([str(root / "bin/api.exe")], env=env, stdout=log, stderr=log)
url = "http://127.0.0.1:18083"

def get(path):
    with urllib.request.urlopen(url + path, timeout=20) as r:
        return r.read()

try:
    for i in range(100):
        try:
            get("/debug/pprof/")
            break
        except OSError:
            time.sleep(.05)
    else:
        raise RuntimeError("server did not start")
    for mode in ["slow", "fast"]:
        stop = threading.Event()
        counts = [0, 0]
        def load(i):
            while not stop.is_set():
                body = get("/work?n=38&mode=" + mode)
                if body != b"39088169\n":
                    raise RuntimeError(body)
                counts[i] += 1
        with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
            jobs = [pool.submit(load, i) for i in range(2)]
            try:
                (art / (mode + "_cpu.pprof")).write_bytes(get("/debug/pprof/profile?seconds=3"))
            finally:
                stop.set()
                for job in jobs:
                    job.result()
        print(mode, "HTTP requests", sum(counts))
        for kind in ["heap", "goroutine", "block", "mutex"]:
            (art / (mode + "_" + kind + ".pprof")).write_bytes(get("/debug/pprof/" + kind))
        run(["go", "tool", "pprof", "-top", "bin/api.exe", "artifacts/" + mode + "_cpu.pprof"], mode + "_cpu_top.txt")
        if mode == "slow":
            run(["go", "tool", "pprof", "-list", "Fib", "bin/api.exe", "artifacts/" + mode + "_cpu.pprof"], mode + "_cpu_list.txt")
        run(["go", "tool", "pprof", "-dot", "bin/api.exe", "artifacts/" + mode + "_cpu.pprof"], mode + "_graph.dot")
        run(["go", "tool", "pprof", "-top", "-sample_index=alloc_space", "bin/api.exe", "artifacts/" + mode + "_heap.pprof"], mode + "_heap_top.txt")
finally:
    server.terminate()
    server.wait(timeout=10)
    log.close()
run(["go", "test", "./internal/work", "-run=^$", "-bench=.", "-benchmem", "-benchtime=1s", "-count=3"], "benchmarks.txt")
for mode, benchmark in [("before", "BenchmarkFib$"), ("after", "BenchmarkFibFast$")]:
    run(["go", "test", "./internal/work", "-run=^$", "-bench=^" + benchmark, "-benchmem", "-benchtime=1s", "-count=3", "-o", "bin/work.test.exe", "-cpuprofile=artifacts/" + mode + "_bench.pprof"], mode + "_profiled_benchmark.txt")
    run(["go", "tool", "pprof", "-top", "bin/work.test.exe", "artifacts/" + mode + "_bench.pprof"], mode + "_bench_top.txt")
