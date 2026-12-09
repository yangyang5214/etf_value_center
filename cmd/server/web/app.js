const state = {
  items: [],
  prefs: null,
  prefsQ: '',
  view: 'board',
  sortKey: 'pe_percentile',
  sortDir: 'asc',
  modalCode: null,
  peHistoryCache: new Map(),
  settingsTab: 'display',
};

const el = (id) => document.getElementById(id);
const evaLabel = { low: '低估', mid: '适中', high: '高估' };
const catLabel = { '1': '宽基', '2': '策略', '3': '行业' };
const catLabelLong = { '1': '宽基指数', '2': '策略指数', '3': '行业指数' };
const PE_HIST_LOW_PCT = 0.03;
const SUBSCRIBE_EMAIL_KEY = 'evc.subscribeEmail.v1';
const SUBSCRIBE_META_KEY = 'evc.subscribeMeta.v1';
const pct = (v) => (Number(v || 0) * 100).toFixed(1) + '%';
const num = (v, d = 2) => Number(v || 0).toFixed(d);

/** 当前 PE 处于近 10 年历史最低 3% 区间 */
function peExtremeLow(item) {
  const p = Number(item?.pe_percentile);
  return Number.isFinite(p) && p <= PE_HIST_LOW_PCT;
}

function cardAccentClasses(item) {
  const parts = [];
  if (item.pe_uplift_signal) parts.push('has-bottom-right');
  if (peExtremeLow(item)) parts.push('pe-extreme-low');
  return parts.length ? ` ${parts.join(' ')}` : '';
}

function showToast(msg) {
  const t = el('toast');
  t.textContent = msg;
  t.classList.remove('hidden');
  setTimeout(() => t.classList.add('hidden'), 2800);
}

function setLoading(on) {
  el('loading').classList.toggle('hidden', !on);
}

async function api(path, options) {
  const res = await fetch(path, options);
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.json();
}

function visibleItems() {
  return state.items.filter((item) => IndexPrefs.isVisible(item, state.prefs));
}

function renderSummary(summary) {
  const cards = [
    { key: 'all', label: '全部指数', value: summary.total || 0, cls: '' },
    { key: 'low', label: '低估', value: summary.low || 0, cls: 'low' },
    { key: 'mid', label: '适中', value: summary.mid || 0, cls: 'mid' },
    { key: 'high', label: '高估', value: summary.high || 0, cls: 'high' },
  ];
  el('summary-cards').innerHTML = cards
    .map((c) => `<div class="mini-card ${c.cls}"><div class="label">${c.label}</div><div class="value">${c.value}</div></div>`)
    .join('');

  const total = Math.max(1, summary.total || 1);
  el('dist-bar').innerHTML = ['low', 'mid', 'high']
    .map((k) => {
      const n = summary[k] || 0;
      const w = ((n / total) * 100).toFixed(2);
      return `<div class="dist-seg ${k}" style="width:${w}%" title="${evaLabel[k]} ${n}"></div>`;
    })
    .join('');
}

function gauge(name, value) {
  const left = Math.max(0, Math.min(100, Number(value || 0) * 100));
  return `<div class="gauge"><div class="gauge-label"><span>${name} 百分位</span><span>${pct(value)}</span></div><div class="track"><span class="zone-line z30"></span><span class="zone-line z70"></span><div class="marker" style="left:calc(${left}% - 1.5px)"></div></div></div>`;
}

function bottomRightTag(item, compact = false) {
  if (!item.pe_uplift_signal) return '';
  const trough = item.pe_prior_high > 0 ? num(item.pe_prior_high) : '--';
  if (compact) {
    return `<span class="badge bottom-right" title="PE 与指数点位同步：自低估区底部抬升，百分位向右侧移动（底部 PE ${trough}）">底部走右</span>`;
  }
  return `<div class="bottom-right-note"><span class="badge bottom-right">PE+走势·底部走右</span><span class="bottom-right-ref">底部 PE ${trough}</span></div>`;
}

function peHist3Tag(item, histPE3 = 0, compact = false) {
  if (!peExtremeLow(item)) return '';
  const ref = histPE3 > 0 ? num(histPE3) : '--';
  const pePct = pct(item.pe_percentile);
  if (compact) {
    return `<span class="badge pe-hist-3" title="当前 PE 百分位 ${pePct}，处于近 10 年历史最低 3% 区间；历史 3% 分位 PE ${ref}">历史 PE≤3%</span>`;
  }
  return `<div class="pe-hist-3-note"><span class="badge pe-hist-3">历史 PE≤3%</span><span class="pe-hist-3-ref">百分位 ${pePct} · 历史 3% 分位 PE ${ref}</span></div>`;
}

