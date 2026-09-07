import json
import time
import urllib.request
import urllib.parse
import os

CITIES_OUT = "data/cities.json"

def get_all_cities():
    url = "https://api.myquran.com/v2/sholat/kota/semua"
    print("Mengambil daftar 514 kota dari MyQuran...")
    try:
        req = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
        with urllib.request.urlopen(req) as response:
            data = json.loads(response.read().decode())
            if "data" in data:
                return data["data"]
    except Exception as e:
        print(f"Gagal mengambil daftar kota: {e}")
    return []

def fetch_city_data(city_name):
    search_query = city_name.replace("KAB. ", "").replace("KOTA ", "").replace("KEPULAUAN ", "")
    query = urllib.parse.quote(search_query + " Indonesia")
    url = f"https://geocoding-api.open-meteo.com/v1/search?name={query}&count=1&language=en&format=json"
    
    try:
        req = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
        with urllib.request.urlopen(req) as response:
            data = json.loads(response.read().decode())
            if "results" in data and len(data["results"]) > 0:
                res = data["results"][0]
                return {
                    "lat": res.get("latitude", 0.0),
                    "lng": res.get("longitude", 0.0),
                    "elevation": res.get("elevation", 0.0)
                }
    except Exception as e:
        print(f"Error Geocode {city_name}: {e}")
    
    return None

def main():
    raw_cities = get_all_cities()
    if not raw_cities:
        return
        
    existing_data = []
    processed_ids = set()
    if os.path.exists(CITIES_OUT):
        with open(CITIES_OUT, "r", encoding="utf-8") as f:
            try:
                existing_data = json.load(f)
                for item in existing_data:
                    processed_ids.add(item["id"])
            except:
                pass

    total = len(raw_cities)
    print(f"Ditemukan {total} kota. Memulai proses geocoding & elevasi...")

    for i, city in enumerate(raw_cities):
        city_id = city["id"]
        city_name = city["lokasi"]
        
        if city_id in processed_ids:
            continue

        print(f"[{i+1}/{total}] Memproses {city_name}...")
        geo = fetch_city_data(city_name)
        
        new_city = {
            "id": city_id,
            "lokasi": city_name,
            "provinsi": "N/A",
            "lat": geo["lat"] if geo else 0.0,
            "lng": geo["lng"] if geo else 0.0,
            "elevation": geo["elevation"] if geo else 0.0,
            "timezone": "Asia/Jakarta"
        }
        
        if new_city["lng"] >= 135.0:
            new_city["timezone"] = "Asia/Jayapura"
        elif new_city["lng"] >= 116.0:
            new_city["timezone"] = "Asia/Makassar"

        existing_data.append(new_city)
        processed_ids.add(city_id)
        
        with open(CITIES_OUT, "w", encoding="utf-8") as f:
            json.dump(existing_data, f, indent=2)

        time.sleep(1)

    print("Selesai mengunduh semua data kota!")

if __name__ == "__main__":
    main()
