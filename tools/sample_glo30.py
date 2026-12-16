"""Ambil sampel GLO-30 untuk audit. Tidak menimpa data produksi."""
import argparse
import csv
import json
import math
import struct
import sys
from collections import defaultdict
from pathlib import Path

from osgeo import gdal

ROOT = Path(__file__).resolve().parents[1]
SOURCE = "/vsicurl/https://copernicus-dem-30m.s3.eu-central-1.amazonaws.com"


def tile_name(lat, lng):
    # Grid titik GLO-30 di Indonesia berjarak satu detik busur.
    # Piksel paling barat dan paling utara termasuk dalam tile.
    south = math.ceil(round(lat * 3600) / 3600) - 1
    west = math.floor(round(lng * 3600) / 3600)
    ns = "S" if south < 0 else "N"
    ew = "W" if west < 0 else "E"
    return f"Copernicus_DSM_COG_10_{ns}{abs(south):02}_00_{ew}{abs(west):03}_00_DEM"


def sample(ds, lat, lng):
    crs = ds.GetSpatialRef()
    if not crs or crs.GetAuthorityCode(None) != "4326":
        raise ValueError("Raster harus WGS84 EPSG:4326")
    transform = ds.GetGeoTransform()
    if not (math.isclose(transform[1], 1 / 3600) and
            math.isclose(transform[5], -1 / 3600) and
            transform[2] == transform[4] == 0):
        raise ValueError("Resolusi raster tidak sesuai GLO-30 Indonesia")
    x, y = gdal.ApplyGeoTransform(gdal.InvGeoTransform(transform), lng, lat)
    col, row = math.floor(x), math.floor(y)
    if not (0 <= col < ds.RasterXSize and 0 <= row < ds.RasterYSize):
        raise ValueError(f"Titik di luar raster: {lat}, {lng}")
    band = ds.GetRasterBand(1)
    if not band.GetMaskBand().ReadRaster(col, row, 1, 1)[0]:
        raise ValueError(f"Piksel tanpa data: {lat}, {lng}")
    raw = band.ReadRaster(col, row, 1, 1, buf_type=gdal.GDT_Float64)
    value, = struct.unpack("d", raw)
    if not math.isfinite(value) or value == band.GetNoDataValue() or not -100 <= value <= 4900:
        raise ValueError(f"Elevasi tidak valid: {value}")
    return round(value, 2)


def collect(cities, source):
    groups = defaultdict(set)
    for city in cities:
        point = city["lat"], city["lng"]
        groups[tile_name(*point)].add(point)
    results = {}
    for tile, points in sorted(groups.items()):
        ds = gdal.Open(f"{source}/{tile}/{tile}.tif")
        for point in sorted(points):
            results[point] = sample(ds, *point)
        ds = None
    return results


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--local", type=Path, help="Direktori tile lokal dengan struktur bucket")
    args = parser.parse_args()
    gdal.UseExceptions()
    gdal.SetConfigOption("GDAL_DISABLE_READDIR_ON_OPEN", "EMPTY_DIR")
    gdal.SetConfigOption("GDAL_HTTP_MAX_RETRY", "2")
    gdal.SetConfigOption("GDAL_HTTP_TIMEOUT", "30")
    cities = json.loads((ROOT / "data/cities.json").read_text())
    results = collect(cities, str(args.local) if args.local else SOURCE)
    write_samples(cities, results, sys.stdout)


def write_samples(cities, results, output):
    writer = csv.writer(output, lineterminator="\n")
    writer.writerow(["id", "lokasi", "lat", "lng", "sebelum_m", "glo30_m", "delta_m", "tile"])
    for city in cities:
        point = city["lat"], city["lng"]
        old = city["elevation"]
        new = results[point]
        writer.writerow([city["id"], city["lokasi"], *point, old, new,
                         round(new - old, 2), tile_name(*point)])


if __name__ == "__main__":
    main()
