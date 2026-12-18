"""Launch the local engine and emit a version 1 startup record."""
import argparse
import json
import signal
import threading

from .engine import LocalEngine


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--db")
    args = parser.parse_args()
    engine = LocalEngine(database_path=args.db)
    stop = threading.Event()
    signal.signal(signal.SIGINT, lambda *_: stop.set())
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    print(json.dumps(engine.config), flush=True)
    try:
        stop.wait()
    finally:
        engine.close()


if __name__ == "__main__":
    main()
