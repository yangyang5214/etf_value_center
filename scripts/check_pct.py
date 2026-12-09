#!/usr/bin/env python3
import json, urllib.request
req = urllib.request.Request("https://danjuanfunds.com/djapi/index_eva/dj", headers={"User-Agent":"Mozilla/5.0"})
items = json.load(urllib.request.urlopen(req))["data"]["items"]
bad = []
for i in items:
    pe = i["pe_percentile"]
    over = i["pe_over_history"]
    if abs(pe - (1-over)) > 0.0001:
        bad.append((i["name"], pe, 1-over))
print("pe mismatch", len(bad))
for row in bad[:5]: print(row)
bad2=[]
for i in items:
    pe = i["pb_percentile"]
    over = i["pb_over_history"]
    if abs(pe - (1-over)) > 0.0001:
        bad2.append((i["name"], pe, 1-over))
print("pb mismatch", len(bad2))

