"""Bounded comment-only review evidence for checksum-verified selected Go files."""
import hashlib
from pathlib import Path
import re

MAX_FILE = 64 * 1024 * 1024
MAX_MARKERS = 12
MAX_COMMENTS = 160
MAX_LINE = 300
GNU_MARKERS = (b'gnu general public license', b'gnu lesser general public license',
               b'gnu library general public license', b'gnu lgpl',
               b'spdx-license-identifier: gpl', b'spdx-license-identifier: lgpl')
START = re.compile(rb'''//|/\*|["'`]''')
QUOTED_END = {b'"': re.compile(rb'\\[^\n]|"'), b"'": re.compile(rb"\\[^\n]|'")}


def segments(line, state):
    """Yield lexical segments and the state carried to the next source line.

    This is a deliberately small Go comment/literal lexer, not a parser. It
    never exports literal values or code. Malformed quotes fail closed.
    """
    parts = []
    i = 0
    while i < len(line):
        if state == 'block-comment':
            end = line.find(b'*/', i)
            stop = len(line) if end == -1 else end + 2
            parts.append((state, i, stop))
            i = stop
            if end != -1:
                state = None
        elif state == 'string-literal':
            end = line.find(b'`', i)
            stop = len(line) if end == -1 else end + 1
            parts.append((state, i, stop))
            i = stop
            if end != -1:
                state = None
        else:
            match = START.search(line, i)
            if not match:
                parts.append(('code', i, len(line)))
                break
            start = match.start()
            if start > i:
                parts.append(('code', i, start))
            token = match.group()
            if token == b'//':
                parts.append(('line-comment', start, len(line)))
                break
            if token == b'/*':
                end = line.find(b'*/', match.end())
                i = len(line) if end == -1 else end + 2
                state = 'block-comment' if end == -1 else None
                parts.append(('block-comment', start, i))
            elif token == b'`':
                end = line.find(b'`', match.end())
                i = len(line) if end == -1 else end + 1
                state = 'string-literal' if end == -1 else None
                parts.append(('string-literal', start, i))
            else:
                for end in QUOTED_END[token].finditer(line, match.end()):
                    if end.group() == token:
                        i = end.end()
                        break
                else:
                    raise ValueError('unterminated Go quoted literal')
                parts.append(('string-literal', start, i))
    return parts, state


def collect_context(path, row):
    path = Path(path)
    marker = row['markers']['gnu-license']
    positions = marker['first_lines']
    if not positions or len(positions) > MAX_MARKERS or marker['count'] < len(positions):
        raise ValueError('invalid marker evidence')
    if any(type(n) is not int or n < 1 for n in positions) or positions != sorted(set(positions)):
        raise ValueError('invalid marker position')
    wanted = {n for pos in positions for n in range(max(1, pos - 20), pos + 21)}
    position_set = set(positions)
    digest = hashlib.sha256()
    comments = []
    classification = []
    length = 0
    number = 0
    state = None
    partial = marker['count'] > len(positions)
    with path.open('rb') as stream:
        for number, raw in enumerate(stream, 1):
            length += len(raw)
            if length > MAX_FILE or length > row['bytes']:
                raise ValueError('selected source exceeds bounds or changed')
            digest.update(raw)
            parts, state = segments(raw, state)
            if number not in wanted and number > 8:
                continue
            kinds = set()
            for kind, start, stop in parts:
                fragment = raw[start:stop]
                if number in position_set and any(pattern in fragment.lower() for pattern in GNU_MARKERS):
                    kinds.add(kind)
                if kind not in ('line-comment', 'block-comment'):
                    continue
                if len(comments) >= MAX_COMMENTS:
                    partial = True
                    continue
                text = fragment.decode('utf-8', errors='replace').rstrip('\r\n')
                if len(text) > MAX_LINE:
                    partial = True
                comments.append({'line': number, 'text': text[:MAX_LINE]})
            if number in position_set:
                kinds = kinds or {'unclassified'}
                if not kinds <= {'line-comment', 'block-comment'}:
                    partial = True
                classification.append({'line': number, 'kinds': sorted(kinds)})
    if state is not None:
        raise ValueError('unterminated Go comment or raw literal')
    if length != row['bytes'] or digest.hexdigest() != row['sha256'] or max(positions) > number:
        raise ValueError('selected source does not match provenance evidence')
    return {'sha256': row['sha256'], 'marker_count': marker['count'], 'marker_lines': positions,
            'partial': partial, 'marker_context': classification, 'comments': comments,
            'scope': 'bounded lexical Go comments only; literal values and code omitted; not a linkage or license determination'}
