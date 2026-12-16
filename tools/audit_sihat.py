"""Bandingkan tiga metode API lokal dengan 517 × 12 respons bulanan SIHAT 2026."""
import argparse
import calendar
import csv
import json
import re
from collections import Counter, defaultdict
from http.client import HTTPConnection
from pathlib import Path

from audit_jadwal import FIELDS, minutes

ROOT = Path(__file__).resolve().parents[1]
METHODS = ("default", "mixed", "tiered")
ALIASES = {"3171", "3172", "3173", "3174", "3175"}


def degrees(value):
    # Beberapa koordinat SIHAT hanya mencantumkan derajat dan menit.
    if not value.endswith(("N", "S", "E")):
        raise ValueError(value)
    parts = list(map(float, re.findall(r"[0-9.]+", value)))
    d, m, s = parts + [0] if len(parts) == 2 else parts
    return (d + m / 60 + s / 3600) * (-1 if value[-1] == "S" else 1)


def reference(path, city, month):
    raw = json.loads(path.read_text())
    name = raw["kabko"].replace("KAB. ADMINISTRASI ", "KAB. ")
    days = raw["data"]
    dates = {f"2026-{month:02}-{d:02}" for d in range(1, calendar.monthrange(2026, month)[1] + 1)}
    if (raw["status"] != 1 or name != city["lokasi"] or days.keys() != dates
            or abs(degrees(raw["lintang"]) - city["lat"]) > 1e-7
            or abs(degrees(raw["bujur"]) - city["lng"]) > 1e-7):
        raise ValueError(f"Periksa lokasi atau tanggal pada {path}")
    return days


def schedule(client, city, month, method, dates):
    client.request("GET", f"/api/v1/sholat/jadwal/{city['id']}/2026-{month:02}?method={method}")
    response = client.getresponse()
    if response.status != 200:
        raise ValueError((city["id"], month, method, response.status))
    data = json.load(response)["data"]
    if (data["id"] != city["id"] or data["jadwal"].keys() != dates
            or data["koordinat"] != {k: city[k] for k in ("lat", "lng")}):
        raise ValueError((city["id"], month, method))
    return data["jadwal"]


def summary(hist):
    n = sum(hist.values())
    mae = sum(abs(k) * v for k, v in hist.items()) / n
    large = sum(v for k, v in hist.items() if abs(k) > 2)
    return [n, hist[0], round(100 * hist[0] / n, 4), round(mae, 6),
            min(hist), max(hist), large]


def audit(folder, client):
    cities = [c for c in json.loads((ROOT / "data/cities.json").read_text())
              if c["id"] not in ALIASES]
    if (len({(c["lat"], c["lng"]) for c in cities}) != 517
            or len({c["id"] for c in cities}) != 517 or len(cities) != 517):
        raise ValueError("Diperlukan 517 titik unik")
    groups = defaultdict(Counter)
    for city in cities:
        for month in range(1, 13):
            path = folder / f"{city['id']}-{month:02}.json"
            ref = reference(path, city, month)
            for method in METHODS:
                days = schedule(client, city, month, method, ref.keys())
                worst = dict.fromkeys(ref, 0)
                for field in FIELDS:
                    hist = Counter()
                    for d in ref:
                        delta = minutes(days[d][field]) - minutes(ref[d][field])
                        hist[delta] += 1
                        worst[d] = max(worst[d], abs(delta))
                    for group, label in (("nasional", "2026"), ("bulan", f"2026-{month:02}"),
                                         ("waktu", field), ("kota", city["id"]),
                                         ("kota_waktu", (city["id"], field))):
                        groups[group, label, method].update(hist)
                    if month != 1:
                        groups["nasional", "Feb-Des", method].update(hist)
                groups["harian", "maks_abs", method].update(worst.values())
    return cities, groups


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path, help="Direktori berkas ID-MM.json")
    parser.add_argument("output", type=Path)
    parser.add_argument("--port", type=int, default=3000)
    args = parser.parse_args()
    client = HTTPConnection("localhost", args.port, timeout=30)
    try:
        cities, groups = audit(args.folder, client)
    finally:
        client.close()
    names = {c["id"]: c["lokasi"] for c in cities}
    args.output.mkdir(parents=True, exist_ok=True)
    for group in ("nasional", "bulan", "waktu", "kota", "kota_waktu", "harian"):
        with (args.output / f"{group}.csv").open("w", newline="") as out:
            writer = csv.writer(out, lineterminator="\n")
            keys = ["id", "lokasi"] if group.startswith("kota") else [group]
            if group == "kota_waktu":
                keys.append("waktu")
            writer.writerow(keys + ["metode", "total", "cocok", "persen", "mae_menit",
                                    "min_menit", "maks_menit", "lebih_dari_2_menit"])
            for (kind, label, method), hist in groups.items():
                if kind != group:
                    continue
                if kind == "kota_waktu":
                    row = [label[0], names[label[0]], label[1]]
                elif kind == "kota":
                    row = [label, names[label]]
                else:
                    row = [label]
                writer.writerow(row + [method] + summary(hist))


if __name__ == "__main__":
    main()