function barCell(value) {
  const w = Math.max(2, Math.min(100, Number(value || 0) * 100));
  const color = value < 0.3 ? 'var(--low)' : value > 0.7 ? 'var(--high)' : 'var(--mid)';
  return `<div class="pe-bar"><i style="width:${w}%;background:${color}"></i></div>`;
}

function compareItems(a, b, key) {
  if (key === 'name' || key === 'ttype' || key === 'eva_type') {
    return String(a[key] || '').localeCompare(String(b[key] || ''), 'zh-CN');
  }
  return Number(a[key] || 0) - Number(b[key] || 0);
}

function getFilteredSorted() {
  let items = visibleItems().slice().sort((a, b) => {
    const base = compareItems(a, b, state.sortKey);
    return state.sortDir === 'asc' ? base : -base;
  });
  return items;
}

function renderBoard(items) {
  const zones = ['low', 'mid', 'high'];
  el('board-view').innerHTML = zones
    .map((z) => {
      const list = items.filter((x) => x.eva_type === z);
      const inner = list.length
        ? list
            .map(
              (item) => `<article class="board-item${peExtremeLow(item) ? ' pe-extreme-low' : ''}" data-code="${item.index_code}"${peExtremeLow(item) ? ' title="PE 处于历史最低 3% 区间"' : ''}><div class="name">${item.name} ${bottomRightTag(item, true)}${peHist3Tag(item, 0, true)}</div><div class="code">${item.index_code} · ${catLabel[item.ttype] || '其他'}</div><div class="mini-metrics"><span>PE% ${pct(item.pe_percentile)}</span><span>PB% ${pct(item.pb_percentile)}</span><span>股息 ${pct(item.yeild)}</span></div></article>`
            )
            .join('')
        : '<div class="empty">暂无指数</div>';
      return `<section class="board-col ${z}"><h3><span>${evaLabel[z]}</span><span>${list.length}</span></h3><div class="board-list">${inner}</div></section>`;
    })
    .join('');
}

function renderCards(items) {
  if (!items.length) {
    el('cards-view').innerHTML = '<div class="empty card">没有匹配的指数，可在「显示配置」里调整可见范围</div>';
    return;
  }
  el('cards-view').innerHTML = items.map((item) => {
    const eva = item.eva_type || 'mid';
    return `<article class="index-card${cardAccentClasses(item)}" data-code="${item.index_code}"${peExtremeLow(item) ? ' title="PE 处于历史最低 3% 区间"' : ''}><div class="head"><div><h3>${item.name}</h3><div class="code">${item.index_code} · ${catLabel[item.ttype] || '其他'}</div></div><span class="badge ${eva}">${evaLabel[eva]}</span></div>${bottomRightTag(item)}${peHist3Tag(item)}<div class="metrics"><div class="metric"><span>PE</span><strong>${num(item.pe)}</strong></div><div class="metric"><span>PB</span><strong>${num(item.pb)}</strong></div><div class="metric"><span>股息率</span><strong>${pct(item.yeild)}</strong></div></div>${gauge('PE', item.pe_percentile)}${gauge('PB', item.pb_percentile)}</article>`;
  }).join('');
}

function renderTable(items) {
  document.querySelectorAll('th[data-sort]').forEach((th) => {
    th.classList.remove('sorted-asc', 'sorted-desc');
    if (th.dataset.sort === state.sortKey) {
      th.classList.add(state.sortDir === 'asc' ? 'sorted-asc' : 'sorted-desc');
    }
  });

  if (!items.length) {
    el('table-body').innerHTML = '<tr><td colspan="8" class="empty">没有匹配的指数</td></tr>';
    return;
  }

  el('table-body').innerHTML = items.map((item) => {
    const eva = item.eva_type || 'mid';
    return `<tr class="${peExtremeLow(item) ? 'pe-extreme-low' : ''}" data-code="${item.index_code}"${peExtremeLow(item) ? ' title="PE 处于历史最低 3% 区间"' : ''}><td>${item.name} ${bottomRightTag(item, true)}${peHist3Tag(item, 0, true)}<div class="code">${item.index_code}</div></td><td>${catLabel[item.ttype] || '-'}</td><td><span class="badge ${eva}">${evaLabel[eva]}</span></td><td>${num(item.pe)}</td><td>${num(item.pb)}</td><td>${barCell(item.pe_percentile)} ${pct(item.pe_percentile)}</td><td>${barCell(item.pb_percentile)} ${pct(item.pb_percentile)}</td><td>${pct(item.yeild)}</td></tr>`;
  }).join('');
}

