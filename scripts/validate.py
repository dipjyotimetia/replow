#!/usr/bin/env python3
"""Validate planning artifacts, not the Replow product."""
import hashlib
import json
import re
from pathlib import Path
from urllib.parse import unquote

from jsonschema import Draft202012Validator, FormatChecker
from task_queue import load, require, ROOT

REQ = ROOT / 'docs/requirements'
CON = REQ / 'contracts'
EX = CON / 'examples'


def read(path):
    return json.loads(path.read_text(encoding='utf-8'))


def digest(data):
    return 'sha256:' + hashlib.sha256(data).hexdigest()


def main():
    index = read(REQ / 'spec-index.json')
    specs = index['specs']
    ids = {s['id'] for s in specs}
    require(ids == set(range(1, 23)) and len(specs) == len(ids), 'spec coverage differs')
    seen = set()
    def visit(i, active):
        require(i not in active, f'spec dependency cycle at {i}')
        if i in seen:
            return
        for dep in by_id[i]['deps']:
            require(dep in ids, f'unknown prerequisite {dep}')
            visit(dep, active | {i})
        seen.add(i)
    by_id = {s['id']: s for s in specs}
    tests = set()
    for s in specs:
        visit(s['id'], set())
        body = (REQ / 'specs' / s['file']).read_text()
        for h in ('Problem Statement', 'Solution', 'User Stories', 'Implementation Decisions', 'Testing Decisions', 'Out of Scope', 'Further Notes'):
            require(f'## {h}' in body, f"{s['file']}: missing {h}")
        for ident in s['test_ids']:
            require(f'**{ident.rsplit("-", 1)[-1]}**' in body and ident not in tests, f'unknown/duplicate test {ident}')
            tests.add(ident)
    require(len(index['prd_requirements']) == 21, 'PRD traceability count differs')
    for req, refs in index['prd_requirements'].items():
        require(bool(refs) and set(refs) <= ids, f'invalid traceability for {req}')
    print(f'Specifications: {len(specs)}; indexed test decisions: {len(tests)}; PRD mappings: 21; acyclic hard dependencies')

    schemas = {}
    for p in sorted(CON.glob('*.schema.json')):
        schema = read(p)
        Draft202012Validator.check_schema(schema)
        schemas[p.name.split('.')[0]] = Draft202012Validator(schema, format_checker=FormatChecker())
    require(len(schemas) == 6, 'schema count differs')
    names = {'manifest': EX / 'snapshot/manifest.json', 'policy': EX / 'policy.json', 'profile': EX / 'profile.json',
             'scenario': EX / 'scenario.json', 'report': EX / 'report-illustrative.json'}
    objects = {k: read(p) for k, p in names.items()}
    for k, obj in objects.items():
        schemas[k].validate(obj)
    manifest = objects['manifest']
    snapshot = EX / 'snapshot'
    blobs = {}
    for b in manifest['blobs']:
        path = snapshot / 'blobs' / b['digest'].removeprefix('sha256:')
        raw = path.read_bytes()
        require(digest(raw) == b['digest'] and len(raw) == b['bytes'], f'blob integrity: {path.name}')
        blobs[b['digest']] = b['bytes']
    events = {}
    for s in manifest['segments']:
        path = snapshot / 'segments' / (s['digest'].removeprefix('sha256:') + '.ndjson')
        raw = path.read_bytes()
        require(digest(raw) == s['digest'] and len(raw) == s['bytes'], f'segment integrity: {path.name}')
        lines = raw.splitlines()
        require(len(lines) == s['events'] and raw.endswith(b'\n'), 'segment count or final LF')
        for line in lines:
            event = json.loads(line)
            schemas['event'].validate(event)
            ident = event['eventId']
            require(ident not in events, 'duplicate event ID')
            events[ident] = event
            if 'payload' in event:
                p = event['payload']
                require(blobs.get(p['digest']) == p['bytes'], 'missing/wrong payload reference')
    require(manifest['policyDigest'] == digest(names['policy'].read_bytes()), 'policy digest mismatch')
    require(objects['scenario']['snapshotDigest'] == digest(names['manifest'].read_bytes()), 'scenario snapshot digest mismatch')
    for ident in objects['scenario']['entryPoints']:
        require(ident in events and events[ident]['role'] == 'entry', 'invalid fixture entry')
    for rule in objects['scenario']['mockRules']:
        for key in ('requestEventId', 'responseEventId'):
            require(rule[key] in events, 'invalid fixture mock event reference')
    for k in ('manifest', 'policy', 'profile', 'scenario'):
        key = ('snapshot' if k == 'manifest' else k) + 'Digest'
        require(objects['report'][key] == digest(names[k].read_bytes()), f'illustrative report {key} mismatch')
    negative = dict(objects['manifest'], version='unsupported')
    require(not schemas['manifest'].is_valid(negative), 'invalid manifest accepted')
    negative = dict(objects['scenario'], unknownControl=True)
    require(not schemas['scenario'].is_valid(negative), 'unknown scenario control accepted')
    print(f'Schemas: {len(schemas)}; validated instances: {len(objects)+len(events)}; invalid instances rejected: 2; fixture hashes and references checked')

    tasks, progress = load()
    print(f'Queue: {len(tasks)} tasks; 23 acceptance vectors assigned once; ledger structure valid')
    # Markdown link integrity for relative links, excluding example placeholders and fenced code.
    count = 0
    for p in ROOT.rglob('*.md'):
        rel = p.relative_to(ROOT).parts
        if '.git' in rel or '.venv' in rel or rel[:2] == ('.claude', 'worktrees'):
            continue
        text = re.sub(r'```.*?```', '', p.read_text(), flags=re.S)
        for target in re.findall(r'\]\(([^\s)]+)\)', text):
            if target.startswith(('http:', 'https:', 'mailto:', '#')):
                continue
            target = unquote(target.split('#', 1)[0])
            if target:
                require((p.parent / target).exists(), f'{p.relative_to(ROOT)}: broken relative link {target}')
                count += 1
    require(count > 0, 'no relative Markdown links were checked; link check did not run')
    for name in ('implement', 'review', 'acceptance', 'security', 'release'):
        p = ROOT / f'.agents/skills/replow-{name}/SKILL.md'
        require(p.read_text().startswith(f'---\nname: replow-{name}\ndescription: '), f'bad skill manifest: {p.name}')
    print(f'Relative Markdown links checked: {count}; 5 skill manifests checked')
    print('Planning/scaffold validation only. No product capability or release gate passed.')


if __name__ == '__main__':
    main()
