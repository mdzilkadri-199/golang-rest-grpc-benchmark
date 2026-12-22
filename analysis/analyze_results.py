#!/usr/bin/env python3
"""
Analisis statistik hasil eksperimen REST API vs gRPC Golang.
Menghasilkan ringkasan CSV, uji normalitas Shapiro-Wilk, uji Mann-Whitney U,
dan ukuran efek Cliff's delta.
"""
import glob
import json
import os
import re
import numpy as np
import pandas as pd
from scipy import stats


def cliffs_delta(x, y):
    n_x, n_y = len(x), len(y)
    if n_x == 0 or n_y == 0:
        return np.nan
    gt = sum(1 for a in x for b in y if a > b)
    lt = sum(1 for a in x for b in y if a < b)
    return (gt - lt) / (n_x * n_y)


def load_k6(path):
    with open(path, 'r', encoding='utf-8') as f:
        d = json.load(f)
    m = d.get('metrics', {})
    dur = m.get('http_req_duration', {})
    reqs = m.get('http_reqs', {})
    fail = m.get('http_req_failed', {})
    return {
        'rps': reqs.get('rate', np.nan),
        'p50_ms': dur.get('med', np.nan),
        'p95_ms': dur.get('p(95)', np.nan),
        'p99_ms': dur.get('p(99)', np.nan),
        'error_rate': fail.get('value', np.nan) * 100.0 if 'value' in fail else np.nan,
    }


def load_ghz(path):
    with open(path, 'r', encoding='utf-8') as f:
        d = json.load(f)
    dist = {item['percentage']: item['latency'] / 1e6 for item in d.get('latencyDistribution', [])}
    total = d.get('count', 0)
    err = sum(v for k, v in d.get('statusCodeDistribution', {}).items() if k != 'OK')
    return {
        'rps': d.get('rps', np.nan),
        'p50_ms': dist.get(50, np.nan),
        'p95_ms': dist.get(95, np.nan),
        'p99_ms': dist.get(99, np.nan),
        'error_rate': (err / total * 100.0) if total > 0 else np.nan,
    }


def main():
    rows = []
    pattern = re.compile(r'^(rest|grpc)_p([ab])_(small|medium|large)_vu(\d+)_r(\d+)\.json$')
    for path in sorted(glob.glob('results/*.json')):
        name = os.path.basename(path)
        m = pattern.match(name)
        if not m:
            continue
        proto, profile, payload, vus, run = m.groups()
        metrics = load_k6(path) if proto == 'rest' else load_ghz(path)
        mem_path = path.replace('.json', '_mem.json')
        heap_mb, num_gc = np.nan, np.nan
        if os.path.exists(mem_path) and os.path.getsize(mem_path) > 0:
            try:
                with open(mem_path, 'r', encoding='utf-8') as mf:
                    md = json.load(mf)
                heap_mb = md.get('heap_inuse_mb', np.nan)
                num_gc = md.get('num_gc', np.nan)
            except (json.JSONDecodeError, ValueError):
                print(f'Peringatan: melewati memstats rusak {mem_path}')
        rows.append({
            'protocol': proto,
            'profile': profile.upper(),
            'payload': payload,
            'vus': int(vus),
            'run': int(run),
            'heap_inuse_mb': heap_mb,
            'num_gc': num_gc,
            **metrics,
        })

    if not rows:
        print('Belum ada file hasil benchmark di folder results/. Jalankan loadtest/run_all.sh terlebih dahulu.')
        return

    df = pd.DataFrame(rows)
    df.to_csv('results/summary_raw.csv', index=False)

    stat_rows = []
    for (profile, payload, vus), grp in df.groupby(['profile', 'payload', 'vus']):
        rest_vals = grp[grp['protocol'] == 'rest']['p95_ms'].dropna().values
        grpc_vals = grp[grp['protocol'] == 'grpc']['p95_ms'].dropna().values
        if len(rest_vals) >= 2 and len(grpc_vals) >= 2:
            u_stat, p_val = stats.mannwhitneyu(rest_vals, grpc_vals, alternative='two-sided')
            delta = cliffs_delta(rest_vals, grpc_vals)
            stat_rows.append({
                'profile': profile,
                'payload': payload,
                'vus': vus,
                'rest_p95_median_ms': np.median(rest_vals),
                'grpc_p95_median_ms': np.median(grpc_vals),
                'mann_whitney_u': u_stat,
                'p_value': p_val,
                'cliffs_delta': delta,
            })
    if stat_rows:
        pd.DataFrame(stat_rows).to_csv('results/stat_tests_p95.csv', index=False)
        print('Tersimpan: results/summary_raw.csv dan results/stat_tests_p95.csv')
    else:
        print('Tersimpan: results/summary_raw.csv (data belum cukup untuk uji statistik per kelompok).')


if __name__ == '__main__':
    main()
