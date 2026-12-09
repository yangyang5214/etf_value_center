#!/usr/bin/env python3
import json
import time
import urllib.request

NOW_MS = 1796659200000  # from sample
def get(url):
    req = urllib.request.Request(url, headers={"Accept": "application/json", "User-Agent": "Mozilla/5.0", "Referer": "https://danjuanfunds.com/"})
    return json.load(urllib.request.urlopen(req, timeout=30))

code = "SZ399975"
detail = get(f"https://danjuanfunds.com/djapi/index_eva/detail/{code}")["data"]
pe = detail["pe"]
hist = get(f"https://danjuanfunds.com/djapi/index_eva/pe_history/{code}?day=all")["data"]["index_eva_pe_growths"]
# 10 years window
cut = NOW_MS - 10 * 365.25 * 24 * 3600 * 1000
window = [x["pe"] for x in hist if x["ts"] >= cut]
allv = [x["pe"] for x in hist]

for name, vals in [("all", allv), ("10y", window), ("all excl last", allv[:-1]), ("10y excl last", window[:-1] if window else [])]:
    if not vals:
        continue
    lt = sum(v < pe for v in vals) / len(vals)
    le = sum(v <= pe for v in vals) / len(vals)
    print(name, "n", len(vals), "lt", round(lt,6), "le", round(le,6))

print("api pe%", detail["pe_percentile"], "over", detail["pe_over_history"], "1-over", 1-detail["pe_over_history"])

