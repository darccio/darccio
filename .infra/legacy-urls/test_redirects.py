"""Offline checks for the exact list uploaded to Cloudflare."""
import csv
from pathlib import Path
import subprocess
import sys
import unittest

ROOT = Path(__file__).resolve().parents[2]


def generate():
    data = subprocess.check_output(
        [sys.executable, Path(__file__).with_name("da-rio-hn.py")], text=True
    )
    return list(csv.reader(data.splitlines()))


class LegacyURLs(unittest.TestCase):
    def test_scope_and_flags(self):
        rows = generate()
        self.assertEqual(len(rows), len({row[0] for row in rows}))
        self.assertEqual(len(rows), 101)
        for source, target, *flags in rows:
            self.assertTrue(source.startswith("da.rio.hn/"), source)
            self.assertTrue(target.startswith("https://dario.cat/"), target)
            self.assertEqual(flags, ["308", "TRUE", "FALSE", "FALSE", "FALSE"])
        mapping = {src: dst for src, dst, *_ in rows}
        self.assertEqual(mapping["da.rio.hn/index.html"], "https://dario.cat/")
        self.assertEqual(mapping["da.rio.hn/contact.html"], "https://dario.cat/contact/")
        for path in ("/mergo/extra", "/.well-known/webfinger", "/posts/delete-facebook-3/",
                     "/en/posts/portal-between-ruby-and-go/extra", "/search/", "/missing"):
            self.assertNotIn("da.rio.hn" + path, mapping)

    def test_routes_still_point_to_published_sources(self):
        targets = {}
        for source, target, *_ in generate():
            targets.setdefault(target.removeprefix("https://dario.cat"), set()).add(
                source.removeprefix("da.rio.hn")
            )
        self.assertEqual(targets.pop("/"), {"/", "/index.html"})
        self.assertEqual(targets.pop("/contact/"), {"/contact", "/contact/", "/contact.html"})
        # The Mergo guide is generated from upstream, not a local index.md.
        self.assertEqual(targets.pop("/mergo/"), {"/mergo", "/mergo/", "/mergo/index.html"})
        self.assertEqual(len(targets), 31)
        for path, aliases in targets.items():
            self.assertRegex(path, r"^/(?:(?:(?:en|es)/)?posts/[a-z0-9-]+|rizoma/00[1-4]|lyd(?:/(?:flow|nexus|delegation))?)/$")
            self.assertEqual(aliases, {path[:-1], path, path + "index.html"})
            source = ROOT / path.lstrip("/") / "index.md"
            metadata = source.read_text(encoding="utf-8").split("-->", 1)[0]
            self.assertNotRegex(metadata, r"(?m)^(?:(?:draft|private): true|publish: false)$")
            if not path.startswith("/lyd/"):
                self.assertIn("article: true", metadata)


if __name__ == "__main__":
    unittest.main()