function updatePrefsMeta() {
  const shown = visibleItems().length;
  const all = state.items.length;
  el('prefs-hint').textContent = `已显示 ${shown} / 共 ${all} 个指数（配置保存在本浏览器）`;
}

function rerender() {
  const items = getFilteredSorted();
  const summary = IndexPrefs.summaryForItems(items);
  renderSummary(summary);
  el('filter-count').textContent = `共 ${items.length} 个指数`;
  updatePrefsMeta();
  renderBoard(items);
  renderCards(items);
  renderTable(items);

  const visible = visibleItems();
  const latest = visible.reduce((max, it) => ((it.date || '') > max ? it.date : max), '');
  el('data-date').textContent = latest || '--';

  el('board-view').classList.toggle('hidden', state.view !== 'board');
  el('cards-view').classList.toggle('hidden', state.view !== 'cards');
  el('table-view').classList.toggle('hidden', state.view !== 'table');
}

function persistPrefs(prefs) {
  state.prefs = prefs;
  IndexPrefs.save(prefs);
  rerender();
  renderPrefsList();
}

function renderPrefsList() {
  const q = state.prefsQ.toLowerCase();
  const groups = { '1': [], '2': [], '3': [] };
  const sorted = state.items.slice().sort((a, b) => a.name.localeCompare(b.name, 'zh-CN'));
  for (const item of sorted) {
    if (q && !(item.name.toLowerCase().includes(q) || item.index_code.toLowerCase().includes(q))) continue;
    (groups[item.ttype] || groups['1']).push(item);
  }

  const parts = ['1', '2', '3'].map((ttype) => {
    const list = groups[ttype];
    if (!list.length) return '';
    const rows = list
      .map((item) => {
        const checked = IndexPrefs.isVisible(item, state.prefs);
        return `<label class="prefs-row"><input type="checkbox" data-pref-code="${item.index_code}" ${checked ? 'checked' : ''} /><span class="prefs-name">${item.name}</span><span class="prefs-code">${item.index_code}</span></label>`;
      })
      .join('');
    return `<section class="prefs-group"><h4>${catLabelLong[ttype]}</h4>${rows}</section>`;
  });
  el('prefs-list').innerHTML = parts.join('') || '<div class="empty">没有匹配的指数</div>';
}

function setSettingsTab(tab) {
  state.settingsTab = tab;
  ['display', 'subscribe'].forEach((t) => {
    const active = t === tab;
    const tabBtn = el(`settings-tab-${t}`);
    const panel = el(`settings-panel-${t}`);
    tabBtn?.classList.toggle('active', active);
    tabBtn?.setAttribute('aria-selected', active ? 'true' : 'false');
    panel?.classList.toggle('hidden', !active);
  });
}

function loadSubscribeEmail() {
  try {
    const raw = localStorage.getItem(SUBSCRIBE_EMAIL_KEY);
    return raw ? String(raw).trim() : '';
  } catch {
    return '';
  }
}

function saveSubscribeEmail(email) {
  const addr = String(email || '').trim();
  try {
    if (addr) localStorage.setItem(SUBSCRIBE_EMAIL_KEY, addr);
    else localStorage.removeItem(SUBSCRIBE_EMAIL_KEY);
  } catch {
    /* ignore quota errors */
  }
}

function loadSubscribeMeta() {
  try {
    const raw = localStorage.getItem(SUBSCRIBE_META_KEY);
    if (!raw) return null;
    const data = JSON.parse(raw);
    return data && typeof data === 'object' ? data : null;
  } catch {
    return null;
  }
}

function saveSubscribeMeta(email, unsubToken) {
  const addr = String(email || '').trim();
  const token = String(unsubToken || '').trim();
  if (!addr || !token) return;
  try {
    localStorage.setItem(SUBSCRIBE_META_KEY, JSON.stringify({ email: addr, unsubToken: token }));
    saveSubscribeEmail(addr);
  } catch {
    /* ignore quota errors */
  }
}

function loadUnsubTokenForEmail(email) {
  const addr = String(email || '').trim().toLowerCase();
  const meta = loadSubscribeMeta();
  if (!meta || String(meta.email || '').toLowerCase() !== addr) return '';
  return String(meta.unsubToken || '').trim();
}

