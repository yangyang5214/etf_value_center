const task = await taskSpace("danjuan valuation api");
const page = task.page("p1");
const hits = [];
page.on("request", (req) => {
  const u = req.url();
  if (u.includes("djapi/index_eva") || u.includes("index_eva")) {
    hits.push({ method: req.method(), url: u });
  }
});
page.on("response", async (res) => {
  const u = res.url();
  if (!u.includes("index_eva")) return;
  let body = "";
  try {
    body = (await res.text()).slice(0, 800);
  } catch {}
  hits.push({ status: res.status(), url: u, body });
});

await page.goto("https://danjuanfunds.com/dj-valuation-table-detail/SZ399975", {
  waitUntil: "networkidle",
  timeout: 120000,
});
await page.waitForTimeout(5000);

const snapshot = await page.snapshot();
console.log(JSON.stringify({ hits, snapshotText: snapshot?.text?.slice?.(0, 4000) ?? String(snapshot).slice(0, 4000) }, null, 2));

