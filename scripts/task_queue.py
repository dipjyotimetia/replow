#!/usr/bin/env python3
"""Inspect the human-approved ledger. Does not execute or accept product tasks."""
import argparse
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def require(condition, message):
    if not condition:
        raise ValueError(message)


def evidence_path(value):
    require(isinstance(value, str) and bool(value), 'missing evidence path')
    path = (ROOT / value).resolve()
    require(path.is_relative_to(ROOT / 'docs/evidence') and path.is_file() and path.name != 'TEMPLATE.md',
            f'invalid evidence path: {value}')
    return path


def load():
    queue = json.loads((ROOT / 'engineering/tasks.json').read_text())
    ledger = json.loads((ROOT / 'engineering/progress.json').read_text())
    require(queue['schema_version'] == ledger['schema_version'] == 1, 'unknown queue version')
    tasks = {t['id']: t for t in queue['tasks']}
    progress = ledger['tasks']
    require(len(tasks) == len(queue['tasks']), 'duplicate task ID')
    require(tasks.keys() == progress.keys(), 'ledger and queue IDs differ')
    spec_ids = {s['id'] for s in json.loads((ROOT / 'docs/requirements/spec-index.json').read_text())['specs']}
    acs = []
    seen = set()
    for ident, t in tasks.items():
        require(set(t['depends_on']) <= seen, f'{ident}: unknown, cyclic or out-of-order dependency')
        require(set(t['specs']) <= spec_ids, f'{ident}: unknown spec ID')
        acs.extend(t['acceptance_ids'])
        p = progress[ident]
        require(p['status'] in {'pending', 'in_progress', 'blocked', 'review', 'accepted'}, f'{ident}: invalid status')
        require(set(p['acceptance']) <= set(t['acceptance_ids']), f'{ident}: unknown acceptance ID')
        if p['status'] == 'accepted':
            require(all(progress[d]['status'] == 'accepted' for d in t['depends_on']), f'{ident}: unaccepted prerequisite')
            check_evidence(t, p)
        seen.add(ident)
    require(sorted(acs) == [f'AC{i:02d}' for i in range(1, 24)], 'M1 acceptance assignment is incomplete or duplicated')
    return tasks, progress


def check_evidence(t, p):
    ident = t['id']
    evidence_path(p['evidence_file'])
    require(isinstance(p['tested_commit'], str) and bool(re.fullmatch(r'[0-9a-f]{40}|[0-9a-f]{64}', p['tested_commit'])), f'{ident}: missing tested commit')
    require(isinstance(p['approval_ref'], str) and bool(p['approval_ref'].strip()), f'{ident}: missing human approval reference')
    for ac in t['acceptance_ids']:
        a = p['acceptance'].get(ac, {})
        require(a.get('status') == 'PASS', f'{ident}: {ac} lacks passing acceptance evidence')
        require(a.get('tested_commit') == p['tested_commit'], f'{ident}: {ac} tested different revision')
        for key in ('test_id', 'command', 'environment'):
            require(isinstance(a.get(key), str) and bool(a[key].strip()), f'{ident}: {ac} missing {key}')
        evidence_path(a.get('evidence_file'))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=['status', 'gate'])
    parser.add_argument('task', nargs='?')
    args = parser.parse_args()
    try:
        tasks, progress = load()
        if args.mode == 'status':
            for ident, t in tasks.items():
                p = progress[ident]
                waiting = [d for d in t['depends_on'] if progress[d]['status'] != 'accepted']
                state = p['status']
                if state == 'pending':
                    state = 'eligible (approval required)' if not waiting else 'waiting: ' + ', '.join(waiting)
                print(f'{ident:20} {state:45} {t["title"]}')
            print('\nLedger status only; no acceptance tests executed.')
        else:
            require(args.task in tasks, 'provide a valid task ID')
            p = progress[args.task]
            require(p['status'] == 'accepted', f'{args.task}: not accepted ({p["status"]})')
            check_evidence(tasks[args.task], p)
            print(f'{args.task}: recorded acceptance structure valid; actual test evidence and human approval require independent verification.')
    except (ValueError, KeyError, TypeError, OSError) as err:
        parser.exit(1, f'Ledger check failed: {err}\n')


if __name__ == '__main__':
    main()
