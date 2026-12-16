"""Kemas respons SIHAT lokal ke ZIP untuk go:embed tanpa mengubah jadwal."""
import argparse
import json
import re
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

from audit_sihat import ALIASES, FIELDS, ROOT, reference


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folders", nargs="+", type=Path, help="Folder sihat-YYYY berisi ID-MM.json")
    args = parser.parse_args()
    cities = {c["id"]: c for c in json.loads((ROOT / "data/cities.json").read_text())
              if c["id"] not in ALIASES}
    target = ROOT / "data/sihat.zip"
    temp = target.with_suffix(".tmp")
    entries = set()
    with ZipFile(temp, "w") as archive:
        for folder in sorted(args.folders):
            year = int(folder.name.removeprefix("sihat-"))
            files = sorted(folder.glob("*.json"))
            if not files:
                raise ValueError(folder)
            for path in files:
                city_id, month = path.stem.split("-")
                days = reference(path, cities[city_id], int(month), year)
                for date, row in days.items():
                    if (row.keys() != {"tanggal", *FIELDS} or not row["tanggal"]
                            or any(not re.fullmatch(r"(?:[01]\d|2[0-3]):[0-5]\d", row[k]) for k in FIELDS)):
                        raise ValueError((path, date))
                name = f"{city_id}-{year:04}-{int(month):02}.json"
                if name in entries:
                    raise ValueError(name)
                entries.add(name)
                # Urutan tanggal dan kolom tetap, tanpa pengulangan nama atribut.
                rows = [[days[d][k] for k in ("tanggal", *FIELDS)] for d in sorted(days)]
                archive.writestr(ZipInfo(name), json.dumps(rows, separators=(",", ":")),
                                 compress_type=ZIP_DEFLATED)
    if target.exists():
        with ZipFile(target) as old:
            missing = set(old.namelist()) - entries
            if missing:
                raise ValueError(f"{len(missing)} bulan lama tidak disertakan")
    temp.replace(target)
    print(f"{len(entries)} jadwal bulanan disimpan di {target}")


if __name__ == "__main__":
    main()
