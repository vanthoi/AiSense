'use strict';
// The page is written in English. t() translates its own text; ts() translates
// finished messages from the server. Translations: internal/i18n/<language>.json.
const lang = LANGUAGES[localStorage.getItem('lang')] ? localStorage.getItem('lang') : 'en';
const locale = { en: 'en-GB', vi: 'vi-VN' }[lang] || lang;
const decimal = (1.1).toLocaleString(locale)[1];
const texts = LANGUAGES[lang].text;
document.documentElement.lang = lang;

const fill = (s, args) => s.replace(/\{(\d)\}/g, (m, i) => (i in args ? args[i] : m));
const t = (en, ...args) => fill(Object.hasOwn(texts, en) ? texts[en] : en, args);

// translator returns a function that translates finished messages using one table.
// Text without a translation stays in English. Results are remembered, because
// the page is redrawn every few seconds.
function translator(table) {
  const patterns = Object.entries(table).filter(([en]) => en.includes('{0}')).map(([en, to]) => {
    const fixed = en.split(/\{\d\}/);
    return { re: new RegExp('^' + fixed.map(x => x.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('(.*?)') + '$', 's'), to, size: fixed.join('').length };
  }).sort((a, b) => b.size - a.size || (a.to < b.to ? -1 : 1));
  const seen = new Map();
  const tr = s => {
    if (!seen.has(s)) { if (seen.size > 2000) seen.clear(); seen.set(s, find(s)); }
    return seen.get(s);
  };
  const find = s => {
    const body = (s || '').trim();
    if (!body) return s;
    if (Object.hasOwn(table, body)) return s.replace(body, () => table[body]);
    for (const p of patterns) {
      const m = p.re.exec(body);
      if (m) return s.replace(body, () => fill(p.to, m.slice(1).map(tr)));
    }
    return s;
  };
  return tr;
}
const ts = translator(texts);
// A plugin brings its own translations in plugin.json.
const pluginText = manifest => translator(manifest?.translations?.[lang] || {});
function setLanguage(l) { localStorage.setItem('lang', l); location.reload(); }
