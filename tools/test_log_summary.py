import unittest
from log_summary import summarize


class SummaryTest(unittest.TestCase):
    def test_window(self):
        rows = ['{"msg":"http","status":200,"duration_us":10}'] * 19
        rows += ['{"msg":"http","status":503,"duration_us":300}',
                 '{"msg":"month_cache","hits":3,"misses":1}', 'invalid']
        rows.append('{"msg":"response_cache","hits":1,"misses":3}')
        result = summarize(rows)
        self.assertEqual(result["response_hit_rate"], .25)
        self.assertEqual(result["p95_us"], 10)
        self.assertEqual(result["p99_us"], 300)
        self.assertEqual(result["error_rate"], .05)
        self.assertEqual(result["month_hit_rate"], .75)
        self.assertIsNone(summarize([])["month_hit_rate"])