function clearSubscribeLocal() {
  try {
    localStorage.removeItem(SUBSCRIBE_EMAIL_KEY);
    localStorage.removeItem(SUBSCRIBE_META_KEY);
  } catch {
    /* ignore quota errors */
  }
}

function formatSubscribeDate(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return d.toLocaleString('zh-CN', { hour12: false });
}

function setSubscribeStatusUI(status, email, verifiedAt) {
  const wrap = el('subscribe-status');
  const badge = el('subscribe-status-badge');
  const title = el('subscribe-status-title');
  const detail = el('subscribe-status-detail');
  const submit = el('subscribe-submit');
  const unsubBtn = el('subscribe-unsub-btn');
  if (!wrap) return;

  wrap.classList.remove('is-verified', 'is-pending', 'hidden');
  unsubBtn?.classList.add('hidden');
  if (!email) {
    wrap.classList.add('hidden');
    if (submit) submit.textContent = '发送验证邮件';
    return;
  }

  if (status === 'verified') {
    wrap.classList.add('is-verified');
    badge.textContent = '已订阅';
    title.textContent = email;
    const when = formatSubscribeDate(verifiedAt);
    detail.textContent = when ? `验证于 ${when}。每周五 9:00 将收到定投参考邮件。` : '每周五 9:00 将收到定投参考邮件。';
    if (submit) submit.textContent = '重新发送验证邮件';
    unsubBtn?.classList.remove('hidden');
    return;
  }

  if (status === 'pending') {
    wrap.classList.add('is-pending');
    badge.textContent = '待验证';
    title.textContent = email;
    detail.textContent = '验证邮件已发送，请在 24 小时内点击邮件中的链接完成订阅。';
    if (submit) submit.textContent = '重新发送验证邮件';
    return;
  }

  wrap.classList.remove('is-verified', 'is-pending');
  badge.textContent = '未订阅';
  title.textContent = email;
  detail.textContent = '该邮箱尚未完成验证，请发送验证邮件并在收件箱中确认。';
  if (submit) submit.textContent = '发送验证邮件';
}

async function refreshSubscribeStatus() {
  const input = el('subscribe-email');
  const email = (input?.value || '').trim() || loadSubscribeEmail();
  if (!email) {
    setSubscribeStatusUI('none', '');
    return;
  }
  if (input && !input.value) input.value = email;
  try {
    const res = await api(`/api/subscribe/status?email=${encodeURIComponent(email)}`);
    const addr = res.email || email;
    setSubscribeStatusUI(res.status || 'none', addr, res.verified_at);
    state.subscribeStatus = res.status || 'none';
    state.subscribeEmail = addr;
  } catch (err) {
    el('subscribe-hint').textContent = `无法查询订阅状态：${err.message}`;
  }
}

function openPrefs(tab) {
  if (tab) setSettingsTab(tab);
  else setSettingsTab(state.settingsTab);
  renderPrefsList();
  if (state.settingsTab === 'subscribe') refreshSubscribeStatus();
  el('prefs-modal').classList.remove('hidden');
  el('prefs-modal').setAttribute('aria-hidden', 'false');
}

function closePrefs() {
  el('prefs-modal').classList.add('hidden');
  el('prefs-modal').setAttribute('aria-hidden', 'true');
}

function peAtPercentile(values, p) {
  if (!values.length) return 0;
  const sorted = values.slice().sort((a, b) => a - b);
  const idx = Math.max(0, Math.min(sorted.length - 1, Math.floor(p * (sorted.length - 1))));
  return sorted[idx];
}

function formatIndexClose(v) {
  const n = Number(v || 0);
  if (!Number.isFinite(n)) return '--';
  return n >= 1000 ? n.toFixed(0) : num(n, 2);
}

