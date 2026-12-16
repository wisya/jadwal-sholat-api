"""Konversi snapshot SQL wilayah ke JSON tanpa mengeksekusi SQL."""
import csv
import hashlib
import json
from pathlib import Path
import sys

SHA256 = "98287d5f1e4000ae1df3f97b3c47cccb52ba7562f81096594bd6c0a15d078572"
ZONES = {7: "Asia/Jakarta", 8: "Asia/Makassar", 9: "Asia/Jayapura"}
# Titik rujukan sebelum perluasan data, agar jadwal lama tetap sama.
LEGACY = {
    "1101": (2.9845, 97.3503, 10.0),
    "3171": (-6.1862, 106.8340, 8.0),
    "3204": (-7.0253, 107.5258, 725.0),
    "3217": (-6.8407, 107.4586, 700.0),
    "3273": (-6.9218, 107.6062, 710.0),
    "3471": (-7.8039, 110.3621, 113.0),
    "7371": (-5.1354, 119.4238, 10.0),
    "9171": (-2.5337, 140.7181, 10.0),
}


def convert(raw):
    if hashlib.sha256(raw).hexdigest() != SHA256:
        raise ValueError("Checksum sumber berbeda. Periksa versi dan format SQL.")
    provinces = {}
    cities = {}
    for line in raw.decode().splitlines():
        if not line.startswith("('"):
            continue
        # Ambil tujuh kolom pertama. Abaikan poligon dan statistik.
        prefix = line[1:].split(",", 7)
        fields = next(csv.reader([",".join(prefix[:7])], quotechar="'", escapechar="\\"))
        code, name, _, lat, lng, elevation, offset = fields
        name = name.upper()
        if "." not in code:
            provinces[code] = {"31": "DKI JAKARTA", "34": "DI YOGYAKARTA"}.get(code, name)
            continue
        key = code.replace(".", "")
        name = name.replace("ADMINISTRASI ", "").replace("KABUPATEN ", "KAB. ")
        point = (round(float(lat), 6), round(float(lng), 6), float(elevation))
        lat, lng, elevation = LEGACY.get(key, point)
        cities[key] = dict(id=key, lokasi=name, provinsi=provinces[key[:2]],
                           lat=lat, lng=lng, elevation=elevation, timezone=ZONES[int(offset)])
    if len(provinces) != 38 or len(cities) != 514 or not LEGACY.keys() <= cities.keys():
        raise ValueError("Cakupan wilayah tidak lengkap")
    return [cities[key] for key in sorted(cities)]


if __name__ == "__main__":
    print(json.dumps(convert(Path(sys.argv[1]).read_bytes()), indent=2, ensure_ascii=False))
