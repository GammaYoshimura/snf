import unittest

from roadmap import check_change, next_open, parse


SAMPLE = """- [x] **D001** Preparar
### W01 · Jugar
- [ ] **W01.01** Salir
- [ ] **W01.02** Cobrar
### M01 · Portar
- [ ] **M01.01** Iniciar
"""


class RoadmapTests(unittest.TestCase):
    def test_select_and_close(self):
        old = parse(SAMPLE)
        new = parse(SAMPLE.replace("[ ]", "[x]", 1))
        self.assertEqual(next_open(old), "W01.01")
        check_change(old, new, "W01.01")
        self.assertEqual(next_open(new), "W01.02")
        self.assertIsNone(next_open(parse(SAMPLE.replace("[ ]", "[x]"))))

    def test_reject_batch(self):
        with self.assertRaises(ValueError):
            check_change(parse(SAMPLE), parse(SAMPLE.replace("[ ]", "[x]")), "W01.01")

    def test_reject_duplicate_gap_and_wrong_phase(self):
        for other in ("W01.01", "W01.03", "M01.02"):
            with self.subTest(other=other), self.assertRaises(ValueError):
                parse(SAMPLE.replace("W01.02", other))

    def test_subtask(self):
        expanded = SAMPLE.replace("- [ ] **W01.01**", "- [ ] **W01.01a** Preparar viaje\n- [ ] **W01.01**")
        self.assertEqual(next_open(parse(expanded)), "W01.01a")

    def test_reject_deleted_id(self):
        with self.assertRaises(ValueError):
            check_change(parse(SAMPLE), parse(SAMPLE.replace("- [ ] **W01.02** Cobrar", "")
                                              .replace("[ ]", "[x]", 1)), "W01.01")


if __name__ == "__main__":
    unittest.main()
