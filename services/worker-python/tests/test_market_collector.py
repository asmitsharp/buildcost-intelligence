import json
import unittest

from worker.market_collector import (
    LAUNCH_CITIES,
    collect_city_batches,
    parse_feed_json,
)


class MarketCollectorTests(unittest.TestCase):
    def test_collect_all_five_cities(self) -> None:
        batches = collect_city_batches()
        cities = {b.city for b in batches}
        self.assertEqual(cities, set(LAUNCH_CITIES))
        for b in batches:
            self.assertTrue(len(b.samples_inr) >= 3)

    def test_parse_feed_json_filters_unknown_cities_and_nonpositive(self) -> None:
        raw = json.dumps(
            {
                "observations": [
                    {
                        "city": "Varanasi",
                        "material_code": "MAT-CEM-50",
                        "material_name": "OPC 43 / PPC Cement",
                        "unit": "Bag",
                        "samples_inr": ["380", "-5", "390", "400"],
                    },
                    {
                        "city": "Mumbai",
                        "material_code": "MAT-CEM-50",
                        "samples_inr": ["420"],
                    },
                ]
            }
        )
        batches = parse_feed_json(raw)
        self.assertEqual(len(batches), 1)
        self.assertEqual(batches[0].city, "Varanasi")
        self.assertEqual(batches[0].samples_inr, ["380.00", "390.00", "400.00"])


if __name__ == "__main__":
    unittest.main()
