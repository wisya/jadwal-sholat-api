import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from zipfile import ZipFile

import update_sihat
from pack_sihat import ARCHIVE, CITIES, FIELDS, merge


class TestArchive(unittest.TestCase):
    def test_partial_and_invalid(self):
        with tempfile.TemporaryDirectory() as scratch:
            target = Path(scratch) / "sihat.zip"
            with ZipFile(ARCHIVE) as source:
                month = source.read("3273-2026-01.json")
            merge({"3273-2026-01.json": month}, target)
            merge({"3273-2027-01.json": month}, target)
            with ZipFile(target) as z:
                self.assertEqual(z.read("3273-2026-01.json"), month)
                self.assertEqual(len(z.namelist()), 2)

            folder = Path(scratch) / "sihat-2026"
            folder.mkdir()
            args = ["update_sihat", "2026", "--cache", scratch, "--month", "1",
                    "--ids", "3273", "--offline", "--apply"]
            city = CITIES["3273"]
            days = {f"2026-01-{n:02}": dict(zip(["tanggal", *FIELDS], row))
                    for n, row in enumerate(json.loads(month), 1)}
            raw = {"status": 1, "kabko": city["lokasi"], "lintang": "6° 55' 17.7\" S",
                   "bujur": "107° 36' 21.59\" E", "data": days}
            path = folder / "3273-01.json"
            with patch("sys.argv", args), patch.object(update_sihat, "merge") as apply:
                with self.assertRaises(SystemExit):
                    update_sihat.main()
                path.write_text(json.dumps(raw))
                update_sihat.main()
                apply.assert_called_once_with({"3273-2026-01.json": month})
                apply.reset_mock()
                days["2026-01-01"]["subuh"] = "26:10"
                path.write_text(json.dumps(raw))
                with self.assertRaises(ValueError):
                    update_sihat.main()
                apply.assert_not_called()