function renderPEChartSVG(points, currentPE, signal = null, priceSeriesName = '指数') {
  if (!points || points.length < 2) {
    return '<div class="pe-chart-error">暂无近 10 年 PE 历史数据</div>';
  }
  const W = 860;
  const H = 300;
  const pes = points.map((p) => Number(p.pe || 0));
  const closes = points.map((p) => Number(p.close || 0));
  const hasPrice = closes.filter((c) => c > 0).length >= 2;
  const pad = { l: 48, r: hasPrice ? 56 : 16, t: 16, b: 32 };
  const innerW = W - pad.l - pad.r;
  const innerH = H - pad.t - pad.b;
  const minPE = Math.min(...pes);
  const maxPE = Math.max(...pes);
  const span = Math.max(maxPE - minPE, 0.5);
  const yMin = minPE - span * 0.08;
  const yMax = maxPE + span * 0.08;
  const yScale = (v) => pad.t + innerH - ((v - yMin) / (yMax - yMin)) * innerH;
  const xScale = (i) => pad.l + (i / (points.length - 1)) * innerW;

  let priceMin = 0;
  let priceMax = 0;
  let yPrice = () => 0;
  if (hasPrice) {
    const valid = closes.filter((c) => c > 0);
    priceMin = Math.min(...valid);
    priceMax = Math.max(...valid);
    const priceSpan = Math.max(priceMax - priceMin, priceMin * 0.02, 1);
    const pMin = priceMin - priceSpan * 0.06;
    const pMax = priceMax + priceSpan * 0.06;
    yPrice = (v) => pad.t + innerH - ((v - pMin) / (pMax - pMin)) * innerH;
  }

  const line = points
    .map((p, i) => `${i === 0 ? 'M' : 'L'}${xScale(i).toFixed(2)},${yScale(Number(p.pe)).toFixed(2)}`)
    .join(' ');

  let pricePath = '';
  if (hasPrice) {
    const segs = [];
    for (let i = 0; i < points.length; i++) {
      const c = closes[i];
      if (c <= 0) continue;
      segs.push(`${segs.length ? 'L' : 'M'}${xScale(i).toFixed(2)},${yPrice(c).toFixed(2)}`);
    }
    pricePath = segs.join(' ');
  }

  const p03 = peAtPercentile(pes, PE_HIST_LOW_PCT);
  const p30 = peAtPercentile(pes, 0.3);
  const p70 = peAtPercentile(pes, 0.7);
  const y30 = yScale(p30);
  const y70 = yScale(p70);
  const lastIdx = points.length - 1;
  const lastX = xScale(lastIdx);
  const lastY = yScale(Number(points[lastIdx].pe));
  const lastClose = closes[lastIdx] > 0 ? closes[lastIdx] : closes.slice().reverse().find((c) => c > 0) || 0;
  const lastCloseY = hasPrice && lastClose > 0 ? yPrice(lastClose) : 0;

  const yTicks = [yMin, (yMin + yMax) / 2, yMax];
  const xLabels = [
    { i: 0, label: points[0].date || '' },
    { i: Math.floor(lastIdx / 2), label: points[Math.floor(lastIdx / 2)].date || '' },
    { i: lastIdx, label: points[lastIdx].date || '' },
  ];
  const grid = yTicks
    .map((v) => {
      const y = yScale(v);
      return `<line class="pe-grid" x1="${pad.l}" y1="${y.toFixed(1)}" x2="${W - pad.r}" y2="${y.toFixed(1)}" /><text class="pe-axis" x="${pad.l - 8}" y="${(y + 4).toFixed(1)}" text-anchor="end">${num(v, 1)}</text>`;
    })
    .join('');

  let rightAxis = '';
  if (hasPrice) {
    const valid = closes.filter((c) => c > 0);
    const pLo = Math.min(...valid);
    const pHi = Math.max(...valid);
    const pSpan = Math.max(pHi - pLo, pLo * 0.02, 1);
    const pMin = pLo - pSpan * 0.06;
    const pMax = pHi + pSpan * 0.06;
    const pTicks = [pMin, (pMin + pMax) / 2, pMax];
    rightAxis = pTicks
      .map((v) => {
        const y = pad.t + innerH - ((v - pMin) / (pMax - pMin)) * innerH;
        return `<text class="pe-axis-right" x="${W - pad.r + 8}" y="${(y + 4).toFixed(1)}" text-anchor="start">${formatIndexClose(v)}</text>`;
      })
      .join('');
  }

  const xAxis = xLabels
    .map(({ i, label }) => `<text class="pe-axis" x="${xScale(i).toFixed(1)}" y="${H - 8}" text-anchor="middle">${label.slice(0, 7)}</text>`)
    .join('');
  const cur = Number(currentPE || 0);

  let p03Mark = '';
  if (p03 > 0 && p03 >= yMin && p03 <= yMax) {
    const y03 = yScale(p03);
    p03Mark = `<line class="pe-p03-ref" x1="${pad.l}" y1="${y03.toFixed(1)}" x2="${W - pad.r}" y2="${y03.toFixed(1)}" /><text class="pe-p03-label" x="${(pad.l + 4).toFixed(1)}" y="${(y03 - 5).toFixed(1)}" text-anchor="start">历史 PE 3% · PE ${num(p03)}</text>`;
  }

  let bottomMark = '';
  const troughPE = signal?.active && signal.troughPE > 0 ? Number(signal.troughPE) : 0;
  if (troughPE > 0 && troughPE >= yMin && troughPE <= yMax) {
    const yT = yScale(troughPE);
    bottomMark = `<line class="pe-bottom-ref" x1="${pad.l}" y1="${yT.toFixed(1)}" x2="${W - pad.r}" y2="${yT.toFixed(1)}" /><text class="pe-bottom-label" x="${(W - pad.r - 4).toFixed(1)}" y="${(yT - 5).toFixed(1)}" text-anchor="end">底部走右 · PE ${num(troughPE)}</text>`;
  }

  const priceLayer =
    hasPrice && pricePath
      ? `<path class="pe-price-line" d="${pricePath}"/><circle class="pe-price-dot" cx="${lastX.toFixed(1)}" cy="${lastCloseY.toFixed(1)}" r="3.5"/><text class="pe-axis-right" x="${(lastX - 8).toFixed(1)}" y="${(lastCloseY - 6).toFixed(1)}" text-anchor="end">收盘 ${formatIndexClose(lastClose)}</text>`
      : '';
  const peTag = `<text class="pe-axis" x="${(lastX + 6).toFixed(1)}" y="${(lastY + 4).toFixed(1)}">PE ${num(cur)}</text>`;

  const legendExtra = [
    '<span><i class="zone" style="color:rgba(255,107,107,0.92)"></i>历史 3% 分位 PE</span>',
    troughPE > 0 ? '<span><i class="zone" style="color:rgba(159,212,255,0.95)"></i>近段底部参考线</span>' : '',
    hasPrice ? '' : '<span class="muted">暂未加载到指数收盘走势</span>',
  ].join('');

  const aria = hasPrice ? '近10年PE与指数收盘走势' : '近10年PE走势';
  return `<div class="pe-chart-wrap"><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="${aria}"><defs><linearGradient id="peFill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="rgba(108,180,255,0.28)"/><stop offset="100%" stop-color="rgba(108,180,255,0.02)"/></linearGradient></defs>${grid}${rightAxis}<rect x="${pad.l}" y="${y70.toFixed(1)}" width="${innerW}" height="${Math.max(0, y30 - y70).toFixed(1)}" fill="rgba(255,181,71,0.06)"/><line class="pe-zone" x1="${pad.l}" y1="${y30.toFixed(1)}" x2="${W - pad.r}" y2="${y30.toFixed(1)}"/><line class="pe-zone" x1="${pad.l}" y1="${y70.toFixed(1)}" x2="${W - pad.r}" y2="${y70.toFixed(1)}"/>${p03Mark}${bottomMark}${priceLayer}<path class="pe-area" fill="url(#peFill)" d="${line} L ${xScale(lastIdx).toFixed(2)} ${(pad.t + innerH).toFixed(2)} L ${pad.l} ${(pad.t + innerH).toFixed(2)} Z"/><path class="pe-line" d="${line}"/><circle class="pe-dot" cx="${lastX.toFixed(1)}" cy="${lastY.toFixed(1)}" r="4"/>${peTag}${xAxis}</svg></div>${peChartLegend(legendExtra, hasPrice, priceSeriesName)}`;
}

