"""Summarize a bounded window of API JSON logs from stdin."""
import json
import sys
from collections import Counter


def summarize(lines):
    latency = Counter()
    requests = errors = limited = hits = misses = rh = rm = 0
    for line in lines:
        try:
            row = json.loads(line)
        except ValueError:
            continue
        if not isinstance(row, dict):
            continue
        if row.get("msg") == "http":
            requests += 1
            errors += 500 <= row["status"] < 600
            limited += row["status"] == 429
            latency[row["duration_us"]] += 1
        elif row.get("msg") == "response_cache":
            rh += row["hits"]
            rm += row["misses"]
        elif row.get("msg") == "month_cache":
            hits += row["hits"]
            misses += row["misses"]

    def percentile(p):
        count = 0
        for duration in sorted(latency):
            count += latency[duration]
            if count * 100 >= p * requests:
                return duration

    return dict(requests=requests, errors_5xx=errors, responses_429=limited,
                error_rate=errors / requests if requests else None,
                p50_us=percentile(50), p95_us=percentile(95), p99_us=percentile(99),
                response_hits=rh, response_misses=rm,
                response_hit_rate=rh / (rh + rm) if rh + rm else None,
                month_hits=hits, month_misses=misses,
                month_hit_rate=hits / (hits + misses) if hits + misses else None)


if __name__ == "__main__":
    print(json.dumps(summarize(sys.stdin)))
