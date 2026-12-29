import json
import shutil
import subprocess
import tempfile
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path
from unittest.mock import patch

from script import cast_to_svg


HEADER = '{"version":2,"width":32,"height":4,"title":"private title"}\n'
CAST = HEADER + (
    '[0.0,"i","private input"]\n'
    '[0.1,"o","Hello\\r\\n"]\n'
    '[1.0,"o","Done\\r\\n"]\n'
)
SVG = b'<svg xmlns="http://www.w3.org/2000/svg"><text>Hello</text></svg>'


@unittest.skipUnless(shutil.which("svg-term"), "svg-term not installed")
class RendererTest(unittest.TestCase):
    def test_render_local_recording(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "sample recording.cast"
            target = Path(directory) / "video.svg"
            source.write_text(CAST, encoding="utf-8")
            cast_to_svg.convert(source, target)
            svg = ET.parse(target)
            text = "".join(svg.getroot().itertext())
            self.assertIn("Hello", text)
            self.assertIn("Done", text)
            self.assertNotIn(b"private", target.read_bytes())


class ConversionTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.source = Path(directory.name) / "sample recording.cast"
        self.target = Path(directory.name) / "video.svg"
        self.source.write_text(CAST, encoding="utf-8")
        self.target.write_bytes(b"old video")
        which = patch("script.cast_to_svg.shutil.which", return_value="/bin/svg-term")
        self.which = which.start()
        self.addCleanup(which.stop)
        renderer = patch("script.cast_to_svg.subprocess.run")
        self.render = renderer.start()
        self.addCleanup(renderer.stop)

    def test_render_output_only(self):
        self.render.return_value.stdout = SVG
        cast_to_svg.convert(self.source, self.target)
        self.which.assert_called_once_with("svg-term")
        args, kwargs = self.render.call_args
        self.assertEqual(args, (["/bin/svg-term"],))
        self.assertTrue(kwargs["check"])
        self.assertEqual(kwargs["stdout"], subprocess.PIPE)
        self.assertEqual([json.loads(line) for line in kwargs["input"].splitlines()], [
            {"version": 2, "width": 32, "height": 4},
            [0.1, "o", "Hello\r\n"],
            [1.0, "o", "Done\r\n"],
        ])
        self.assertEqual(self.target.read_bytes(), SVG)
        self.assertEqual(self.source.read_text(encoding="utf-8"), CAST)

    def test_invalid_recordings_skip_renderer(self):
        for invalid in ("", '{"version":3}', '{"version":2}', HEADER,
                        HEADER + 'bad json', HEADER + '[0,"o"]', HEADER + '[0,"i","a"]'):
            with self.subTest(recording=invalid):
                self.source.write_text(invalid, encoding="utf-8")
                with self.assertRaises(ValueError):
                    cast_to_svg.convert(self.source, self.target)
                self.assertEqual(self.target.read_bytes(), b"old video")
        self.render.assert_not_called()

    def test_cannot_overwrite_recording(self):
        with self.assertRaises(ValueError):
            cast_to_svg.convert(self.source, self.source)
        self.render.assert_not_called()

    def test_missing_renderer(self):
        self.which.return_value = None
        with self.assertRaisesRegex(FileNotFoundError, "svg-term-cli"):
            cast_to_svg.convert(self.source, self.target)
        self.render.assert_not_called()

    def test_renderer_failure_preserves_existing_video(self):
        self.render.side_effect = subprocess.CalledProcessError(1, "svg-term")
        with self.assertRaises(subprocess.CalledProcessError):
            cast_to_svg.convert(self.source, self.target)
        self.assertEqual(self.target.read_bytes(), b"old video")

    def test_invalid_output_preserves_existing_video(self):
        for output in (b"", b"<svg>", b"<html/>"):
            with self.subTest(output=output):
                self.render.return_value.stdout = output
                with self.assertRaises((ValueError, ET.ParseError)):
                    cast_to_svg.convert(self.source, self.target)
                self.assertEqual(self.target.read_bytes(), b"old video")