function peChartLegend(extra = '', hasPrice = false, priceSeriesName = '指数') {
  const priceLegend = hasPrice ? `<span><i style="color:#ffb547"></i>${priceSeriesName}收盘（右轴）</span>` : '';
  return `<div class="pe-chart-legend"><span><i style="color:var(--accent)"></i>PE(TTM)（左轴）</span>${priceLegend}<span><i class="zone" style="color:var(--mid)"></i>历史 30% / 70% 分位 PE</span><span><i class="zone" style="color:rgba(255,181,71,0.7)"></i>30%–70% 估值带</span>${extra}</div>`;
}

function indexModalInfoHTML(item) {
  const peg = item.peg != null ? num(item.peg) : '--';
  return `<span class="code">${item.index_code} · ${catLabel[item.ttype] || '其他'}</span><h2 id="index-modal-title">${item.name}</h2><span class="badge ${item.eva_type}">${evaLabel[item.eva_type]}</span>${bottomRightTag(item)}${peHist3Tag(item)}${gauge('PE', item.pe_percentile)}${gauge('PB', item.pb_percentile)}<div class="detail-grid"><div><span>PE(TTM)</span><strong>${num(item.pe)}</strong></div><div><span>PB</span><strong>${num(item.pb)}</strong></div><div><span>ROE</span><strong>${pct(item.roe)}</strong></div><div><span>股息率</span><strong>${pct(item.yeild)}</strong></div><div><span>PEG</span><strong>${peg}</strong></div><div><span>数据日期</span><strong>${item.date || '--'}</strong></div></div><section class="index-modal-chart"><h3>近 10 年 PE 与指数走势</h3><p class="muted chart-hint">蓝线 PE（左轴）· 橙线指数收盘点位（右轴），与「底部走右」信号同一口径</p><div id="pe-chart-slot" class="pe-chart-loading">图表加载中…</div></section>`;
}

