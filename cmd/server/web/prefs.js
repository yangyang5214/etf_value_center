/* 指数显示偏好：仅存于浏览器 localStorage */
(function (global) {
  const STORAGE_KEY = 'evc.indexPrefs.v1';

  const DEFAULT_WIDE_BASE = ['SH000300', 'SH000852', 'SZ399006', 'SH000688'];

  function defaultPrefs() {
    return {
      version: 2,
      hiddenCodes: [],
    };
  }

  function normalize(prefs) {
    const base = defaultPrefs();
    if (!prefs || typeof prefs !== 'object') return base;

    if (prefs.version === 2) {
      return {
        version: 2,
        hiddenCodes: Array.isArray(prefs.hiddenCodes) ? [...new Set(prefs.hiddenCodes)] : [],
      };
    }

    // v1：仅保留用户显式勾掉的指数；原先由规则隐藏的会改为显示，由用户自行再隐藏
    return {
      version: 2,
      hiddenCodes: Array.isArray(prefs.hiddenCodes) ? [...new Set(prefs.hiddenCodes)] : [],
    };
  }

  function load() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (!raw) return null;
      return normalize(JSON.parse(raw));
    } catch {
      return null;
    }
  }

  function save(prefs) {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(normalize(prefs)));
  }

  function ensurePrefs() {
    let prefs = load();
    if (!prefs) {
      prefs = defaultPrefs();
      save(prefs);
    }
    return prefs;
  }

  function isVisible(item, prefs) {
    return !prefs.hiddenCodes.includes(item.index_code);
  }

  function setVisible(prefs, code, visible) {
    const next = normalize(prefs);
    if (visible) {
      next.hiddenCodes = next.hiddenCodes.filter((c) => c !== code);
    } else if (!next.hiddenCodes.includes(code)) {
      next.hiddenCodes.push(code);
    }
    return next;
  }

  function applyWideBaseOnly(prefs, allCodes) {
    const keep = new Set(DEFAULT_WIDE_BASE);
    const codes = Array.isArray(allCodes) ? allCodes : [];
    return {
      ...normalize(prefs),
      hiddenCodes: codes.filter((code) => !keep.has(code)),
    };
  }

  function applyShowAll(prefs) {
    return {
      ...normalize(prefs),
      hiddenCodes: [],
    };
  }

  function resetToDefaults() {
    const prefs = defaultPrefs();
    save(prefs);
    return prefs;
  }

  function summaryForItems(items) {
    const s = { total: 0, low: 0, mid: 0, high: 0, wide_base: 0, strategy: 0, industry: 0 };
    for (const item of items) {
      s.total += 1;
      if (item.eva_type === 'low') s.low += 1;
      else if (item.eva_type === 'mid') s.mid += 1;
      else if (item.eva_type === 'high') s.high += 1;
      if (item.ttype === '1') s.wide_base += 1;
      else if (item.ttype === '2') s.strategy += 1;
      else if (item.ttype === '3') s.industry += 1;
    }
    return s;
  }

  global.IndexPrefs = {
    STORAGE_KEY,
    DEFAULT_WIDE_BASE,
    ensurePrefs,
    load,
    save,
    isVisible,
    setVisible,
    applyWideBaseOnly,
    applyShowAll,
    resetToDefaults,
    summaryForItems,
  };
})(window);
