"""Validasi dan gabungkan respons SIHAT lokal ke arsip go:embed."""
import argparse
import json
import re
from datetime import date
from pathlib import Path
from tempfile import NamedTemporaryFile
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

from audit_sihat import ALIASES, FIELDS, ROOT, reference

ARCHIVE = ROOT / "data/sihat.zip"
CITIES = {c["id"]: c for c in json.loads((ROOT / "data/cities.json").read_text())
          if c["id"] not in ALIASES}
WEEK = "Senin Selasa Rabu Kamis Jumat Sabtu Minggu".split()


def encode(path, city_id, year, month):
    city = CITIES[city_id]
    days = reference(path, city, month, year)
    rows = []
    for key, row in sorted(days.items()):
        day = date.fromisoformat(key)
        label = f"{WEEK[day.weekday()]}, {day:%d/%m/%Y}"
        if (row.keys() != {"tanggal", *FIELDS} or row["tanggal"] != label
                or any(not re.fullmatch(r"(?:[01]\d|2[0-3]):[0-5]\d", row[k]) for k in FIELDS)):
            raise ValueError((path, key))
        times = [row[k] for k in FIELDS]
        if any(a >= b for a, b in zip(times, times[1:])):
            raise ValueError(f"Urutan waktu tidak valid: {path} {key}")
        rows.append([label, *times])
    return json.dumps(rows, separators=(",", ":")).encode()


def merge(updates, target=ARCHIVE):
    """Jaga bulan di luar cakupan dan ganti ZIP hanya setelah CRC lolos."""
    if not updates:
        raise ValueError("Tidak ada jadwal")
    entries = {}
    if target.exists():
        with ZipFile(target) as old:
            entries = {name: old.read(name) for name in old.namelist()}
    changed = sum(entries.get(k) != v for k, v in updates.items())
    if changed == 0:
        print(f"{len(updates)} bulan diverifikasi, tidak ada perubahan")
        return
    entries.update(updates)
    with NamedTemporaryFile(dir=target.parent, delete=False) as f:
        temp = Path(f.name)
    try:
        with ZipFile(temp, "w") as archive:
            for name in sorted(entries, key=lambda n: (n[5:9], n)):
                archive.writestr(ZipInfo(name), entries[name], compress_type=ZIP_DEFLATED)
        with ZipFile(temp) as archive:
            if archive.testzip() is not None:
                raise ValueError("CRC arsip gagal")
        temp.chmod(0o644)
        temp.replace(target)
    finally:
        temp.unlink(missing_ok=True)
    print(f"{changed} bulan diperbarui, total {len(entries)}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folders", nargs="+", type=Path, help="Folder sihat-YYYY berisi ID-MM.json")
    args = parser.parse_args()
    updates = {}
    for folder in args.folders:
        year = int(folder.name.removeprefix("sihat-"))
        files = sorted(folder.glob("*.json"))
        if not files:
            raise ValueError(folder)
        for path in files:
            city_id, month = path.stem.split("-")
            name = f"{city_id}-{year:04}-{int(month):02}.json"
            if name in updates:
                raise ValueError(name)
            updates[name] = encode(path, city_id, year, int(month))
    merge(updates)


if __name__ == "__main__":
    main()