function setPeChartSlot(html) {
  const slot = el('pe-chart-slot');
  if (slot) slot.outerHTML = `<div id="pe-chart-slot">${html}</div>`;
}

async function loadPEHistory(item) {
  setPeChartSlot('<div class="pe-chart-loading">图表加载中…</div>');
  try {
    const code = item.index_code;
    let payload = state.peHistoryCache.get(code);
    if (!payload) {
      payload = await api(`/api/indices/${encodeURIComponent(code)}/pe-history`);
      state.peHistoryCache.set(code, payload);
    }
    const points = payload.points || [];
    const priceName = payload.price_series || (item.index_code === 'SZ399006' ? '创业板指' : '指数');
    const signal = item.pe_uplift_signal
      ? { active: true, troughPE: Number(item.pe_prior_high || 0) }
      : null;
    const hint = el('index-modal-body')?.querySelector('.chart-hint');
    if (hint) {
      const hasClose = Boolean(payload.has_close);
      hint.textContent = hasClose
        ? `蓝线 PE（左轴）· 橙线 ${priceName}收盘（右轴，指数口径，非 ETF）`
        : `蓝线 PE（左轴）· 暂未加载 ${priceName} 指数收盘`;
    }
    const pes = points.map((p) => Number(p.pe) || 0).filter((v) => v > 0);
    const histPE3 = peAtPercentile(pes, PE_HIST_LOW_PCT);
    const histRef = el('index-modal-body')?.querySelector('.pe-hist-3-ref');
    if (histRef && peExtremeLow(item)) {
      histRef.textContent = `百分位 ${pct(item.pe_percentile)} · 历史 3% 分位 PE ${histPE3 > 0 ? num(histPE3) : '--'}`;
    }
    setPeChartSlot(renderPEChartSVG(points, item.pe, signal, priceName));
  } catch (err) {
    setPeChartSlot(`<div class="pe-chart-error">加载 PE 历史失败：${err.message}</div>`);
  }
}

function openIndexModal(code) {
  const item = state.items.find((x) => x.index_code === code);
  if (!item) return;
  state.modalCode = code;
  el('index-modal-body').innerHTML = indexModalInfoHTML(item);
  el('index-modal-panel').classList.toggle('pe-extreme-low', peExtremeLow(item));
  el('index-modal').classList.remove('hidden');
  el('index-modal').setAttribute('aria-hidden', 'false');
  document.body.classList.add('modal-open');
  loadPEHistory(item);
}

function closeIndexModal() {
  state.modalCode = null;
  el('index-modal-panel').classList.remove('pe-extreme-low');
  el('index-modal').classList.add('hidden');
  el('index-modal').setAttribute('aria-hidden', 'true');
  document.body.classList.remove('modal-open');
}

function setView(view) {
  state.view = view;
  ['board', 'cards', 'table'].forEach((v) => {
    el(`view-${v}`).classList.toggle('active', v === view);
  });
  rerender();
}

async function loadData() {
  setLoading(true);
  try {
    const list = await api('/api/indices');
    state.items = list.items || [];
    rerender();
  } finally {
    setLoading(false);
  }
}

state.prefs = IndexPrefs.ensurePrefs();

el('prefs-btn').addEventListener('click', () => openPrefs());

document.querySelectorAll('[data-settings-tab]').forEach((btn) => {
  btn.addEventListener('click', () => {
    setSettingsTab(btn.dataset.settingsTab);
    if (btn.dataset.settingsTab === 'subscribe') refreshSubscribeStatus();
  });
});
el('prefs-close').addEventListener('click', closePrefs);
el('prefs-modal').addEventListener('click', (e) => {
  if (e.target === el('prefs-modal')) closePrefs();
});

el('prefs-search').addEventListener('input', (e) => {
  state.prefsQ = e.target.value.trim();
  renderPrefsList();
});

el('prefs-list').addEventListener('change', (e) => {
  const input = e.target.closest('[data-pref-code]');
  if (!input) return;
  persistPrefs(IndexPrefs.setVisible(state.prefs, input.dataset.prefCode, input.checked));
});

