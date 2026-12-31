import json
import unittest
from calendar_release import ROOT, compile_calendar

def fixture(month, start):
    return dict(month=month, start=start, source='https://kemenag.go.id/test-fixture')

class CalendarTest(unittest.TestCase):
    def test_repository_decisions(self):
        compile_calendar(json.loads((ROOT / 'calendar/decisions.json').read_text()))

    def test_shift_preserves_confirmations(self):
        _, changed = compile_calendar([fixture('1448-09', '2027-02-09')])
        self.assertIn(('1448-09', 1), changed)
        self.assertIn(('1448-10', 1), changed)
        self.assertNotIn(('1448-11', 1), changed)

    def test_conflict(self):
        with self.assertRaises(ValueError):
            compile_calendar([fixture('1448-09', '2027-02-09'), fixture('1448-10', '2027-03-09')])

    def test_bad_input(self):
        row = fixture('1448-09', '2027-02-08')
        for records in [{}, [dict(row, month="1448-9")], [row,row], [dict(row,source='https://kemenag.go.id.example.com/x')],
                        [dict(row,start='2027-03-08')]]:
            with self.assertRaises(ValueError):
                compile_calendar(records)

if __name__ == '__main__':
    unittest.main()
