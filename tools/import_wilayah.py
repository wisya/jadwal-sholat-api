"""Gabungkan titik SIHAT dengan ID, elevasi dan zona waktu wilayah."""
import csv
import hashlib
import json
from pathlib import Path
import sys

SHA256 = "98287d5f1e4000ae1df3f97b3c47cccb52ba7562f81096594bd6c0a15d078572"
ZONES = {7: "Asia/Jakarta", 8: "Asia/Makassar", 9: "Asia/Jayapura"}
# Elevasi lokal yang dipakai sejak versi awal.
LEGACY = {"1101": 10, "3171": 8, "3204": 725, "3217": 700,
          "3273": 710, "3471": 113, "7371": 10, "9171": 10}

# ID internal API untuk titik SIHAT tanpa kode administratif yang setara.
EXTRA = {
    "PULAU TAMBELAN KAB. BINTAN": ("2191", 7),
    "PEKAJANG KAB. LINGGA": ("2192", 7),
    "PULAU SERASAN KAB. NATUNA": ("2193", 7),
    "PULAU MIDAI KAB. NATUNA": ("2194", 7),
    "PULAU LAUT KAB. NATUNA": ("2195", 7),
    "KOTA JAKARTA": ("3191", 7),
    "KOTA SOFIFI": ("8291", 9),
    "KAB. YAPEN WAROPEN": ("9191", 9),
}
JAKARTA = {"3171", "3172", "3173", "3174", "3175"}
MAPPING = Path(__file__).resolve().parents[1] / "docs" / "pemetaan-sihat.csv"


def convert(raw):
    if hashlib.sha256(raw).hexdigest() != SHA256:
        raise ValueError("Checksum sumber berbeda. Periksa versi dan format SQL.")
    base = {}
    for line in raw.decode().splitlines():
        if not line.startswith("('"):
            continue
        prefix = line[1:].split(",", 7)
        fields = next(csv.reader([",".join(prefix[:7])], quotechar="'", escapechar="\\"))
        code, _, _, _, _, elevation, offset = fields
        if "." in code:
            key = code.replace(".", "")
            base[key] = (float(LEGACY.get(key, elevation)), int(offset))

    with MAPPING.open(encoding="utf-8") as f:
        rows = list(csv.DictReader(f))
    jakarta, = [r for r in rows if r["nama_sihat"] == "KOTA JAKARTA"]
    cities = {}
    for row in rows:
        key = row["id"]
        point = jakarta if key in JAKARTA else row
        name = row["nama_api"] if key in JAKARTA else point["nama_sihat"]
        if key:
            elevation, offset = base[key]
        else:
            key, offset = EXTRA[name]
            elevation = 0.0
        if key in JAKARTA or key == "3191":
            elevation = base["3171"][0]
        if key in cities or not name or not point["provinsi_sihat"]:
            raise ValueError(f"Pemetaan tidak valid untuk {key}")
        city = dict(id=key, lokasi=name, provinsi=point["provinsi_sihat"],
                    lat=float(point["lat_sihat"]), lng=float(point["lng_sihat"]),
                    elevation=elevation, timezone=ZONES[offset])
        if row["nama_api"] and row["nama_api"] != name:
            city["alias"] = row["nama_api"]
        cities[key] = city

    extra_ids = {key for key, _ in EXTRA.values()}
    if len(base) != 514 or base.keys() & extra_ids or cities.keys() != base.keys() | extra_ids:
        raise ValueError("Cakupan wilayah tidak lengkap")
    return [cities[key] for key in sorted(cities)]


if __name__ == "__main__":
    print(json.dumps(convert(Path(sys.argv[1]).read_bytes()), indent=2, ensure_ascii=False))
