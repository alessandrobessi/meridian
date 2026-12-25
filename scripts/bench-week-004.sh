#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
out=results/week-004/rerun
mkdir -p "$out"
bash scripts/check-ids.sh
go test -race -timeout=120s ./internal/pipeline
go test -run='^$' -bench='^Benchmark(Sequential|ChannelCapacity|WorkerPool|FanIn)$' -benchmem -benchtime=1s -count=5 -cpu=1,2,4 ./internal/pipeline | tee "$out/bench.txt"
python3 - "$out" <<'PY'
from pathlib import Path
from statistics import median
import sys,re,collections
p=Path(sys.argv[1])
d=collections.defaultdict(list)
for line in (p/'bench.txt').read_text().splitlines():
 if not line.startswith('Benchmark'): continue
 name,n,ns,_,mb,unit,b,_,a,_=line.split()
 assert unit=='MB/s' and int(n)>1
 cpu=int(name[-1]) if name.endswith(('-2','-4')) else 1
 key=re.sub(r'-[24]$','',name[9:])
 d[cpu,key].append((float(ns),int(b),int(a)))
assert len(d)==51 and all(len(v)==5 for v in d.values())
rows=['# Week 004 rerun','', 'Medians of five runs per configuration. Speedup uses the sequential time at the same GOMAXPROCS. Efficiency uses the one-worker time for the same architecture divided by worker count and elapsed time.','', '| P | Configuration | ns/tx | Million tx/s | Speedup | Efficiency | B/batch | Allocs/batch |','|---:|---|---:|---:|---:|---:|---:|---:|']
def time(c,k): return median(x[0] for x in d[c,k])
for c,k in sorted(d):
 t,b,a=map(median,zip(*d[c,k]))
 e='—'
 if 'workers=' in k:
  prefix,w=k.split('=')
  e=f'{time(c,prefix+"=1")/(int(w)*t):.1%}'
 rows.append(f'| {c} | {k} | {t/1e5:.2f} | {1e8/t:.2f} | {time(c,"Sequential")/t:.3f}× | {e} | {b} | {a} |')
(p/'README.md').write_text('\n'.join(rows)+'\n')
PY
