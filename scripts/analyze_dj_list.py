#!/usr/bin/env python3
import json, urllib.request, datetime as dt

req = urllib.request.Request(
    "https://danjuanfunds.com/djapi/index_eva/dj",
    headers={"User-Agent": "Mozilla/5.0", "Accept": "application/json"},
)
with urllib.request.urlopen(req, timeout=30) as r:
    items = json.load(r)["data"]["items"]

begins = [i.get("begin_at", 0) for i in items]
print("count", len(items))
print("sources", sorted(set(i.get("source") for i in items)))
print("begin_at min", dt.datetime.utcfromtimestamp(min(begins) / 1000))
print("begin_at max", dt.datetime.utcfromtimestamp(max(begins) / 1000))

for code in ["SZ399975", "SH000300"]:
    s = next(i for i in items if i["index_code"] == code)
    print(code, s["name"], "pe%", s["pe_percentile"], "pb%", s["pb_percentile"], "pe_over", s["pe_over_history"], "source", s.get("source"))

