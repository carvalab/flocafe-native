import io
import sys
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import klm  # noqa: E402


def write_doc(text):
    tmp = tempfile.NamedTemporaryFile("w", suffix=".md", delete=False)
    tmp.write(text)
    tmp.close()
    return Path(tmp.name)


def run_main(args):
    out = io.StringIO()
    err = io.StringIO()
    with redirect_stdout(out), redirect_stderr(err):
        code = klm.main(args)
    return code, out.getvalue(), err.getvalue()


class KlmParserTest(unittest.TestCase):
    def test_computes_operator_costs(self):
        doc = write_doc(
            "```klm\n"
            "t1 flocafe P P R(0.5)\n"
            "t1 mvp K K M\n"
            "```\n"
        )
        tasks = klm.parse_document(doc.read_text())
        self.assertEqual(len(tasks), 1)
        task = tasks[0]
        self.assertEqual(task.task_id, "t1")
        fc = task.sides["flocafe"]
        self.assertEqual(fc.taps, 2)
        self.assertEqual(fc.keys, 0)
        self.assertEqual(fc.mental, 0)
        self.assertAlmostEqual(fc.wait, 0.5)
        self.assertAlmostEqual(fc.seconds(), 2 * 1.1 + 0.5)

        mvp = task.sides["mvp"]
        self.assertEqual(mvp.taps, 0)
        self.assertEqual(mvp.keys, 2)
        self.assertEqual(mvp.mental, 1)
        self.assertAlmostEqual(mvp.seconds(), 2 * 0.28 + 1.35)

    def test_ignores_comments_and_blank_lines(self):
        doc = write_doc(
            "```klm\n"
            "# comment\n"
            "\n"
            "t1 flocafe M P  # tap\n"
            "t1 mvp M P\n"
            "```\n"
        )
        task = klm.parse_document(doc.read_text())[0]
        self.assertAlmostEqual(task.sides["flocafe"].seconds(), 1.1 + 1.35)

    def test_rejects_missing_side(self):
        doc = write_doc("```klm\nt1 flocafe P\n```\n")
        with self.assertRaises(klm.KlmError):
            klm.parse_document(doc.read_text())

    def test_rejects_unknown_operator(self):
        doc = write_doc("```klm\nt1 flocafe P X\nt1 mvp P\n```\n")
        with self.assertRaises(klm.KlmError):
            klm.parse_document(doc.read_text())

    def test_rejects_duplicate_side(self):
        doc = write_doc("```klm\nt1 flocafe P\nt1 flocafe P\nt1 mvp P\n```\n")
        with self.assertRaises(klm.KlmError):
            klm.parse_document(doc.read_text())

    def test_rejects_missing_block(self):
        with self.assertRaises(klm.KlmError):
            klm.parse_document("# no block here\n")


class KlmCheckTest(unittest.TestCase):
    def test_passes_when_mvp_equal_or_better(self):
        doc = write_doc(
            "```klm\n"
            "t1 flocafe M P M P R(0.2)\n"
            "t1 mvp M P R(0.2)\n"
            "```\n"
        )
        code, out, _ = run_main(["--check", str(doc)])
        self.assertEqual(code, 0)
        self.assertIn("PASS", out)

    def test_fails_when_mvp_has_more_taps(self):
        doc = write_doc(
            "```klm\n"
            "t1 flocafe P P\n"
            "t1 mvp P P P\n"
            "```\n"
        )
        code, out, _ = run_main(["--check", str(doc)])
        self.assertEqual(code, 1)
        self.assertIn("t1", out)
        self.assertIn("taps", out)

    def test_fails_when_mvp_time_is_longer(self):
        doc = write_doc(
            "```klm\n"
            "t1 flocafe M P\n"
            "t1 mvp M M P\n"
            "```\n"
        )
        code, out, _ = run_main(["--check", str(doc)])
        self.assertEqual(code, 1)
        self.assertIn("time", out)

    def test_fails_on_parse_error(self):
        doc = write_doc("```klm\nt1 flocafe P X\nt1 mvp P\n```\n")
        code, _, err = run_main(["--check", str(doc)])
        self.assertEqual(code, 2)
        self.assertIn("X", err)

    def test_real_tasks_doc_passes_check(self):
        code, out, err = run_main(["--check"])
        self.assertEqual(code, 0, msg=out + err)


if __name__ == "__main__":
    unittest.main()
