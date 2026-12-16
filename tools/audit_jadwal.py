"""Bandingkan API lokal dengan arsip Bimas 2026. Lihat docs/audit-2026.md."""
import hashlib
import json
import sys
from collections import defaultdict
from datetime import date, timedelta
from http.client import HTTPConnection
from pathlib import Path
from statistics import mean

SHA256 = "ce6501d2aa3d6ba566df9c224a9726fef259a5b4a88cc9212fbd31d5df133e16"
FIELDS = "imsak subuh terbit dhuha dzuhur ashar maghrib isya".split()
SAMPLES = {
    "3171": "KOTA JAKARTA",
    "3273": "KOTA BANDUNG",
    "1271": "KOTA MEDAN",
    "7371": "KOTA MAKASSAR",
    "5171": "KOTA DENPASAR",
    "9171": "KOTA JAYAPURA",
    "8171": "KOTA AMBON",
    "3307": "KAB. WONOSOBO",
    "9405": "KAB. PUNCAK",
}


def minutes(value):
    h, m = map(int, value.split(":"))
    if not (0 <= h < 24 and 0 <= m < 60):
        raise ValueError(value)
    return 60 * h + m


def compare(client, city_id, reference):
    actual = {}
    for month in range(1, 13):
        client.request("GET", f"/api/v1/sholat/jadwal/{city_id}/2026-{month:02}")
        response = client.getresponse()
        if response.status != 200:
            raise ValueError((city_id, month, response.status))
        data = json.load(response)["data"]
        if data["id"] != city_id:
            raise ValueError(data["id"])
        actual.update(data["jadwal"])
    dates = {(date(2026, 1, 1) + timedelta(days=i)).isoformat() for i in range(365)}
    if actual.keys() != dates or reference.keys() != dates:
        raise ValueError(f"Tanggal tidak lengkap untuk {city_id}")
    return {field: [minutes(actual[d][field]) - minutes(reference[d][field])
                    for d in sorted(dates)] for field in FIELDS}


def main():
    raw = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(raw).hexdigest() != SHA256:
        raise ValueError("Checksum arsip berbeda")
    archive = json.loads(raw)
    client = HTTPConnection("127.0.0.1", int(sys.argv[2]), timeout=10)
    totals = defaultdict(list)
    print("| ID | Referensi | " + " | ".join(FIELDS) + " |")
    print("|---" * (2 + len(FIELDS)) + "|")
    for city_id, name in SAMPLES.items():
        ref, = [item["data"] for item in archive if item["kota"] == name]
        diff = compare(client, city_id, ref)
        cells = []
        for field, values in diff.items():
            totals[field].extend(values)
            cells.append(f"{mean(values):+.2f}")
        print(f"| {city_id} | {name} | " + " | ".join(cells) + " |")
    client.close()
    print("\n| Waktu | Rerata absolut (menit) | Minimum | Maksimum | Selisih ≤ 2 menit |")
    print("|---|---:|---:|---:|---:|")
    for field, values in totals.items():
        share = mean(abs(v) <= 2 for v in values)
        print(f"| {field} | {mean(map(abs, values)):.2f} | {min(values)} | {max(values)} | {share:.1%} |")


if __name__ == "__main__":
    main()
