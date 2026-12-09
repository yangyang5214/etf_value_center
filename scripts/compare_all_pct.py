#!/usr/bin/env python3
import json
import urllib.request
import time

def get(url):
    req = urllib.request.Request(url, headers={"Accept": "application/json", "User-Agent": "Mozilla/5.0", "Referer": "https://danjuanfunds.com/"})
    return json.load(urllib.request.urlopen(req, timeout=60))

items = get("https://danjuanfunds.com/djapi/index_eva/dj")["data"]["items"]
cache = {}

def pct_from_hist(code, field, cur):
    key = (code, field)
    if key not in cache:
        data = get(f"https://danjuanfunds.com/djapi/index_eva/{field}_history/{code}?day=all")["data"]
        cache[key] = [x[field] for x in data[f"index_eva_{field}_growths"]]
    vals = cache[key]
    return sum(v < cur for v in vals) / len(vals)

max_diff = 0
worst = None
for item in items:
    code = item["index_code"]
    pe_api = item["pe_percentile"]
    pe_hist = pct_from_hist(code, "pe", item["pe"])
    pe_over = 1 - item["pe_over_history"]
    d1 = abs(pe_api - pe_hist)
    d2 = abs(pe_api - pe_over)
    if d1 > max_diff:
        max_diff = d1
        worst = (item["name"], pe_api, pe_hist, pe_over)
    if d1 > 0.02:
        print(f"large diff {item['name']}: api={pe_api:.4f} hist_lt={pe_hist:.4f} 1-over={pe_over:.4f}")

print("max diff api vs hist_lt", max_diff, worst)
print("done", len(items))

