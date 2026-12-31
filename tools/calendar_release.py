"""Compile offline Hijri tables for the sibling checkouts. No network or publishing."""
import argparse
import hashlib
import json
import re
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
EPOCH = date(1970, 1, 1)


def compile_calendar(records):
    if not isinstance(records, list):
        raise ValueError('Decisions must be an array')
    packed = list(map(int, (ROOT / 'calendar/ummalqura.txt').read_text().split()))
    if len(packed) != 101:
        raise ValueError('Expected Hijri years 1400–1500')
    starts = []
    for value in packed:
        day = value >> 12
        if starts and starts[-1] != day:
            raise ValueError('Broken year boundary')
        if not starts:
            starts.append(day)
        for m in range(12):
            day += 29 + ((value >> m) & 1)
            starts.append(day)
    fixed = {0: starts[0], len(starts)-1: starts[-1]}
    for row in records:
        if not isinstance(row, dict) or set(row) != {'month', 'start', 'source'}:
            raise ValueError('Each decision needs month, start and source')
        if not re.fullmatch(r'[0-9]{4}-[0-9]{2}', row['month']) or not re.fullmatch(
                r'[0-9]{4}-[0-9]{2}-[0-9]{2}', row['start']):
            raise ValueError('Use YYYY-MM and YYYY-MM-DD')
        y, m = map(int, row['month'].split('-'))
        i = (y-1400)*12+m-1
        if not 1 <= m <= 12 or not 0 < i < len(starts)-1 or i in fixed:
            raise ValueError('Invalid or duplicate month')
        if not re.fullmatch(r'https://(?:[a-z0-9-]+\.)*kemenag\.go\.id/[^\s]+', row['source']):
            raise ValueError('Provide the Kemenag announcement URL')
        day = (date.fromisoformat(row['start']) - EPOCH).days
        if abs(day-starts[i]) > 2:
            raise ValueError('Check the date against the announcement')
        fixed[i] = day
    # Keep confirmed dates intact. Clamp estimates to the closest feasible
    # date given the preceding month and the next confirmed date.
    result = [starts[0]]
    for stop in sorted(fixed)[1:]:
        for i in range(len(result), stop+1):
            remaining = stop-i
            low = max(result[-1]+29, fixed[stop]-30*remaining)
            high = min(result[-1]+30, fixed[stop]-29*remaining)
            if low > high:
                raise ValueError('Conflicting decisions, check 29/30 day lengths')
            result.append(min(high, max(low, starts[i])))
    values = []
    for i in range(0, len(result)-1, 12):
        mask = sum((result[j+1]-result[j]-29) << (j-i) for j in range(i,i+12))
        values.append((result[i]<<12) | mask)
    return values, [(f'{1400+i//12}-{i%12+1:02}', b-a) for i,(a,b) in
                    enumerate(zip(starts,result)) if a != b]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--write', action='store_true')
    args = parser.parse_args()
    records = json.loads((ROOT/'calendar/decisions.json').read_text())
    values, changes = compile_calendar(records)
    version = hashlib.sha256(str(values).encode()).hexdigest()[:12]
    print('Calendar', version, 'changed starts (days)', changes)
    targets = [
        ROOT/'internal/service/calendar.go',
        ROOT.parent/'jadwal-sholat-web/js/city-calendar.js',
        ROOT.parent/'jadwal-sholat-masjid/js/hijri.js',
        next((ROOT.parent/'jadwal-sholat-kotlin/app/src/main').rglob('HijriCalendar.kt')),
        ROOT.parent/'jadwal-sholat-watchface-garmin/source/UmmAlQura.mc',
        ROOT.parent/'jadwal-sholat-watchface-garmin/source/JadwalSholatIndonesia.mc',
    ]
    pending = {}
    for path in targets:
        old = path.read_text()
        if path.name == 'JadwalSholatIndonesia.mc':
            new = re.sub(r'hijriShift-[a-f0-9]+', 'hijriShift-'+version,old,count=1)
        elif path.suffix == '.mc':
            new, count = re.subn(r'\d+(?=,? // (\d{4})$)', lambda m: str(values[int(m[1])-1400]), old, flags=re.M)
            if count != 101:
                raise ValueError(path)
        else:
            sep = ', ' if path.suffix == '.go' else ','
            new, count = re.subn(r'(?<=// calendar-data\n)(.*?)(?=\n)', lambda m:
                re.sub(r'(?<=[{(\[])[\d, ]+(?=[})\]])', sep.join(map(str,values)),m[0]),old)
            if count != 1 or sep.join(map(str,values)) not in new:
                raise ValueError(path)
            new = re.sub(r'hijriShift-[a-f0-9]+', 'hijriShift-'+version,new)
        if old != new:
            pending[path] = new
    for repo, prefix in [('web','jadwal-sholat-v'), ('masjid',"prefix + 'v")]:
        root = ROOT.parent / ('jadwal-sholat-'+repo)
        if any(root in p.parents for p in pending):
            sw = root / 'sw.js'
            code,count = re.subn(re.escape(prefix)+r'(\d+)', lambda m: prefix+str(int(m[1])+1),sw.read_text())
            if count != 1:
                raise ValueError(sw)
            pending[sw] = code
    for path, new in pending.items():
        print(path)
        if args.write:
            path.write_text(new)
    if pending and not args.write:
        raise SystemExit('Run with --write to synchronize')


if __name__ == '__main__':
    main()
