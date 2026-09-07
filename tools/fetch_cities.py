import requests
import json
import time
import os
import sys

def get_timezone(provinsi):
    prov = provinsi.upper()
    wita = ["BALI", "NUSA TENGGARA", "KALIMANTAN SELATAN", "KALIMANTAN TIMUR", "KALIMANTAN UTARA", "SULAWESI"]
    wit = ["MALUKU", "PAPUA"]
    for w in wit:
        if w in prov: return "Asia/Jayapura"
    for w in wita:
        if w in prov: return "Asia/Makassar"
    return "Asia/Jakarta"

def main():
    print("Mendapatkan daftar kota dari MyQuran API...", flush=True)
    try:
        res = requests.get("https://api.myquran.com/v2/sholat/kota/semua", timeout=10)
        cities_data = res.json().get("data", [])
    except Exception as e:
        print(f"Gagal mengambil data kota: {e}", flush=True)
        return

    output_path = os.path.join(os.path.dirname(__file__), "..", "data", "cities.json")
    
    # Load existing progress if any
    results = []
    processed_ids = set()
    if os.path.exists(output_path):
        try:
            with open(output_path, "r") as f:
                results = json.load(f)
                processed_ids = {item["id"] for item in results}
            print(f"Melanjutkan dari {len(results)} kota yang sudah tersimpan.", flush=True)
        except Exception:
            pass

    total = len(cities_data)
    print(f"Total {total} kota. Memulai proses Geocoding...", flush=True)
    
    for i, city in enumerate(cities_data):
        id_kota = city.get("id")
        lokasi = city.get("lokasi")
        
        if id_kota in processed_ids:
            continue
            
        search_query = lokasi.replace("KAB. ", "Kabupaten ").replace("KOTA ", "Kota ") + ", Indonesia"
        url = f"https://nominatim.openstreetmap.org/search?q={search_query}&format=json&limit=1"
        headers = {'User-Agent': 'JadwalSholatApp/1.0 (test@example.com)'}
        
        lat, lng = 0.0, 0.0
        try:
            geo_res = requests.get(url, headers=headers, timeout=5)
            geo_data = geo_res.json()
            
            if len(geo_data) > 0:
                lat = float(geo_data[0].get("lat"))
                lng = float(geo_data[0].get("lon"))
            else:
                fallback_query = lokasi.replace("KAB. ", "").replace("KOTA ", "") + ", Indonesia"
                url_fb = f"https://nominatim.openstreetmap.org/search?q={fallback_query}&format=json&limit=1"
                geo_fb = requests.get(url_fb, headers=headers, timeout=5).json()
                if len(geo_fb) > 0:
                    lat = float(geo_fb[0].get("lat"))
                    lng = float(geo_fb[0].get("lon"))
        except Exception as e:
            print(f"Error Geocode {lokasi}: {e}", flush=True)
            
        tz = get_timezone(lokasi)
        item = {
            "id": id_kota,
            "lokasi": lokasi,
            "provinsi": "N/A",
            "lat": lat,
            "lng": lng,
            "timezone": tz
        }
        
        results.append(item)
        processed_ids.add(id_kota)
        
        print(f"[{len(results)}/{total}] {lokasi} -> Lat: {lat}, Lng: {lng}", flush=True)
        
        # Simpan secara berkala (setiap 5 data atau di akhir)
        with open(output_path, "w") as f:
            json.dump(results, f, indent=2)
            
        time.sleep(1.5)

    print(f"\n✅ Selesai! Data {len(results)} kota tersimpan ke {output_path}", flush=True)

if __name__ == "__main__":
    main()
