"""Bounded JSON decoding for untrusted HTTP bodies and JSON-valued parameters."""
import json
import math

MAX_BYTES = 65536
MAX_DEPTH = 32


def _object(pairs):
    result, seen = {}, set()
    for key, value in pairs:
        folded = key.casefold()
        if folded in seen:
            raise ValueError("duplicate JSON key")
        seen.add(folded)
        result[key] = value
    return result


def _invalid_constant(value):
    raise ValueError("invalid JSON number")


def _validate(value, depth=0):
    if isinstance(value, (dict, list)):
        if depth >= MAX_DEPTH:
            raise ValueError("JSON nesting limit exceeded")
        if isinstance(value, dict):
            for key, item in value.items():
                key.encode("utf-8")
                _validate(item, depth + 1)
        else:
            for item in value:
                _validate(item, depth + 1)
    elif isinstance(value, str):
        value.encode("utf-8")
    elif isinstance(value, float) and not math.isfinite(value):
        raise ValueError("invalid JSON number")


def loads(raw):
    if isinstance(raw, bytes):
        if len(raw) > MAX_BYTES:
            raise ValueError("JSON size limit exceeded")
        raw = raw.decode("utf-8")
    elif len(raw.encode("utf-8")) > MAX_BYTES:
        raise ValueError("JSON size limit exceeded")
    try:
        value = json.loads(raw, object_pairs_hook=_object, parse_constant=_invalid_constant)
        _validate(value)
        return value
    except RecursionError as exc:
        raise ValueError("JSON nesting limit exceeded") from exc
