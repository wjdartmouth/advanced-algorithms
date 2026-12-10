import json
import pathlib
import unittest

from algorithms.karatsuba import karatsuba

FIXTURES = pathlib.Path(__file__).resolve().parents[2] / "fixtures" / "karatsuba.json"


class KaratsubaTests(unittest.TestCase):
    def test_shared_fixtures(self):
        for case in json.loads(FIXTURES.read_text()):
            with self.subTest(case=case):
                self.assertEqual(karatsuba(int(case["a"]), int(case["b"])), int(case["product"]))

    def test_small_integer_pairs(self):
        for a in range(-40, 41):
            for b in range(-40, 41):
                self.assertEqual(karatsuba(a, b), a * b)

    def test_large_operands_and_immutability(self):
        a, b = 10 ** 90 + 123456789, -(10 ** 75 + 987654321)
        self.assertEqual(karatsuba(a, b), a * b)


if __name__ == "__main__":
    unittest.main()
