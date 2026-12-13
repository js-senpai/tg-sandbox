"""Bounded comment-only review evidence for checksum-verified selected Go files."""
import hashlib
from pathlib import Path

MAX_FILE = 64 * 1024 * 1024
MAX_MARKERS = 12
MAX_COMMENTS = 160
MAX_LINE = 300


def collect_context(path, row):
    path = Path(path)
    marker = row['markers']['gnu-license']
    positions = marker['first_lines']
    if not positions or len(positions) > MAX_MARKERS or marker['count'] < len(positions):
        raise ValueError('invalid marker evidence')
    if any(type(n) is not int or n < 1 for n in positions):
        raise ValueError('invalid marker position')
    wanted = {n for pos in positions for n in range(max(1, pos - 20), pos + 21)}
    digest = hashlib.sha256()
    comments = []
    length = 0
    number = 0
    partial = marker['count'] > len(positions)
    with path.open('rb') as stream:
        for number, raw in enumerate(stream, 1):
            length += len(raw)
            if length > MAX_FILE or length > row['bytes']:
                raise ValueError('selected source exceeds bounds or changed')
            digest.update(raw)
            if number not in wanted and number > 8:
                continue
            text = raw.lstrip()
            if not text.startswith(b'//'):
                continue
            if len(comments) >= MAX_COMMENTS:
                partial = True
                continue
            text = text.decode('utf-8', errors='replace').rstrip('\r\n')
            if len(text) > MAX_LINE:
                partial = True
            comments.append({'line': number, 'text': text[:MAX_LINE]})
    if length != row['bytes'] or digest.hexdigest() != row['sha256'] or max(positions) > number:
        raise ValueError('selected source does not match provenance evidence')
    return {'sha256': row['sha256'], 'marker_count': marker['count'], 'marker_lines': positions,
            'partial': partial, 'comments': comments,
            'scope': 'bounded line comments only; not a linkage or license determination'}
