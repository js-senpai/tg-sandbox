import time
import unittest
from unittest.mock import patch

from tg_sandbox import Sandbox


class StartupTimeoutTests(unittest.TestCase):
    def test_deadline_closes_engine_after_slow_initialization(self):
        closed = []

        class SlowEngine:
            def __init__(self, **kwargs):
                time.sleep(0.03)
                self.config = {}

            def close(self):
                closed.append(True)

        with patch('tg_sandbox.engine.LocalEngine', SlowEngine):
            with self.assertRaises(TimeoutError):
                Sandbox.start(timeout=0.01)
        self.assertEqual(closed, [True])

    def test_invalid_timeout(self):
        for timeout in (0, -1, float('nan'), float('inf'), True, 10 ** 1000):
            with self.subTest(timeout=timeout), self.assertRaises(ValueError):
                Sandbox.start(timeout=timeout)
