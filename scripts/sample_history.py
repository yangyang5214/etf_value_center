#!/usr/bin/env python3
import json, urllib.request

def get(url):
    req = urllib.request.Request(url, headers={"Accept": "application/json", "User-Agent": "Mozilla/5.0", "Referer": "https://danjuanfunds.com/"})
    return json.load(urllib.request.urlopen(req, timeout=30))

detail = get("https://danjuanfunds.com/djapi/index_eva/detail/SZ399975")["data"]
pe = detail["pe"]
pb = detail["pb"]
pe_hist = get("https://danjuanfunds.com/djapi/index_eva/pe_history/SZ399975?day=all")["data"]["index_eva_pe_growths"]
pb_hist = get("https://danjuanfunds.com/djapi/index_eva/pb_history/SZ399975?day=all")["data"]["index_eva_pb_growths"]


def try_formulas(vals, cur, api):
    n = len(vals)
    body = vals[:-1]
    m = len(body)
    candidates = {
        "1-over": 1 - detail["pe_over_history"] if api == pe else 1 - detail["pb_over_history"],
        "strict_lt_body/m": sum(v < cur for v in body) / m,
        "strict_lt_all/m": sum(v < cur for v in vals) / m,
        "leq_body/m": sum(v <= cur for v in body) / m,
        "strict_lt_all/n": sum(v < cur for v in vals) / n,
    }
    print("metric api", api)
    for k, v in candidates.items():
        print(" ", k, v)


try_formulas([x["pe"] for x in pe_hist], pe, pe)
try_formulas([x["pb"] for x in pb_hist], pb, pb)

