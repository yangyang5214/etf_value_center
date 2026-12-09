#!/usr/bin/env python3
import json, urllib.request

def get(url):
    req = urllib.request.Request(url, headers={"Accept": "application/json", "User-Agent": "Mozilla/5.0", "Referer": "https://danjuanfunds.com/"})
    return json.load(urllib.request.urlopen(req, timeout=30))

def recompute(code):
    detail = get(f"https://danjuanfunds.com/djapi/index_eva/detail/{code}")["data"]
    pe = detail["pe"]
    pb = detail["pb"]
    pe_hist = get(f"https://danjuanfunds.com/djapi/index_eva/pe_history/{code}?day=all")["data"]["index_eva_pe_growths"]
    pb_hist = get(f"https://danjuanfunds.com/djapi/index_eva/pb_history/{code}?day=all")["data"]["index_eva_pb_growths"]
    pe_vals = [x["pe"] for x in pe_hist]
    pb_vals = [x["pb"] for x in pb_hist]
    pe_pct_lt = sum(v < pe for v in pe_vals) / len(pe_vals)
    pb_pct_lt = sum(v < pb for v in pb_vals) / len(pb_vals)
    print(code, detail["name"])
    print("  pe api", detail["pe_percentile"], "re lt", pe_pct_lt, "1-over", 1-detail["pe_over_history"])
    print("  pb api", detail["pb_percentile"], "re lt", pb_pct_lt, "1-over", 1-detail["pb_over_history"])

for c in ["SZ399975", "SH000300", "SH000688"]:
    recompute(c)
    print()