el('preset-wide').addEventListener('click', () => {
  persistPrefs(IndexPrefs.applyWideBaseOnly(state.prefs, state.items.map((item) => item.index_code)));
  showToast('已应用：仅宽基精选（沪深300 / 中证1000 / 创业板指 / 科创50）');
});

el('preset-all').addEventListener('click', () => {
  persistPrefs(IndexPrefs.applyShowAll(state.prefs));
  showToast('已显示全部指数');
});

el('preset-reset').addEventListener('click', () => {
  persistPrefs(IndexPrefs.resetToDefaults());
  showToast('已恢复默认：显示全部指数');
});

el('view-board').addEventListener('click', () => setView('board'));
el('view-cards').addEventListener('click', () => setView('cards'));
el('view-table').addEventListener('click', () => setView('table'));

document.querySelectorAll('th[data-sort]').forEach((th) => {
  th.addEventListener('click', () => {
    const key = th.dataset.sort;
    if (state.sortKey === key) {
      state.sortDir = state.sortDir === 'asc' ? 'desc' : 'asc';
    } else {
      state.sortKey = key;
      state.sortDir = 'asc';
    }
    rerender();
  });
});

document.body.addEventListener('click', (e) => {
  if (e.target.closest('#prefs-modal') || e.target.closest('#index-modal')) return;
  const node = e.target.closest('[data-code]');
  if (node) openIndexModal(node.dataset.code);
});

el('index-modal-close').addEventListener('click', closeIndexModal);
el('index-modal').addEventListener('click', (e) => {
  if (e.target === el('index-modal')) closeIndexModal();
});

document.addEventListener('keydown', (e) => {
  if (e.key !== 'Escape') return;
  if (!el('index-modal').classList.contains('hidden')) closeIndexModal();
  else if (!el('prefs-modal').classList.contains('hidden')) closePrefs();
});
async function submitSubscribe(e) {
  e.preventDefault();
  const input = el('subscribe-email');
  const btn = el('subscribe-submit');
  const email = (input?.value || '').trim();
  if (!email) {
    showToast('请输入邮箱');
    return;
  }
  btn.disabled = true;
  try {
    const res = await api('/api/subscribe', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email }),
    });
    saveSubscribeEmail(email);
    const msg = res.message || '验证邮件已发送，请查收';
    el('subscribe-hint').textContent = msg;
    showToast(msg);
    await refreshSubscribeStatus();
  } catch (err) {
    showToast(err.message);
  } finally {
    btn.disabled = false;
  }
}

async function submitUnsubscribe() {
  const email = (el('subscribe-email')?.value || '').trim() || loadSubscribeEmail();
  if (!email) {
    showToast('请输入邮箱');
    return;
  }
  if (!window.confirm(`确定退订 ${email} 的周五定投邮件？`)) return;

  const btn = el('subscribe-unsub-btn');
  btn.disabled = true;
  try {
    const token = loadUnsubTokenForEmail(email);
    const body = token ? { token } : { email };
    const res = await api('/api/subscribe/unsubscribe', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    const msg = res.message || '操作成功';
    el('subscribe-hint').textContent = msg;
    showToast(msg);
    if (res.status === 'unsubscribed') {
      clearSubscribeLocal();
      await refreshSubscribeStatus();
    }
  } catch (err) {
    showToast(err.message);
  } finally {
    btn.disabled = false;
  }
}

el('subscribe-form')?.addEventListener('submit', submitSubscribe);
el('subscribe-unsub-btn')?.addEventListener('click', submitUnsubscribe);
el('subscribe-email')?.addEventListener('change', () => {
  const email = (el('subscribe-email')?.value || '').trim();
  if (email) saveSubscribeEmail(email);
  refreshSubscribeStatus();
});
el('subscribe-email')?.addEventListener('blur', () => {
  if (state.settingsTab !== 'subscribe') return;
  const email = (el('subscribe-email')?.value || '').trim();
  if (email) refreshSubscribeStatus();
});

(function initSubscribeFromURL() {
  const params = new URLSearchParams(window.location.search);
  if (params.get('open') !== 'subscribe') return;
  const saved = loadSubscribeEmail();
  if (saved) {
    const input = el('subscribe-email');
    if (input) input.value = saved;
  }
  openPrefs('subscribe');
  window.history.replaceState({}, '', window.location.pathname);
})();

loadData().catch((err) => showToast(`加载失败：${err.message}`));

