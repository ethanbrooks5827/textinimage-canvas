import unittest
from textinimage_canvas import HOMEPAGE_URL, list_presets, get_preset, build_workflow_url


class TestPkg(unittest.TestCase):
    def test_presets(self):
        self.assertGreaterEqual(len(list_presets()), 5)
        self.assertEqual(get_preset("caption-top-strip")["id"], "caption-top-strip")
        self.assertEqual(build_workflow_url(), HOMEPAGE_URL)


if __name__ == "__main__":
    unittest.main()
