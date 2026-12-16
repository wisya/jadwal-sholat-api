"""Ambil dan validasi jadwal SIHAT. Tanpa --apply, ZIP produksi tidak berubah."""
import argparse
import json
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.parse import urlencode
from urllib.request import urlopen

from pack_sihat import CITIES, ROOT, encode, merge


def fetch(route, **params):
    url = "https://bimasislam.kemenag.go.id/api/sihat/" + route
    if params:
        url += "?" + urlencode(params)
    for attempt in range(4):
        time.sleep(0.3)
        try:
            with urlopen(url, timeout=30) as response:
                return response.read()
        except HTTPError as exc:
            if exc.code not in (429, 500, 502, 503, 504) or attempt == 3:
                raise
            delay = exc.headers.get("Retry-After", "")
            time.sleep(int(delay) if delay.isdigit() else (60 if exc.code == 429 else 2**attempt))
        except (URLError, TimeoutError):
            if attempt == 3:
                raise
            time.sleep(2**attempt)


def locations(provinces):
    codes = {v["name"]: v["id"] for v in json.loads(fetch("provinsi"))["data"]}
    index = {}
    for province in sorted(provinces):
        code = codes[province]
        for city in json.loads(fetch("kabko", prov=code))["data"]:
            key = province, city["name"].replace("KAB. ADMINISTRASI ", "KAB. ")
            if key in index:
                raise ValueError(key)
            index[key] = code, city["id"]
    return index


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("year", type=int)
    parser.add_argument("--month", type=int, choices=range(1, 13))
    parser.add_argument("--ids", nargs="+")
    parser.add_argument("--cache", type=Path, default=ROOT.parent)
    parser.add_argument("--apply", action="store_true")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--offline", action="store_true")
    mode.add_argument("--refresh", action="store_true")
    args = parser.parse_args()
    ids = sorted(set(args.ids or CITIES))
    if not 1900 <= args.year <= 9999 or not set(ids) <= CITIES.keys():
        parser.error("Periksa tahun dan ID. Gunakan 3191 untuk Jakarta.")
    folder = args.cache / f"sihat-{args.year}"
    folder.mkdir(exist_ok=True, parents=True)
    months = [args.month] if args.month else range(1, 13)
    jobs = [(i, m, folder / f"{i}-{m:02}.json") for i in ids for m in months]
    missing = {i for i, _, path in jobs if args.refresh or not path.exists()}
    if args.offline and missing:
        parser.error(f"Cache tidak lengkap untuk {len(missing)} lokasi")
    index = locations({CITIES[i]["provinsi"] for i in missing}) if missing else {}

    def worker(job):
        i, m, path = job
        city = CITIES[i]
        if args.refresh or not path.exists():
            prov, kabko = index[city["provinsi"], city["lokasi"]]
            raw = fetch("jadwal", prov=prov, kabko=kabko, thn=args.year, bln=f"{m:02}")
            temp = path.with_suffix(".part")
            temp.write_bytes(raw)
            encode(temp, i, args.year, m)
            temp.replace(path)
        return f"{i}-{args.year}-{m:02}.json", encode(path, i, args.year, m)

    updates = {}
    with ThreadPoolExecutor(max_workers=3) as pool:
        for name, payload in pool.map(worker, jobs):
            updates[name] = payload
            if len(updates) % 100 == 0:
                print(f"{len(updates)}/{len(jobs)}", flush=True)
    print(f"{len(updates)} bulan lolos validasi")
    if args.apply:
        merge(updates)


if __name__ == "__main__":
    main()
