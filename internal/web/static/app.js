'use strict';
// All text goes through textContent via h(), so log and config data cannot inject HTML.
const app = document.getElementById('app');
let S = null, page = 'home', main = null, aiView = null, prevTraffic = null, logFilter = { minutes: '60', action: '', src: '', dst: '', port: '' };

function h(tag, props, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'class') e.className = v;
    else if (k in e && k !== 'list') e[k] = v;
    else e.setAttribute(k, v);
  }
  for (const c of kids.flat(9)) if (c !== null && c !== undefined && c !== false) e.append(c);
  return e;
}
const svg = (tag, attrs, ...kids) => {
  const e = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
  e.append(...kids);
  return e;
};
const icons = {
  globe: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M3 12h18M12 3c-6 6-6 12 0 18M12 3c6 6 6 12 0 18',
  info: 'M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18M12 11v6M12 7.5h.01',
  bell: 'M6 16V11a6 6 0 0 1 12 0v5l2 2H4zM10 21h4',
  clock: 'M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18M12 7v5l3.5 2', door: 'M6 21V3h9v18M3 21h18M12 12h.01M15 6l4 1v14',
  stream: 'M12 13a1.5 1.5 0 1 0 0-3a1.5 1.5 0 0 0 0 3M8 15.5a5.5 5.5 0 0 1 0-8M16 7.500a5.5 5.5 0 0 1 0 8M5 18a9.500 9.500 0 0 1 0-13M19 5a9.500 9.500 0 0 1 0 13', chart: 'M4 4v16h16M7 15l4-5 3 3 5-6', wake: 'M13 3L5 13h6l-1 8 8-10h-6z',
  users: 'M9 11a4 4 0 1 0 0-8a4 4 0 0 0 0 8M2 21c0-4 3-7 7-7s7 3 7 7M16 3.5a4 4 0 0 1 0 7M18 14.5c2.500 .8 4 3.200 4 6.500', save: 'M5 4h11l3 3v13H5zM8 4v5h7V4M8 20v-6h8v6',
  home: 'M4 11l8-7 8 7v9h-5v-6H9v6H4z', log: 'M5 4h14v16H5zM8.5 9h7M8.5 13h7M8.5 17h4', wall: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z',
  nat: 'M4 8h13M13 4l4 4-4 4M20 16H7M11 12l-4 4 4 4', alias: 'M4 4h8l8 8-8 8-8-8zM8.5 8.5h.01', net: 'M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4',
  ai: 'M12 3l2 6 6 2-6 2-2 6-2-6-6-2 6-2zM19 17v4M17 19h4', plugin: 'M9 3v5M15 3v5M6 8h12v4a6 6 0 0 1-12 0zM12 18v3',
  system: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 5v4M9 15v4', page: 'M4 5h16v14H4zM4 10h16', out: 'M14 4h6v16h-6M10 8l-4 4 4 4M6 12h9',
  dhcp: 'M4 5h16v10H4zM9 19h6M12 15v4M8 10h.01M12 10h.01M16 10h.01', dns: 'M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18', pulse: 'M3 12h4l3-7 4 14 3-7h4',
  menu: 'M4 7h16M4 12h16M4 17h16', chevron: 'M6 9l6 6 6-6', port: 'M4 5h16v14H4zM8 19v-5h8v5M12 5v3',
  lock: 'M6 11h12v9H6zM9 11V7a3 3 0 0 1 6 0v4M12 14.500v2',
  bell: 'M6 16v-5a6 6 0 0 1 12 0v5l2 2H4zM10 21h4',
  restart: 'M20 12a8 8 0 1 1-2.3-5.6M20 3v5h-5', stop: 'M7 7h10v10H7z', start: 'M8 5l11 7-11 7z', sliders: 'M4 7h9M17 7h3M15 5v4M4 17h3M11 17h9M9 15v4', gauge: 'M4 19h16M7 19v-6M12 19V6M17 19v-9',
  ok: 'M4 12.5l5 5L20 6.5', no: 'M6 6l12 12M18 6L6 18', alert: 'M12 4L2.5 20h19zM12 10v4M12 17h.01', up: 'M12 19V5M6 11l6-6 6 6', down: 'M12 5v14M6 13l6 6 6-6',
  edit: 'M4 20h4L19 9l-4-4L4 16zM13 7l4 4', del: 'M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13', on: 'M12 3v8M7 6a8 8 0 1 0 10 0', add: 'M12 5v14M5 12h14', dot: 'M12 11v2',
};
const icon = name => svg('svg', { class: 'icon', viewBox: '0 0 24 24', 'aria-hidden': 'true' }, svg('path', { d: icons[name] }));
// Icon-only button; the label is its accessible name and tooltip.
const tool = (name, label, onclick, props = {}) => h('button', { type: 'button', class: 'icon-only ' + (props.class || ''), title: label, 'aria-label': label, disabled: !!props.disabled, onclick }, icon(name));
// The "?" beside a title opens the section of the guide on the website that
// tells about the page. The names on the right are the sections of the guide.
const guide = 'https://vanthoi.github.io/AiSense/guide.html';
function guideSection() {
  if (page.startsWith('iface:')) return 'iface';
  if (page.startsWith('plugin:')) return page === 'plugin:suricata' ? 'suricata' : 'plugins';
  if (page === 'general') return { notify: 'notify', ssh: 'ssh', cert: 'cert' }[generalTab] || 'general';
  if (page === 'assign') return { assign: 'assign', wireless: 'wifi' }[assignTab] || 'vlan';
  if (page === 'monitor' && (monitorKind === 'devices' || monitorKind === 'sites')) return 'devices';
  return { usage: 'monitor', traffic: 'monitor', gateways: 'routing', resolver: 'dns', power: 'smart', upnpstat: 'upnp', vpn: 'wireguard', vpnstat: 'wireguard',
    ifstat: 'iface', ra: 'dhcp6', capture: 'tools', tables: 'tools' }[page] || page;
}
const helpLink = () => h('a', { class: 'guide', target: '_blank', rel: 'noopener noreferrer', title: t('Guide to this page (opens the website)'), 'aria-label': t('Guide to this page (opens the website)'),
  href: `${guide}?lang=${lang}#${guideSection()}` }, '?');
const head = (title, lead, ...actions) => h('div', { class: 'head' }, h('div', {}, h('h2', {}, title, helpLink()), lead ? h('p', { class: 'lead' }, lead) : null), actions.length ? h('div', { class: 'row' }, actions) : null);
const notice = text => h('div', { class: 'notice' }, icon('alert'), h('span', {}, text));
const btn = (label, onclick, cls = '') => h('button', { type: 'button', class: cls, onclick }, label);

let ui = null; // build of the page this tab is running
async function api(method, path, body, poll) {
  if (S && !S.user.admin && method !== 'GET' && path !== 'password' && path !== 'logout') throw new Error(t('your account can only view, not change anything'));
  const r = await fetch('/api/' + path, {
    method, headers: { ...(body !== undefined && { 'Content-Type': 'application/json' }), ...(poll && { 'X-Poll': '1' }) },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(e => { waitBack(); throw e; });
  if (r.headers.get('X-Down')) waitBack('restart');
  const build = r.headers.get('X-UI');
  if (ui && build && build !== ui && !typing()) { location.reload(); return new Promise(() => {}); } // AiSense was updated
  ui ||= build;
  const v = await r.json();
  if (r.status === 401 && path !== 'login') {
    S = null;
    // Signed out: nothing is drawn any more. A sign-in form that stands stays,
    // with what has been typed into it, however many requests still come back.
    clearInterval(trafficTimer); clearInterval(deviceTimer); mapFollow = undefined;
    if (!document.querySelector('.login')) { document.querySelectorAll('dialog').forEach(d => d.close()); login(); }
  }
  if (!r.ok) {
    const said = ts(v.error) || r.statusText;
    // What Go says when there is no way out means nothing to most people.
    // Only that part goes: what came before says what it was that failed.
    const e = new Error(/dial (tcp|udp)|no such host|network is unreachable/.test(said) ? said.replace(/(\b(Get|Post|Put|Head) "[^"]*": |dial (tcp|udp)|lookup ).*$/s, () => t('No connection to the Internet, or the address does not answer.')) : said);
    e.detail = said;
    throw e;
  }
  return v;
}

// While AiSense does not answer, whatever is pressed would be lost: the page is
// locked until it does, then signed in again if the session is gone. Not while a
// change waits to be kept: its button has to stay within reach.
// why: 'reboot' after the button that restarts the machine, 'restart' when
// AiSense says so itself, nothing when a request just did not arrive.
function waitBack(why) {
  if (S?.pending && why !== 'reboot') return;
  const rank = w => ['restart', 'reboot'].indexOf(w);
  let d = document.querySelector('.waiting');
  if (d) { if (rank(why) > rank(d.why)) d.say(why); return; }
  d = h('dialog', { class: 'waiting', oncancel: e => e.preventDefault() });
  const since = Date.now(), seconds = () => Math.round((Date.now() - since) / 1000);
  const count = h('p', { class: 'mono' });
  const tick = setInterval(() => { count.textContent = t('{0} seconds', seconds()); }, 1000);
  d.say = w => {
    d.why = w;
    count.textContent = t('{0} seconds', seconds());
    d.replaceChildren(h('h3', {}, w === 'reboot' ? t('Restarting the firewall') : w ? t('AiSense is restarting') : t('No connection to AiSense')),
      h('p', {}, w ? t('Wait a moment: the page goes on by itself.') : t('The page goes on by itself once it reaches AiSense again.')), ...(w ? [count] : []));
  };
  d.say(why);
  document.body.append(d);
  d.showModal();
  // A machine told to restart still answers for a while: it has to be gone
  // first. One that never goes does not lock the page for good.
  let gone = false;
  const again = () => setTimeout(() => fetch('/api/state', { headers: { 'X-Poll': '1' } }).then(r => {
    if (r.headers.get('X-Down')) { gone = true; if (rank('restart') > rank(d.why)) d.say('restart'); return again(); }
    if (d.why === 'reboot' && !gone && seconds() < 90) return again();
    const build = r.headers.get('X-UI');
    if (r.status === 401 || ui && build && build !== ui) return location.reload();
    clearInterval(tick); d.close(); d.remove();
  }, () => { gone = true; again(); }), 1500);
  again();
}

// Typing in a page (not a dialog) must survive background refreshes.
const typing = () => !!document.querySelector('dialog, .page-form.dirty') || (/^(INPUT|TEXTAREA)$/.test(document.activeElement?.tagName) && !!document.activeElement.value && document.activeElement.type !== 'checkbox' && !document.querySelector('.login'));

let toastTimer;
function toast(msg) {
  const t = document.getElementById('toast') || document.body.appendChild(h('div', { id: 'toast', role: 'status' }));
  t.textContent = msg;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.textContent = ''; }, 6000);
}
async function act(f, ok) {
  try { await f(); if (ok) toast(ok); } catch (e) { toast(e.message); }
  if (S) await reload();
}
const view = () => JSON.stringify([S.plugin_pages, S.plugin_asks, S.rev, S.config, !!S.pending, S.warnings, S.alerts, S.audit.incidents.length, S.audit.ok]);
async function reload(poll) {
  if (S) askNames();
  const seen = S && view();
  try { S = await api('GET', 'state', undefined, poll); } catch (e) { if (S) toast(t('Lost contact with AiSense: {0}', e.message)); return; }
  sample();
  const live = page === 'home' || page.startsWith('plugin:');
  if (!poll || view() !== seen) { if (poll && (typing() || page === 'ai')) drawBar(); else render(); return; }
  if (live && !moving) drawPage(); // keeps the navigation, and keyboard focus in it, in place
  drawBar();
}
// Edits a copy of the draft and saves it; the server validates with nft before accepting.
async function edit(change) {
  const c = structuredClone(S.config);
  change(c);
  await api('PUT', 'config?rev=' + S.rev, c);
}

const languagePicker = () => { const s = h('select', { 'aria-label': 'Language', onchange: () => setLanguage(s.value) }, Object.entries(LANGUAGES).map(([k, l]) => h('option', { value: k }, l.name))); s.value = lang; return s; };

// The browser tab says which page it shows.
let pageName = '';
const titled = (name, tab) => { pageName = name; document.title = ['AiSense', name, tab].filter(Boolean).join(' - '); };
// The tabs inside a page, [key, name, count]; the chosen one is in the browser tab too.
const tabButtons = (tabs, at, pick, outer) => {
  titled(pageName, [outer, tabs.find(([k]) => k === at)?.[1]].filter(Boolean).join(' - '));
  return tabs.map(([k, n, count]) => h('button', { type: 'button', role: 'tab', 'aria-selected': String(k === at), onclick: () => pick(k) }, n, count > 0 ? h('span', { class: 'n' }, String(count)) : null));
};
const tabBar = (tabs, at, pick, outer) => h('div', { class: 'tabs', role: 'tablist' }, tabButtons(tabs, at, pick, outer));

function login() {
  titled(t('Sign in'));
  const user = h('input', { value: 'admin', autocomplete: 'username', required: true });
  const pw = h('input', { type: 'password', autocomplete: 'current-password', required: true });
  const err = h('p', { class: 'error', role: 'alert' });
  app.replaceChildren(h('form', { class: 'panel login', onsubmit: async e => {
    e.preventDefault();
    try { await api('POST', 'login', { User: user.value, Password: pw.value }); await reload(); }
    catch (x) { err.textContent = x.message; pw.select(); }
  } }, h('h2', {}, h('span', {}, 'Ai'), 'Sense'), h('p', { class: 'dim' }, t('Admin sign-in')),
    h('label', {}, h('span', {}, t('User name')), user), h('label', {}, h('span', {}, t('Password')), pw), err,
    h('button', { class: 'primary' }, t('Sign in')), h('label', {}, h('span', {}, t('Language')), languagePicker())));
  pw.focus();
}

let generalTab = 'machine';
const pages = {
  home: [t('Overview'), home, 'home'],
  general: [t('General settings'), general, 'system'], routing: [t('Routing'), routingPage, 'nat'], users: [t('Users'), usersPage, 'users'], plugins: ['Plugins', plugins, 'plugin'], monitor: [t('Monitoring'), monitorPage, 'chart'], traffic: [t('Traffic graph'), trafficPage, 'pulse'], usage: [t('Device traffic'), usagePage, 'chart'], gateways: ['Gateways', gatewayStatusPage, 'nat'], openvpn: ['OpenVPN', openvpnPage, 'lock'], vpnstat: ['VPN', vpnStatusPage, 'lock'], ipsec: ['IPsec', ipsecPage, 'net'], smart: ['S.M.A.R.T.', smartPage, 'save'], snmp: ['SNMP', snmpPage, 'pulse'], upnp: ['UPnP IGD & PCP', upnpPage, 'door'], igmp: ['IGMP Proxy', igmpPage, 'stream'], ups: ['UPS', upsPage, 'pulse'], cron: ['Cron', cronPage, 'clock'], upnpstat: ['UPnP IGD & PCP', upnpStatusPage, 'door'], updates: [t('Updates'), updatesPage, 'system'], ha: [t('High availability'), haPage, 'net'], sitesync: [t('Sync between places'), siteSyncPage, 'net'], ai: [t('AI assistant'), ai, 'ai'],
  assign: [t('Interface assignments'), assignPage, 'net'],
  aliases: ['Alias', aliases, 'alias'], nat: ['NAT', natPage, 'nat'], rules: ['Rules', rules, 'wall'], schedules: [t('Schedules'), schedulesPage, 'pulse'], vips: ['Virtual IP', vipPage, 'net'], protect: [t('Attack protection'), protection, 'alert'], shaper: [t('Bandwidth'), shaperPage, 'pulse'], block: [t('Block lists'), blockPage, 'no'], limited: [t('Device limits'), limitedPage, 'lock'], guests: [t('Guests'), guestsPage, 'users'],
  dhcp: ['DHCP Server', dhcp, 'dhcp'], dhcp6: ['DHCPv6 Server', dhcp6, 'dhcp'], ra: ['Router Advertisement', raPage, 'pulse'], relay: ['DHCP Relay', relayPage, 'nat'], dns: ['DNS Forwarder', () => dnsPage(false), 'dns'], resolver: ['DNS Resolver', () => dnsPage(true), 'dns'], autobackup: [t('Auto backup'), autoBackup, 'save'], wol: ['Wake-on-LAN', wolPage, 'wake'], ddns: ['Dynamic DNS', ddnsPage, 'dns'], portal: ['Captive Portal', portalPage, 'door'], pppoed: ['PPPoE Server', pppoeServerPage, 'net'], watchdog: [t('Service watchdog'), watchdog, 'pulse'],
  vpn: ['WireGuard', vpnPage, 'lock'], site: ['Site-to-site', sitePage, 'net'],
  ifstat: [t('Interface status'), ifaceStatus, 'net'], services: [t('Service status'), servicesPage, 'pulse'], leases: [t('DHCP leases'), leasesPage, 'users'], logs: [t('System Logs'), logs, 'log'],
  backup: [t('Backup & restore'), backup, 'save'],
  tools: [t('Network tools'), toolsPage, 'pulse'], tables: [t('Network tables'), tablesPage, 'net'], capture: [t('Packet capture'), capturePage, 'log'], power: [t('Restart & shut down'), powerPage, 'system'], integrity: [t('Rule check'), integrity, 'wall'],
  about: [t('About'), aboutPage, 'info'], report: [t('Report a problem'), reportPage, 'alert'],
};
// The grouping follows pfSense, so its users find their way at once. The groups
// stand by importance; the entries of each are drawn in alphabetical order.
const groups = [['', ['home']], [t('System'), ['general', 'users', 'routing', 'updates', 'plugins', 'ha', 'sitesync', 'ai', 'about'], 'system'], ['Interfaces', ['assign'], 'interfaces'],
  [t('Firewall'), ['rules', 'nat', 'vips', 'aliases', 'schedules', 'block', 'limited', 'guests', 'protect', 'shaper'], 'firewall'], [t('Services'), ['dhcp', 'dhcp6', 'ra', 'relay', 'dns', 'resolver', 'ddns', 'snmp', 'upnp', 'igmp', 'wol', 'ups', 'cron', 'autobackup', 'watchdog', 'portal', 'pppoed'], 'services'], ['VPN', ['vpn', 'site', 'openvpn', 'ipsec'], 'vpn'],
  [t('Status'), ['leases', 'services', 'ifstat', 'gateways', 'vpnstat', 'monitor', 'traffic', 'usage', 'upnpstat', 'logs'], 'status'], [t('Diagnostics'), ['backup', 'tools', 'tables', 'capture', 'smart', 'integrity', 'power', 'report'], 'diagnostics']];

// The page is kept in the address, so a reload or the Back button stays put.
function fromHash() {
  const k = decodeURIComponent(location.hash.slice(1));
  if (k === 'ntp') { generalTab = 'time'; page = 'general'; return; }
  if (k === 'notify') { generalTab = 'notify'; page = 'general'; return; }
  if (k === 'ssh') { generalTab = 'ssh'; page = 'general'; return; }
  page = k === 'ifaces' ? 'assign' : pages[k] || /^(plugin|iface):/.test(k) ? k : 'home';
}
fromHash();
addEventListener('hashchange', () => { menuOpen = false; fromHash(); if (S) { render(); scrollTo(0, 0); } });
const go = k => { location.hash = k; };

// On a phone the menu is a button that opens a list. One group at a time is
// unfolded: the one the user opened last, or that of the page they went to.
const narrow = matchMedia('(max-width: 900px)');
let menuOpen = false, openGroup = '', groupOfPage = '';
try { openGroup = localStorage.getItem('open-group') || ''; } catch { /* all folded */ }
const unfold = key => { openGroup = key; localStorage.setItem('open-group', key); };
const closeMenu = () => { if (menuOpen) { menuOpen = false; render(); } };
// Turning a phone must not throw away a form that is being filled in.
narrow.addEventListener('change', () => { if (S && !typing()) { menuOpen = false; render(); } });

function render() {
  if (!S) return login();
  const item = (k, label, ic, count) => h('button', { type: 'button', ...(k === page && { 'aria-current': 'page' }), onclick: () => { if (k === page) closeMenu(); else go(k); } }, icon(ic), h('span', {}, label),
    count ? h('span', { class: 'count', title: t('{0} proposals waiting for approval', count) }, String(count)) : null);
  main = h('div', {});
  const here = page.startsWith('iface:') ? S.config.interfaces.find(i => 'iface:' + i.id === page)?.name || '' : page.startsWith('plugin:') ? (p => p && (p.names[lang] || p.name) || '')(S.plugin_pages.find(p => 'plugin:' + p.id === page)) : pages[page][0];
  titled(here);
  const group = (key, title, holds, items) => {
    if (!title) return items;
    // Going to a page of another group opens that group.
    if (holds && groupOfPage !== page) { groupOfPage = page; unfold(key); }
    const open = openGroup === key;
    const box = h('div', { hidden: !open }, items);
    const head = h('button', { type: 'button', class: 'group', 'aria-expanded': String(open), onclick: () => {
      box.hidden = !box.hidden; head.setAttribute('aria-expanded', String(!box.hidden));
      for (const other of head.closest('nav').querySelectorAll('button.group[aria-expanded="true"]')) {
        if (other !== head) { other.setAttribute('aria-expanded', 'false'); other.parentNode.nextElementSibling.hidden = true; }
      }
      unfold(box.hidden ? '' : key);
    } }, h('span', {}, title), icon('chevron'));
    return [h('h2', {}, head), box];
  };
  const nav = h('nav', { 'aria-label': t('Main menu'), class: menuOpen ? 'open' : '' },
    h('div', { class: 'top' }, h('h1', {}, h('a', { href: '#home', title: t('Overview'), onclick: () => { if (page === 'home') closeMenu(); } }, h('span', {}, 'Ai'), 'Sense')), h('span', { class: 'where' }, here), bell(),
      h('button', { type: 'button', class: 'burger', 'aria-expanded': String(menuOpen), onclick: () => { menuOpen = !menuOpen; render(); } }, icon(menuOpen ? 'no' : 'menu'), h('span', {}, menuOpen ? t('Close') : t('Menu')))),
    h('div', { class: 'items' }, groups.map(([title, keys, id]) => {
      // A plugin may place its page in a group; it is listed there by name.
      const plug = S.plugin_pages.filter(p => id && p.menu === id);
      const list = keys.filter(k => S.user.admin || k !== 'backup').map(k => [k, k === 'assign' ? t('Assignments') : pages[k][0], pages[k][2], k === 'plugins' ? S.plugin_asks : 0])
        .concat(plug.map(p => ['plugin:' + p.id, p.names[lang] || p.name, p.icon || 'page', 0])).sort((a, b) => (a[0] === 'about') - (b[0] === 'about') || a[1].localeCompare(b[1], locale));
      // About is about the product, not a setting: it closes its group.
      // Assignments gives the interfaces out, so it stays above them.
      return group(keys[0], title, keys.includes(page) || plug.some(p => 'plugin:' + p.id === page) || keys[0] === 'assign' && page.startsWith('iface:'), [
        list.map(x => item(...x)),
        keys[0] === 'assign' ? S.config.interfaces.filter(i => !i.disabled).map(i => item('iface:' + i.id, i.name, 'port')) : null]);
    }),
      (rest => rest.length ? group('plugin-pages', t('Plugin pages'), rest.some(p => 'plugin:' + p.id === page), rest.map(p => item('plugin:' + p.id, p.names[lang] || p.name, p.icon || 'page'))) : null)(S.plugin_pages.filter(p => !p.menu)),
      h('div', { class: 'foot' }, languagePicker(), h('button', { type: 'button', onclick: async () => { try { await api('POST', 'logout'); } finally { S = null; login(); } } }, icon('out'), h('span', {}, t('Sign out ({0})', S.user.name))))));
  // The page is empty for a moment, which would send the reader to its top.
  const at = document.querySelector('nav')?.scrollTop || 0, read = scrollY;
  app.replaceChildren(h('div', { class: 'shell' }, nav, h('main', {}, h('div', { id: 'bar' }), main)));
  nav.scrollTop = at;
  drawPage();
  drawBar();
  scrollTo(0, read);
}
// The bell is there only while something dangerous is: it opens the list.
function bell() {
  const list = S.alerts || [];
  if (!list.length) return null;
  const label = t('{0} serious warnings', list.length);
  return h('button', { type: 'button', class: 'bell', title: label, 'aria-label': label, onclick: showAlerts }, icon('bell'), h('span', {}, String(list.length)));
}
function showAlerts() {
  const list = S.alerts || [], d = h('dialog', { class: 'one alarm' });
  const open = a => { d.close(); closeMenu(); go(a.page); };
  d.append(h('h3', {}, icon('bell'), t('Serious warnings')), h('ul', { class: 'alerts' }, list.map(a => h('li', {},
    h('p', {}, ts(a.text)), a.detail ? h('p', { class: 'msg mono dim' }, ts(a.detail)) : null,
    h('p', { class: 'row between' }, h('span', { class: 'dim' }, a.time ? when(a.time) : t('Still so now')), btn(t('Look'), () => open(a), 'small'))))),
    h('div', { class: 'row' }, S.user.admin && list.some(a => a.time) ? btn(t('Mark as seen'), () => { d.close(); act(() => api('POST', 'alerts/seen')); }) : null, btn(t('Close'), () => d.close())));
  d.addEventListener('close', () => d.remove());
  document.body.append(d);
  d.showModal();
}

// The icons at the top right of a page, like pfSense. A page has only what
// means something there: a service can be restarted and stopped, a status page
// leads to the settings, a page of the firewall only to its log.
// dnsmasq does these as well: its state says nothing about one that is off.
const lan6 = on => S.config.interfaces.some(i => i.type === 'lan' && i.ipv6?.mode && on(i.ipv6));
const serviceOf = {
  dhcp: { id: 'dhcp', status: 'leases', log: 'dhcp' }, dhcp6: { id: 'dhcp', status: 'leases', log: 'dhcp', used: () => lan6(n => n.server) }, ra: { id: 'dhcp', log: 'dhcp', used: () => lan6(n => n.ra?.mode) },
  leases: { id: 'dhcp', settings: 'dhcp', log: 'dhcp' }, relay: { log: 'aisense' },
  dns: { id: 'dns', log: 'dns' }, resolver: { id: 'recursive', log: 'recursive' },
  vpn: { log: 'wireguard' }, openvpn: { id: 'openvpn', log: 'openvpn' }, ipsec: { id: 'ipsec', log: 'ipsec' },
  upnp: { id: 'upnp', status: 'upnpstat', log: 'upnp' }, upnpstat: { id: 'upnp', settings: 'upnp', log: 'upnp' },
  snmp: { id: 'snmp', log: 'snmp' }, igmp: { id: 'igmp', log: 'igmp' }, ups: { id: 'ups', log: 'ups' }, pppoed: { id: 'pppoed', log: 'pppoed' }, ssh: { id: 'ssh', log: 'ssh' },
  rules: { log: 'firewall' }, protect: { log: 'firewall' }, block: { log: 'firewall' },
};
function serviceTools(of) {
  if (of.used && !of.used()) of = { log: of.log };
  const box = h('span', { class: 'row tools service-tools' });
  const go_ = (name, label, to) => tool(name, label, () => go(to));
  const fill = s => {
    const act_ = (verb, done) => act(() => api('POST', `services/${of.id}/${verb}`), done).then(load);
    const can = s && s.restart && S.user.admin, up = s?.state === 'running';
    box.replaceChildren(...[
      s && badge(...serviceState[s.state]),
      can && tool('restart', t('Restart the service'), () => act_('restart', t('Restarted {0}', serviceName(s)))),
      can && of.id !== 'ssh' && (up
        ? tool('stop', t('Stop the service'), () => confirm((s.id === 'dhcp' || s.id === 'dns' ? t('DHCP and DNS are one program: both stop.') + '\n\n' : '') + t('Stop {0}? It stays stopped until you start it, apply a change or restart the machine. The service watchdog starts it again if it watches it.', serviceName(s))) && act_('stop', t('Stopped')), { class: 'danger' })
        : tool('start', t('Start the service'), () => act_('start', t('Started')))),
      of.settings && go_('sliders', t('Settings'), of.settings),
      of.status && go_('gauge', t('Status'), of.status),
      of.rules && go_('wall', 'Rules', of.rules),
      of.log && tool('log', t('Log'), () => openLog(of.log)),
    ].filter(Boolean));
  };
  const load = () => of.id ? api('GET', 'services', undefined, true).then(l => { serviceList = l; fill(l.find(x => x.id === of.id)); }, () => fill()) : fill();
  fill();
  load();
  return box;
}

// An interface leads to its state, its rules and the log of how it connects.
function ifaceTools(id) {
  const i = S.config.interfaces.find(x => x.id === id);
  return i && { status: 'ifstat', rules: i.type !== 'mgmt' ? 'rules' : null, log: i.mode === 'pppoe' ? 'pppoe' : i.dhcp?.enabled ? 'dhcp' : 'network' };
}

function drawPage() {
  if (page.startsWith('plugin:')) return pluginPage(page.slice(7));
  main.replaceChildren(...[page.startsWith('iface:') ? ifacePage(page.slice(6)) : pages[page][1]()].flat(9).filter(Boolean));
  const of = page.startsWith('iface:') ? ifaceTools(page.slice(6)) : serviceOf[page === 'general' && generalTab === 'ssh' ? 'ssh' : page], top = main.querySelector('.head');
  if (of && top) {
    let row = top.querySelector(':scope > .row');
    if (!row) top.append(row = h('div', { class: 'row' }));
    row.append(serviceTools(of));
  }
}

// On a narrow screen a row of tabs scrolls sideways: the chosen one is brought
// into view once, so that scrolling by hand is not undone.
const shownTabs = new WeakMap();
new MutationObserver(() => {
  for (const bar of document.querySelectorAll('.tabs')) {
    const on = bar.querySelector('[aria-selected=true]');
    if (!on || !on.offsetWidth || shownTabs.get(bar) === on) continue;
    bar.scrollLeft = on.offsetLeft - (bar.clientWidth - on.offsetWidth) / 2;
    shownTabs.set(bar, on);
  }
}).observe(document.body, { childList: true, subtree: true });

// Applying takes a few seconds. A second press in that time would be refused
// as "an earlier change is still waiting", so the button is off until then.
let applying = false;
function drawBar() {
  const b = document.getElementById('bar');
  if (!b || !S) return;
  const out = [];
  if (S.pending) {
    out.push(h('div', { class: 'bar row between' },
      h('span', {}, t('The new configuration is on trial. It is undone in {0} seconds unless you confirm.', S.seconds_left), ' ', h('b', {}, t('Try that it works before you keep it. If it does not, do nothing: it goes back by itself.'))),
      h('span', { class: 'row' }, S.seconds_left <= 10 && S.user.admin ? btn(t('More time'), () => act(() => api('POST', 'extend'))) : null, btn(t('Restore now'), () => act(() => api('POST', 'rollback'), t('Restored'))),
        btn(t('Keep this configuration'), () => act(() => api('POST', 'confirm'), t('Configuration saved')), 'primary'))));
  } else if (S.dirty) {
    out.push(h('div', { class: 'bar row between' }, h('span', {}, t('The draft has changes that are not applied yet.')),
      h('span', { class: 'row' }, btn(t('Discard changes'), () => act(() => api('POST', 'discard'), t('Changes discarded'))),
        h('button', { type: 'button', class: 'primary', disabled: applying, onclick: () => {
          const next = movedAway();
          if (next && !confirm(t('The address of this firewall changes. After Apply, open {0}, sign in and press Keep this configuration, or the change is undone. Apply now?', next))) return;
          if (applying) return;
          applying = true;
          drawBar();
          act(async () => { try { await ensureNeeded(S.config); await api('POST', 'apply'); } finally { applying = false; } }, t('Applied, please confirm'));
        } }, applying ? t('Applying…') : t('Apply')))));
  }
  if (!S.user.admin) out.push(h('p', { class: 'dim gap' }, t('You can view everything here but not change it.')));
  if (S.message) out.push(notice(ts(S.message)));
  b.replaceChildren(...out);
}

const bytes = n => { const u = ['B', 'KB', 'MB', 'GB', 'TB']; let i = 0; while (n >= 1024 && i < 4) { n /= 1024; i++; } return n.toFixed(i ? 1 : 0) + ' ' + u[i]; };
const table = (heads, rows, empty) => {
  rows = rows.flat().filter(Boolean);
  if (!rows.length) return h('p', { class: 'empty' }, empty);
  // On a phone each row is shown as a card, where every cell needs its heading.
  // Several things in one cell stay one below the other in one box; side by
  // side on a phone they would be squeezed to a letter a line.
  for (const r of rows) [...r.children].forEach((c, n) => {
    if (heads[n]) c.dataset.label = heads[n];
    if (c.childNodes.length > 1) { const box = h('div', {}); box.append(...c.childNodes); c.append(box); }
  });
  return h('div', { class: 'scroll' }, h('table', { class: 'cards' }, h('thead', {}, h('tr', {}, heads.map(x => h('th', {}, x)))), h('tbody', {}, rows)));
};
const td = (v, cls = '') => h('td', { class: cls }, v);
const when = t => new Date(t).toLocaleString(locale, { hour12: false });
const badge = (kind, label) => h('span', { class: 'badge ' + kind }, icon({ pass: 'ok', block: 'no', reject: 'no', warn: 'alert' }[kind] || 'dot'), label);
const actionName = { pass: t('Pass'), block: t('Block'), reject: t('Reject') };

// smooth draws readings, oldest first and each as [x, y, time], as a curve that
// passes through every one of them without ever rising above or falling below
// its neighbours. Where more than "gap" passed between two there was nothing
// measured, and the curve breaks. "area" is the same, closed down to "floor".
function smooth(points, gap, floor) {
  const parts = [];
  for (const p of points) {
    if (!parts.length || p[2] - parts.at(-1).at(-1)[2] > gap) parts.push([]);
    parts.at(-1).push(p);
  }
  let line = '', area = '';
  const n = v => v.toFixed(1);
  for (const q of parts) {
    const slope = q.slice(1).map((b, i) => (b[1] - q[i][1]) / (b[0] - q[i][0] || 1));
    const m = q.map((_, i) => !i ? slope[0] || 0 : i === slope.length ? slope[i - 1] : slope[i - 1] * slope[i] <= 0 ? 0 : (slope[i - 1] + slope[i]) / 2);
    slope.forEach((d, i) => {
      if (!d) { m[i] = m[i + 1] = 0; return; }
      const k = Math.hypot(m[i] / d, m[i + 1] / d);
      if (k > 3) { m[i] *= 3 / k; m[i + 1] *= 3 / k; }
    });
    let d = `M${n(q[0][0])} ${n(q[0][1])}`;
    q.slice(1).forEach((b, i) => {
      const a = q[i], w = (b[0] - a[0]) / 3;
      d += `C${n(a[0] + w)} ${n(a[1] + m[i] * w)} ${n(b[0] - w)} ${n(b[1] - m[i + 1] * w)} ${n(b[0])} ${n(b[1])}`;
    });
    if (q.length === 1) d += `h.1`;
    line += d;
    area += `${d}L${n(q.at(-1)[0])} ${n(floor)}L${n(q[0][0])} ${n(floor)}Z`;
  }
  return { line, area };
}
// The colours under the curves, fading towards the bottom.
const fades = () => svg('defs', {}, ...['down', 'up', 'one'].map(k => svg('linearGradient', { id: 'fade-' + k, x1: 0, y1: 0, x2: 0, y2: 1 },
  svg('stop', { class: k, offset: 0, 'stop-opacity': .34 }), svg('stop', { class: k, offset: 1, 'stop-opacity': 0 }))));

// The WANs over five minutes, newest last.
const history = [];
let rates = {};
function sample() {
  const s = S.status, t = Date.parse(s.time);
  // The last five minutes come from the firewall itself.
  history.length = 0;
  history.push(...(S.recent || []).map(([at, down, up]) => ({ t: at, v: [down, up] })).filter(p => t - p.t <= 3e5));
  if (prevTraffic && t - prevTraffic.t < 1000) return;
  if (prevTraffic) {
    const dt = (t - prevTraffic.t) / 1000;
    rates = {};
    for (const i of s.interfaces) {
      const p = prevTraffic.m[i.id];
      if (p && i.rx_bytes >= p[0] && i.tx_bytes >= p[1]) rates[i.id] = [(i.rx_bytes - p[0]) / dt, (i.tx_bytes - p[1]) / dt];
    }
    const up = wansOf(S.config).map(i => rates[i.id]).filter(Boolean);
    if (up.length) rates.all = [0, 1].map(k => up.reduce((n, x) => n + x[k], 0));
  }
  prevTraffic = { t, m: Object.fromEntries(s.interfaces.map(i => [i.id, [i.rx_bytes, i.tx_bytes]])) };
}
const bits = n => { n *= 8; const u = ['bit/s', 'Kbit/s', 'Mbit/s', 'Gbit/s']; let i = 0; while (n >= 1000 && i < 3) { n /= 1000; i++; } return (n < 10 && i ? n.toFixed(1) : n.toFixed(0)).replace('.', decimal) + ' ' + u[i]; };

// One element for the life of the page, so hovering survives the refresh.
const chart = h('div', { class: 'chart' });
let hover = null;
function drawChart() {
  const W = Math.max(chart.clientWidth, 280), H = Math.max(chart.clientHeight, 80), L = 74, R = 12, T = 10, B = 24;
  const now = Date.parse(S.status.time), x = t => W - R - (now - t) / 3e5 * (W - L - R);
  const top = Math.max(...history.flatMap(p => p.v), 1250) * 8, mag = 10 ** Math.floor(Math.log10(top)), max = [1, 2, 5, 10].map(m => m * mag).find(m => m >= top) / 8;
  const y = v => H - B - v / max * (H - T - B);
  const g = svg('svg', { class: 'plot', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': t('WAN traffic over the last 5 minutes') });
  for (const f of [0, .5, 1]) g.append(svg('line', { class: 'gridline', x1: L, x2: W - R, y1: y(max * f), y2: y(max * f) }), svg('text', { x: L - 8, y: y(max * f) + 4, 'text-anchor': 'end' }, f ? bits(max * f) : '0'));
  for (const m of W < 480 ? [5, 0] : [5, 4, 3, 2, 1, 0]) g.append(svg('text', { x: x(now - m * 6e4), y: H - 5, 'text-anchor': m === 0 ? 'end' : m === 5 ? 'start' : 'middle' }, m ? t('−{0} min', m) : t('now')));
  if (history.length > 1) {
    const [down, up] = [0, 1].map(k => smooth(history.map(p => [x(p.t), y(p.v[k]), p.t]), 15000, y(0)));
    g.append(fades(), svg('path', { class: 'wash', fill: 'url(#fade-up)', d: up.area }), svg('path', { class: 'wash', fill: 'url(#fade-down)', d: down.area }), svg('path', { class: 'up', d: up.line }), svg('path', { class: 'down', d: down.line }));
  } else g.append(svg('text', { x: (L + W - R) / 2, y: H / 2 - 8, 'text-anchor': 'middle' }, t('Measuring…')));
  const out = [g];
  const p = hover !== null && history.length > 1 ? history.reduce((a, b) => Math.abs(x(b.t) - hover) < Math.abs(x(a.t) - hover) ? b : a) : null;
  if (p) {
    g.append(svg('line', { class: 'cross', x1: x(p.t), x2: x(p.t), y1: T, y2: H - B }), svg('circle', { class: 'up', cx: x(p.t), cy: y(p.v[1]), r: 5 }), svg('circle', { class: 'down', cx: x(p.t), cy: y(p.v[0]), r: 5 }));
    const tip = h('div', { class: 'tip' }, h('div', { class: 'dim' }, new Date(p.t).toLocaleTimeString(locale, { hour12: false })),
      [['down', t('Download')], ['up', t('Upload')]].map(([c, n], k) => h('div', { class: 'key' }, h('i', { class: c }), h('b', {}, bits(p.v[k])), h('span', { class: 'dim' }, n))).flatMap(e => [e, h('br')]).slice(0, -1));
    tip.style.left = x(p.t) > W / 2 ? '' : x(p.t) + 12 + 'px';
    tip.style.right = x(p.t) > W / 2 ? W - x(p.t) + 12 + 'px' : '';
    out.push(tip);
  }
  chart.replaceChildren(...out);
}
chart.addEventListener('pointermove', e => { hover = e.clientX - chart.getBoundingClientRect().left; drawChart(); });
chart.addEventListener('pointerleave', () => { hover = null; drawChart(); });
// Its block can be resized as well as the window.
new ResizeObserver(() => { if (S && chart.isConnected) drawChart(); }).observe(chart);

// Since when an interface has had its network, or has been without it.
function upFor(id) {
  const v = S.link_times?.[id];
  if (!v) return '';
  const d = span(v.for);
  return v.up ? v.at_least ? t('Connected for at least {0}', d) : t('Connected for {0}', d) : v.at_least ? t('No network for at least {0}', d) : t('No network for {0}', d);
}

const incidents = () => S.audit.incidents.filter(i => Date.parse(S.status.time) - Date.parse(i.time) < 864e5);
// The machine itself, as the "System information" of pfSense.
// heat shows a temperature as a bar whose stripes move: green, orange from 70,
// red from 85 degrees.
function heat(c) {
  const fill = h('i', {});
  // Set from the script, which the content policy allows. The page is drawn anew
  // every few seconds; the stripes carry on where they were.
  fill.style.width = Math.max(2, Math.min(100, c)) + '%';
  fill.style.animationDelay = `-${(Date.now() % 1000) / 1000}s`;
  return [h('div', { class: 'heat' + (c >= 85 ? ' full' : c >= 70 ? ' high' : ''), role: 'meter', 'aria-label': t('CPU temperature'), 'aria-valuemin': 0, 'aria-valuemax': 100, 'aria-valuenow': Math.round(c) }, fill), c.toFixed(1) + ' °C'];
}

function systemPanel() {
  const s = S.status, m = s.machine, up = s.uptime;
  const rows = [[t('Machine name'), S.config.hostname], [t('Computer'), m.model], ['CPU', m.cpu && t('{0} ({1} cores)', m.cpu, m.cores)], [t('System'), [m.system, m.kernel && 'kernel ' + m.kernel].filter(Boolean).join(' · ')],
    ['AiSense', S.aisense_version], [t('Date & time'), new Date(s.time).toLocaleString(locale, { hour12: false, timeZone: S.config.time?.zone || undefined, timeZoneName: 'short' })],
    [t('Running for'), t('{0} days {1} hours {2} minutes', Math.floor(up / 86400), Math.floor(up % 86400 / 3600), Math.floor(up % 3600 / 60))],
    [t('Last configuration change'), S.changed ? when(S.changed) : '–'], [t('CPU temperature'), m.temp ? heat(m.temp) : t('No sensor on this machine')]];
  return h('section', { class: 'panel' }, h('h3', {}, t('System information')), h('dl', { class: 'facts' }, rows.filter(([, v]) => v).map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v)))));
}

// As on pfSense only ports in use are listed: not the ones switched off or never set up.
const inUse = id => { const c = S.config.interfaces.find(x => x.id === id); return !c || !c.disabled; };
// What this browser was told to leave out of the overview. Anything new shows.
const overviewHidden = () => { try { return JSON.parse(localStorage.getItem('overview-hidden')) || []; } catch { return []; } };
function customizeOverview() {
  const blocks = [['traffic', t('WAN traffic')], ['status', t('Status')], ['system', t('System')], ['meters', t('CPU, memory, disk, connections')], ['cards', t('Interface statistics')]];
  const ports = S.status.interfaces.filter(i => inUse(i.id)).map(i => ['if:' + i.id, i.name]), hidden = overviewHidden();
  const shown = l => l.map(([k]) => k).filter(k => !hidden.includes(k));
  dialog(t('Choose what the overview shows'), [['blocks', t('Sections'), 'checks', blocks], ['ports', t('Ports'), 'checks', ports], ['reset', t('Layout'), 'check', t('Put order and sizes back as they were')]], { blocks: shown(blocks), ports: shown(ports) },
    v => { if (v.reset) for (const k of ['overview-order', 'overview-size']) localStorage.removeItem(k);
      localStorage.setItem('overview-hidden', JSON.stringify([...blocks, ...ports].map(([k]) => k).filter(k => !v.blocks.includes(k) && !v.ports.includes(k)))); drawPage(); });
}
// The order of the overview's blocks, kept in this browser like what is left out.
const overviewOrder = () => {
  const all = ['traffic', 'status', 'meters', 'system', 'cards', 'alerts'];
  let kept; try { kept = JSON.parse(localStorage.getItem('overview-order')); } catch { kept = null; }
  // For a while each figure was a block of its own: its place is taken for the four.
  return [...new Set([...(Array.isArray(kept) ? kept : []).map(k => ['cpu', 'mem', 'disk', 'conns'].includes(k) ? 'meters' : k), ...all])].filter(k => all.includes(k));
};
let moving = false; // no redraw under a block that is being moved or resized
// Sizes chosen by hand: w in percent of the row, h in pixels; a block without is sized by itself.
const overviewSizes = () => { try { return JSON.parse(localStorage.getItem('overview-size')) || {}; } catch { return {}; } };
// Widths in percent of the board, which has twelve columns.
const widths = [25, 33.33, 41.67, 50, 58.33, 66.67, 75, 100], scrolled = {}; // where one was reading, over redraws
// The board packs its blocks by rows of 8 px: each takes as many as its height
// needs, so that a low block leaves room for the next one beneath it.
const rowsTaken = {}; // kept over redraws, so that the page does not jump
// Blocks not sized by hand share what a row leaves free to their right.
function shareRows(board) {
  const blocks = [...board.children];
  const column = (b, v) => { b.style.gridColumnStart = v; }; // where the style sheet puts the span
  for (const b of blocks) column(b, '');
  const col = (board.clientWidth + 16) / 12, at = blocks.map(b => {
    const x = Math.round((b.offsetLeft - board.offsetLeft) / col);
    return { b, x, end: x + Math.round((b.offsetWidth + 16) / col), top: b.offsetTop, bottom: b.offsetTop + b.offsetHeight };
  });
  const wider = [];
  for (const top of new Set(at.map(a => a.top))) {
    // Each run of blocks standing side by side, and the free columns after it.
    const row = at.filter(a => a.top === top).sort((a, b) => a.x - b.x);
    for (let i = 0, from = 0; i < row.length; i++) {
      if (row[i + 1]?.x === row[i].end) continue;
      const run = row.slice(from, i + 1), bottom = Math.max(...run.map(a => a.bottom)), end = row[i].end;
      from = i + 1;
      const limit = Math.min(12, ...at.filter(o => o.x >= end && o.top < bottom && o.bottom > top).map(o => o.x));
      const open = run.filter(a => !a.b.classList.contains('sized'));
      for (let free = limit - end, k = 0; free > 0 && open.length; free--, k++) open[k % open.length].more = (open[k % open.length].more || 0) + 1;
      wider.push(...open.filter(a => a.more));
    }
  }
  for (const a of wider) column(a.b, 'span ' + (a.end - a.x + a.more));
}
const packer = new ResizeObserver(list => {
  let board;
  for (const { target: b } of list) if (b.isConnected) { b.style.gridRowEnd = 'span ' + (rowsTaken[b.dataset.k] = Math.ceil((b.offsetHeight + 16) / 8)); board = b.parentNode; }
  if (board) shareRows(board);
});
function sizeBlock(block, { w, h: tall } = {}) {
  block.classList.toggle('sized', !!w);
  block.classList.toggle('tall', !!tall);
  block.style.setProperty('--span', w ? Math.round(w * .12) : '');
  block.style.setProperty('--h', tall ? tall + 'px' : '');
}
// The corner that sets width and height; twice clicked, the block sizes itself again.
function sizer(block, k) {
  const corner = h('button', { type: 'button', class: 'size', title: t('Drag to resize, double-click for automatic'), 'aria-label': t('Drag to resize, double-click for automatic') });
  let now = overviewSizes()[k] || {};
  const put = next => { now = next; sizeBlock(block, now); };
  const keep = () => {
    const all = overviewSizes();
    if (now.w || now.h) all[k] = now; else delete all[k];
    localStorage.setItem('overview-size', JSON.stringify(all));
    if (block.isConnected) drawPage();
  };
  const share = () => (block.offsetWidth + 16) / (block.parentNode.clientWidth + 16) * 100;
  const snap = v => widths.reduce((a, b) => Math.abs(b - v) < Math.abs(a - v) ? b : a);
  const tall = v => Math.max(160, Math.round(v / 10) * 10);
  corner.addEventListener('pointerdown', e => {
    if (e.button) return;
    e.preventDefault();
    const from = { x: e.clientX, y: e.clientY, w: block.offsetWidth, h: block.offsetHeight }, row = block.parentNode.clientWidth;
    let moved = false;
    moving = true;
    const over = e => {
      const dx = e.clientX - from.x, dy = e.clientY - from.y;
      if (!moved && Math.hypot(dx, dy) < 6) return;
      moved = true;
      // Only what was pulled changes, so that widening does not fix the height.
      put({ w: Math.abs(dx) > 20 ? snap((from.w + dx + 16) / (row + 16) * 100) : now.w, h: Math.abs(dy) > 20 ? tall(from.h + dy) : now.h });
    };
    const done = () => {
      for (const [n, f] of [['pointermove', over], ['pointerup', done], ['pointercancel', done]]) removeEventListener(n, f);
      moving = false;
      if (moved) keep();
    };
    for (const [n, f] of [['pointermove', over], ['pointerup', done], ['pointercancel', done]]) addEventListener(n, f);
  });
  corner.addEventListener('dblclick', () => { put({}); keep(); });
  corner.addEventListener('keydown', e => {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key], up = { ArrowUp: -40, ArrowDown: 40 }[e.key];
    if (!step && !up) return;
    e.preventDefault();
    const at = widths.indexOf(snap(now.w || share()));
    put(step ? { ...now, w: widths[Math.max(0, Math.min(widths.length - 1, at + step))] } : { ...now, h: tall(block.offsetHeight + up) });
    keep();
    document.querySelector(`.block[data-k="${k}"] .size`)?.focus();
  });
  put(now);
  return corner;
}
// A block of the overview, moved by holding its title, or with the arrow keys
// on a handle that shows only to someone using the keyboard.
function movable(k, node) {
  const grip = h('button', { type: 'button', class: 'grip', title: t('Drag to move'), 'aria-label': t('Drag to move') });
  const block = h('div', { class: 'block b-' + k, 'data-k': k }, grip, node);
  block.append(sizer(block, k));
  if (rowsTaken[k]) block.style.gridRowEnd = 'span ' + rowsTaken[k];
  packer.observe(block);
  // What is cut short can still be read by pointing at it.
  block.addEventListener('pointerover', e => {
    const el = e.target.closest('dt, dd, b, small, div, h3');
    if (el && el.scrollWidth > el.clientWidth && !el.childElementCount) el.title = el.textContent;
  });
  node.addEventListener('scroll', () => { scrolled[k] = node.scrollTop; });
  queueMicrotask(() => { node.scrollTop = scrolled[k] || 0; });
  const keep = () => {
    if (!block.isConnected) return;
    const now = [...block.parentNode.children].map(x => x.dataset.k);
    localStorage.setItem('overview-order', JSON.stringify([...now, ...overviewOrder().filter(x => !now.includes(x))]));
    drawPage();
  };
  const move = other => { const later = block.compareDocumentPosition(other) & Node.DOCUMENT_POSITION_FOLLOWING; block.parentNode.insertBefore(block, later ? other.nextSibling : other); };
  // Pressing and holding the strip at the top of the block, where its title is,
  // picks it up. A finger that moves before that is scrolling the page.
  block.addEventListener('pointerdown', down => {
    if (down.button || down.clientY - block.getBoundingClientRect().top > 48 || down.target.closest('a, button, input, select, label')) return;
    const mouse = down.pointerType === 'mouse';
    if (mouse) down.preventDefault(); // holding must not select the title
    let last = null, held = false;
    const hold = e => e.preventDefault();
    const start = () => { held = true; moving = true; block.classList.add('moving'); addEventListener('touchmove', hold, { passive: false }); };
    const timer = setTimeout(start, mouse ? 200 : 400);
    const over = e => {
      if (!held) {
        if (Math.hypot(e.clientX - down.clientX, e.clientY - down.clientY) < 8) return;
        clearTimeout(timer);
        if (!mouse) return done();
        start();
      }
      const other = document.elementFromPoint(e.clientX, e.clientY)?.closest('.block');
      if (other && other !== block && other !== last && other.parentNode === block.parentNode) move(other);
      last = other;
    };
    const done = () => {
      clearTimeout(timer);
      for (const [n, f] of [['pointermove', over], ['pointerup', done], ['pointercancel', done]]) removeEventListener(n, f);
      removeEventListener('touchmove', hold);
      if (held) { moving = false; block.classList.remove('moving'); keep(); }
    };
    for (const [n, f] of [['pointermove', over], ['pointerup', done], ['pointercancel', done]]) addEventListener(n, f);
  });
  grip.addEventListener('keydown', e => {
    const other = { ArrowUp: block.previousSibling, ArrowLeft: block.previousSibling, ArrowDown: block.nextSibling, ArrowRight: block.nextSibling }[e.key];
    if (!other) return;
    e.preventDefault(); move(other); keep(); document.querySelector(`.block[data-k="${k}"] .grip`)?.focus();
  });
  return block;
}
// Suggests encrypted DNS once it is known to work from here. It is never
// turned on by itself: with it on, lookups stop when port 853 is closed.
let dot = { key: '', ok: false, at: 0 };
function dotPossible() {
  const d = S.config.dns, key = (d.upstreams || []).join(' ');
  if (d.encrypt || d.recursive || !key) return false;
  if (dot.key !== key || Date.now() - dot.at > 600000) {
    const asked = dot = { key, ok: false, at: Date.now() };
    api('GET', 'dns/encryptable', undefined, true).then(ok => { asked.ok = ok; if (ok && dot === asked && S && !typing() && ['home', 'resolver', 'dns'].includes(page)) drawPage(); }, () => {});
  }
  return dot.ok;
}
const turnOnDot = () => act(() => edit(c => { c.dns.encrypt = true; c.dns.from_provider = false; }), t('Saved to the draft. Press Apply to put it into effect.'));
// A window, not a hover box: it stays readable inside a narrow column, on a
// phone, and while the overview redraws itself.
function dotHelp() {
  const show = () => {
    const d = h('dialog', {}, h('form', { method: 'dialog' }, h('h3', {}, t('What does DNS encryption do?')), h('div', { class: 'help-text' },
    h('p', {}, t('Before a device opens a page it asks a DNS server for the address of its name. Sent in the clear, your provider and anyone on the way can read every name your network asks for, and can change the answer, for example to lead you to a fake page.')),
    h('p', {}, t('Encrypted (DNS over TLS, port 853), only the DNS service you chose can read the questions, and the answers cannot be changed on the way. Nothing has to be set on your devices, and downloads, games and calls are not slower.')),
    h('ul', {},
      h('li', {}, t('The DNS service you chose still sees the names, and your provider still sees which addresses you connect to. It is no virus scanner.')),
      h('li', {}, t('If encryption stops working, AiSense asks in plain text for the time being, warns you, and goes back by itself. Someone on the line could force this by blocking port 853: tick "Never in plain text" under Services, DNS Forwarder if that matters more than staying online.')),
      h('li', {}, t('The DNS servers of your provider cannot be used at the same time.')))), h('div', { class: 'row' }, h('button', { class: 'primary' }, t('Close')))));
    d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal();
  };
  return h('button', { type: 'button', class: 'info', 'aria-label': t('What does DNS encryption do?'), onclick: show }, 'i');
}
function home() {
  const s = S.status, c = S.config, m = s.machine;
  const stat = (label, value, small, frac) => h('div', { class: 'panel stat' }, h('div', { class: 'label' }, label), h('b', {}, value), h('small', {}, small),
    h('div', { class: 'meter' + (frac > .9 ? ' full' : frac > .75 ? ' high' : '') }, svg('svg', { 'aria-hidden': 'true' }, svg('rect', { width: Math.min(100, frac * 100).toFixed(1) + '%', height: 6 }))));
  const mode = { static: t('static IP'), dhcp: 'DHCP', pppoe: 'PPPoE', external: t('not managed') };
  const check = (state, title, text, cls) => h('li', { class: cls || '' }, h('span', { class: state }, icon({ good: 'ok', bad: 'no', warn: 'alert' }[state])), h('div', {}, h('b', {}, title), h('div', {}, text)));
  const link = i => { const k = c.interfaces.find(x => x.id === i.id), w = S.wans.find(x => x.id === i.id), ok = i.up && !i.problem && i.addresses.length; return check(ok ? w && w.v4.state !== 'up' ? 'warn' : 'good' : 'bad', i.name + (k ? ` (${mode[k.mode]})` : ''), [upFor(i.id) && h('div', { class: 'dim' }, upFor(i.id)), ts(i.problem) || (!i.up ? t('No cable') : i.addresses.filter(a => !a.startsWith('fe80')).join(', ') || t('No address yet')), w && ok ? h('div', { class: 'dim' }, lineText(w.v4, w.active), k ? pingHelp(k) : null) : null]); };
  const never = S.audit.last.startsWith('0001'), bad = incidents();
  const alerts = [...S.warnings.map(ts), ...(s.forwarding ? [] : [t('IP forwarding is off: LAN machines cannot reach the Internet.')]),
    ...bad.slice(0, 3).map(i => i.fixed ? t('{0}: {1} (repaired). See Diagnostics, Rule check.', when(i.time), ts(i.what)) : t('{0}: {1}. See Diagnostics, Rule check.', when(i.time), ts(i.what))), ...(S.log_error ? [t('Logs cannot be collected: {0}', ts(S.log_error))] : [])];
  const r = rates.all, states = s.states / (s.states_max || 1);
  const dotHint = () => S.user.admin && !localStorage.getItem('dot-hint-off') && dotPossible() && h('li', { class: 'dot-hint' }, h('span', { class: 'warn' }, icon('alert')), h('div', {}, h('b', {}, t('DNS is not encrypted'), dotHelp()),
    h('div', {}, t('This connection can encrypt it, so your provider cannot read which names are looked up.')),
    h('div', { class: 'row' }, btn(t('Turn on encryption'), turnOnDot, 'small'), btn(t('Do not remind me'), () => { localStorage.setItem('dot-hint-off', '1'); drawPage(); }, 'small'))));
  queueMicrotask(() => requestAnimationFrame(() => { if (S && chart.isConnected) drawChart(); }));
  const hidden = overviewHidden(), show = k => !hidden.includes(k), ports = s.interfaces.filter(i => inUse(i.id) && show('if:' + i.id));
  const blocks = {
    traffic: () => h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('WAN traffic')), h('div', { class: 'legend' }, [['down', t('Download')], ['up', t('Upload')]].map(([k, n], i) => h('span', { class: 'key' }, h('i', { class: k }), `${n} ${r ? bits(r[i]) : ''}`)))), chart),
    status: () => h('section', { class: 'panel' }, h('h3', {}, t('Status')), h('ul', { class: 'checks' }, ports.map(link), check({ pass: 'good', warn: 'warn', block: 'bad' }[guardState[S.protection][0]], t('Attack protection'), linked(guardState[S.protection][1])),
        never ? check('warn', t('Firewall rules'), t('Not checked yet')) : check(S.audit.ok ? 'good' : 'bad', t('Firewall rules'), S.audit.ok ? t('Match the configuration, checked at {0}', new Date(S.audit.last).toLocaleTimeString(locale, { hour12: false })) : t('They do not match the configuration and could not be repaired. See Diagnostics, Rule check.')),
        // Said here too: the list of warnings is far down, and without names nothing seems to work.
        S.warnings.filter(w => /^(Encrypted DNS is not answering|DNS server \S+ does not answer)/.test(w)).map(w => check(w.includes('cannot look up') ? 'bad' : 'warn', t('Encrypted DNS'), ts(w), 'wrap')), dotHint())),
    system: systemPanel,
    meters: () => h('div', { class: 'grid' }, stat('CPU', s.cpu.toFixed(0) + '%', t('load {0}', m.load.map(x => x.toFixed(2)).join(' · ')), s.cpu / 100),
      stat(t('Memory'), bytes(s.mem_used), m.swap_total ? t('of {0}, swap {1}', bytes(s.mem_total), bytes(m.swap_used)) : t('of {0}', bytes(s.mem_total)), s.mem_used / (s.mem_total || 1)),
      stat(t('Disk'), bytes(m.disk_used), t('of {0}', bytes(m.disk_total)), m.disk_used / (m.disk_total || 1)),
      stat(t('Open connections'), s.states.toLocaleString(locale), t('at most {0}', s.states_max.toLocaleString(locale)), states)),
    alerts: () => h('section', { class: 'panel' }, h('h3', {}, t('Needs attention')), alerts.map(notice)),
    cards: () => h('section', { class: 'panel' }, h('h3', {}, t('Interface statistics')), table([t('Name'), t('Device'), t('Address'), t('Receiving'), t('Sending'), t('Total received'), t('Total sent')], ports.map(i => h('tr', {},
      td(i.name), td(devName(i.device), 'mono'), td(i.addresses.map(a => h('div', { class: 'mono' }, a))), td(rates[i.id] ? bits(rates[i.id][0]) : '', 'num'), td(rates[i.id] ? bits(rates[i.id][1]) : '', 'num'), td(withPort(i.rx_bytes, i.port_rx_bytes), 'num'), td(withPort(i.tx_bytes, i.port_tx_bytes), 'num')))))
  };
  packer.disconnect();
  const there = k => k === 'alerts' ? alerts.length > 0 : show(k);
  return [head(t('Overview'), '', btn(t('Choose'), customizeOverview)),
    S.release?.newer ? releaseNotice() : null,
    h('div', { class: 'board' }, overviewOrder().filter(there).map(k => movable(k, blocks[k]())))];
}

// fields: [key, label, kind, options|hint, help]
// kind: text | password | check | select | lines | rows | pick | cidr | title | note
// makeFields builds the controls; dialog() and settingsForm() lay them out.
const kept = '••••••••', saved = id => !!S.saved?.includes(id);
let fieldId = 0;
// A picture from elsewhere is only a shape filled with the colour of the text.
function maskIcon(svg) {
  const e = h('span', { class: 'appicon', 'aria-hidden': 'true' });
  e.style.setProperty('--icon', `url(data:image/svg+xml;base64,${svg})`);
  return e;
}
function makeFields(fields, values, usable) {
  fields = keepOff(fields, values);
  const inputs = {}, els = {}, own = '\u0000';
  const list = fields.map(([k, label, kind, opt, help]) => {
    // Dots stand for a secret that is saved and is never sent to the page.
    const dots = kind === 'password' && opt === kept;
    if (dots) help = [t('Saved. Leave the dots to keep it, or type a new one.'), help].filter(Boolean).join(' ');
    const id = 'f' + ++fieldId, f = { k, label, kind, opt, help, id };
    if (kind === 'title') return f;
    if (kind === 'note') return Object.assign(f, { main: h('span', { id }) });
    let i, extra;
    if (kind === 'check') { i = h('input', { type: 'checkbox', checked: !!values[k] }); inputs[k] = () => i.checked; }
    else if (kind === 'select') { i = h('select', {}, opt.map(([v, n, off]) => h('option', { value: v, disabled: !!off }, n))); i.value = values[k] ?? ''; if (i.selectedIndex < 0 && values[k] === undefined) i.selectedIndex = 0; }
    else if (kind === 'checks') { // any number of a list
      const boxes = opt.map(([v, n, off, picture]) => [v, h('input', { type: 'checkbox', checked: (values[k] || []).includes(v), disabled: !!off }), n, picture]);
      // What follows the first " · " of a name says more about it, on its own line.
      i = h('div', { class: boxes.every(([v]) => /^\d$/.test(v)) ? 'checks short' : 'checks', role: 'group', 'aria-label': label }, boxes.map(([, b, n, picture]) => { const [name, ...more] = String(n).split(' · '); return h('label', { class: 'check' }, b, picture ? maskIcon(picture) : null, h('span', {}, h('b', {}, name), more.length ? h('small', {}, more.join(' · ')) : null)); }));
      inputs[k] = () => boxes.filter(([, b]) => b.checked).map(([v]) => v);
      if (boxes.length > 12) { // a long list is narrowed by typing
        const list = i, find = h('input', { placeholder: t('Search'), 'aria-label': t('Search'), oninput: () => { for (const l of list.children) l.hidden = !l.textContent.toLowerCase().includes(find.value.trim().toLowerCase()); } });
        i = h('div', { class: 'filtered' }, find, list);
      }
    }
    else if (kind === 'time') i = h('input', { type: 'time', value: values[k] ?? '' });
    else if (kind === 'lines') { i = h('textarea', { rows: 6, value: (values[k] || []).join('\n') }); inputs[k] = () => i.value.split('\n').map(x => x.trim()).filter(Boolean); }
    else if (kind === 'area') { // text kept as written; opt: rows and buttons below
      i = h('textarea', { rows: opt?.rows || 4, value: values[k] ?? '', spellcheck: false });
      inputs[k] = () => i.value;
      if (opt?.tools) extra = h('div', { class: 'row tools' }, opt.tools(i));
    }
    else if (kind === 'rows') { // a list with a button for one more
      i = h('div', { class: 'rows', role: 'group', 'aria-label': label });
      const one = v => { const r = h('div', { class: 'row' }, h('input', { value: v, placeholder: opt.hint, 'aria-label': label }), btn(t('Remove'), () => { r.remove(); if (!i.children.length) one(''); i.dispatchEvent(new Event('input', { bubbles: true })); })); i.append(r); return r; };
      (values[k]?.length ? values[k] : ['']).forEach(one);
      extra = btn(opt.add, () => one('').querySelector('input').focus());
      inputs[k] = () => [...i.querySelectorAll('input')].flatMap(x => x.value.split(/[\s,]+/)).filter(Boolean);
    } else if (kind === 'cidr') { // an address and the size of its network
      const [ip, bits] = (values[k] || '/24').split('/');
      i = h('input', { value: ip, placeholder: opt || '' });
      extra = h('select', { 'aria-label': t('Network size'), class: 'bits' }, Array.from({ length: 25 }, (_, n) => 32 - n).map(n => h('option', { value: n }, `/${n}  (${[24, 16, 8, 0].map(s => (n ? (0xffffffff << (32 - n)) >>> 0 : 0) >>> s & 255).join('.')})`)));
      extra.value = bits;
      inputs[k] = () => i.value.trim() && `${i.value.trim()}/${extra.value}`;
    } else if (kind === 'pick') { // everything AiSense knows, plus a box for anything else
      const known = opt.groups.some(([, l]) => l.some(([v]) => v === (values[k] ?? '')));
      i = h('select', {}, opt.groups.filter(([, l]) => l.length).map(([g, l]) => { const o = l.map(([v, n]) => h('option', { value: v }, n)); return g ? h('optgroup', { label: g }, o) : o; }), h('option', { value: own }, opt.other));
      extra = h('input', { 'aria-label': t('{0}, custom value', label), placeholder: opt.hint, value: known ? '' : values[k] ?? '' });
      i.value = known || (values[k] ?? '') === '' && !opt.blank ? values[k] ?? opt.groups.find(([, l]) => l.length)?.[1][0][0] ?? own : own;
      const show = () => { extra.hidden = i.value !== own; };
      i.addEventListener('change', () => { show(); if (!extra.hidden) extra.focus(); });
      show();
      inputs[k] = () => { if (i.value !== own) return i.value; if (!extra.value.trim() && !i.disabled) throw new Error(t('{0}: enter a value or choose one from the list', label)); return extra.value.trim(); };
    } else if (kind === 'fixed') i = h('input', { value: values[k] ?? '', readOnly: true, class: 'mono' });
    else if (kind === 'password') i = h('input', { type: 'password', autocomplete: 'off', placeholder: opt || '', class: dots ? 'kept' : '' });
    else i = h('input', { value: values[k] ?? '', placeholder: opt || '' });
    i.id = id;
    if (help) i.setAttribute('aria-describedby', id + 'h');
    inputs[k] ||= () => i.value.trim();
    els[k] = { set disabled(v) { i.disabled = v; if (extra) extra.disabled = v; } };
    return Object.assign(f, { main: i, extra });
  });
  const read = () => Object.fromEntries(Object.entries(inputs).map(([k, f]) => [k, f()]));
  // For deciding what to show while someone types: an unfinished field is just empty.
  const peek = () => Object.fromEntries(Object.entries(inputs).map(([k, f]) => { try { return [k, f()]; } catch { return [k, '']; } }));
  // usable(key, current values) says whether a field applies.
  const each = apply => { if (!usable) return; const v = peek(); for (const f of list) if (f.k) { const ok = !!usable(f.k, v); if (els[f.k]) els[f.k].disabled = !ok; apply?.(f, ok); } };
  return { list, read, peek, each };
}

// look.two lays the form out in two columns.
function dialog(title, fields, values, save, usable, action = t('Save'), look = {}) {
  const err = h('p', { class: 'error', role: 'alert' }), f = makeFields(fields, values, usable);
  const explain = (el, { help, id, kind }) => help ? h('div', { class: 'field' + (kind === 'lines' ? ' wide' : '') }, el, h('p', { class: 'help', id: id + 'h' }, linked(help))) : el;
  const boxes = new Map(), keep = (x, el) => { boxes.set(x.k, el); return el; };
  const form = f.list.map(x => keep(x, explain((({ label, kind, main, extra }) => kind === 'title' ? h('h4', {}, label)
    : kind === 'check' ? h('label', { class: 'check' }, main, h('span', {}, label))
    : kind === 'checks' ? h('div', { class: 'pick' }, h('span', {}, label), main)
    : extra ? h('div', { class: 'pick' }, h('label', {}, h('span', {}, label), main), extra)
    : h('label', { class: kind === 'lines' ? 'wide' : '' }, h('span', {}, label), main))(x), x)));
  const each = () => f.each((x, ok) => {
    if (look.hide?.includes(x.k)) boxes.get(x.k).hidden = !ok;
    // An explanation that depends on what is chosen above.
    const text = look.help?.(x.k, f.peek());
    if (text) boxes.get(x.k).querySelector('.help').replaceChildren(...linked(text));
  });
  each();
  const from = f.list.findIndex(x => x.k === look.fold);
  if (from >= 0) {
    const rest = form.splice(from), used = f.list.slice(from).some(x => values[x.k]);
    form.push(h('details', { class: 'fold', open: used }, h('summary', {}, t('Advanced')), h('div', { class: 'form' }, rest)));
  }
  const d = h('dialog', { class: look.two ? 'two' : look.one ? 'one' : '' }, h('form', { oninput: () => { err.textContent = ''; each(); }, onsubmit: async e => {
    e.preventDefault();
    try { await save(f.read()); d.close(); await reload(); }
    catch (x) { err.textContent = x.message; }
  } }, h('h3', {}, title, look.info ? infoButton(title, look.info) : null), h('div', { class: 'form' }, form, look.more || null), err,
    h('div', { class: 'row' }, h('button', { class: 'primary' }, action), btn(t('Cancel'), () => d.close()))));
  if (boxes.has('schedule')) scheduleInfo(boxes.get('schedule'));
  look.wire?.(boxes);
  d.addEventListener('close', () => d.remove());
  document.body.append(d);
  d.showModal();
}

// A round "i" that opens a longer explanation over whatever is on the screen.
const infoButton = (title, body) => h('button', { type: 'button', class: 'info', 'aria-label': t('How does this work?'), onclick: () => {
  const d = h('dialog', {}, h('form', { method: 'dialog' }, h('h3', {}, title), h('div', { class: 'help-text' }, body.map(p => h('p', {}, ...linked(p)))),
    h('div', { class: 'row' }, h('button', { class: 'primary' }, t('Close')))));
  d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal();
} }, 'i');

// The "i" beside a choice of schedule: what it is, and the way to where the
// schedules are made.
function scheduleInfo(label) {
  const select = label.querySelector('select'), name = label.querySelector('span');
  select.id ||= 'f' + ++fieldId;
  label.htmlFor = select.id; // or a tap on the name would press the "i"
  name.append(infoButton(t('Schedules'), [t('A schedule is a set of days and hours, such as office hours. What is chosen here counts only at those times.'),
    t('Add them under [Firewall, Schedules](#schedules), then come back and choose one. Opening that page closes this form without saving it.')]));
}

// A full-page form like pfSense's: sections, names on the left, each field
// explained below it. Fields and sections that do not apply are hidden.
// sections: [[key, title, fields]]
// "[label](#page)" in a text becomes a link; "#page:part" also picks a tab of
// that page or scrolls to a part of it.
function linked(text) {
  return String(text).split(/(\[[^\]]+\]\((?:#[a-z]+(?::[a-z]+)?|https:\/\/[^)\s]+)\))/).map(piece => {
    const out = piece.match(/^\[(.+)\]\((https:\/\/[^)\s]+)\)$/); // a page of someone else, in its own tab
    if (out) return h('a', { href: out[2], target: '_blank', rel: 'noopener noreferrer' }, out[1]);
    const m = piece.match(/^\[(.+)\]\(#([a-z]+)(?::([a-z]+))?\)$/);
    if (!m) return piece;
    const [, label, at, part] = m;
    return h('a', { href: '#' + at, onclick: e => {
      e.preventDefault();
      if (at === page && part) { document.getElementById(part)?.scrollIntoView({ behavior: 'smooth' }); return; }
      if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return;
      document.querySelectorAll('dialog[open]').forEach(d => d.close()); // or the page opens behind them
      if (at === 'users') usersTab = part || 'users';
      if (at === 'rules' && part) ruleTab = part;
      go(at);
    } }, label);
  });
}

function settingsForm(sections, values, save, usable, done) {
  const err = h('p', { class: 'error', role: 'alert' });
  const parts = sections.map(([k, title, fields, closed]) => {
    const rows = new Map(), f = makeFields(fields, values);
    const body = f.list.map(x => {
      const r = h('div', { class: 'setting' }, ['check', 'note', 'rows'].includes(x.kind) ? h('span', { class: 'name' }, x.label) : h('label', { class: 'name', for: x.id }, x.label),
        h('div', {}, x.kind === 'check' ? h('label', { class: 'check' }, x.main, h('span', {}, x.opt)) : h('div', { class: 'control' }, x.main, x.extra), x.help ? h('p', { class: 'help', id: x.id + 'h' }, linked(x.help)) : null));
      rows.set(x.k, [r, x]);
      return r;
    });
    // A closed section is for what few need; it opens by itself when used.
    const used = closed && fields.some(([name]) => [values[name]].flat().some(Boolean));
    return { k, f, rows, box: closed ? h('details', { class: 'panel settings', open: !!used }, h('summary', {}, h('h3', {}, title)), body) : h('section', { class: 'panel settings' }, h('h3', {}, title), body) };
  });
  const values_ = strict => Object.assign({}, ...parts.map(p => strict ? p.f.read() : p.f.peek()));
  const lock = () => {
    const v = values_();
    for (const p of parts) {
      p.box.hidden = !usable(p.k, v);
      for (const [k, [r, x]] of p.rows) { const ok = !p.box.hidden && !!usable(k, v); r.hidden = !ok; x.main.disabled = !ok; if (x.extra) x.extra.disabled = !ok; }
    }
  };
  lock();
  const form = h('form', { class: 'page-form', oninput: () => { form.classList.add('dirty'); err.textContent = ''; lock(); }, onsubmit: async e => {
    e.preventDefault();
    try { await save(values_(true)); form.classList.remove('dirty'); toast(done); await reload(); }
    catch (x) { err.textContent = x.message; err.scrollIntoView({ block: 'nearest' }); }
  } }, parts.map(p => p.box), err, h('div', { class: 'row' }, h('button', { class: 'primary' }, icon('save'), t('Save'))));
  return form;
}

const wansOf = c => c.interfaces.filter(i => i.type === 'wan' && !i.disabled).sort((a, b) => a.id < b.id ? -1 : 1);
const multiWAN = () => wansOf(S.config).length > 1;
const gwName = id => (S.config.routing?.groups || []).find(g => g.id === id)?.name || ifName(id);
// An interface that is off is offered nowhere, as in pfSense.
const shown = () => S.config.interfaces.filter(i => !i.disabled);
// What already points at one keeps it, marked as off, so that editing does not
// quietly move it to another.
const keepOff = (fields, values) => fields.map(f => {
  const [k, label, type, opts, ...rest] = f;
  if ((type !== 'select' && type !== 'checks') || !Array.isArray(opts)) return f;
  const off = S.config.interfaces.filter(i => i.disabled && [].concat(values?.[k] ?? []).includes(i.id) && !opts.some(o => o[0] === i.id));
  return off.length ? [k, label, type, [...opts, ...off.map(i => [i.id, t('{0} (off)', i.name)])], ...rest] : f;
});
const ifaceOpts = () => shown().map(i => [i.id, i.name]);
// Those who dial in with PPPoE have rules of their own, as if on an interface.
const PPPOE_RULES = 'pppoesrv';
const dialIn = () => S.config.pppoe_server?.enabled || S.config.rules.some(r => r.interface === PPPOE_RULES) ? [[PPPOE_RULES, t('PPPoE clients')]] : [];
const protoOpts = [['any', t('Any protocol')], ['tcp', 'TCP'], ['udp', 'UDP'], ['tcp/udp', t('TCP and UDP')], ['icmp', 'ICMP']];

// Names for the config's own notation (any, self, lan:net, @alias), so nobody has to learn it.
let leases = [];
const loadLeases = web => api('GET', web ? 'leases?web=1' : 'leases', undefined, true).then(l => { leases = l; return l; });
const machine = l => (l.name && l.name !== '*' ? `${l.name} (${l.ip})` : l.ip);
const machines = () => {
  const m = new Map(leases.map(l => [l.ip, [l.ip, machine(l)]]));
  for (const i of S.config.interfaces) for (const l of i.dhcp.static) if (l.ip) m.set(l.ip, [l.ip, machine(l)]);
  return [...m.values()];
};
const places = () => [['', [['any', t('Anywhere, including the Internet')], ['self', t('This firewall itself')]]],
  [t('Network'), shown().map(i => [i.id + ':net', i.type === 'wan' ? t('Network directly attached to {0} (not the Internet)', i.name) : t('Every machine in the {0} network', i.name)])],
  [t('Interface groups'), (S.config.groups || []).map(g => [g.id + ':net', t('Every machine in the networks of group {0}', g.name)])],
  [t('Firewall addresses'), shown().map(i => [i.id + ':addr', t('IP of the {0} card', i.name)])],
  [t('Machines with an IP'), machines()],
  [t('Address groups (alias)'), S.config.aliases.filter(a => a.type === 'address').map(a => ['@' + a.name, a.name + (a.description ? `: ${a.description}` : '')])]];
const placePick = { get groups() { return places(); }, other: t('Enter another IP or network…'), hint: t('10.0.0.5 or 10.0.0.0/24') };
// Only what stands for addresses of machines: a limit on "anywhere" means nothing.
const limitPick = { get groups() { const [, nets, , , known, aliases] = places(); return [[t('Network'), nets[1].filter(([v]) => S.config.interfaces.some(i => v === i.id + ':net' && i.type !== 'wan'))], known, aliases]; }, get other() { return placePick.other; }, get hint() { return placePick.hint; } };
const services = [['80', 'Web HTTP (80)'], ['443', 'Web HTTPS (443)'], ['80,443', t('Web HTTP and HTTPS (80, 443)')], ['22', 'SSH (22)'], ['3389', 'Remote Desktop (3389)'], ['53', 'DNS (53)'], ['25', t('Sending mail SMTP (25)')], ['587', t('Sending mail, encrypted (587)')], ['993', t('Receiving mail IMAP (993)')], ['21', 'FTP (21)'], ['445', t('Windows file sharing (445)')], ['5900', 'VNC (5900)'], ['3306', 'MySQL (3306)'], ['5432', 'PostgreSQL (5432)'], ['123', t('Time NTP (123)')]];
const portPick = { get groups() { return [['', [['', t('Any port')]]], [t('Common services'), services], [t('Port groups (alias)'), S.config.aliases.filter(a => a.type === 'port').map(a => ['@' + a.name, a.name + (a.description ? `: ${a.description}` : '')])]]; }, other: t('Enter another port…'), hint: t('8080, or 80,443, or 8000-8100') };
const single = services.filter(([v]) => !v.includes(','));
const placeName = v => [...places(), ...byMAC()].flatMap(([, l]) => l).find(([k]) => k === v)?.[1] || v;
// A source may also be a machine by the address of its network card: it stays
// that machine when it takes another IP.
const isMAC = v => /^[0-9a-f]{2}([:-][0-9a-f]{2}){5}(\s*,\s*[0-9a-f]{2}([:-][0-9a-f]{2}){5})*$/i.test((v || '').trim());
function byMAC() {
  const m = new Map(leases.filter(l => l.mac).map(l => [l.mac.toLowerCase(), machine(l)]));
  for (const i of S.config.interfaces) for (const l of i.dhcp.static) m.set(l.mac.toLowerCase(), l.name || l.ip || l.mac);
  return [[t('Machines by MAC address (stays when the IP changes)'), [...m].map(([k, n]) => [k, `${n} · ${k}`])]];
}
const srcPick = { get groups() { const all = places(); return [...all.slice(0, 5), ...byMAC(), ...all.slice(5)]; }, get other() { return t('Enter another IP, network or MAC address…'); }, get hint() { return t('10.0.0.5, 10.0.0.0/24 or 00:11:22:33:44:55'); } };
const portName = v => v ? portPick.groups.flatMap(([, l]) => l).find(([k]) => k === v)?.[1] || v : t('Any port');
const protoName = v => protoOpts.find(([k]) => k === v)?.[1] || v;
const butMark = not => not ? h('span', { class: 'dim' }, t('everything but') + ' ') : null;
const named = (label, raw) => h('span', { title: label === raw ? '' : raw, class: label === raw ? 'mono' : '' }, label);

// Caps on connections, for a rule that lets in and for a port forward.
const capFields = () => [['max_conn', t('Most connections at once'), 'text', '', t('Empty: no limit. All connections this lets in, counted together.')],
  ['max_src_conn', t('From one address at once'), 'text', '', t('Empty: no limit. Connections one address may hold open.')],
  ['max_src_rate', t('New a minute from one address'), 'text', '', t('Empty: no limit. Protects a weak device, such as a camera, from being flooded.')]];
const capValues = o => Object.fromEntries(capFields().map(([k]) => [k, o?.[k] ? String(o[k]) : '']));
const capNumbers = v => Object.fromEntries(capFields().map(([k]) => [k, Number(v[k]) || 0]));
function ruleDialog(r, index, iface) {
  dialog(r ? t('Edit rule') : t('Add rule'), [
    ['action', t('Action'), 'select', Object.entries(actionName), t('Allow lets the connection through. Block drops it silently, best toward the Internet. Reject refuses it at once, so programs in your LAN do not wait.')], ['interface', t('Coming in from'), 'select', [...ifaceOpts(), ...dialIn(), ...(S.config.groups || []).map(g => [g.id, t('Group {0}', g.name)]), ['float', t('Floating (several interfaces)')]], t('The interface where the connection starts. To limit what LAN machines may reach, choose LAN, not WAN.')],
    ['ifaces', t('Interfaces'), 'checks', ifaceOpts(), t('None ticked: every interface.')], ['direction', t('Direction'), 'select', [['', t('Coming in')], ['out', t('Going out')]], t('Going out also stops what this firewall sends itself.')],
    ['family', t('IP version'), 'select', [['', t('IPv4 and IPv6')], ['4', 'IPv4'], ['6', 'IPv6']], t('With "IPv4 and IPv6", a rule for any address or a whole network opens or blocks both.')],
    ['proto', t('Protocol'), 'select', protoOpts, t('Web pages use TCP, names (DNS) and many games use UDP, ping uses ICMP. Ports exist only for TCP and UDP.')], ['src', t('Source: who sends'), 'pick', srcPick, t('The machine or network that opens the connection. Replies are allowed automatically. A MAC address works for machines directly on a LAN or VLAN of this firewall, not behind another router.')], ['dst', t('Destination: sent to where'), 'pick', placePick, t('Where the connection goes: any place, one machine, a network or an alias.')],
    ['src_not', t('Everyone but this source'), 'check', undefined, t('The rule counts for every sender except the source chosen above.')], ['dst_not', t('Everything but this destination'), 'check', undefined, t('The rule counts for every destination except the one chosen above. For example: guests may go anywhere but the internal network.')],
    ['dst_port', t('Destination port: which service'), 'pick', portPick, t('The service being used, for example 443 for secure web pages. This is the port you normally want.')], ['src_port', t('Source port (usually any)'), 'pick', portPick, t('Chosen at random by the sender, so leave it at any port in nearly every case.')],
    ...(multiWAN() ? [['gateway', t('Gateway'), 'select', [['', t('Default')], ...wansOf(S.config).map(w => [w.id, w.name]), ...(S.config.routing?.groups || []).map(g => [g.id, t('Group {0}', g.name)])], t('Which way to the Internet this traffic takes. Default follows System, Routing. Use it for example to send games by the line with the lowest delay and downloads by the other. Networks behind this firewall stay reachable whatever you choose.')],
      ['gateway_strict', t('Only by this gateway'), 'check', undefined, t('When this gateway does not work, the traffic is blocked instead of going out by another WAN. For services that accept only one of your addresses. Leave off for everything else.')]] : []),
    ['schedule', t('Schedule'), 'select', [['', t('Always')], ...(S.config.schedules || []).map(s => [s.id, s.name])]],
    ...capFields(),
    ['description', t('Description'), 'text', '', t('A note for yourself: why this rule exists.')],
    ...(S.config.site_sync?.role === 'source' ? [['shared', t('For other places'), 'check', undefined, t('The places that fetch settings from this machine take this rule, and it counts there before their own rules.')]] : []),
    ['cut', t('Cut open connections'), 'check', t('Also end the connections that are open already'), t('A new block rule normally stops new connections only; those already open go on until they are closed. Ticked, they are ended when the change is applied: use it to shut out a machine that was taken over. Connections to this firewall itself are never cut.')],
    ['enabled', t('On'), 'check', undefined, t('Turn off to keep the rule without using it.')], ['log', t('Write to the log'), 'check', undefined, t('Each match appears under Status, System Logs. Useful while testing; leave off for busy rules.')],
  ], r ? { ...r, ...capValues(r), ifaces: r.ifaces || [], direction: r.out ? 'out' : '' } : { ...capValues(), ifaces: [], direction: '', action: 'pass', interface: iface, proto: 'tcp', src: S.config.interfaces.find(i => i.id === iface)?.type === 'lan' ? iface + ':net' : 'any', dst: 'any', dst_port: '', src_port: '', enabled: true, gateway: '', family: '', cut: true },
  v => edit(c => { const { direction, ...n } = { id: r ? r.id : newID(), ...v, ...capNumbers(v), out: v.direction === 'out' }; if (n.interface !== 'float') { delete n.ifaces; delete n.out; } if (!n.cut || n.action === 'pass' || n.out) delete n.cut; if (!wayFor(n)) delete n.gateway; if (!n.gateway) delete n.gateway_strict; if (!hasPorts(v)) n.src_port = n.dst_port = ''; if (r) c.rules[index] = n; else c.rules.push(n); ruleTab = n.interface; }),
  (k, v) => k.startsWith('max_') ? v.action === 'pass' : k === 'cut' ? v.action !== 'pass' && !(v.interface === 'float' && v.direction === 'out') : k === 'ifaces' || k === 'direction' ? v.interface === 'float' : k === 'gateway' ? wayFor(v) : k === 'gateway_strict' ? wayFor(v) && !!v.gateway : !k.endsWith('_port') || hasPorts(v), undefined, { hide: ['gateway', 'gateway_strict', 'ifaces', 'direction'], wire: followSource });
}
// A rule that another one in front of it covers entirely.
function neverNote(r) {
  const by = S.shadowed?.[r.id], a = by && S.config.rules.find(x => x.id === by);
  if (!a) return null;
  const name = a.description || actionName[a.action] + ' · ' + placeName(a.src) + ' → ' + placeName(a.dst);
  return h('div', { class: a.action === r.action ? 'dim' : 'warn' }, a.action === r.action ? t('Not needed: the rule “{0}” in front of it already does this.', name) : t('Never applies: the rule “{0}” in front of it matches the same first. Move this one above it.', name));
}
// A source that is "the network of this interface" stays that when another
// interface is chosen, or the rule would match nobody who comes in there.
function followSource(boxes) {
  const from = boxes.get('interface').querySelector('select'), src = boxes.get('src').querySelector('select');
  let was = from.value;
  from.addEventListener('change', () => {
    if (src.value === was + ':net' && S.config.interfaces.some(i => i.id === from.value && i.type === 'lan')) src.value = from.value + ':net';
    was = from.value;
  });
}
// What a rule really counts for: an address given as such settles it.
const familyName = r => {
  if (r.family) return 'IPv' + r.family;
  if (isMAC(r.src) && r.dst === 'any') return 'IPv4+6';
  const of = e => isMAC(e) ? '' : /^\d+\.\d+\.\d+\.\d+(\/\d+)?$/.test(e) ? 'IPv4' : /^[0-9a-f]*:[0-9a-f:]*(\/\d+)?$/i.test(e) ? 'IPv6' : '';
  return of(r.src) || of(r.dst) || 'IPv4+6';
};
const wayFor = v => v.action === 'pass' && v.interface !== 'float' && v.interface !== PPPOE_RULES && S.config.interfaces.find(i => i.id === v.interface)?.type !== 'wan';
const hasPorts = v => v.proto !== 'any' && v.proto !== 'icmp'; // only TCP and UDP have ports
const newID = () => Array.from(crypto.getRandomValues(new Uint8Array(4)), b => b.toString(16).padStart(2, '0')).join('');

const leasesFor = p => loadLeases().then(() => { if (page === p && !typing() && JSON.stringify(leases) !== leasesFor.seen) { leasesFor.seen = JSON.stringify(leases); drawPage(); } }, () => {});
// One tab per interface and group, like pfSense's.
let ruleTab = '';
// What AiSense opens, closes and redirects by itself. Shown with the rules of
// the person, so that no door is open that they cannot see; not to be edited.
// A port with VLANs: the number of the interface alone, and below it the whole port.
const withPort = (own, all) => all ? [h('div', {}, bytes(own)), h('div', { class: 'dim' }, t('whole port {0}', bytes(all)))] : bytes(own);
const autoWhy = () => ({ admin: t('Anti-lockout: the web page and SSH'), dns: t('DNS: names for the devices of this network'), dhcp: t('DHCP: devices asking for an address'),
  provider: t('DHCP on WAN: the address from the provider'), time: t('NTP: the time service'), upnp: t('UPnP: devices asking to have a port opened'), forward: t('Port forwarding: opened for it'),
  ipv6: t('IPv6: it needs these to work'), vpn: 'WireGuard', openvpn: 'OpenVPN', ipsec: 'IPsec', adminonly: t('Only the listed addresses may administer'), vpnonly: t('VPN: blocked when the tunnel is down'), snmp: 'SNMP',
  ha: t('High availability: the other firewall'), tunnel: t('Tunnel'), same: t('Devices of the same network'), off: t('Interface turned off'), redirect: t('Redirected by a function that is on'), other: t('A function that is on') });
const anyWord = () => t('Anything');
function autoPanel(title, about, pick) {
  const box = h('section', { class: 'panel auto', hidden: true });
  api('GET', 'auto-rules', undefined, true).then(all => {
    const list = all.filter(pick);
    if (!list.length) return;
    const names = a => a.interfaces.length ? a.interfaces.map(ifName).join(', ') : t('Every interface');
    box.hidden = false;
    box.replaceChildren(h('div', { class: 'row between' }, h('h3', {}, title), h('span', { class: 'dim' }, t('{0} automatic', list.length))), h('p', { class: 'dim' }, about),
      table(['', t('Interface'), t('Protocol'), t('Source'), t('Destination'), t('Port'), t('Function that made it')], list.map(a => h('tr', {},
        td(badge(a.action === 'block' ? 'block' : 'pass', a.action === 'redirect' ? t('Redirect') : actionName[a.action])), td(names(a)), td(a.proto || anyWord()), td(a.source || anyWord(), a.source ? 'mono' : ''),
        td([a.dest || (a.where === 'in' ? t('To this firewall') : anyWord()), a.to ? ` → ${a.to}` : ''], a.dest || a.to ? 'mono' : ''), td(a.port || anyWord(), 'mono'),
        td([a.why === 'upnp' && a.where === 'through' ? t('Ports that devices opened by UPnP') : autoWhy()[a.action === 'redirect' ? 'redirect' : a.why] || autoWhy().other, a.line ? h('div', { class: 'mono dim' }, a.line) : null])))));
  }, () => {});
  return box;
}

function rules() {
  leasesFor('rules');
  const c = S.config, all = [{ id: 'float', name: t('Floating'), floating: true }, ...(c.groups || []).map(g => ({ ...g, group: true })), ...c.interfaces.filter(i => !i.disabled), ...dialIn().map(([id, name]) => ({ id, name, dial: true }))], count = i => c.rules.filter(r => r.interface === i.id).length;
  const at = all.find(i => i.id === ruleTab) || all.find(i => !i.floating && count(i)) || all.find(i => !i.floating);
  ruleTab = at.id;
  return [head('Rules', t('Rules check new connections coming in on each interface, from top to bottom. The first match decides. Anything that matches no rule is blocked.')),
    tabBar(all.map(i => [i.id, i.group ? t('Group {0}', i.name) : i.name, count(i)]), at.id, k => { ruleTab = k; drawPage(); }),
    [at].map(i => {
      const list = c.rules.map((r, k) => [r, k]).filter(([r]) => r.interface === i.id);
      const swap = (a, b) => act(() => edit(x => { [x.rules[a], x.rules[b]] = [x.rules[b], x.rules[a]]; }));
      return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, i.group ? t('Group {0}', i.name) : i.name), h('button', { type: 'button', class: 'small', onclick: () => ruleDialog(null, -1, i.id) }, icon('add'), h('span', {}, t('Add rule')))),
        i.group ? h('p', { class: 'dim' }, t('For {0}. Checked before the rules of each interface.', i.members.map(ifName).join(', '))) : null,
        i.floating ? h('p', { class: 'dim' }, t('Checked before the rules of the interfaces and before opened ports.')) : null,
        i.dial ? h('p', { class: 'dim' }, c.pppoe_server?.closed ? t('For devices that dial in. Nothing passes without a rule here; names (DNS) and ping to the firewall always work.') : t('For devices that dial in. After these rules they reach the Internet; local networks and this page need a rule here.')) : null,
        i.block_private ? h('p', { class: 'dim' }, t('Private source addresses are blocked before the rules below.')) : null,
        table(['', t('Protocol'), t('Source'), t('Destination'), t('Port'), t('Description'), ''], list.map(([r, k], n) => h('tr', { class: r.enabled ? '' : 'off' },
          td([badge(r.action, actionName[r.action]), r.schedule ? h('div', { class: 'dim' }, (c.schedules || []).find(s => s.id === r.schedule)?.name) : null]), td([h('div', {}, familyName(r)), protoName(r.proto)]), td([butMark(r.src_not), named(placeName(r.src), r.src)]), td([butMark(r.dst_not), named(placeName(r.dst), r.dst), i.floating ? h('div', { class: 'dim' }, (r.out ? t('Going out') : t('Coming in')) + ': ' + (r.ifaces?.length ? r.ifaces.map(ifName).join(', ') : t('every interface'))) : null]), td(hasPorts(r) ? named(portName(r.dst_port), r.dst_port) : ''), td([t(r.description), r.log ? h('span', { class: 'dim' }, ` (${t('logged')})`) : '', r.gateway && multiWAN() ? h('div', { class: 'dim' }, r.gateway_strict ? t('Only by {0}', gwName(r.gateway)) : t('By {0}', gwName(r.gateway))) : '', r.cut ? h('div', { class: 'dim' }, t('Cuts open connections')) : null, neverNote(r)]),
          td([h('span', { class: 'row tools' },
            tool('up', t('Move up'), () => swap(k, list[n - 1][1]), { disabled: n === 0 }), tool('down', t('Move down'), () => swap(k, list[n + 1][1]), { disabled: n === list.length - 1 }),
            tool('on', r.enabled ? t('Off') : t('On'), () => act(() => edit(x => { x.rules[k].enabled = !r.enabled; }))),
            tool('edit', t('Edit'), () => ruleDialog(r, k)), tool('del', t('Delete'), () => act(() => edit(x => { x.rules.splice(k, 1); })), { class: 'danger' }))]))),
        t('No rules yet: every new connection from this interface is blocked.')));
    }),
    // The floating tab tells of all, an interface of what holds for it.
    autoPanel(t('Automatic rules'), t('Made by the functions that are turned on, named on each line. They cannot be edited or deleted: turn the function off and its rules go.'),
      a => a.where !== 'redirect' && (at.floating || !a.interfaces.length || a.interfaces.includes(at.id) || at.group && at.members.some(m => a.interfaces.includes(m))))];
}

let natTab = 'forwards';
function natPage() {
  const tabs = [['forwards', t('Port forwarding')], ['one', 'NAT 1:1'], ['outbound', t('Outbound NAT')]];
  const pick = k => { natTab = k; render(); };
  const [top, ...rest] = natTab === 'one' ? oneToOneTab() : natTab === 'outbound' ? outboundTab() : [...nat(), autoPanel(t('Automatic redirects'), t('Made by the functions that are turned on. They cannot be edited or deleted: turn the function off and they go.'), a => a.where === 'redirect')];
  top.classList.add('sub'); // the tab already names it
  return [head('NAT'), tabBar(tabs, natTab, pick), top, ...rest];
}

const editNAT = f => edit(x => { x.nat = { ...x.nat }; x.nat.one_to_one = [...(x.nat.one_to_one || [])]; x.nat.rules = [...(x.nat.rules || [])]; f(x.nat, x); });
const wanOpts = () => shown().filter(i => i.type === 'wan').map(i => [i.id, i.name]);
// Where an outbound NAT rule can lead: every WAN, and any other port AiSense manages.
const natOpts = () => shown().filter(i => i.type !== 'mgmt' && i.mode !== 'external').map(i => [i.id, i.name]);
// The addresses of a WAN that can be given away: its virtual IPs, and its own when fixed.
const wanAddresses = own => [
  ...(S.config.virtual_ips || []).filter(v => !v.address.includes(':')).map(v => [v.interface, v.address.split('/')[0]]),
  ...(own ? S.config.interfaces.filter(i => i.mode === 'static' && i.address).map(i => [i.id, i.address.split('/')[0]]) : []),
].filter(([i]) => wanOpts().some(([k]) => k === i)).map(([i, a]) => [a, a + ' (' + wanOpts().find(([k]) => k === i)[1] + ')']);
const rowTools = (r, change, remove, open) => h('span', { class: 'row tools' }, tool('on', r.enabled ? t('Off') : t('On'), () => act(() => editNAT(change))), tool('edit', t('Edit'), open), tool('del', t('Delete'), () => act(() => editNAT(remove)), { class: 'danger' }));

function oneToOneTab() {
  leasesFor('nat');
  const list = S.config.nat?.one_to_one || [];
  const open = (o, k) => dialog(o ? t('Edit 1:1 NAT') : t('Add 1:1 NAT'), [
    ['interface', 'Interface', 'select', wanOpts(), t('The WAN the outside address belongs to.')], ['external', t('Outside address'), 'select', wanAddresses(true), t('A virtual IP or the fixed address of the WAN. Add addresses under Virtual IP.')],
    ['internal', t('Machine inside'), 'pick', { groups: [[t('Machines with an IP'), machines()]], other: t('Enter another IP…'), hint: '192.168.1.10' }, t('The one machine that gets this address. Give it a fixed IP so that it does not move.')],
    ['reflection', 'NAT reflection', 'check', undefined, t('Machines inside can use the outside address too.')], ['description', t('Description'), 'text', ''], ['enabled', t('On'), 'check'],
  ], o || { interface: wanOpts()[0]?.[0], external: wanAddresses(true)[0]?.[0] || '', internal: '', enabled: true },
  v => editNAT(n => { const r = { id: o ? o.id : newID(), ...v }; if (o) n.one_to_one[k] = r; else n.one_to_one.push(r); }));
  return [head('NAT 1:1', t('One machine inside gets an outside address of its own, in both directions. Nothing is opened by this: add a rule on the WAN interface to the machine for what may come in.'), btn(t('Add 1:1 NAT'), () => open(), 'primary')),
    h('div', { class: 'panel' }, table(['Interface', t('Outside address'), t('Machine inside'), t('Description'), ''], list.map((o, k) => h('tr', { class: o.enabled ? '' : 'off' },
      td(ifName(o.interface)), td(o.external, 'mono'), td(named(placeName(o.internal), o.internal)), td([o.description, o.reflection ? h('div', { class: 'dim' }, 'NAT reflection') : null]),
      td(rowTools(o, n => { n.one_to_one[k] = { ...o, enabled: !o.enabled }; }, n => n.one_to_one.splice(k, 1), () => open(o, k))))), t('No address is mapped yet.')))];
}

function outboundTab() {
  const nat = S.config.nat || {}, mode = nat.outbound || '', list = nat.rules || [];
  const open = (o, k) => dialog(o ? t('Edit outbound rule') : t('Add outbound rule'), [
    ['interface', t('Leaving through'), 'select', natOpts()], ['src', t('From'), 'pick', placePick], ['dst', t('To'), 'pick', placePick],
    ['to', t('Translate to'), 'select', [['', t('Address of the interface')], ...wanAddresses(false)]], ['no_nat', t('Do not translate'), 'check'],
    ['description', t('Description'), 'text', ''], ['enabled', t('On'), 'check'],
  ], o || { interface: wanOpts()[0]?.[0], src: 'lan:net', dst: 'any', to: '', enabled: true },
  v => editNAT(n => { const r = { id: o ? o.id : newID(), ...v, to: v.no_nat ? '' : v.to }; if (o) n.rules[k] = r; else n.rules.push(r); }));
  const setMode = m => act(() => editNAT((n, x) => {
    n.outbound = m;
    // Start from what automatic translation does, so nothing loses the Internet.
    if (m === 'manual' && !n.rules.length) for (const w of x.interfaces.filter(i => i.type === 'wan' && !i.disabled)) for (const i of x.interfaces.filter(i => i.type !== 'wan' && !i.disabled)) n.rules.push({ id: newID(), enabled: true, interface: w.id, src: i.id + ':net', dst: 'any', description: i.name });
  }), t('Saved. Press Apply to put it into effect.'));
  // All four choices in sight, each saying what it does; nothing changes before Save.
  const radios = [['', t('Automatic'), t('Every network behind this machine goes out with the address of the WAN. No rules to write; right for almost everyone.')],
    ['hybrid', t('Hybrid'), t('Your own rules below are checked first; everything else is translated automatically.')],
    ['manual', t('Manual'), t('Only your own rules below. On choosing it, rules that do what Automatic did are made for you. A network without a rule has no Internet.')],
    ['off', t('No translation'), t('No address is translated at all. Only for networks whose addresses the provider or another router already sends here.')]]
    .map(([v, name, about]) => h('label', { class: 'choice' }, h('input', { type: 'radio', name: 'outbound', value: v, checked: v === mode }), h('b', {}, name), h('span', { class: 'dim' }, about)));
  const save = h('form', { class: 'page-form', oninput: e => e.currentTarget.classList.add('dirty'), onsubmit: e => {
    e.preventDefault();
    const m = new FormData(e.currentTarget).get('outbound');
    e.currentTarget.classList.remove('dirty');
    if (m !== mode) setMode(m);
  } }, h('section', { class: 'panel' }, h('h3', {}, t('Mode')), h('div', { class: 'choices' }, radios),
    mode === 'off' || mode === 'manual' ? h('p', { class: 'gap' }, badge('warn', t('Attention')), ' ', t('Machines that no rule translates cannot reach the Internet.')) : null,
    h('div', { class: 'row' }, h('button', { class: 'primary' }, icon('save'), t('Save')))));
  const automatic = mode === '' || mode === 'hybrid' ? h('section', { class: 'panel' }, h('h3', {}, t('Automatic rules')), table([t('Leaving through'), t('From'), t('To'), t('Translate to')],
    S.config.interfaces.filter(i => i.type === 'wan' && !i.disabled).map(w => h('tr', {}, td(w.name), td(t('Every network')), td(t('Any place')), td(t('Address of the interface')))), t('There is no WAN.'))) : null;
  return [head(t('Outbound NAT'), t('How connections leaving through a WAN are translated. Automatic is right for almost everyone.'), mode === 'hybrid' || mode === 'manual' ? btn(t('Add outbound rule'), () => open(), 'primary') : null),
    save,
    mode === 'hybrid' || mode === 'manual' ? h('section', { class: 'panel' }, h('h3', {}, t('Your rules')), table([t('Leaving through'), t('From'), t('To'), t('Translate to'), t('Description'), ''], list.map((o, k) => h('tr', { class: o.enabled ? '' : 'off' },
      td(ifName(o.interface)), td(named(placeName(o.src), o.src)), td(named(placeName(o.dst), o.dst)), td(o.no_nat ? t('Do not translate') : o.to || t('Address of the interface')), td(o.description),
      td(rowTools(o, n => { n.rules[k] = { ...o, enabled: !o.enabled }; }, n => n.rules.splice(k, 1), () => open(o, k))))), t('No own rule yet.'))) : null, automatic];
}

function nat() {
  leasesFor('nat');
  const c = S.config;
  const open = (p, k) => dialog(p ? t('Edit port NAT') : t('Add port NAT'), [
    ['interface', 'Interface', 'select', ifaceOpts(), t('Where outside connections arrive, normally WAN.')], ['proto', t('Protocol'), 'select', protoOpts.slice(1, 4), t('Use what the service needs: web is TCP, many games and VPNs are UDP.')],
    ['src', t('Who may come in'), 'pick', placePick, t('Any place means the whole Internet. If only a few addresses need it, choose them here: much safer.')], ['port', t('Port opened to the outside'), 'pick', { groups: [[t('Common services'), single]], other: t('Enter another port…'), hint: t('8080 or 8000-8100') }, t('The port people outside connect to, at the address of your WAN.')],
    ['target', t('Send to machine'), 'pick', { groups: [[t('Machines with an IP'), machines()]], other: t('Enter another IP…'), hint: '192.168.1.10' }, t('The machine that runs the service. Give it a fixed IP under DHCP, or this stops working when its address changes.')], ['target_port', t('Port on that machine'), 'pick', { groups: [['', [['', t('Same as the outside port')]]], [t('Common services'), single]], other: t('Enter another port…'), hint: '8080' }, t('Only needed when the service listens on a different port than the one opened outside.')],
    ...((S.config.virtual_ips || []).length ? [['to', t('On address'), 'select', [['', t('Every address of the interface')], ...S.config.virtual_ips.filter(v => !v.address.includes(':')).map(v => [v.address.split('/')[0], v.address.split('/')[0] + ' (' + (S.config.interfaces.find(i => i.id === v.interface)?.name || v.interface) + ')'])], t('Choose a virtual IP to forward only what comes to it.')]] : []),
    ['reflection', 'NAT reflection', 'check', undefined, t('Machines inside can use the outside address too.')], ...capFields(), ['description', t('Description'), 'text', '', t('A note for yourself, for example the name of the service.')], ['enabled', t('On'), 'check', undefined, t('Turn off to close the port without deleting this entry.')],
  ], p ? { ...p, ...capValues(p) } : { ...capValues(), interface: 'wan', proto: 'tcp', src: 'any', port: '443', target_port: '', enabled: true },
  v => edit(x => { const n = { id: p ? p.id : newID(), ...v, ...capNumbers(v) }; if (p) x.port_forwards[k] = n; else x.port_forwards.push(n); }));
  return [head(t('Port forwarding'), t('Port forwarding: make a LAN service reachable from outside. The path to the target machine opens automatically. Internet access for LAN machines is already handled by automatic NAT.'), btn(t('Add port NAT'), () => open(), 'primary')),
    h('div', { class: 'panel' }, table([t('Coming in from'), t('Protocol'), t('Who may come in'), t('Outside port'), t('Sent to'), t('Description'), ''], c.port_forwards.map((p, k) => h('tr', { class: p.enabled ? '' : 'off' },
      td(ifName(p.interface)), td(protoName(p.proto)), td(named(placeName(p.src), p.src)), td(p.port, 'mono'), td([named(placeName(p.target), p.target), p.target_port ? h('span', {}, ' ' + t('port {0}', p.target_port)) : '']), td([p.description, p.reflection ? h('div', { class: 'dim' }, 'NAT reflection') : null]),
      td(h('span', { class: 'row tools' }, tool('on', p.enabled ? t('Off') : t('On'), () => act(() => edit(x => { x.port_forwards[k].enabled = !p.enabled; }))), tool('edit', t('Edit'), () => open(p, k)), tool('del', t('Delete'), () => act(() => edit(x => { x.port_forwards.splice(k, 1); })), { class: 'danger' }))))), t('No port is open yet.')))];
}

function aliases() {
  const c = S.config;
  const open = (a, k) => dialog(a ? t('Edit alias') : t('Add alias'), [
    ['name', t('Name'), 'text', 'WebServers', t('Letters, digits and _ only. Rules show it as @name.')], ['type', t('Type'), 'select', [['address', t('Address')], ['port', t('Port')]], t('Address groups go in the source and destination of a rule, port groups in its port.')],
    ['description', t('Description'), 'text', '', t('What this group is for.')], ['values', t('Values, one per line'), 'lines', undefined, t('Addresses: 192.168.1.10, a network such as 10.0.0.0/8, or a name such as example.com, which is looked up again every few minutes. Ports: 443 or a range such as 8000-8100. Changing the group changes every rule that uses it.')],
  ], a || { type: 'address', values: [] }, v => edit(x => { v.values = v.values.flatMap(l => l.split(/[\s,;]+/)).filter(Boolean); if (a) x.aliases[k] = v; else x.aliases.push(v); }));
  return [head('Alias', t('Groups of addresses or ports to reuse in rules.'), btn(t('Add alias'), () => open(), 'primary')),
    h('div', { class: 'panel' }, table([t('Name'), t('Type'), t('Values'), t('Description'), ''], c.aliases.map((a, k) => h('tr', {}, td('@' + a.name, 'mono'), td(a.type === 'port' ? t('Port') : t('Address')),
      td(a.values.slice(0, 8).join(', ') + (a.values.length > 8 ? ' ' + t('and {0} more', a.values.length - 8) : ''), 'mono'), td(a.description),
      td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => open(a, k)), tool('del', t('Delete'), () => act(() => edit(x => { x.aliases.splice(k, 1); })), { class: 'danger' }))))), t('No aliases yet.')))];
}

const ifaceModes = [['static', t('Static')], ['dhcp', 'DHCP'], ['pppoe', 'PPPoE'], ['external', t('Not managed')]];
const modesOf = i => ifaceModes.filter(m => m[0] !== 'pppoe' || i.type === 'wan');
const mssOpts = [['', t('Automatic (recommended)')], ['1452', t('1452: PPPoE line')], ['1400', t('1400: through a VPN or tunnel')], ['1360', t('1360: 4G/5G or several tunnels')]];
const lanMACs = () => leases.filter(l => l.mac).map(l => [l.mac, `${l.mac}, ${machine(l)}`]);
const ifaceTitle = i => h('span', {}, h('span', { class: 'dim' }, 'Interfaces / '), i.name, h('span', { class: 'dim' }, ` (${devName(i.device)})`));
// Every interface has the same page; only what cannot apply to it is left out.
function ifacePage(id) {
  const k = S.config.interfaces.findIndex(i => i.id === id), i = S.config.interfaces[k];
  if (!i) return assignPage();
  const box = h('div', {}, t('Loading…'));
  const v6 = i.ipv6 || {};
  const modes6 = [['', t('None')], ...(i.type === 'lan' ? [] : [['dhcp', 'DHCPv6'], ['slaac', 'SLAAC']]), ['static', t('Static IPv6')], ...(i.type === 'lan' ? [['track', t('Track WAN (automatic)')]] : [])];
  const usable6 = { mode6: v => v.mode !== 'external', static6: v => v.mode6 === 'static', address6: v => v.mode6 === 'static', gateway6: v => v.mode6 === 'static' && i.type === 'wan',
    client6: v => v.mode6 === 'dhcp' && i.type === 'wan', prefix_size: () => true, prefix_only: () => true, hint6: () => true, now6: () => true, parent6: () => true, track6: v => v.mode6 === 'track', subnet: () => true, share6: v => i.type === 'wan' && !!v.mode6, nat6: () => true };
  const usable = (f, v) => usable6[f] ? (f === 'mode6' || usable6.mode6(v)) && usable6[f](v) : f === 'static' || f === 'address' ? v.mode === 'static' : f === 'gateway' ? i.type === 'wan'
    : ['pppoe', 'user', 'password', 'service', 'retry'].includes(f) ? v.mode === 'pppoe' : f === 'ppp_mtu' ? v.mode === 'pppoe' : f === 'mtu' ? ['dhcp', 'static'].includes(v.mode) : f === 'clone_mac' ? v.mode !== 'external' : true;
  const pppMTU = i.pppoe?.mtu && i.pppoe.mtu !== 1492 ? String(i.pppoe.mtu) : '';
  // Choosing how a port that is off gets its address means it is to be used.
  const wake = form => {
    if (i.disabled) form.addEventListener('change', e => {
      const s = e.target;
      if (s.tagName === 'SELECT' && s.value !== 'external' && [...s.options].some(o => o.value === 'external')) form.querySelector('input[type=checkbox]').checked = true;
    });
    return form;
  };
  const draw = () => box.replaceChildren(wake(settingsForm([
    ['general', t('General configuration'), [
      ['enabled', t('Enable'), 'check', t('Enable interface'), t('When off, the settings are kept but the interface has no address and nothing gets in or out.')],
      ['name', t('Description'), 'text', i.id.toUpperCase(), t('A name for this interface, shown in the menu and in rules.')],
      ['mode', t('IPv4 configuration type'), 'select', modesOf(i), i.type === 'wan' ? t('How this interface gets its address. DHCP: the provider\'s modem or router gives one automatically. PPPoE: you sign in with an account from the provider. Static: the provider gave you a fixed address to type in.') : t('A LAN normally has a static address, which its machines use as their gateway.')],
      ['mode6', t('IPv6 configuration type'), 'select', modes6, i.type === 'wan' ? t('DHCPv6: right for most providers. Asks for an address and for a prefix, which is a block of addresses for your LANs. SLAAC: takes an address from what the router in front announces, but gets no prefix for the LANs. Static: the provider gave you fixed addresses. Works with PPPoE as well.')
        : i.type === 'lan' ? t('Track WAN: this LAN gets a part of the prefix that the provider gives to WAN, and follows it when it changes. Static: you type in the address, for example a private one that starts with fd. How machines get theirs is set under [Services, Router Advertisement](#ra).') : t('Only for reaching this firewall. It never becomes the way to the Internet.')],
      ['clone_mac', t('MAC address'), 'pick', { groups: [['', [['', t('Original ({0})', i.mac || devName(i.device))]]], ...(i.type === 'wan' ? [[t('Copy from a LAN machine'), lanMACs()]] : [])], other: t('Enter another MAC address…'), hint: '00:11:22:33:44:55' }, t('The hardware address the network sees. Normally keep the original. Change it when the provider only accepts a registered device, such as your old router: enter that router\'s MAC here.')],
      ['mtu', 'MTU', 'pick', { groups: [['', [['', t('Automatic: 1500 (recommended)')], ['1492', '1492'], ['1480', '1480'], ['9000', t('9000 (jumbo frames)')]]]], other: t('Enter another value…'), hint: '1500' }, t('The largest packet this interface sends, in bytes. 1500 is the standard of nearly every network. Choose less only if your provider says so. 9000 is for storage networks where every device supports it.')],
      ['ppp_mtu', 'MTU', 'pick', { groups: [['', [['', t('Automatic: 1492 (recommended, most providers)')], ['1500', t('1500 (only some providers)')], ['1480', '1480'], ['1460', '1460']]]], other: t('Enter another value…'), hint: '1492' }, t('The largest packet, in bytes. PPPoE uses 8 bytes of each 1500-byte frame, so 1492 is right for most providers. 1500 works only if both the provider and your network card support larger frames; if the provider does not, AiSense goes back to 1492 by itself.')],
      ['mss', 'MSS', 'pick', { groups: [['', mssOpts]], other: t('Enter another value…'), hint: '1400' }, t('The largest piece of data in one TCP packet, normally MTU minus 40. Leave it automatic. Lower it, for example to 1400, when some web pages never finish loading although others work. Enter the final value: unlike pfSense, AiSense does not subtract 40 from it. IPv6 uses 20 less.')]]],
    ['static', t('Static IPv4 configuration'), [
      ['address', t('IPv4 address'), 'cidr', '192.168.1.1', t('The address of this firewall on this network, and the size of the network. /24 fits most: 254 machines.')],
      ['gateway', t('IPv4 upstream gateway'), 'text', '203.0.113.1', t('The provider\'s router. Your provider gives you this address.')]]],
    ['static6', t('Static IPv6 configuration'), [
      ['address6', t('IPv6 address'), 'text', '2001:db8:1::1/64', t('The address and the size of the network. A LAN always uses /64.')],
      ['gateway6', t('IPv6 upstream gateway'), 'text', 'fe80::1', t('The provider\'s router. It often starts with fe80.')]]],
    ['client6', t('IPv6: DHCPv6 client'), [
      ['prefix_size', t('IPv6 prefix size to ask for'), 'select', [48, 52, 56, 59, 60, 62, 63, 64].map(n => [String(n), n === 56 ? t('/56 (recommended): 256 networks') : n === 64 ? t('/64: 1 network') : t('/{0}: {1} networks', n, 2 ** (64 - n))]), t('How many networks you would like behind this firewall; each LAN needs one. This is a wish: the provider decides. If nothing arrives, choose the size the provider names.')],
      ['prefix_only', t('Only an IPv6 prefix'), 'check', t('Do not ask for an address for WAN itself'), t('Some providers give only a prefix and refuse a request for both. Leave off unless WAN gets nothing.')],
      ['hint6', t('Send IPv6 prefix hint'), 'check', t('Tell the provider which prefix size is wanted'), t('Leave on. Turn off only when the provider refuses requests that name a size; it then decides alone.')],
      ['now6', t('Do not wait for a router advertisement'), 'check', t('Ask for IPv6 right away'), t('Leave on. Off: AiSense asks only after the router of the provider has announced itself, and gets nothing if it never does.')]]],
    ['track6', t('IPv6 from WAN (Track IPv6 Interface)'), [
      multiWAN() ? ['parent6', t('IPv6 interface'), 'select', wansOf(S.config).map(w => [w.id, w.name]), t('The WAN whose provider gives the addresses. This LAN takes one network of the block (prefix) that WAN gets. When another WAN takes over, IPv6 goes on behind the address of that one.')]
        : ['parent6', t('IPv6 interface'), 'note', '', t('WAN. The provider gives WAN a block of IPv6 addresses (a prefix), and this LAN takes one network of it.')],
      ['subnet', t('IPv6 prefix ID'), 'pick', { groups: [['', [['', t('Automatic (recommended)')], ...Array.from({ length: Math.min(16, 2 ** (64 - (S.config.interfaces.find(x => x.id === (v6.from || 'wan'))?.ipv6?.prefix_size || 56))) }, (_, n) => [n.toString(16), t('{0}: network number {1}', n.toString(16), n + 1)])]]], other: t('Enter another value…'), hint: '1f' }, t('Which network of the block this LAN uses. Automatic is right for nearly everyone. Choose one yourself only if the addresses of this LAN must keep the same number; two LANs cannot share it. Own values are hexadecimal.')]]],
    ['share6', t('IPv6 without a prefix (NAT66)'), [
      ['nat6', t('Share the IPv6 address of WAN'), 'check', t('Hide private IPv6 addresses behind the address of WAN (NAT66)'), t('Only for when the router in front gives no prefix. Give the LAN a static address that starts with fd, for example fd12:3456:789a:1::1/64. Its machines can then reach the IPv6 Internet, but cannot be reached from it, and most programs will still prefer IPv4. With a real prefix leave this off. Ping does not change noticeably.')]]],
    ...(i.type === 'wan' ? [['pppoe', t('PPPoE configuration'), [
      ['user', t('User name'), 'text', '', t('From your provider, often in the form name@provider.')],
      ['password', t('Password'), 'password', saved('pppoe:' + i.id) ? kept : '', t('It is stored encrypted and never shown again.')],
      ['service', t('Service name'), 'text', '', t('Leave empty unless your provider asks for it.')],
      ['retry', t('Connect again after'), 'pick', { groups: [['', [5, 10, 30, 60, 300].map(n => [String(n), n < 60 ? t('{0} seconds', n) : n === 60 ? t('1 minute') : t('{0} minutes', n / 60)])]], other: t('Enter another value…'), hint: '20' }, t('When the connection drops or the login is refused, AiSense waits this many seconds and tries again, for as long as it takes. 5 seconds fits most providers. Choose more if yours locks the account after many attempts.')]]]] : []),
    ['reserved', t('Reserved networks'), [
      ['block_private', t('Block private networks'), 'check', t('Block traffic from private and loopback addresses'), t('Blocks new connections from 10/8, 172.16/12, 192.168/16, 100.64/10, 169.254/16, 127/8 and fc00::/7. These never come from the Internet, so turn this on for WAN. Turn it off if WAN is inside another private network whose machines must reach a service here. Leave it off for a LAN: its own machines use these addresses.')],
      ['block_bogons', t('Block bogon networks'), 'check', t('Block sources that do not exist on the Internet'), t('Bogons are addresses kept for documentation, tests or no use at all, so real traffic never comes from them. Use it on WAN only; on a LAN it can block needed traffic.')]]],
  ], { ...i, enabled: !i.disabled, user: i.pppoe?.user, service: i.pppoe?.service, retry: String(i.pppoe?.retry || 5), mtu: i.mtu ? String(i.mtu) : '', ppp_mtu: pppMTU, mss: i.mss ? String(i.mss) : '', clone_mac: i.clone_mac || '',
    mode6: v6.mode || '', address6: v6.address || '', gateway6: v6.gateway || '', prefix_size: String(v6.prefix_size || 56), prefix_only: v6.prefix_only, hint6: !v6.no_hint, now6: !v6.wait_ra, subnet: v6.subnet || '', parent6: v6.from || 'wan', nat6: v6.nat },
  v => {
    const stale = i.type !== 'wan' && v.mode === 'static' && leftOut(i.address, v.address);
    if (stale && !confirm(t('The administering addresses ({0}) have none in the new network {1}. After Apply, machines there cannot open SSH or this page. Add the new network under General settings first. Save anyway?', stale, v.address))) throw new Error(t('Nothing was changed.'));
    return edit(x => {
    const n = x.interfaces[k], ppp = v.mode === 'pppoe';
    Object.assign(n, { disabled: !v.enabled, name: v.name, mode: v.mode, address: v.mode === 'static' ? v.address : '', gateway: v.mode === 'static' && i.type === 'wan' ? v.gateway : '', block_private: v.block_private, block_bogons: v.block_bogons,
      mss: Number(v.mss) || 0, mtu: ppp || v.mode === 'external' ? 0 : Number(v.mtu) || 0, clone_mac: v.mode === 'external' ? '' : v.clone_mac });
    if (n.dhcp && n.address) n.dhcp = moveDHCP(n.dhcp, i.address, n.address);
    if (ppp) n.pppoe = { ...i.pppoe, user: v.user, password: v.password, service: v.service, mtu: Number(v.ppp_mtu) || 0, retry: Number(v.retry) || 0 };
    const m = v.mode === 'external' ? '' : v.mode6, old = m && i.type === 'lan' ? v6 : {};
    // A LAN that gets IPv6 for the first time serves it, or its machines would see nothing of it.
    n.ipv6 = !m ? {} : { mode: m, ...(m === 'static' && { address: v.address6, gateway: i.type === 'wan' ? v.gateway6 : '' }), ...(m === 'dhcp' && i.type === 'wan' && { prefix_size: +v.prefix_size, prefix_only: v.prefix_only, no_hint: !v.hint6, wait_ra: !v.now6 }), ...(m === 'track' && { subnet: v.subnet.toLowerCase() }), ...(i.type === 'lan' && { from: m === 'track' && v.parent6 !== 'wan' && v.parent6 || '' }),
      ...(i.type === 'wan' && { nat: v.nat6 }), ...(i.type === 'lan' && { ra: old.mode ? old.ra : { mode: !relayed6(S.config, i.id) ? 'stateless' : m === 'track' ? 'assisted' : 'managed' }, server: old.server, start: old.start, end: old.end, lease: old.lease }) };
  }); }, usable, t('Saved to the draft. Press Apply to put it into effect.'))));
  loadLeases().catch(() => {}).then(draw); // their machines are offered in the MAC list
  return [head(ifaceTitle(i), i.type === 'wan' ? t('Connection to the Internet') : i.type === 'mgmt' ? t('Management network: its devices may sign in to this firewall') : t('Local network')), modulePanel(i.id), box];
}
// What the SFP module of an interface measures, read again every 5 seconds
// while its page shows. The panel stays hidden when there is no module.
// Named values, as the blocks of the status page or the facts of a panel show them.
const facts = (pairs, rows) => { const l = rows.filter(([, v]) => v); return pairs
  ? h('dl', { class: 'pairs' }, l.flatMap(([k, v]) => [h('dt', {}, k), h('dd', {}, v)]))
  : h('dl', { class: 'facts' }, l.map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v)))); };
function modulePanel(id, inside) {
  const el = h(inside ? 'div' : 'section', { class: inside ? 'module' : 'panel', hidden: true });
  const n = (v, unit) => v === undefined ? '' : `${v.toLocaleString(locale, { maximumFractionDigits: 2 })} ${unit}`;
  const load = () => api('GET', 'module?interface=' + encodeURIComponent(id), undefined, true).then(m => {
    el.hidden = !m;
    if (m) el.replaceChildren(h(inside ? 'h4' : 'h3', {}, t('Optical module')), facts(inside, [[t('Model'), [m.vendor, m.part].filter(Boolean).join(' ')], [t('Temperature'), n(m.temp, '°C')], [t('Sent light'), n(m.tx_dbm, 'dBm')], [t('Received light'), n(m.rx_dbm, 'dBm')], [t('Voltage'), n(m.voltage, 'V')]]),
      ...(m.alarms ? [notice(t('The module reports a limit passed: {0}', m.alarms.join(', ')))] : []));
    if (m && el.isConnected) setTimeout(() => el.isConnected && load(), 5000);
  }, () => {});
  load();
  return el;
}
// Which card is WAN, LAN and so on, like pfSense's Interface Assignments.
// What an interface can sit on: a card (by MAC), a VLAN or a bridge (by ID).
let assignTab = 'assign';
const low = m => (m || '').toLowerCase();
const ifName = id => S.config.interfaces.find(i => i.id === id)?.name || id;
const portOf = i => i.port || low(i.mac);
const setPort = (i, p) => { if (p.includes(':')) { i.mac = p; delete i.port; if (low(i.clone_mac) === p) i.clone_mac = ''; } else { i.port = p; i.mac = ''; } };
const onPort = (c, p) => c.interfaces.find(i => portOf(i) === p);
// The bridge or LAGG a port is part of.
const bridgeOf = (c, p) => [...(c.bridges || []), ...(c.laggs || [])].find(b => b.members.some(m => low(m) === p));
const nextID = (prefix, from, list) => { let n = from; while ((list || []).some(x => x.id === prefix + n)) n++; return prefix + n; };
const usesIface = (r, id) => r.interface === id || [r.src, r.dst].some(x => (x || '').startsWith(id + ':'));
const newWAN = (x, name) => { const id = nextID('wan', 2, x.interfaces); return { id, name: name || id.toUpperCase(), device: id, mac: '', type: 'wan', mode: 'dhcp', block_private: true, block_bogons: true }; };
const newLAN = (x, name) => {
  const id = nextID('opt', 1, x.interfaces), taken = b => x.interfaces.some(i => (i.address || '').startsWith(b)) || S.status.interfaces.some(i => i.addresses.some(a => a.startsWith(b)));
  const net = Array.from({ length: 25 }, (_, n) => `192.168.${(n + 1) * 10}.`).find(b => !taken(b));
  return { id, name: name || id.toUpperCase(), device: id, mac: '', type: 'lan', mode: 'static', address: `${net}1/24` };
};
// A phone has no room for the whole hardware address: its end is enough to
// tell cards apart there.
// The machine's own name of a card. Older installations renamed their cards, so
// the pages look the name up: it is the one that helps to find the right socket.
const sysNames = {};
// A VLAN is shown as the port it runs on with its number, such as enp5s0f0.10.
const sysMACs = {};
const devName = d => {
  const c = S?.config, on = c?.interfaces.find(i => i.device === d && i.port), v = on && (c.vlans || []).find(x => x.id === on.port);
  return v ? `${sysMACs[v.card.toLowerCase()] || v.card}.${v.tag}` : sysNames[d] || d;
};
const noteCards = l => { for (const k of l || []) if (k.system) { sysNames[k.name] = k.system; sysMACs[k.mac.toLowerCase()] = k.system; } return l; };
// Asked once after signing in, then the page is drawn again with the names.
let namesAsked = false;
const askNames = () => { if (namesAsked) return; namesAsked = true; api('GET', 'cards', undefined, true).then(l => { noteCards(l); if (S && !typing() && !document.querySelector('dialog')) drawPage(); }, () => { namesAsked = false; }); };
const cardLabel = k => [k.system || k.name, matchMedia('(max-width: 640px)').matches ? '…' + k.mac.slice(-8) : k.mac, k.wifi ? 'Wi-Fi' : '', k.missing ? t('not found') : k.problem ? ts(k.problem) : k.cable ? t('cable connected') : t('no cable, or off')].filter(Boolean).join(' · ');
const cardName = (cards, m) => { const k = cards.find(k => low(k.mac) === low(m)); return k?.system || k?.name || m; };
const portLabel = (cards, p) => {
  const c = S.config, v = (c.vlans || []).find(x => x.id === p), b = (c.bridges || []).find(x => x.id === p), l = (c.laggs || []).find(x => x.id === p), u = (c.tunnels || []).find(x => x.id === p);
  if (u) return t('{0} tunnel to {1}', u.kind.toUpperCase(), u.remote) + (u.description ? ` · ${u.description}` : '');
  const note = x => x.description ? ` · ${x.description}` : '';
  if (v) return t('VLAN {0} on {1}', v.tag, cardName(cards, v.card)) + note(v);
  if (b) return t('{0} of {1}', b.id, b.members.map(m => portLabel(cards, m)).join(' + ')) + note(b);
  if (l) return t('{0} of {1}', l.id, l.members.map(m => portLabel(cards, m)).join(' + ')) + note(l);
  return m1(cards, p);
};
const m1 = (cards, p) => cardName(cards, p);

function assignPage() {
  const box = h('div', {}, h('section', { class: 'panel' }, h('p', {}, t('Loading…'))));
  const tabs = [['assign', t('Interface assignments'), assignTable], ['groups', t('Interface groups'), groupsTab], ['wireless', t('Wireless'), wirelessTab], ['vlans', 'VLANs', vlansTab], ['ppps', 'PPPs', pppsTab], ['bridges', 'Bridges', bridgesTab], ['laggs', 'LAGGs', laggsTab], ['tunnels', 'GREs / GIFs', tunnelsTab]];
  const pick = k => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; assignTab = k; drawPage(); };
  const draw = cards => {
    const all = [...cards]; // a card that is not in the machine now still has to be shown
    const need = [...S.config.interfaces.filter(i => i.mac).map(i => [i.device, i.mac]), ...(S.config.cards || []).map(k => [k.device, k.mac])];
    for (const [name, mac] of need) if (!all.some(k => low(k.mac) === low(mac))) all.push({ name, mac, missing: cards.length > 0 });
    box.replaceChildren(...[tabs.find(([k]) => k === assignTab)[2](all)].flat().filter(Boolean));
  };
  api('GET', 'cards').then(draw, e => { draw([]); toast(e.message); });
  return [head(t('Interface assignments'), t('Decides which network port is WAN, LAN and so on, and builds ports from cards. A change is undone unless you confirm it after Apply.')),
    tabBar(tabs, assignTab, pick), box];
}

// One list with Edit, Delete and an Add button below it, as pfSense has them.
const listTab = (about, heads, rows, empty, add, more) => [h('p', { class: 'dim gap' }, about), more, h('section', { class: 'panel' }, table([...heads, ''], rows, empty),
  h('div', { class: 'row end' }, add ? h('button', { type: 'button', class: 'primary', onclick: add }, icon('add'), h('span', {}, t('Add'))) : null))];
const tools = (edit, del) => td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), edit), tool('del', t('Delete'), del, { class: 'danger' })));
const noteField = ['description', t('Description'), 'text', '', t('A note for yourself, shown wherever this can be chosen.')];

// The port of the PPPoE account of a WAN: that of the WAN while in use, else the one chosen for it.
const pppPort = (c, all, w) => { const p = w.pppoe?.port; return w.mode !== 'pppoe' && p && (all.some(k => low(k.mac) === p) || (c.vlans || []).some(v => v.id === p)) ? p : portOf(w); };
// Removes an interface and everything that refers to it.
const dropIface = (x, id) => {
  const gone = [id], r = x.routing || {}, way = g => x.interfaces.some(i => i.type === 'wan' && i.id === g) || (r.groups || []).some(y => y.id === g);
  for (const g of x.groups || []) { g.members = g.members.filter(m => m !== id); if (!g.members.length) gone.push(g.id); }
  x.groups = (x.groups || []).filter(g => g.members.length); x.interfaces = x.interfaces.filter(y => y.id !== id);
  for (const k of gone) { x.rules = x.rules.filter(y => !usesIface(y, k)); x.port_forwards = x.port_forwards.filter(y => !usesIface(y, k)); x.rules = x.rules.filter(y => !(y.ifaces?.length === 1 && y.ifaces[0] === k)).map(y => y.ifaces ? { ...y, ifaces: y.ifaces.filter(i => i !== k) } : y); if (x.nat) x.nat = { ...x.nat, one_to_one: (x.nat.one_to_one || []).filter(y => y.interface !== k), rules: (x.nat.rules || []).filter(y => !usesIface(y, k)) }; }
  for (const y of [x.relay, x.relay6]) if (y?.interfaces) { y.interfaces = y.interfaces.filter(z => z !== id); if (!y.interfaces.length) y.enabled = false; }
  for (const g of r.groups || []) g.members = g.members.filter(m => m.wan !== id);
  r.groups = (r.groups || []).filter(g => g.members.length); r.static = (r.static || []).filter(y => y.via !== id);
  if (!way(r.default)) r.default = '';
  x.rules = x.rules.filter(y => !y.gateway_strict || way(y.gateway)); for (const y of x.rules) if (y.gateway && !way(y.gateway)) y.gateway = '';
  for (const i of x.interfaces) if (i.ipv6?.from === id) i.ipv6.from = '';
  if (x.guests) { for (const k of ['watch', 'networks']) if (x.guests[k]) x.guests[k] = x.guests[k].filter(y => y !== id); if (x.guests.zone === id) { delete x.guests.zone; delete x.guests.made; } }
};

function assignTable(all) {
  const c = S.config, ports = [...all.map(k => low(k.mac)), ...(c.vlans || []).map(v => v.id), ...(c.bridges || []).map(b => b.id), ...(c.laggs || []).map(l => l.id), ...(c.tunnels || []).map(u => u.id)];
  const cardOf = p => all.find(k => low(k.mac) === p);
  const pport = i => pppPort(c, all, i), cur = i => i.mode === 'pppoe' ? 'pppoe' : portOf(i), port = i => picks[i.id].value === 'pppoe' ? pport(i) : picks[i.id].value;
  const label = (p, i) => p === 'pppoe' ? t('PPPoE {0} on {1}', i.pppoe.user, portLabel(all, pport(i))) : cardOf(p) ? cardLabel(cardOf(p)) : portLabel(all, p);
  const barred = p => cardOf(p)?.problem ? ' ' : bridgeOf(c, p) ? t('in {0}', bridgeOf(c, p).id) : cardOf(p)?.wifi && !(c.wireless || []).some(w => low(w.mac) === p) ? t('set it up under Wireless first') : '';
  const here = c.interfaces.find(i => (S.status.interfaces.find(x => x.id === i.id)?.addresses || []).some(a => a.split('/')[0] === location.hostname.replace(/^\[|\]$/g, '')));
  const err = h('p', { class: 'error', role: 'alert' }), picks = {};
  const mark = () => form.classList.add('dirty');
  // Any port can be chosen, so that two interfaces can trade; saving needs one port each.
  const clash = () => { for (const i of c.interfaces) { const o = c.interfaces.find(x => x !== i && port(x) === port(i)); if (o) return t('{0} and {1} have the same network port ({2}). Choose another port for one of them.', i.name, o.name, portLabel(all, port(i))); } return ''; };
  const show = () => { for (const me of c.interfaces) for (const o of picks[me.id].options) {
    const by = c.interfaces.find(i => i !== me && port(i) === (o.value === 'pppoe' ? pport(me) : o.value)), no = barred(o.value).trim();
    o.textContent = by ? t('{0} · used by {1}', label(o.value, me), by.name) : label(o.value, me) + (no ? ` · ${no}` : '');
  } };
  for (const i of c.interfaces) {
    const s = picks[i.id] = h('select', { 'aria-label': t('Network port for {0}', i.name), onchange: () => { show(); err.textContent = clash(); mark(); } }, [...(i.type === 'wan' && i.pppoe?.user ? ['pppoe'] : []), ...ports].map(p => h('option', { value: p, disabled: !!barred(p) && p !== portOf(i) }, label(p, i))));
    s.value = cur(i);
  }
  show();
  const free = ports.filter(p => !barred(p) && !cardOf(p)?.missing && !onPort(c, p));
  const spare = h('select', { 'aria-label': t('Available network ports') }, free.map(p => h('option', { value: p }, label(p))));
  const used = i => c.rules.filter(r => usesIface(r, i.id)).length + c.port_forwards.filter(r => usesIface(r, i.id)).length;
  const remove = i => {
    const n = used(i);
    if (!confirm(n ? t('Remove {0}? Its settings and the {1} rules that use it are removed too.', i.name, n) : t('Remove {0} and its settings?', i.name))) return;
    act(() => edit(x => dropIface(x, i.id)));
  };
  const add = () => {
    const mgmt = !c.interfaces.some(i => i.type === 'mgmt');
    dialog(t('Add an interface'), [
      ['type', t('Purpose'), 'select', [['lan', t('Local network (LAN)')], ['wan', t('Internet (another WAN)')], ...(mgmt ? [['mgmt', t('Management: this port may sign in to the firewall')]] : [])], t('A new local network has no rules yet, so its machines reach nothing until you add some under Rules. That is how pfSense does it too. Another WAN takes over when the first one fails; share the load or choose the way under System, Routing.')],
      ['name', t('Name'), 'text', 'LAN2', t('For example Guests, Cameras or the name of the second provider.')]], { type: 'lan', name: '' },
      v => edit(x => { const n = v.type === 'mgmt' ? { id: 'mgmt', name: v.name || 'Management', device: 'mgmt0', type: 'mgmt', mode: 'dhcp' } : v.type === 'wan' ? newWAN(x, v.name) : newLAN(x, v.name); setPort(n, spare.value); x.interfaces.push(n); }));
  };
  const form = h('form', { class: 'page-form', onsubmit: async e => {
    e.preventDefault();
    if (clash()) { err.textContent = clash(); return; }
    const moved = c.interfaces.filter(i => picks[i.id].value !== cur(i));
    if (!moved.length) { toast(t('Nothing was changed.')); return; }
    const ppp = moved.find(i => i.mode === 'pppoe'); if (ppp && !confirm(t('{0} then uses DHCP directly on this port. To keep PPPoE and only change its card, edit it on the PPPs tab instead. Continue?', ppp.name))) return;
    if (here && moved.includes(here) && !confirm(t('You are connected through {0}. After Apply you have to reach this page through its new card within 3 minutes and confirm there; otherwise everything goes back to how it was. Continue?', here.name))) return;
    try { await edit(x => { for (const i of x.interfaces) if (picks[i.id].value !== cur(i)) {
      if (picks[i.id].value === 'pppoe') { setPort(i, pport(i)); i.mode = 'pppoe'; i.address = i.gateway = ''; delete i.pppoe.port; continue; }
      if (i.mode === 'pppoe') { i.mode = 'dhcp'; i.pppoe.port = portOf(i); }
      setPort(i, picks[i.id].value);
    } }); form.classList.remove('dirty'); toast(t('Saved to the draft. Press Apply to put it into effect.')); await reload(); }
    catch (x) { err.textContent = x.message; }
  } }, h('div', { class: 'panel' }, table([t('Interface'), t('Network port'), t('Current address'), ''], [...c.interfaces.map(i => h('tr', {},
    td([h('button', { type: 'button', class: 'link', onclick: () => go('iface:' + i.id) }, i.name), h('div', { class: 'dim' }, devName(i.device)), i === here ? h('div', { class: 'dim' }, t('You are connected through this one.')) : null]), td(picks[i.id]),
    td([h('div', {}, i.disabled ? t('Off') : ifaceModes.find(m => m[0] === i.mode)[1]), ...(S.status.interfaces.find(x => x.id === i.id)?.addresses || []).filter(a => !a.startsWith('fe80')).map(a => h('div', { class: 'mono dim' }, a))]),
    td(h('div', { class: 'row nowrap' }, btn(t('Edit'), () => go('iface:' + i.id), 'small'), i.id === 'wan' || i.id === 'lan' ? null : btn(t('Remove'), () => remove(i), 'small'))))),
    h('tr', {}, td(h('b', {}, t('Available network ports'))), td(free.length ? spare : h('span', { class: 'dim' }, t('Every network port of this machine is in use.'))), td(''), td(free.length ? btn(t('Add'), add, 'small') : ''))])), err, h('div', { class: 'row' }, h('button', { class: 'primary' }, icon('save'), t('Save'))));
  return [h('p', { class: 'dim gap' }, t('Settings and rules belong to the interface and move to the new port with it. Two interfaces can trade ports; each port can only be used once, which is checked when you save.')), form];
}

function groupsTab() {
  const list = S.config.groups || [];
  const open = g => dialog(g ? t('Edit group') : t('Add group'), [
    ['name', t('Name'), 'text', t('Inside'), t('Shown on the Rules page, for example Inside or Guests.')],
    ['members', t('Interfaces'), 'checks', ifaceOpts(), t('A rule for the group applies to a connection coming in on any of these. Be careful with WAN: a rule that allows something then allows it from the Internet too.')], noteField],
    g || { name: '', members: [] }, v => edit(x => { x.groups ||= []; if (g) Object.assign(x.groups.find(y => y.id === g.id), v); else x.groups.push({ id: nextID('grp', 1, x.groups), ...v }); }));
  const del = g => {
    const n = S.config.rules.filter(r => usesIface(r, g.id)).length;
    if (confirm(n ? t('Delete group {0} and the {1} rules that use it?', g.name, n) : t('Delete group {0}?', g.name))) act(() => edit(x => { x.groups = x.groups.filter(y => y.id !== g.id); x.rules = x.rules.filter(r => !usesIface(r, g.id)); x.port_forwards = x.port_forwards.filter(r => !usesIface(r, g.id)); if (x.nat?.rules) x.nat.rules = x.nat.rules.filter(r => !usesIface(r, g.id)); }));
  };
  return listTab(t('One rule can apply to several interfaces: put them in a group, then choose the group under Rules. Group rules are checked before the rules of each interface.'),
    [t('Name'), t('Interfaces'), t('Description')], list.map(g => h('tr', {}, td(h('b', {}, g.name)), td(g.members.map(ifName).join(', ')), td(g.description), tools(() => open(g), () => del(g)))), t('No groups yet.'), () => open());
}

// Who uses a new port. Doing it in the same step saves an unusable moment in between.
const useField = (p, what) => ['use', t('Use it for'), 'select', [['', t('Not used yet')], ...S.config.interfaces.filter(i => i.mode !== 'external').map(i => [i.id, i.name])], what];
const place = (x, v, p) => { const o = onPort(x, p), i = x.interfaces.find(y => y.id === v.use); if (i && i !== o) setPort(i, p); };

function vlansTab(all) {
  const c = S.config, list = c.vlans || [], cards = all.filter(k => !k.wifi && !k.problem);
  const open = v => dialog(v ? t('Edit VLAN') : t('Add VLAN'), [
    ['card', t('Network card'), 'select', [...cards.map(k => [low(k.mac), cardLabel(k)]), ...(c.laggs || []).map(l => [l.id, portLabel(all, l.id)])], t('The card whose cable carries the VLAN. It can keep its own role; untagged traffic still belongs to that.')],
    ['tag', t('VLAN number'), 'text', '10', t('1 to 4094. It must be the number your provider or your switch uses, or nothing gets through.')],
    ['priority', t('Priority'), 'select', [['0', t('0: normal (default)')], ['1', t('1: background')], ['2', '2'], ['3', '3'], ['4', t('4: video')], ['5', t('5: voice')], ['6', '6'], ['7', t('7: highest')]], t('The 802.1p mark on everything sent into this VLAN. A switch or the provider may let packets with a higher number go first when the line is full; many ignore it. It does not make the line faster. Leave it at 0 unless your provider names a number, or your own switch uses these marks, for example 5 for telephones.')],
    ...(v && onPort(c, v.id) ? [] : [useField(v?.id, t('For a provider that needs a VLAN choose WAN here. PPPoE and its account then run over the VLAN. For a separate local network leave it at nothing and add an interface on the first tab.'))]), noteField],
    v ? { ...v, card: low(v.card), priority: String(v.priority || 0), use: '' } : { card: low(cards[0]?.mac), tag: '', priority: '0', use: '' },
    ({ use, ...f }) => { if (!/^\d+$/.test(f.tag)) throw new Error(t('The VLAN number must be between 1 and 4094.')); return edit(x => { x.vlans ||= []; const n = { id: v?.id || nextID('vlan', 1, x.vlans), ...f, tag: +f.tag, priority: +f.priority }; if (v) x.vlans[x.vlans.findIndex(y => y.id === v.id)] = n; else x.vlans.push(n); if (use) place(x, { use }, n.id); }); });
  const del = v => {
    const i = onPort(c, v.id), b = bridgeOf(c, v.id), back = i && !onPort(c, low(v.card)) && !bridgeOf(c, low(v.card));
    if (i && !back) { toast(t('{0} still uses it. Remove {0} first, or give it another port on the first tab.', i.name)); return; }
    if (b) { toast(t('{0} still uses it. Take it out there first.', b.id)); return; }
    if (confirm(i ? t('Delete VLAN {0}? {1} then uses the card {2} directly.', v.tag, i.name, v.card.includes(':') ? cardName(all, v.card) : v.card) : t('Delete VLAN {0}?', v.tag))) act(() => edit(x => { if (i) setPort(x.interfaces.find(y => y.id === i.id), low(v.card)); x.vlans = x.vlans.filter(y => y.id !== v.id); }));
  };
  return listTab(t('Several separate networks over one cable, told apart by a number. The switch or the provider at the other end must use the same number.'),
    [t('Network card'), t('VLAN number'), t('Priority'), t('Used by'), t('Description')], list.map(v => h('tr', {}, td(v.card.includes(':') ? cardName(all, v.card) : v.card, 'mono'), td(String(v.tag)), td(v.priority ? String(v.priority) : ''), td(onPort(c, v.id)?.name || bridgeOf(c, v.id)?.id || h('span', { class: 'dim' }, t('Nothing yet'))), td(v.description), tools(() => open(v), () => del(v)))), t('No VLANs yet.'), cards.length ? () => open() : null);
}

const laggModes = () => [['lacp', t('LACP: combined bandwidth, the switch must be set up for it')], ['failover', t('Failover: one cable at a time')], ['loadbalance', t('Load balance: fixed group on the switch')]];
function laggsTab(all) {
  const c = S.config, list = c.laggs || [];
  const open = l => {
    const own = l && onPort(c, l.id);
    const opts = all.filter(k => !k.problem && !k.missing && !k.wifi).map(k => {
      const p = low(k.mac), o = onPort(c, p), other = bridgeOf(c, p);
      const off = o && o.type === 'wan' || other && other.id !== l?.id;
      return [p, cardLabel(k) + (o ? ` · ${t('used by {0}', o.name)}` : off && other ? ` · ${t('in {0}', other.id)}` : ''), off];
    });
    dialog(l ? t('Edit LAGG') : t('Add LAGG'), [
      ['members', t('Ports'), 'checks', opts, t('These cables go to the same switch and count as one link.')],
      ['mode', t('Mode'), 'select', laggModes(), t('LACP and load balance need the switch set up for these ports. Failover works with any switch: pick it when unsure.')],
      ...(own ? [] : [useField(l?.id, t('The interface moves to the LAGG with its address, DHCP and rules. For VLANs over it, choose it on the VLAN tab.'))]), noteField],
      l ? { ...l, members: l.members.map(low), use: '' } : { members: [], use: '', mode: 'lacp' },
      ({ use, ...f }) => {
        const to = use || own?.id, busy = f.members.map(p => onPort(c, p)).find(i => i && i.id !== to);
        if (busy) throw new Error(t('A chosen port is used by {0}. Choose {0} under “{1}”, or another port.', busy.name, t('Use it for')));
        return edit(x => { x.laggs ||= []; const n = { id: l?.id || nextID('lagg', 0, x.laggs), ...f }; if (l) x.laggs[x.laggs.findIndex(y => y.id === l.id)] = n; else x.laggs.push(n); if (use) place(x, { use }, n.id); });
      });
  };
  const del = l => {
    const i = onPort(c, l.id), first = l.members.map(low)[0];
    if ((c.vlans || []).some(v => v.card === l.id) || bridgeOf(c, l.id)) { toast(t('{0} still uses it. Take it out there first.', 'VLAN')); return; }
    if (confirm(i ? t('Delete {0}? {1} then uses only {2}; the other ports are free again.', l.id, i.name, portLabel(all, first)) : t('Delete {0}?', l.id))) act(() => edit(x => { if (i) setPort(x.interfaces.find(y => y.id === i.id), first); x.laggs = x.laggs.filter(y => y.id !== l.id); }));
  };
  return listTab(t('Several cables to one switch as a single link, so that one may fail or to combine their bandwidth.'),
    [t('Name'), t('Mode'), t('Ports'), t('Used by'), t('Description')], list.map(l => h('tr', {}, td(h('b', {}, l.id)), td(laggModes().find(([k]) => k === l.mode)?.[1]), td(l.members.map(m => portLabel(all, m)).join(', '), 'mono'), td(onPort(c, l.id)?.name || h('span', { class: 'dim' }, t('Nothing yet'))), td(l.description), tools(() => open(l), () => del(l)))), t('No LAGG yet.'), () => open());
}

const tunnelKinds = () => [['gre', t('GRE: carries IPv4 and IPv6, can use routing protocols')], ['gif', t('GIF (IP in IP): IPv4 only')]];
function tunnelsTab(all) {
  const c = S.config, list = c.tunnels || [];
  const own = [...c.interfaces.filter(i => !i.disabled && i.mode === 'static' && i.address && !(c.tunnels || []).some(u => u.id === i.port)).map(i => [i.address.split('/')[0], i.address.split('/')[0] + ' (' + i.name + ')']), ...(c.virtual_ips || []).filter(v => !v.address.includes(':')).map(v => [v.address.split('/')[0], v.address.split('/')[0]])];
  const open = u => dialog(u ? t('Edit tunnel') : t('Add tunnel'), [
    ['kind', t('Kind'), 'select', tunnelKinds(), t('Both ends must use the same kind. Neither encrypts: for traffic over the Internet that must stay private, use IPsec or WireGuard.')], ['local', t('This end'), 'select', own, t('A fixed address of this firewall that the other router can reach, usually that of WAN.')],
    ['remote', t('Other end'), 'text', '203.0.113.9', t('The public address of the other router. It needs the same kind of tunnel back to this one.')], noteField],
    u || { kind: 'gre', local: own[0]?.[0] || '', remote: '' },
    f => edit(x => { x.tunnels ||= []; const n = { id: u?.id || nextID('tunnel', 1, x.tunnels), ...f, remote: f.remote.trim() }; if (u) x.tunnels[x.tunnels.findIndex(y => y.id === u.id)] = n; else x.tunnels.push(n); }));
  const del = u => {
    const i = onPort(c, u.id);
    if (i) { toast(t('{0} still uses it. Delete that interface first.', i.name)); return; }
    if (confirm(t('Delete {0}?', u.remote))) act(() => edit(x => { x.tunnels = x.tunnels.filter(y => y.id !== u.id); }));
  };
  return listTab(t('A link to one other router that carries whole networks, without encryption: use a VPN across the Internet when the content is private. After adding it, add an interface for it on the first tab, give that an address such as 10.255.0.1/30, and add a static route and rules.'),
    [t('Kind'), t('This end'), t('Other end'), t('Used by'), t('Description')], list.map(u => h('tr', {}, td(u.kind.toUpperCase()), td(u.local, 'mono'), td(u.remote, 'mono'), td(onPort(c, u.id)?.name || h('span', { class: 'dim' }, t('Nothing yet'))), td(u.description), tools(() => open(u), () => del(u)))), t('No tunnel yet.'), own.length ? () => open() : null);
}

function bridgesTab(all) {
  const c = S.config, list = c.bridges || [];
  const open = b => {
    const own = b && onPort(c, b.id), opts = [...all.filter(k => !k.problem && !k.missing).map(k => low(k.mac)), ...(c.vlans || []).map(v => v.id), ...(b?.members || []).map(low)].filter((p, n, l) => l.indexOf(p) === n).map(p => {
      const o = onPort(c, p), other = bridgeOf(c, p), k = all.find(x => low(x.mac) === p), wifi = k?.wifi && !(c.wireless || []).some(w => low(w.mac) === p);
      const off = o && o.type === 'wan' || other && other.id !== b?.id || wifi;
      return [p, (k ? cardLabel(k) : portLabel(all, p)) + (o ? ` · ${t('used by {0}', o.name)}` : off && other ? ` · ${t('in {0}', other.id)}` : wifi ? ` · ${t('set it up under Wireless first')}` : ''), off];
    });
    dialog(b ? t('Edit bridge') : t('Add bridge'), [
      ['members', t('Ports'), 'checks', opts, t('These work like the ports of one switch: machines on any of them are in the same network. A port that already belongs to a local network can be chosen only together with that network below.')],
      ...(own ? [] : [useField(b?.id, t('The interface moves to the bridge with its address, DHCP and rules. To give LAN more ports: tick its present port and the new ones, and choose LAN here.'))]),
      ['stp', t('Protect against loops (STP)'), 'check', undefined, t('Turn on if two ports may lead to the same switch. Ports then start after some seconds. Leave off otherwise.')], noteField],
      b ? { ...b, members: b.members.map(low), use: '' } : { members: [], use: '', stp: false },
      ({ use, ...f }) => {
        const to = use || own?.id, busy = f.members.map(p => onPort(c, p)).find(i => i && i.id !== to);
        if (busy) throw new Error(t('A chosen port is used by {0}. Choose {0} under “{1}”, or another port.', busy.name, t('Use it for')));
        return edit(x => { x.bridges ||= []; const n = { id: b?.id || nextID('bridge', 0, x.bridges), ...f }; if (b) x.bridges[x.bridges.findIndex(y => y.id === b.id)] = n; else x.bridges.push(n); if (use) place(x, { use }, n.id); });
      });
  };
  const del = b => {
    const i = onPort(c, b.id), first = b.members.map(low).find(m => m.includes(':') && !(c.wireless || []).some(w => low(w.mac) === m)) || b.members[0];
    if (confirm(i ? t('Delete {0}? {1} then uses only {2}; the other ports are free again.', b.id, i.name, portLabel(all, first)) : t('Delete {0}?', b.id))) act(() => edit(x => { if (i) setPort(x.interfaces.find(y => y.id === i.id), first); x.bridges = x.bridges.filter(y => y.id !== b.id); }));
  };
  return listTab(t('Joins several ports into one network, like a switch. Traffic between these ports is not filtered by the firewall.'),
    [t('Name'), t('Ports'), t('Used by'), t('Description')], list.map(b => h('tr', {}, td(h('b', {}, b.id)), td(b.members.map(m => portLabel(all, m)).join(', '), 'mono'), td(onPort(c, b.id)?.name || h('span', { class: 'dim' }, t('Nothing yet'))), td(b.description), tools(() => open(b), () => del(b)))), t('No bridges yet.'), () => open());
}

function pppsTab(all) {
  const c = S.config, wans = wansOf(c), list = wans.filter(w => w.pppoe?.user), modeName = w => ifaceModes.find(m => m[0] === w.mode)[1];
  // Every card is listed; one that is taken says by whom.
  const ports = [...all.filter(k => !k.problem && !k.wifi && !k.missing).map(k => low(k.mac)), ...(c.vlans || []).map(v => v.id), ...(c.laggs || []).map(l => l.id)];
  // On a free card a new account is a new WAN; on the card of a WAN it is for that one.
  const open = me => { const p = me?.pppoe || {}, on = me?.mode === 'pppoe', mine = me && pppPort(c, all, me), l = mine && !ports.includes(mine) ? [mine, ...ports] : ports;
  const portOpt = x => {
    const k = all.find(y => low(y.mac) === x), o = onPort(c, x), b = bridgeOf(c, x), taken = o && o !== me && (me || o.type !== 'wan' || o.pppoe?.user) ? t('used by {0}', o.name) : b ? t('in {0}', b.id) : '';
    return [x, (k ? cardLabel(k) : portLabel(all, x)) + ' · ' + (taken || (o ? t('used by {0}', o.name) : t('free'))), !!taken];
  };
  const opts = l.map(portOpt), can = opts.filter(([, , no]) => !no).map(([x]) => x), first = can.find(x => onPort(c, x)) || can[0]; // most likely it is for the WAN there is
  dialog(me ? t('Edit PPPoE') : t('Add PPPoE'), [
    ['port', t('Network port'), 'select', opts, me ? t('The card with the cable from the provider, or a VLAN on it when the provider needs one (make it on the VLAN tab). To change cards, just choose another one here; the account stays. A card that is in use has to be freed on the first tab before it can be chosen.') : t('The card with the cable from the provider, or a VLAN on it when the provider needs one (make it on the VLAN tab). A free card becomes a new WAN. The card of a WAN gets the account for that WAN; choose PPPoE for it on the first tab afterwards.')],
    ['user', t('PPPoE user name'), 'text', '', t('From your provider.')],
    ['password', t('PPPoE password'), 'password', saved('pppoe:' + me?.id) ? kept : '', t('From your provider. It is stored encrypted.')],
    ['again', t('Password once more'), 'password', saved('pppoe:' + me?.id) ? kept : '', t('Guards against typing errors.')],
    ['service', t('Service name'), 'text', t('Usually empty'), t('Fill in only if the provider tells you to. Empty accepts any service, like the NULL service name of pfSense.')],
    ['description', t('Description'), 'text', '', t('A note for yourself.')],
    [null, t('Reconnecting'), 'title'],
    ['retry', t('Connect again after'), 'pick', { groups: [['', [5, 10, 30, 60, 300].map(n => [String(n), n < 60 ? t('{0} seconds', n) : n === 60 ? t('1 minute') : t('{0} minutes', n / 60)])]], other: t('Enter another value…'), hint: '20' }, t('Seconds to wait after the connection drops or the login is refused. Choose more if your provider locks the account after many attempts.')],
    ['reset', t('Reconnect on schedule'), 'select', [['', t('Never')], ['daily', t('Every day')], ['weekly', t('Every week')], ['monthly', t('Every month')]], t('For providers that cut the connection after a day or so: AiSense then does it itself at a time that suits you. The Internet is away for a few seconds and the IP usually changes.')],
    ['reset_at', t('At'), 'text', '04:00', t('Hours and minutes, for example 04:00. The time of this firewall counts.')],
    ['weekday', t('Day of the week'), 'select', [1, 2, 3, 4, 5, 6, 0].map(d => [String(d), new Intl.DateTimeFormat(lang, { weekday: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, 0, 4 + d)))]), t('The day it happens.')],
    ['monthday', t('Day of the month'), 'select', Array.from({ length: 28 }, (_, n) => [String(n + 1), String(n + 1)]), t('Up to 28, so that every month has it.')],
    [null, t('Advanced'), 'title'],
    ['mtu', 'MTU', 'text', '1492', t('1492 always works. 1500 avoids splitting packets, if the provider supports it; otherwise AiSense uses 1492.')],
    ['force_mtu', t('Force this MTU'), 'check', undefined, t('Uses the MTU above even when the provider says it is too large. If that is true, pages hang or do not load. Turn on only if you know the provider reports it wrongly.')],
    ['mss', 'MSS', 'text', t('Automatic'), t('Largest piece of data per TCP packet. Automatic fits the MTU, which is what tcpmssfix does in pfSense. Enter a smaller number only if some sites do not load.')],
    ['on_demand', t('Connect only when needed'), 'check', undefined, t('For connections paid by time or volume. WAN stays disconnected until a machine sends something; the first page then takes some seconds. While disconnected nobody can reach your VPN or open ports from outside. Leave off for normal fibre connections.')],
    ['idle', t('Hang up after (seconds)'), 'text', '120', t('How long nothing may be sent before it disconnects, from 30 seconds.')]],
    { port: mine || first || '', user: p.user || '', service: p.service || '', mtu: p.mtu || '', description: p.description || '', retry: String(p.retry || 5), reset: p.reset || '', reset_at: p.reset_at || '04:00', weekday: String(p.reset === 'weekly' ? p.reset_day || 0 : 1), monthday: String(p.reset === 'monthly' ? p.reset_day : 1), force_mtu: !!p.force_mtu, mss: me?.mss || '', on_demand: !!p.on_demand, idle: String(p.idle || 120) },
    v => {
      for (const [k, n] of [['mtu', 'MTU'], ['mss', 'MSS'], ['retry', t('Connect again after')], ['idle', t('Hang up after (seconds)')]]) if (v[k] && !/^\d+$/.test(v[k])) throw new Error(t('{0} must be a number.', n));
      if (v.password !== v.again) throw new Error(t('The two passwords are not the same.'));
      if (!v.port) throw new Error(t('Every network port of this machine is in use.'));
      return edit(x => {
        let w = me ? x.interfaces.find(i => i.id === me.id) : onPort(x, v.port), use = on;
        if (!w) { w = newWAN(x); w.mode = 'pppoe'; use = true; x.interfaces.push(w); }
        w.mss = +v.mss || 0; if (use) setPort(w, v.port);
        w.pppoe = { port: use ? '' : v.port, user: v.user, password: v.password, service: v.service, mtu: +v.mtu || 0, retry: +v.retry || 0, description: v.description, force_mtu: v.force_mtu, on_demand: v.on_demand, idle: v.on_demand ? +v.idle : 0,
          reset: v.reset, reset_at: v.reset ? v.reset_at : '', reset_day: v.reset === 'weekly' ? +v.weekday : v.reset === 'monthly' ? +v.monthday : 0 };
      });
    }, (k, v) => k === 'reset_at' ? !!v.reset : k === 'weekday' ? v.reset === 'weekly' : k === 'monthday' ? v.reset === 'monthly' : k === 'idle' ? v.on_demand : true, undefined, { hide: ['reset_at', 'weekday', 'monthday', 'idle'] }); };
  const del = w => {
    const on = w.mode === 'pppoe';
    if (confirm(on ? t('Delete PPPoE? {0} then gets its address by DHCP on the same port.', w.name) : t('Delete the saved PPPoE account? {0} goes on using {1}.', w.name, modeName(w)))) act(() => edit(x => { const n = x.interfaces.find(i => i.id === w.id); if (on) n.mode = 'dhcp'; n.pppoe = {}; }));
  };
  return listTab(t('Connections with a user name and password from the provider. Each belongs to one WAN; there can be several.'),
    [t('Interface'), t('Network port'), t('Account'), t('State'), t('Description')], list.map(w => h('tr', {}, td([h('b', {}, w.name), h('div', { class: 'dim' }, w.id === 'wan' ? 'pppoe0' : 'pppoe' + w.id.slice(3))]), td(portLabel(all, pppPort(c, all, w)), 'mono'), td(w.pppoe.user),
      td(w.mode === 'pppoe' ? badge('pass', t('In use')) : [badge('', t('Saved, not in use')), h('div', { class: 'dim' }, t('{0} uses {1} now. To use this, choose it for {0} on the first tab.', w.name, modeName(w)))]), td(w.pppoe.description),
      tools(() => open(w), () => del(w)))), t('No PPPoE connection yet. WAN uses {0}.', modeName(wans[0])), () => open());
}

const wifiChannels = { 2.4: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13], 5: [36, 40, 44, 48, 149, 153, 157, 161], 6: [5, 21, 37, 53, 69, 85, 101, 117, 133, 149, 165, 181, 197, 213] };
const wifiAbility = r => r ? Object.entries(r.bands).sort((a, b) => a[0] - b[0]).map(([b, g]) => `${b} GHz Wi-Fi ${g}`).join(', ') : '';
const countries = () => {
  const names = new Intl.DisplayNames([lang], { type: 'region', fallback: 'none' }), out = [], A = [...'ABCDEFGHIJKLMNOPQRSTUVWXYZ'];
  for (const a of A) for (const b of A) { const k = a + b, n = ['EU', 'EZ', 'UN', 'XA', 'XB', 'ZZ', 'QO'].includes(k) ? '' : names.of(k); if (n) out.push([k, n]); }
  return out.sort((x, y) => x[1].localeCompare(y[1], lang));
};
function wirelessTab(all) {
  const c = S.config, list = c.wireless || [], radios = all.filter(k => k.wifi && !k.problem && k.radio?.ap !== false), spare = radios.filter(k => !list.some(w => low(w.mac) === low(k.mac)));
  const joined = m => { const b = bridgeOf(c, m); return onPort(c, m) || b && onPort(c, b.id); };
  const open = w => {
    const lans = c.interfaces.filter(i => i.type === 'lan' && i.mode !== 'external' && !i.disabled), placed = w && (onPort(c, low(w.mac)) || bridgeOf(c, low(w.mac)));
    const card = v => all.find(k => low(k.mac) === low(w?.mac || v.mac))?.radio, gen = (v, b) => card(v) ? card(v).bands[b] || 0 : 6;
    const first = card({ mac: spare[0]?.mac }), start = first && !first.bands['2.4'] ? '5' : '2.4';
    dialog(w ? t('Edit Wi-Fi') : t('Add Wi-Fi'), [
      ...(w ? [] : [['mac', t('Wi-Fi card'), 'select', spare.map(k => [low(k.mac), [k.system || k.name, k.mac, k.driver, wifiAbility(k.radio)].filter(Boolean).join(' · ')]), t('Not every card can be an access point. If this one cannot, Apply says so and nothing changes. Intel cards usually transmit only at 2.4 GHz as an access point; for 5 or 6 GHz a card with a MediaTek or Qualcomm chip is the better choice.')]]),
      ['on', t('Enable'), 'check', undefined, t('Turn off to stop the Wi-Fi and keep its settings.')],
      ['ssid', t('Network name (SSID)'), 'text', 'Home', t('What phones show in their Wi-Fi list, up to 32 characters.')],
      ['password', t('Wi-Fi password'), 'password', w && saved('wifi:' + w.mac) ? kept : '', t('8 to 63 characters. It is stored encrypted and is part of backups.')],
      ...(placed ? [] : [['join', t('Machines on it belong to'), 'select', [...(w ? [['', t('Nothing yet')]] : []), ...lans.map(i => [i.id, i.name]), ['new', t('A new, separate network')]], t('With LAN, phones are in the same network as cabled machines; if LAN has a single port, a bridge is made for both. A separate network suits guests: it has its own addresses and no rules, so it reaches nothing until you allow it.')]]),
      ['security', t('Security'), 'select', [['mixed', 'WPA2 + WPA3'], ['wpa3', 'WPA3'], ['wpa2', 'WPA2']], t('WPA2 + WPA3 suits most. WPA3 alone is safest but older devices cannot connect. Choose WPA2 if a device has trouble.')],
      ['country', t('Country'), 'select', countries(), t('The law of the country decides which channels and what power are allowed.')],
      ['band', t('Band'), 'select', [['2.4', '2.4 GHz'], ['5', '5 GHz'], ['6', '6 GHz (Wi-Fi 6E)']], t('2.4 GHz reaches farther and through walls. 5 GHz is much faster nearby. 6 GHz is fastest and least disturbed, but reaches the shortest way, needs WPA3, and only devices with Wi-Fi 6E or 7 can see it.')],
      ['standard', t('Wi-Fi generation'), 'select', [['6', t('Wi-Fi 6 (recommended)')], ['5', 'Wi-Fi 5']], t('Older devices can connect either way. Choose Wi-Fi 5 only if an old device does not see this Wi-Fi. A Wi-Fi 7 card runs as Wi-Fi 6, because Ubuntu has not turned on Wi-Fi 7 in hostapd yet.')],
      ['ch24', t('Channel'), 'select', wifiChannels[2.4].map(n => [String(n), String(n)]), t('1, 6 and 11 do not disturb each other. Choose the one your neighbours use least.')],
      ['ch5', t('Channel'), 'select', wifiChannels[5].map(n => [String(n), String(n)]), t('36 to 48 work nearly everywhere; 149 to 161 are stronger but not allowed in every country.')],
      ['ch6', t('Channel'), 'select', wifiChannels[6].map(n => [String(n), String(n)]), t('5 to 85 work in most countries that allow 6 GHz; higher ones only in a few, such as South Korea. In the USA Linux does not let an access point use 6 GHz.')],
      ['width', t('Channel width'), 'select', [['20', '20 MHz'], ['40', '40 MHz'], ['80', t('80 MHz (5 and 6 GHz)')], ['160', t('160 MHz (6 GHz only)')]], t('Wider is faster but is disturbed more easily. 20 for 2.4 GHz, 80 for 5 GHz, 80 or 160 for 6 GHz.')],
      ['hidden', t('Hide the name'), 'check', undefined, t('People have to type the name to connect. This does not make it safer.')],
      ['isolate', t('Keep Wi-Fi machines apart'), 'check', undefined, t('Machines on this Wi-Fi cannot reach each other, only the rest of the network. Good for guests.')]],
      w ? { ...w, on: !w.disabled, ch24: w.band === '2.4' ? String(w.channel) : '6', ch5: w.band === '5' ? String(w.channel) : '36', ch6: w.band === '6' ? String(w.channel) : '37', standard: String(w.standard), join: '', width: String(w.width) } : { mac: low(spare[0]?.mac), on: true, ssid: '', join: 'lan', security: 'mixed', country: lang === 'vi' ? 'VN' : (navigator.language.split('-')[1] || 'US').toUpperCase(), band: start, standard: '6', ch24: '6', ch5: '36', ch6: '37', width: start === '5' ? '80' : '20' },
      ({ on, ch24, ch5, ch6, join, ...f }) => { const g = gen(f, f.band); if (!g) throw new Error(t('This card has no {0} GHz. It can do: {1}.', f.band, wifiAbility(card(f)))); return edit(x => {
        const mac = w?.mac || f.mac, n = { ...w, ...f, mac, disabled: !on, channel: +{ 2.4: ch24, 5: ch5, 6: ch6 }[f.band], width: +f.width, standard: f.band === '6' ? 6 : Math.min(+f.standard, Math.max(g, 5)), security: f.band === '6' ? 'wpa3' : f.security };
        x.wireless ||= [];
        if (w) x.wireless[x.wireless.findIndex(y => low(y.mac) === low(mac))] = n; else x.wireless.push(n);
        if (join === 'new') { const i = newLAN(x, f.ssid); setPort(i, mac); x.interfaces.push(i); }
        else if (join) {
          const i = x.interfaces.find(y => y.id === join); let b = (x.bridges ||= []).find(y => y.id === i.port);
          if (!b) { b = { id: nextID('bridge', 0, x.bridges), members: [portOf(i)] }; x.bridges.push(b); setPort(i, b.id); }
          b.members.push(mac);
        }
      }); }, (k, v) => k === 'ch24' ? v.band === '2.4' : k === 'ch5' ? v.band === '5' : k === 'ch6' ? v.band === '6' : k === 'standard' || k === 'security' ? v.band !== '6' : true, undefined, { hide: ['ch24', 'ch5', 'ch6'] });
  };
  const del = w => {
    const m = low(w.mac), i = onPort(c, m);
    if (i) { toast(t('{0} still uses it. Remove {0} or give it another port on the first tab.', i.name)); return; }
    if (confirm(t('Delete Wi-Fi {0}?', w.ssid))) act(() => edit(x => {
      x.wireless = x.wireless.filter(y => low(y.mac) !== m); const b = bridgeOf(x, m);
      if (b) { b.members = b.members.filter(y => low(y) !== m); if (!b.members.length) x.bridges = x.bridges.filter(y => y !== b); }
    }));
  };
  const need = h('div', {}), why = h('p', { class: 'error', role: 'alert' });
  if (radios.length || list.length) api('GET', 'wifi').then(r => { if (!r.ready) need.replaceChildren(h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('A Wi-Fi access point needs the packages hostapd and iw from the official Ubuntu archive. They are not installed yet.')),
    S.user.admin ? h('button', { type: 'button', class: 'primary', onclick: e => { const b = e.currentTarget; b.disabled = true; b.textContent = t('Installing…'); why.textContent = ''; api('POST', 'wifi/install').then(() => { toast(t('Installed')); drawPage(); }, x => { why.textContent = x.message; b.disabled = false; b.textContent = t('Install the packages'); }); } }, t('Install the packages')) : null, why)); }, () => {});
  return listTab(t('Makes a Wi-Fi card of this machine an access point for phones and laptops.'), [t('Network name (SSID)'), t('Wi-Fi card'), t('Belongs to'), t('Channel')],
    list.map(w => h('tr', { class: w.disabled ? 'off' : '' }, td(h('b', {}, w.ssid)), td([h('div', { class: 'mono' }, cardName(all, w.mac)), h('div', { class: 'dim' }, wifiAbility(all.find(k => low(k.mac) === low(w.mac))?.radio))]), td(joined(low(w.mac))?.name || h('span', { class: 'dim' }, t('Nothing yet'))), td(`${w.band} GHz · ${w.channel} · Wi-Fi ${w.standard}`), tools(() => open(w), () => del(w)))),
    radios.length ? t('No Wi-Fi yet.') : t('This machine has no Wi-Fi card. A separate access point connected to a LAN port works too, and needs no settings here.'), spare.length ? () => open() : null, need);
}

const openLog = tab => { logTab = tab; go('logs'); };
const num = ip => ip.split('.').reduce((n, x) => n * 256 + +x, 0);
const dotted = n => [24, 16, 8, 0].map(b => Math.floor(n / 2 ** b) % 256).join('.');
// The DHCP settings follow their LAN to a new network: every address keeps its
// place in it, or the usual range is taken when the new network is too small.
function moveDHCP(d, from, to) {
  const net = cidr => { const [ip, bits] = (cidr || '').split('/'), size = 2 ** (32 - +bits); return /^(\d+\.){3}\d+$/.test(ip) && +bits >= 8 && +bits <= 29 ? { own: num(ip), base: num(ip) - num(ip) % size, size } : null; };
  const a = net(from), b = net(to);
  if (!a || !b || (a.base === b.base && a.size === b.size && a.own === b.own)) return d;
  const inside = (n, ip) => ip && num(ip) >= n.base && num(ip) < n.base + n.size;
  const move = ip => !inside(a, ip) ? ip : num(ip) === a.own ? dotted(b.own) : num(ip) - a.base < b.size - 1 ? dotted(b.base + num(ip) - a.base) : ip;
  const out = { ...d, gateway: move(d.gateway), static: (d.static || []).map(l => ({ ...l, ip: move(l.ip) })) };
  if (d.dns) out.dns = d.dns.map(move);
  if (d.start && !(inside(b, d.start) && inside(b, d.end))) {
    out.start = move(d.start); out.end = move(d.end);
    if (!(inside(b, out.start) && inside(b, out.end))) {
      const size = Math.min(b.size, 256);
      out.start = dotted(b.base + (size === 256 ? 100 : size / 2)); out.end = dotted(b.base + (size === 256 ? 200 : size - 2));
    }
  }
  return out;
}
// Whether two IPv4 networks share an address. An address alone is a /32.
function overlap(a, b) {
  const read = x => { const m = /^(\d+)\.(\d+)\.(\d+)\.(\d+)(?:\/(\d+))?$/.exec((x || '').trim()); return m && [m.slice(1, 5).reduce((n, o) => n * 256 + +o, 0), m[5] === undefined ? 32 : +m[5]]; };
  const p = read(a), q = read(b);
  if (!p || !q) return false;
  const size = 2 ** (32 - Math.min(p[1], q[1]));
  return Math.floor(p[0] / size) === Math.floor(q[0] / size);
}
// The list of administering addresses, when a change of this network would
// leave it behind: some were in the old network and none is in the new one.
function leftOut(from, to) {
  const list = S.config.web?.allow || [];
  return list.some(x => overlap(x, from)) && !list.some(x => overlap(x, to)) ? list.join(', ') : '';
}
// A new address of the network this page is reached through: the page has to be
// opened there to keep the change, or it is undone.
function movedAway() {
  const here = location.hostname;
  const [id] = Object.entries(S.live_addresses || {}).find(([, a]) => a.split('/')[0] === here) || [];
  const now = id && S.config.interfaces.find(i => i.id === id);
  const ip = (now?.address || '').split('/')[0];
  return ip && ip !== here ? `https://${ip}:${location.port || 443}` : '';
}

// The range a new DHCP server starts with, taken from the address of its network:
// .100 to .200 in a /24 or larger, the upper half of a smaller one.
function freshRange(cidr) {
  const [ip, bits] = (cidr || '').split('/'), size = 2 ** (32 - +bits);
  if (!/^(\d+\.){3}\d+$/.test(ip) || !(+bits >= 8 && +bits <= 29)) return {};
  const base = num(ip) - num(ip) % size, part = Math.min(size, 256);
  return { start: dotted(base + (part === 256 ? 100 : part / 2)), end: dotted(base + (part === 256 ? 200 : part - 2)) };
}
function dhcp() {
  const lans = S.config.interfaces.map((i, k) => [i, k]).filter(([i]) => i.type === 'lan' && !i.disabled);
  const fix = (k, l, n) => dialog(l ? t('Edit fixed IP') : t('Add fixed IP'), [
    ['mac', t('Which machine'), 'pick', { groups: [[t('Machines with an IP'), leases.map(x => [x.mac, machine(x)])]], other: t('Enter another MAC address…'), hint: '00:0c:29:ce:32:d8' }, t('A machine is recognized by the MAC address of its network card. Phones can change theirs: turn off private address on the phone first.')], ['ip', t('IP always given to this machine'), 'text', '192.168.1.50', t('Must be inside this LAN. It is best to choose one outside the range given automatically.')], ['name', t('Machine name (optional)'), 'text', '', t('Other machines can use this name instead of the IP.')]],
    l || { mac: leases[0]?.mac || '' }, v => edit(c => { const s = c.interfaces[k].dhcp.static; if (l) s[n] = v; else s.push(v); }));
  loadLeases().catch(() => {});
  const at = lans.find(([i]) => i.id === lanTab) || lans[0];
  const [i, k] = at, pick = id => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; lanTab = id; drawPage(); };
  return [head('DHCP Server', t('Gives LAN machines their IP, gateway and DNS automatically.')),
    tabBar(lans.map(([x]) => [x.id, x.name, x.dhcp.static.length]), i.id, pick),
    settingsForm([['srv', t('DHCP server on {0}', i.name), [
      ['enabled', t('Enable'), 'check', t('Turn on the DHCP server'), t('Machines then get their IP, gateway and DNS by themselves. Run only one DHCP server in a network.')],
      ['start', t('First IP to give'), 'text', '192.168.1.100', t('Must be inside this LAN. Addresses before it stay free for fixed IPs.')],
      ['end', t('Last IP to give'), 'text', '192.168.1.200', t('The distance to the first IP is the number of machines that can connect at once.')],
      ['lease', t('Keep each machine\'s IP for'), 'pick', { groups: [['', [['1h', t('1 hour')], ['12h', t('12 hours')], ['24h', t('1 day')], ['168h', t('7 days')]]]], other: t('Another time span…'), hint: t('30m is 30 minutes, 48h is 48 hours') }, t('After this time without contact, the IP may go to another machine. 12 hours fits an office; use 1 hour for guest Wi-Fi.')]]],
    ['adv', t('Advanced'), [
      ['gateway', t('Gateway for the machines'), 'text', '', t('Empty: this firewall. Set another only if a different router in this network leads to the Internet.')],
      ['dns', t('DNS servers for the machines'), 'rows', { hint: '192.168.1.5', add: t('Add a server') }, t('Empty: this firewall, so that host names and block lists work. Machines that ask other servers get neither.')],
      ['domain', t('Domain name'), 'text', '', t('Empty: the domain set on the DNS page.')],
      ['known_only', t('Known machines only'), 'check', t('Give an IP only to machines with a fixed IP'), t('Other machines get no IP. Someone can still type one in by hand: see the next setting.')],
      ['enforce', t('IP typed in by hand'), 'check', t('Block machines without a fixed IP, even with an IP typed in by hand'), t('Nothing goes through the firewall from a machine whose MAC address has no fixed IP, so a phone that changes its MAC address is stopped too. Give every machine that needs the network a fixed IP first.')],
      ['blocked_ips', t('Blocked IP addresses'), 'rows', { hint: '192.168.1.66', add: t('Add an IP address') }, t('Nothing goes through from these addresses.')],
      ['blocked', t('Refused machines'), 'rows', { hint: '00:0c:29:ce:32:d8', add: t('Add a MAC address') }, t('These MAC addresses get no IP and nothing of theirs goes through, whatever IP they use.')]], 'closed']],
      { ...i.dhcp, ...(!i.dhcp.start && !i.dhcp.end && i.mode === 'static' && freshRange(i.address)), lease: i.dhcp.lease || '12h', dns: i.dhcp.dns || [], blocked: i.dhcp.blocked || [] }, v => edit(c => Object.assign(c.interfaces[k].dhcp, v)), (f, v) => f === 'srv' || f === 'enabled' || v.enabled, t('Saved to the draft. Press Apply to put it into effect.')),
    h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Fixed IPs')), S.user.admin ? btn(t('Add fixed IP'), () => fix(k), 'small') : null),
      table([t('Machine name'), t('Fixed IP'), 'MAC', ''], i.dhcp.static.map((l, n) => h('tr', {}, td(l.name), td(l.ip, 'mono'), td(l.mac, 'mono'), td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => fix(k, l, n)), tool('del', t('Delete'), () => act(() => edit(c => { c.interfaces[k].dhcp.static.splice(n, 1); })), { class: 'danger' }))))), t('No machine has a fixed IP yet.')))];
}

// Pages with one tab per LAN, like pfSense's. The same LAN stays chosen on all of them.
let lanTab = '';
function lanPage(title, lead, form, ...actions) {
  const lans = S.config.interfaces.filter(i => i.type === 'lan' && !i.disabled), i = lans.find(x => x.id === lanTab) || lans[0], v = i.ipv6 || {};
  const now = (S.status.interfaces.find(x => x.id === i.id)?.addresses || []).filter(a => a.includes(':'));
  const pick = id => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; lanTab = id; drawPage(); };
  return [head(title, lead, ...actions), tabBar(lans.map(x => [x.id, x.name]), i.id, pick),
    ...(!v.mode ? [h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('This LAN has no IPv6 address yet. Set one up on its interface page first.')), btn(t('Set up IPv6'), () => go('iface:' + i.id), 'primary'))]
      : [h('p', { class: 'dim gap' }, now.length ? t('Address in effect now: {0}', now.join(', ')) : v.mode === 'track' ? t('No prefix from WAN yet. The provider or the router in front has to delegate one (DHCPv6 prefix delegation).') : t('Not in effect yet.')), form(i, v)])];
}
const fromServer = m => m === 'managed' || m === 'assisted';
const relayed6 = (c, id) => !!c.relay6?.enabled && (c.relay6.interfaces || []).includes(id);
// Router advertisement and server have to fit together, so saving one adjusts the other.
function fit6(c, id, lead) {
  const n = c.interfaces.find(x => x.id === id).ipv6, ra = n.ra ||= {};
  if (lead === 'server') { if (n.server && !fromServer(ra.mode)) ra.mode = 'assisted'; if (!n.server && !relayed6(c, id) && fromServer(ra.mode)) ra.mode = 'stateless'; }
  else if (!fromServer(ra.mode)) n.server = false;
  else if (!relayed6(c, id)) n.server = true;
  if (n.server) { n.start ||= '::1000'; n.end ||= '::1fff'; }
}

function raPage() {
  const modes = [['', t('Disabled')], ['router', t('Router Only')], ['unmanaged', 'Unmanaged (SLAAC)'], ['stateless', t('Stateless DHCP (recommended)')], ['assisted', t('Assisted (SLAAC and DHCPv6)')], ['managed', t('Managed (DHCPv6 only)')]];
  const secs = (l, auto) => ({ groups: [['', [['', auto], ...l.map(n => [String(n), t('{0} seconds', n)])]]], other: t('Enter another value…'), hint: '600' });
  return lanPage('Router Advertisement', t('Tells the machines of a LAN who their IPv6 router is and how they get an address. Each LAN has its own settings.'), (i, v) => {
    const ra = v.ra || {};
    return settingsForm([['ra', t('Router advertisement on {0}', i.name), [
      ['mode', t('Router mode'), 'select', modes, [t('Disabled: nothing is announced, so machines get no IPv6.'), t('Router Only: only the router; you type the address in on each machine.'), t('Unmanaged: machines make their own address.'), t('Stateless DHCP: the same, and old systems such as Windows 7 also learn the DNS server. Right for nearly every network.'), t('Assisted: machines make their own address and get one more from the DHCPv6 server.'), t('Managed: only addresses from the DHCPv6 server. Android phones cannot do that and get no IPv6.')].join(' ')],
      ['server', t('DHCPv6 server'), 'note', '', relayed6(S.config, i.id) ? t('Requests go to the server set under DHCP Relay.') : t('Assisted and Managed need the DHCPv6 server, so saving turns it on. The other modes turn it off.')],
      ['priority', t('Router priority'), 'select', [['low', t('Low')], ['', t('Normal')], ['high', t('High')]], t('Only matters when a LAN has more than one IPv6 router: machines prefer the one with the higher priority.')],
      ['interval', t('Announce every'), 'pick', secs([30, 60, 200, 600], t('Automatic: 600 seconds')), t('How often the router announces itself. New machines ask by themselves and do not have to wait. A shorter time costs phones some battery.')],
      ['lifetime', t('Router lifetime'), 'pick', secs([1800, 3600, 9000], t('Automatic: three intervals')), t('How long machines keep using this router after the last announcement. Must not be shorter than the interval. 9000 seconds is the most that is allowed.')],
      ['dns', t('DNS servers'), 'text', t('Empty: this firewall'), t('IPv6 addresses, at most 3, separated by commas. Leave empty so that machines ask AiSense; encrypted DNS then applies to them as well. With other servers, machines go around it.')]]]],
      { mode: ra.mode || '', priority: ra.priority || '', interval: ra.interval ? String(ra.interval) : '', lifetime: ra.lifetime ? String(ra.lifetime) : '', dns: (ra.dns || []).join(', ') },
      x => edit(c => { c.interfaces.find(y => y.id === i.id).ipv6.ra = { mode: x.mode, priority: x.priority, interval: +x.interval || 0, lifetime: +x.lifetime || 0, dns: x.dns.split(/[\s,]+/).filter(Boolean) }; fit6(c, i.id, 'ra'); }),
      (k, x) => ['ra', 'mode', 'server'].includes(k) || !!x.mode && !(k === 'interval' && (x.mode === 'router' || relayed6(S.config, i.id))), t('Saved to the draft. Press Apply to put it into effect.'));
  }, btn('DHCPv6 Server', () => go('dhcp6')));
}

function dhcp6() {
  return lanPage('DHCPv6 Server', t('Gives the machines of a LAN IPv6 addresses from a range, and lists them under DHCP leases. Most networks do not need it: machines can make their own address.'), (i, v) => relayed6(S.config, i.id) ? h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('Requests go to the server set under DHCP Relay.')), btn('DHCP Relay', () => go('relay')))
    : settingsForm([['srv', t('DHCPv6 server on {0}', i.name), [
      ['on', t('Enable'), 'check', t('Turn on the DHCPv6 server'), t('Machines only ask it when Router Advertisement tells them to. Saving therefore sets Router Advertisement to Assisted, unless it is Managed already; turning the server off sets it to Stateless DHCP.')],
      ['start', t('First ending to give'), 'text', '::1000', t('Only the last part of the address: the first part comes from the network and can change with the provider.')],
      ['end', t('Last ending to give'), 'text', '::1fff', t('The distance to the first ending is the number of machines that can get an address.')],
      ['lease', t('Keep each address for'), 'pick', { groups: [['', [['1h', t('1 hour')], ['12h', t('12 hours')], ['24h', t('1 day')], ['168h', t('7 days')]]]], other: t('Another time span…'), hint: t('30m is 30 minutes, 48h is 48 hours') }, t('After this time without contact, the address may go to another machine. 12 hours fits an office.')]]]],
      { on: v.server, start: v.start || '::1000', end: v.end || '::1fff', lease: v.lease || '12h' },
      x => edit(c => { Object.assign(c.interfaces.find(y => y.id === i.id).ipv6, x.on ? { server: true, start: x.start, end: x.end, lease: x.lease } : { server: false }); fit6(c, i.id, 'server'); }),
      (k, x) => k === 'srv' || k === 'on' || x.on, t('Saved to the draft. Press Apply to put it into effect.')),
    btn('Router Advertisement', () => go('ra')));
}

function relayPage() {
  const lans = S.config.interfaces.filter(i => i.type === 'lan' && !i.disabled);
  const form = (key, title, six) => {
    const r = S.config[key] || {};
    return settingsForm([[key, title, [
      ['on', t('Enable'), 'check', t('Pass requests on'), six ? t('Sends DHCPv6 requests of machines to a server in another network. AiSense still announces itself as the router.') : t('Sends DHCP requests of machines to a server in another network. For one central DHCP server; otherwise the DHCP server of AiSense is the simple choice.')],
      ...lans.map(i => ['if_' + i.id, i.name, 'check', t('Pass on requests from {0}', i.name), six ? i.ipv6?.mode ? t('Its own DHCPv6 server must be off. Router Advertisement is set to Managed, or to Assisted when this LAN follows the prefix of WAN.') : t('Not possible yet: this LAN has no IPv6 address.') : t('This LAN needs a static address, and its own DHCP server must be off.')]),
      ['agent_id', t('Circuit ID and agent ID'), 'check', t('Tell the server where a request comes from'), six ? t('Adds the name of the network card (Interface-ID, option 18) to each request, for servers that decide by it. Leave off unless your server asks for it.') : t('Adds the name of the network card (circuit ID) and of this firewall (agent ID) to each request, as option 82, for servers that decide by it. Leave off unless your server asks for it.')],
      ['servers', t('Upstream servers'), 'rows', { hint: six ? '2001:db8:9::5' : '10.0.0.5', add: t('Add a server') }, six ? t('IPv6 addresses of the DHCPv6 servers. Each gets every request. A server must know a range for this LAN and a route back to it.') : t('IP addresses of the DHCP servers. Each gets every request. A server must know a range for this LAN and a route back to it.')]]]],
      { on: r.enabled, agent_id: r.agent_id, servers: r.servers, ...Object.fromEntries(lans.map(i => ['if_' + i.id, (r.interfaces || []).includes(i.id)])) },
      v => edit(c => { c[key] = { enabled: v.on, interfaces: lans.filter(i => v['if_' + i.id]).map(i => i.id), servers: v.servers, agent_id: v.agent_id };
        if (six) for (const n of c.interfaces) if (n.type === 'lan' && n.ipv6?.mode && !n.ipv6.server) { const ra = n.ipv6.ra ||= {}; if (relayed6(c, n.id)) { if (n.ipv6.mode === 'track') ra.mode = 'assisted'; else if (!fromServer(ra.mode)) ra.mode = 'managed'; } else if (fromServer(ra.mode)) ra.mode = 'stateless'; } }),
      (k, v) => k === key || k === 'on' || v.on, t('Saved to the draft. Press Apply to put it into effect.'));
  };
  return [head('DHCP Relay', t('Lets machines get their address from a DHCP server that is in another network.')), form('relay', t('DHCP relay (IPv4)'), false), form('relay6', t('DHCPv6 relay'), true)];
}

let leaseFind = '';
function leasesPage() {
  const name = x => x.name === '*' ? '' : x.name;
  const fixed = mac => S.config.interfaces.flatMap(i => i.dhcp.static).find(l => l.mac.toLowerCase() === mac.toLowerCase());
  // A fixed address carries the name the admin gives the machine.
  const pin = x => {
    const old = fixed(x.mac);
    // Left empty, a field takes what the machine has now, shown faintly in it.
    dialog(old ? t('Edit fixed IP') : t('Make IP fixed'), [
      ['name', t('Machine name'), 'text', name(x), t('Empty: the name the machine gives itself.')],
      ['ip', t('IP address'), 'text', x.ip, t('Empty: the IP it has now. Another one is taken up when the machine next asks for its address, or after it reconnects.')],
      ['mac', 'MAC', 'fixed'],
    ], { name: old?.name || '', ip: old?.ip || '', mac: x.mac }, v => edit(c => {
      const want = v.name || name(x), ip = v.ip || x.ip;
      const holds = i => { const [a, bits] = (i.address || '').split('/'); return i.type === 'lan' && i.dhcp.enabled && a && (num(a) >>> (32 - bits)) === (num(ip) >>> (32 - bits)); };
      const to = c.interfaces.find(holds);
      if (!to) throw new Error(t('No network with a DHCP server contains {0}', ip));
      // It is fixed in the network of its address, and in no other.
      for (const i of c.interfaces) i.dhcp.static = i.dhcp.static.filter(l => l.mac.toLowerCase() !== x.mac.toLowerCase());
      to.dhcp.static.push({ mac: x.mac, ip, name: want });
    }));
  };
  // Blocked machines and addresses are listed on the DHCP page, under Advanced.
  const blocked = x => S.config.interfaces.some(i => (i.dhcp.blocked || []).includes(x.mac.toLowerCase()) || (i.dhcp.blocked_ips || []).includes(x.ip));
  const lanOf = (c, x) => c.interfaces.find(i => i.dhcp.static.some(l => l.mac.toLowerCase() === x.mac.toLowerCase())) || c.interfaces.find(i => {
    const [a, bits] = (i.address || '').split('/');
    return i.type === 'lan' && !i.disabled && a && (num(a) >>> (32 - bits)) === (num(x.ip) >>> (32 - bits));
  });
  const block = x => {
    const m = x.mac.toLowerCase(), who = name(x) || x.mac;
    if (blocked(x)) {
      act(() => edit(c => {
        for (const i of c.interfaces) for (const [k, v] of [['blocked', m], ['blocked_ips', x.ip]]) if (i.dhcp[k]) i.dhcp[k] = i.dhcp[k].filter(b => b !== v);
      }), t('Saved to the draft. Press Apply to put it into effect.'));
      return;
    }
    dialog(t('Block {0}', who), [['how', t('What to block'), 'select', [['mac', t('This machine (MAC {0})', m)], ['ip', t('This address (IP {0})', x.ip)]], t('By MAC: the machine stays blocked whatever IP it uses, and gets no IP. By IP: whoever uses this address is blocked; the machine may get round it by taking another one. Takes effect after Apply.')]],
      { how: 'mac' }, v => edit(c => {
        const i = lanOf(c, x);
        if (!i) throw new Error(t('No LAN contains {0}', x.ip));
        const [k, val] = v.how === 'mac' ? ['blocked', m] : ['blocked_ips', x.ip];
        i.dhcp[k] = [...(i.dhcp[k] || []), val];
      }), undefined, t('Block'));
  };
  const box = h('div', {}, t('Loading…'));
  loadLeases(true).then(l => {
    const rows = l.map(x => {
      const v6 = x.ip.includes(':');
      const tr = h('tr', {}, td(x.ip, 'mono'), td(name(x) || h('span', { class: 'dim' }, '–')), td(x.mac, 'mono'), td(h('span', { class: 'row tools' }, x.online ? badge('pass', t('Online')) : badge('', t('Offline')),
          x.web ? h('a', { class: 'button small', href: `${x.web}://${x.ip}/`, target: '_blank', rel: 'noopener noreferrer' }, t('Open web page')) : null,
          !x.online && !v6 && S.user.admin && lanOf(S.config, x) && (x.kind === 'computer' || (S.config.wake || []).some(w => w.mac.toLowerCase() === x.mac.toLowerCase())) ? btn(t('Wake'), () => act(() => api('POST', 'wake', { interface: lanOf(S.config, x).id, mac: x.mac }), t('Sent. The machine takes a moment to start.')), 'small') : null)), td(when(x.expires)),
        td(v6 ? badge('', 'DHCPv6') : h('span', { class: 'row tools' }, fixed(x.mac) ? [badge('pass', t('Fixed IP')), btn(t('Edit'), () => pin(x), 'small')] : btn(t('Make IP fixed'), () => pin(x), 'small'),
          blocked(x) ? [badge('block', t('Blocked')), btn(t('Allow again'), () => block(x), 'small')] : btn(t('Block'), () => block(x), 'small'))));
      tr.dataset.find = [x.ip, name(x), x.mac].join(' ').toLowerCase();
      return tr;
    });
    const count = h('small', { class: 'dim' });
    const sift = () => {
      leaseFind = find.value;
      for (const tr of rows) tr.hidden = !tr.dataset.find.includes(leaseFind.trim().toLowerCase());
      count.textContent = t('{0} of {1} devices', rows.filter(tr => !tr.hidden).length, rows.length);
    };
    const find = h('input', { type: 'search', value: leaseFind, placeholder: t('Name, IP or MAC address'), 'aria-label': t('Find a device'), oninput: () => sift() });
    box.replaceChildren(h('div', { class: 'row between' }, count, find),
      h('div', { class: 'scrollbox' }, table(['IP', t('Machine name'), 'MAC', t('Status'), t('Expires'), ''], rows, t('No machine has received an address yet.'))));
    sift();
  }, e => { box.textContent = e.message; });
  return [head(t('DHCP leases'), [t('Machines that received an IP from AiSense.'), lan6(v => v.mode === 'track') ? t('With IPv6 taken from the provider (Track WAN), every machine makes its own IPv6 address from the provider\'s range, so those addresses are not listed here.') : t('IPv6 addresses that machines make themselves are not listed.')].join(' ')), h('section', { class: 'panel' }, box)];
}

const probe = (p, any) => h('li', {}, h('span', { class: p.ok ? 'good' : any ? 'warn' : 'bad' }, icon(p.ok ? 'ok' : any ? 'alert' : 'no')),
  h('div', {}, h('b', {}, p.kind === 'gateway' ? t('Provider gateway {0}', p.target) : p.kind === 'ipv6' ? t('Internet over IPv6 ({0})', p.target) : p.tls ? t('DNS server {0}, encrypted', p.target) : t('DNS server {0}', p.target)), h('div', {}, p.ok ? t('answers in {0} ms', p.ms.toFixed(1)) : p.kind === 'gateway' && any ? t('does not answer ping; many providers block it') : t('no answer'))));
// One device of the VPN. Keys and address are made by the server.
function vpnDialog(p) {
  dialog(p ? t('Edit device') : t('Add device'), [
    ['name', t('Name'), 'text', t('My phone'), t('Whose device this is, so that you recognise it later. One entry per device: two devices with the same QR code disturb each other.')],
    ['access', t('What goes through the VPN'), 'select', [['home', t('Internal network only (recommended)')], ['all', t('Everything, Internet included')]],
      t('Internal network only: just the traffic to machines of the internal network uses the VPN. Everything else goes straight to the Internet as before, so their ping and speed do not change. Everything: all traffic first travels to the internal network and then to the Internet. This protects you on public Wi-Fi, but the delay rises by the time to the internal network, and speed is limited by the upload speed of the line here. After a change the device has to scan its QR code again.')],
    ['admin', t('May manage AiSense'), 'check', undefined, t('Lets this device open the admin page and SSH through the VPN. The password is still needed. Turn it on only for your own devices.')],
    ...(S.config.vpn?.address6 ? [['family', t('Addresses'), 'select', [['', t('IPv4 and IPv6')], ['ipv4', t('IPv4 only')], ['ipv6', t('IPv6 through the VPN, IPv4 outside it')], ['ipv6only', t('IPv6 only, IPv4 cut off')]], t('As a rule both, in one QR code. With "IPv4 cut off" and "Everything" a phone reaches only what has IPv6 while the VPN is on: many sites then do not open. On a computer IPv4 still goes outside the VPN. After a change scan its QR code again.')]] : []),
    ['via', t('Connects over'), 'select', [['', 'IPv4'], ['ipv6', 'IPv6']], t('Which way the device reaches this firewall. IPv4 works from every network. IPv6 needs a network that has it, such as most mobile ones. After a change scan its QR code again.')],
    ['enabled', t('On'), 'check', undefined, t('Turn off to lock this device out without deleting it, for example while a phone is missing. It works again with the same QR code.')],
  ], p ? { family: '', via: '', ...p, enabled: !p.disabled } : { access: 'home', enabled: true, family: '', via: '' },
  v => edit(c => {
    const n = { ...(p || { id: newID() }), family: v.family || '', via: v.via || '', name: v.name, access: v.access, admin: v.admin, disabled: !v.enabled };
    c.vpn ||= { enabled: true };
    c.vpn.peers = p ? c.vpn.peers.map(x => x.id === p.id ? n : x) : [...(c.vpn.peers || []), n];
  }), undefined, undefined, { two: true });
}

// Always black on white with a margin: many cameras cannot read it inverted.
function qrImage(rows) {
  const n = rows.length + 8;
  return svg('svg', { class: 'qr', viewBox: `0 0 ${n} ${n}`, role: 'img', 'aria-label': t('QR code'), 'shape-rendering': 'crispEdges' }, svg('rect', { width: n, height: n, fill: '#fff' }),
    svg('path', { fill: '#000', d: rows.flatMap((r, y) => [...r].map((c, x) => c === '1' ? `M${x + 4} ${y + 4}h1v1h-1z` : '')).join('') }));
}

async function vpnShow(p) {
  let r;
  try { r = await api('POST', `vpn/${p.id}/config`); } catch (e) { toast(e.message); return; }
  const save = () => {
    const url = URL.createObjectURL(new Blob([r.config], { type: 'application/octet-stream' }));
    // WireGuard names the tunnel after the file and accepts only short, plain names.
    h('a', { href: url, download: (plainName(r.name).slice(0, 15) || 'aisense') + '.conf' }).click();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
  };
  const d = h('dialog', { class: 'two' }, h('h3', {}, t('Connect {0}', r.name)), qrImage(r.qr),
    h('ol', { class: 'steps' }, h('li', {}, t('Phone: install the WireGuard app from the app store, press +, choose to scan a QR code, and point the camera at the picture above.')),
      h('li', {}, t('Computer: install WireGuard from wireguard.com, press Download file here, and import that file in the program.')),
      h('li', {}, t('Turn the connection on in the app. To test from outside, switch the phone to mobile data first.'))),
    notice(t('Whoever has this picture or file can enter your network as this device. Do not send it through a chat. If it gets out, delete the device here.')),
    h('div', { class: 'row' }, btn(t('Download file'), save, 'primary'), btn(t('Close'), () => d.close())));
  d.addEventListener('close', () => d.remove());
  document.body.append(d);
  d.showModal();
}

let vpnState = null;
function vpnPage() {
  const v = S.config.vpn || {}, peers = v.peers || [], info = h('div', {}), box = h('div', {});
  const draw = () => {
    const s = vpnState, on = s?.running;
    info.replaceChildren(...[h('p', { class: 'gap' }, badge(on ? 'pass' : 'warn', on ? t('Running') : t('Not running')), ' ', !s ? '' : on ? (s.host ? t('Devices connect to {0}, UDP port {1}.', s.host, v.port || 51820) : t('WAN has no address yet.')) : t('Turn it on below, save, then press Apply.')),
      v.address6 === 'wan' && on ? (s.net6 ? h('p', { class: 'dim' }, t('IPv6 from WAN at the moment: {0}', s.net6)) : notice(t('No LAN has an IPv6 prefix from WAN at the moment, so the VPN carries IPv4 only.'))) : null,
      s?.private ? notice(t('The WAN address {0} is a private one, so the Internet cannot reach it directly. If there is another router in front, forward UDP port {1} on it to this address. If the address comes from your provider, ask them for a public IP.', s.wan, v.port || 51820)) : null].filter(Boolean));
    box.replaceChildren(table([t('Device'), t('Goes through the VPN'), t('Address'), ''], peers.map(p => {
      const x = s?.peers.find(y => y.id === p.id);
      return h('tr', { class: p.disabled ? 'off' : '' }, td([h('b', {}, p.name), p.disabled ? [' ', badge('', t('Off'))] : null]),
        td([p.access === 'all' ? t('Everything') : t('Internal network only'), p.admin ? h('span', { class: 'dim' }, ' + ' + t('admin page')) : '']), td(h('div', {}, p.ip || '', x?.ip6 ? h('div', { class: 'dim' }, x.ip6) : null), 'mono'),
        td(h('span', { class: 'row tools' }, p.disabled || p.public_key || !S.user.admin ? null : btn(t('QR code'), () => vpnShow(p), 'small'), tool('edit', t('Edit'), () => vpnDialog(p)),
          tool('del', t('Delete'), () => { if (confirm(t('Delete {0}? It can no longer connect, and its QR code stops working for good.', p.name))) act(() => edit(c => { c.vpn.peers = c.vpn.peers.filter(y => y.id !== p.id); })); }, { class: 'danger' }))));
    }), t('No devices yet. Press Add device.')));
  };
  draw();
  api('GET', 'vpn', undefined, true).then(s => { vpnState = s; if (box.isConnected) draw(); }, e => { info.textContent = e.message; });
  const auto = t('Automatic ({0})', vpnState?.mtu || 1420);
  return [head('WireGuard', t('Reach the internal network from anywhere, over an encrypted connection. Add a device, press Apply, then scan its QR code.'), btn(t('Add device'), () => vpnDialog(), 'primary')),
    h('section', { class: 'panel' }, h('h3', {}, t('Status')), info), h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Devices')), h('span', { class: 'row' }, peers.length > 5 ? findRows('wgset', box) : null, btn(t('Who is connected'), () => go('vpnstat')))), box),
    settingsForm([['vpn', t('Settings'), [
      ['enabled', t('Enable'), 'check', t('Turn on the VPN'), t('Opens one UDP port on WAN. WireGuard does not answer strangers at all, so a port scan does not find it. It does not slow down machines of the internal network.')],
      ['host', t('Address people connect to'), 'text', t('Automatic'), t('Leave empty to use your Dynamic DNS name, or the IP of WAN if there is none. No domain of your own is needed: DuckDNS, No-IP and Dynu give a free name (Services, Dynamic DNS), and it keeps working when the provider changes your IP.')],
      ['host6', t('IPv6 address to connect to'), 'text', t('Empty: the IPv6 address of WAN'), t('Used by devices set to connect over IPv6. Empty: the address WAN has now; a name from Dynamic DNS keeps working when the provider changes it.')],
      ['port', t('UDP port'), 'text', '51820', t('Leave at 51820 unless a network you often use blocks it. After a change every device has to scan its QR code again.')],
      ['address', t('Network of the VPN'), 'cidr', t('Automatic'), t('Chosen for you so that it matches no internal network on AiSense. After a change every device has to scan its QR code again.')],
      ['ipv6', t('IPv6 for devices'), 'select', [['', t('No, IPv4 only')], ['own', t('Own addresses (recommended)')], ['wan', t('Addresses from WAN')]], t('Nothing else to set: the addresses, the open port and the rules are made by themselves. Own addresses never change, and the Internet sees the address of this firewall. Addresses from WAN are public ones out of what your provider gives a LAN: choose this only if that stays the same, because after it changes every device has to scan its QR code again. After a change here devices scan it again too.')],
      ['mtu', 'MTU', 'select', [['0', auto], ['1380', '1380'], ['1340', '1340'], ['1280', t('1280 (safest)')]], t('The largest packet inside the VPN. Automatic fits your WAN. Choose 1280 if the VPN connects but some pages or apps hang, which happens on some mobile networks. A smaller value costs a little speed and does not affect ping. After a change every device has to scan its QR code again.')]]]],
    { enabled: !!v.enabled, host: v.host || '', host6: v.host6 || '', port: String(v.port || 51820), address: freeNet(v.address, '10.77.0.1/24'), ipv6: v.address6 === 'wan' ? 'wan' : v.address6 ? 'own' : '', mtu: String(v.mtu || 0) },
    x => edit(c => { if (!/^\d+$/.test(x.port)) throw new Error(t('The port must be a number.')); c.vpn = { ...(c.vpn || {}), enabled: x.enabled, host: x.host, host6: x.host6.trim(), port: +x.port, address: x.address, address6: x.ipv6 === 'wan' ? 'wan' : !x.ipv6 ? '' : c.vpn?.address6 && c.vpn.address6 !== 'wan' ? c.vpn.address6 : freeNet6('2001:db8:a153:77::1/64'), mtu: +x.mtu };
      if (!x.ipv6) c.vpn.peers = c.vpn.peers?.map(({ ip6, family, ...p }) => p);
      else if (x.ipv6 === 'wan') c.vpn.peers = c.vpn.peers?.map(({ ip6, ...p }) => p); }),
    (k, x) => k === 'vpn' || k === 'enabled' || x.enabled, t('Saved to the draft. Press Apply to put it into effect.')),
    h('section', { class: 'panel' }, h('h3', {}, t('Good to know')), h('p', { class: 'help' }, t('Devices reach internal machines by IP address. Windows often refuses file sharing and ping from other networks: allow the VPN network in the firewall of that machine. Devices in the VPN cannot reach each other. Your rules for LAN do not apply to them.')))];
}

// What the other side shows, in WireGuard's own format, as values of a form.
function readPeer(text) {
  const get = k => (text.match(new RegExp('^\\s*' + k + '\\s*=\\s*(\\S.*?)\\s*$', 'im')) || [])[1] || '';
  const end = get('Endpoint').match(/^\[?([^\]]+?)\]?:(\d+)$/), r = { public_key: get('PublicKey'), shared_key: get('PresharedKey'), networks: get('AllowedIPs').split(/[\s,]+/).filter(x => x.includes('.')) };
  if (!r.public_key || !r.networks.length) throw new Error(t('This text is not complete. It has to contain the lines PublicKey and AllowedIPs.'));
  return { ...r, shared: !!r.shared_key, host: end ? end[1] : '', port: end ? +end[2] : 0 };
}

function siteDialog(p) {
  const lans = S.config.interfaces.filter(i => i.type !== 'wan' && !i.disabled).map(i => [i.id, i.name]);
  dialog(p ? t('Edit site') : t('Add site'), [
    ['name', t('Name'), 'text', t('Office'), t('What you call the other side.')],
    ...(p ? [] : [['how', t('Details of the other side'), 'select', [['paste', t('Paste the text it shows')], ['hand', t('Enter them one by one')]], t('On the second machine, AiSense shows this text on this page under Enter on the second machine. Choose one by one for pfSense and other devices.')],
      ['text', t('Text of the other side'), 'lines', undefined, t('Everything, starting with [Peer].')]]),
    ['public_key', t('Public key'), 'text', '', t('Of the other side. In pfSense: VPN, WireGuard, the tunnel, Public Key.')],
    ['networks', t('Networks behind it'), 'rows', { hint: '192.168.20.0/24', add: t('Add a network') }, t('The LANs of the other side. They must differ from yours: two sites that both use 192.168.1.x cannot be joined, one has to change its LAN address first.')],
    ['host', t('Address of the other side'), 'text', 'office.example.com', t('A name or an IP. A name is looked up again when the other side gets a new address. Leave it empty if the other side cannot be reached from the Internet: then it has to connect to this one.')],
    ['port', t('UDP port'), 'text', '51820', t('The port of WireGuard on the other side.')],
    ['shared', t('Use a shared key as well'), 'check', undefined, t('Optional second lock. It must be the same on both sides.')],
    ['shared_key', t('Shared key'), 'password', p?.shared ? kept : t('Empty: make a new one'), t('In pfSense: Pre-shared Key.')],
    ['reach', t('The second machine may reach'), 'checks', lans, t('Machines there can open connections to these networks. Untick all if only this side should reach the other one. What your machines may reach there is decided by the rules of each LAN.')],
    ['admin', t('May manage AiSense'), 'check', undefined, t('Lets every machine of the other side open this page and SSH. The password is still needed.')],
    ['enabled', t('On'), 'check', undefined, t('Turn off to cut the connection without deleting it.') + (S.config.vpn?.enabled ? '' : ' ' + t('The VPN is off now. Saving turns it on when you press Apply: its port opens on WAN, and phones and laptops added before can connect again.'))],
  ], p ? { ...p, port: String(p.port || 51820), enabled: !p.disabled } : { how: 'paste', port: '51820', enabled: true, reach: lans.filter(([id]) => S.config.interfaces.find(i => i.id === id).type === 'lan').map(([id]) => id) },
  v => {
    if (!p && v.how === 'paste') Object.assign(v, readPeer(v.text.join('\n')));
    else if (!/^\d+$/.test(v.port)) throw new Error(t('The port must be a number.'));
    return edit(c => {
      const n = { id: p?.id || newID(), name: v.name, public_key: v.public_key, networks: v.networks, host: v.host, port: +v.port, shared: v.shared, shared_key: v.shared ? v.shared_key : '', reach: v.reach, admin: v.admin, disabled: !v.enabled };
      c.vpn ||= {}; c.vpn.enabled = true;
      c.vpn.sites = p ? c.vpn.sites.map(x => x.id === p.id ? n : x) : [...(c.vpn.sites || []), n];
    });
  }, (k, v) => k === 'text' ? v.how === 'paste' : ['public_key', 'networks', 'host', 'port', 'shared'].includes(k) ? p || v.how === 'hand' : k === 'shared_key' ? v.shared && (p || v.how === 'hand') : true, undefined, { two: true, hide: ['text', 'public_key', 'networks', 'host', 'port', 'shared', 'shared_key'] });
}

function sitePage() {
  const v = S.config.vpn || {}, list = v.sites || [], box = h('div', {}), mine = h('div', {}, t('Loading…'));
  const text = s => { const pre = h('pre', { class: 'mono' }, s); return [pre, h('div', { class: 'row' }, btn(t('Copy'), async () => { try { await navigator.clipboard.writeText(s); toast(t('Copied')); } catch { getSelection().selectAllChildren(pre); toast(t('Press Ctrl+C to copy.')); } }))]; };
  const show = async p => {
    let s; try { s = await api('POST', `vpn/sites/${p.id}/config`); } catch (e) { toast(e.message); return; }
    const d = h('dialog', { class: 'two' }, h('h3', {}, t('Settings for {0}', p.name)), h('p', { class: 'gap' }, t('Copy this to the second machine. If it runs AiSense: VPN, Site-to-site, Add site, and paste the text there.')), text(s),
      p.shared ? notice(t('This text contains the shared key. Do not send it through a chat.')) : null, h('div', { class: 'row' }, btn(t('Close'), () => d.close())));
    d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal();
  };
  const draw = s => box.replaceChildren(table([t('Name'), t('State'), t('Networks behind it'), t('Address'), t('Received'), t('Sent'), ''], list.map(p => {
    const x = v.enabled && s?.sites.find(y => y.id === p.id), seen = x && !x.handshake.startsWith('0001');
    return h('tr', { class: p.disabled ? 'off' : '' }, td(h('b', {}, p.name)), td(p.disabled || !v.enabled ? badge('', t('Off')) : !x ? badge('warn', t('Not applied yet')) : x.online ? badge('pass', t('Connected')) : seen ? badge('warn', t('Last seen {0}', when(x.handshake))) : badge('warn', t('Never connected'))),
      td(p.networks.map(n => h('div', { class: 'mono' }, n))), td(p.host ? `${p.host}:${p.port || 51820}` : x?.endpoint || t('It connects to us'), 'mono'), td(x ? bytes(x.received) : '', 'num'), td(x ? bytes(x.sent) : '', 'num'),
      td(!S.user.admin ? null : h('span', { class: 'row tools' }, btn(t('Enter on the second machine'), () => show(p), 'small'), tool('edit', t('Edit'), () => siteDialog(p)), tool('del', t('Delete'), () => { if (confirm(t('Delete {0}? The two networks are no longer connected.', p.name))) act(() => edit(c => { c.vpn.sites = c.vpn.sites.filter(y => y.id !== p.id); })); }, { class: 'danger' }))));
  }), t('No other sites yet. Press Add site.')));
  draw();
  api('GET', 'vpn', undefined, true).then(s => {
    if (!box.isConnected) return;
    draw(s);
    mine.replaceChildren(...(s.share ? [h('p', { class: 'help gap' }, t('Copy the text below to the second machine, the one at the other place. If it runs AiSense: open VPN, Site-to-site, Add site, and paste it there. The text holds no password.')), ...text(s.share),
      s.private && !v.host ? notice(t('The WAN address {0} is a private one, so the other side cannot connect to it. It is enough if one of the two sides can be reached from the Internet.', s.wan)) : null].filter(Boolean)
      : [h('p', {}, t('The VPN is off, so this machine has no key yet.')), S.user.admin ? btn(t('Turn on the VPN'), () => act(() => edit(c => { c.vpn = { ...(c.vpn || {}), enabled: true }; }), t('Saved to the draft. Press Apply to put it into effect.')), 'primary') : null].filter(Boolean)));
  }, e => { mine.textContent = e.message; });
  return [head('Site-to-site', t('Joins the network of another place, such as an office and a shop, with yours. Machines on both sides reach each other as if they were in one building; everything in between is encrypted.'), S.user.admin ? btn(t('Add site'), () => siteDialog(), 'primary') : null),
    h('section', { class: 'panel' }, h('h3', {}, t('Sites')), box), h('section', { class: 'panel' }, h('h3', {}, t('Enter on the second machine')), mine),
    h('section', { class: 'panel' }, h('h3', {}, t('Good to know')), h('p', { class: 'help' }, t('Uses the port, key and MTU of the WireGuard page. If the connection is down, traffic for the other side is dropped and never goes out to the Internet unencrypted. IPv4 only. Phones and laptops from the WireGuard page reach this network, not the other sites.')))];
}

// One of the two answers the LAN: the forwarder asks other servers, the
// resolver looks names up itself. The page of the other one offers to switch.
function dnsPage(resolver) {
  const name = resolver ? 'DNS Resolver' : 'DNS Forwarder', other = resolver ? 'DNS Forwarder' : 'DNS Resolver';
  const about = resolver ? t('AiSense looks names up itself, from the root servers. No DNS provider is needed; a name not asked before takes a little longer.') : t('AiSense passes the questions of your machines to the DNS servers you choose. Fast, and can be encrypted.');
  if (!!S.config.dns.recursive !== resolver) {
    const enable = async () => {
      if (resolver) await ensureInstalled('recursive', 'unbound');
      await edit(c => { c.dns.recursive = resolver; if (resolver) { c.dns.encrypt = false; c.dns.from_provider = false; } });
    };
    return [head(name, about), h('section', { class: 'panel' }, h('p', { class: 'gap' }, badge('warn', t('Off')), ' ', t('{0} is answering now. Only one of the two can be on.', other)),
      S.user.admin ? h('div', { class: 'row' }, h('button', { type: 'button', class: 'primary', onclick: () => act(enable) }, t('Turn on {0}', name))) : null)];
  }
  const d = S.config.dns, up = d.upstreams, box = h('div', {}, t('Testing…'));
  const plainNow = S.warnings.find(w => w.startsWith('Encrypted DNS is not answering. To keep'));
  const known = [['1.1.1.1, 9.9.9.9', t('Cloudflare and Quad9 (1.1.1.1, 9.9.9.9)')], ['8.8.8.8, 8.8.4.4', 'Google (8.8.8.8, 8.8.4.4)'], ['1.1.1.1, 1.0.0.1', 'Cloudflare (1.1.1.1, 1.0.0.1)'], ['1.1.1.3, 1.0.0.3', t('Cloudflare, blocks malware and adult sites (1.1.1.3, 1.0.0.3)')], ['9.9.9.9, 149.112.112.112', t('Quad9, blocks malware (9.9.9.9, 149.112.112.112)')], ['94.140.14.14, 94.140.15.15', t('AdGuard, blocks ads and trackers (94.140.14.14, 94.140.15.15)')]];
  const open = () => resolver
    ? dialog(name, [['dnssec', t('DNSSEC'), 'check', undefined, t('Refuses answers that were changed on the way, for domains that sign theirs. The clock must be right.')]],
      { dnssec: d.dnssec }, v => edit(c => { c.dns.dnssec = v.dnssec; }))
    : dialog(t('DNS servers'), [['dns', t('Where to look up names'), 'pick', { groups: [[t('Popular services'), known]], other: t('Enter other servers…'), hint: '1.1.1.1, 8.8.8.8' }, t('These servers turn names such as example.com into addresses. Two servers are better than one: if the first fails, the second answers. Some also block malware or adult sites.')],
    ['dnssec', t('DNSSEC'), 'check', undefined, t('Refuses answers that were changed on the way, for domains that sign theirs. The clock must be right.')],
    ['encrypt', t('Encrypt DNS'), 'check', undefined, t('Your provider and others on the way cannot read or change which names are looked up (DNS over TLS, port 853). Only lookups are affected: games, calls and downloads are not slower. For a server not in the list, add the name on its certificate: 192.0.2.1#dns.example.com.')],
    ['strict', t('Never in plain text'), 'check', undefined, t('If encryption stops working, names are then not looked up at all instead of being asked in plain text for a while. Safer against someone on the line blocking port 853; the network may stand still until it works again.')]],
    { dns: up.join(', '), encrypt: d.encrypt, strict: !!d.strict, dnssec: d.dnssec }, v => edit(c => { c.dns = { ...c.dns, upstreams: v.dns.split(/[\s,]+/).filter(Boolean), dnssec: v.dnssec, encrypt: v.encrypt, strict: v.encrypt && v.strict }; }),
      (k, v) => k !== 'strict' || v.encrypt);
  const test = async () => {
    box.textContent = t('Testing…');
    try {
      const l = (await api('GET', 'internet', undefined, true)).filter(p => p.kind === 'dns');
      box.replaceChildren(l.length ? h('ul', { class: 'checks' }, l.map(p => probe(p, l.some(x => x.ok)))) : t('Not set'));
    } catch (e) { box.textContent = e.message; }
  };
  test();
  return [head(name, about),
    h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, resolver ? name : t('DNS servers')), btn(t('Change'), open, 'small')),
      h('p', { class: 'gap' }, badge('pass', t('Turned on')), ' ', resolver ? badge(d.dnssec ? 'pass' : 'warn', d.dnssec ? t('DNSSEC on') : t('DNSSEC off')) : known.find(([v]) => v === up.join(', '))?.[1] || up.join(', ') || t('Not set')),
      resolver ? null : h('p', { class: 'dot-hint' }, badge(d.encrypt && !plainNow ? 'pass' : 'warn', d.encrypt ? plainNow ? t('Plain for now') : t('Encrypted') : t('Not encrypted')), ' ', d.encrypt ? plainNow ? ts(plainNow) : t('Your provider cannot see which names are looked up here.') : t('Your provider can read which names are looked up. Press Change to encrypt them.'), dotHelp()),
      !resolver && S.user.admin && dotPossible() ? h('div', { class: 'row' }, h('span', {}, t('This connection can encrypt it.')), btn(t('Turn on encryption'), turnOnDot, 'small primary')) : null),
    h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Do they answer?')), btn(t('Test again'), test, 'small')), h('p', { class: 'help' }, t('Tests the settings in effect now, not changes that still have to be applied.')), box),
    dnsNamesPanel('hosts'), dnsNamesPanel('domains'),
    settingsForm([['dnsmore', t('More settings'), [
      ['domain', t('Domain of the LAN'), 'text', 'home.arpa', t('Added to short names: a machine called nas is then also nas.home.arpa. Leave empty for none. Do not use a domain that exists on the Internet.')],
      ...(resolver ? [] : [['from_provider', t('Provider DNS'), 'check', t('Ask the DNS servers of the provider too'), t('Uses the servers announced on WAN besides the ones above. Not possible while DNS is encrypted.')]]),
      ['log_queries', t('Query log'), 'check', t('Record every DNS query'), t('To find a fault. Every name your network looks up is written to disk: much writing that wears out an SSD, and whoever can read the log sees which sites are visited. Turn it off afterwards.')],
      ['rebind_protect', t('Rebinding protection'), 'check', t('Refuse private addresses in answers from the Internet'), t('Stops a web site from reaching devices inside your network through your browser. Names you enter above are not affected.')]]]],
    { domain: d.domain || '', log_queries: !!d.log_queries, from_provider: !!d.from_provider, rebind_protect: !!d.rebind_protect },
    v => edit(c => { Object.assign(c.dns, { domain: v.domain.trim(), log_queries: v.log_queries, from_provider: v.from_provider, rebind_protect: v.rebind_protect }); }),
    () => true, t('Saved to the draft. Press Apply to put it into effect.'))];
}

// Names answered here (hosts), and domains asked at another server (domains).
function dnsNamesPanel(kind) {
  const hosts = kind === 'hosts', key = hosts ? 'name' : 'domain', l = S.config.dns[kind] || [];
  const change = f => edit(c => { c.dns[kind] = c.dns[kind] || []; f(c.dns[kind]); });
  const open = (e, k) => dialog(hosts ? t('Host name') : t('Forwarded domain'), [
    [key, hosts ? t('Name') : t('Domain'), 'text', hosts ? 'nas' : 'company.local', hosts ? t('A short name such as nas, or a full one such as nas.example.com.') : t('Names in this domain, and below it, are asked at the server given here.')],
    ['ip', hosts ? t('IP address') : t('DNS server'), 'text', hosts ? '192.168.1.10' : '10.0.0.1', hosts ? t('The address the name stands for.') : t('IP address of the server that knows this domain, for example one reached over the VPN.')],
    ['note', t('Note'), 'text', '', t('Why it is here, for later.')],
  ], e ? { ...e, note: e.note || '' } : { [key]: '', ip: '', note: '' }, v => change(x => { const n = { [key]: v[key].trim(), ip: v.ip.trim(), note: v.note.trim() }; if (e) x[k] = n; else x.push(n); }));
  return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, hosts ? t('Host names') : t('Forwarded domains')), S.user.admin ? h('button', { type: 'button', class: 'small', onclick: () => open() }, icon('add'), h('span', {}, t('Add'))) : null),
    table([hosts ? t('Name') : t('Domain'), hosts ? t('IP address') : t('DNS server'), t('Note'), ''], l.map((e, k) => h('tr', {}, td(e[key], 'mono'), td(e.ip, 'mono'), td(e.note || ''),
      S.user.admin ? tools(() => open(e, k), () => act(() => change(x => { x.splice(k, 1); }))) : td(''))), t('Nothing here yet.')));
}

const span = s => { const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60); return d ? t('{0} days {1} hours', d, h) : h ? t('{0} hours {1} minutes', h, m) : t('{0} minutes', m); };
function ifaceStatus() {
  const cards = h('div', {}, t('Loading…')), net = h('div', {}, t('Testing…'));
  const modes = { static: t('Static'), dhcp: 'DHCP', pppoe: 'PPPoE', external: t('Not managed') };
  // One block for each subject, IPv4 and IPv6 apart as on pfSense.
  const block = (title, rows) => rows.some(([, v]) => v) && h('div', {}, h('h4', {}, title), h('dl', { class: 'pairs' }, rows.filter(([, v]) => v).flatMap(([k, v]) => [h('dt', {}, k), h('dd', {}, v)])));
  const n = x => x.toLocaleString(locale);
  const mono = v => v && h('span', { class: 'mono' }, v);
  const modules = {}; // kept over redraws, each reads its module by itself
  const list = l => l.length ? l.map(a => h('div', { class: 'mono' }, a)) : null;
  const card = i => {
    const v4 = i.addresses.filter(a => !a.includes(':')), local = i.addresses.filter(a => /^fe80:/i.test(a)), v6 = i.addresses.filter(a => a.includes(':') && !local.includes(a));
    const wan = S.config.interfaces.find(x => x.id === i.id)?.type === 'wan', lease = i.lease > 0 ? span(i.lease) : null;
    return h('section', { class: 'panel' },
      h('div', { class: 'row between' }, h('div', { class: 'row' }, h('h3', {}, i.name), h('span', { class: 'dim mono' }, devName(i.device)), badge(i.up ? 'pass' : 'block', i.up ? t('Connected') : t('Not connected'))),
        ['dhcp', 'pppoe'].includes(i.mode) && S.user.admin ? btn(i.mode === 'pppoe' ? t('Reconnect') : t('Renew address'), () => act(async () => { await api('POST', `interfaces/${i.id}/renew`); await load(); }, t('Request sent, the state updates in a few seconds')), 'small') : null),
      i.problem ? notice(ts(i.problem)) : null,
      upFor(i.id) ? h('p', {}, upFor(i.id)) : null,
      h('div', { class: 'blocks' },
        block('IPv4', [[t('Connection type'), modes[i.mode]], [t('Address'), list(v4) || t('none yet')], ['Gateway', mono(i.gateway)], [t('Address valid for'), i.mode === 'dhcp' && lease], ['DNS', wan && S.config.dns.upstreams.join(', ')],
          [t('PPPoE session'), !i.since.startsWith('0001') && span(Math.max(0, (Date.parse(S.status.time) - Date.parse(i.since)) / 1000))]]),
        block('IPv6', [[t('Connection type'), i.mode6 && { static: t('Static'), dhcp: 'DHCPv6', slaac: 'SLAAC', track: t('Track WAN') }[i.mode6]], [t('Address'), list(v6)], ['Link-local', list(local)], ['Gateway', mono(i.gateway6)], [t('Address valid for'), i.mode !== 'dhcp' && lease]]),
        block(t('Network card'), [[t('Cable'), i.link ? t('Plugged in') + (i.speed ? `, ${n(i.speed)} Mbit/s` : '') + (i.duplex ? `, ${i.duplex}-duplex` : '') : t('No cable')], ['MAC', mono(i.mac)], ['MTU', i.mtu && String(i.mtu)], [t('Cable changes'), i.mac && n(i.link_changes)]]),
        i.mac && (modules[i.id] ||= modulePanel(i.id, true)),
      i.mac && h('div', { class: 'scroll' }, h('table', {}, h('thead', {}, h('tr', {}, [t('Status'), t('Received'), t('Sent')].map(x => h('th', {}, x)))), h('tbody', {}, [
        [t('Now'), rates[i.id] ? bits(rates[i.id][0]) : '…', rates[i.id] ? bits(rates[i.id][1]) : '…'], [t('Data'), withPort(i.in.bytes, i.port?.[0]), withPort(i.out.bytes, i.port?.[1])], [t('Packets'), n(i.in.packets), n(i.out.packets)],
        [t('Errors'), n(i.in.errors), n(i.out.errors)], [t('Dropped'), n(i.in.dropped), n(i.out.dropped)]].map(r => h('tr', {}, r.map((x, k) => td(x, k ? 'num' : '')))))))));
  };
  const load = async () => { try { // As on pfSense only ports in use are listed: not the ones switched off or never set up.
      cards.replaceChildren(...(await api('GET', 'interfaces', undefined, true)).filter(i => inUse(i.id)).map(card)); } catch (e) { cards.textContent = e.message; } };
  const test = async () => {
    net.textContent = t('Testing…');
    try {
      const l = await api('GET', 'internet', undefined, true), dns = l.some(p => p.kind === 'dns' && p.ok);
      net.replaceChildren(h('p', { class: 'gap' }, badge(dns ? 'pass' : 'block', dns ? t('Internet works') : t('No Internet'))), h('ul', { class: 'checks' }, l.map(p => probe(p, dns))),
        l.some(p => p.kind === 'gateway') ? '' : notice(t('WAN has no gateway.')));
    } catch (e) { net.textContent = e.message; }
  };
  load(); test();
  const timer = setInterval(() => { if (!cards.isConnected) clearInterval(timer); else if (!document.hidden && !document.querySelector('dialog')) load(); }, 3000);
  return [head(t('Interface status'), t('Updated every 3 seconds. Settings are under Interfaces.'), btn(t('Settings'), () => go('assign'))),
    h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Internet connection')), btn(t('Test again'), test, 'small')), net), cards];
}

// Several ways to the Internet, like pfSense's System, Routing.
let routeTab = 'gateways', wayState = null;
const lineText = (l, active) => l.state === 'up' ? [active ? t('in use') : t('ready, not in use'), l.pinged && l.delay ? msTo(l) : '', l.loss ? t('{0}% lost', l.loss) : ''].filter(Boolean).join(' · ') : l.state === 'down' ? ts(l.why) : t('none');
function routingPage() {
  const tabs = [['gateways', t('Gateways'), gatewaysTab], ['groups', t('Gateway groups'), gatewayGroupsTab], ['static', t('Static routes'), staticTab]];
  const pick = k => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; routeTab = k; drawPage(); };
  return [head(t('Routing'), t('Which way traffic leaves this machine. A second WAN is added under Interface assignments.')),
    tabBar(tabs, routeTab, pick), tabs.find(([k]) => k === routeTab)[2]()];
}
// watchWays redraws one part of the page every two seconds.
const watchWays = (box, draw) => {
  const load = async () => { try { wayState = await api('GET', 'gateways', undefined, true); if (box.isConnected || !timer) draw(wayState); } catch { /* the bar says so */ } };
  let timer = null; if (wayState) draw(wayState);
  load().then(() => { timer = setInterval(() => { if (!box.isConnected) clearInterval(timer); else if (!document.hidden && !document.querySelector('dialog')) load(); }, 2000); });
};
// Whose address is pinged, for those everyone knows.
const pingNames = { '1.1.1.1': 'DNS Cloudflare', '1.0.0.1': 'DNS Cloudflare', '2606:4700:4700::1111': 'DNS Cloudflare', '8.8.8.8': 'DNS Google', '8.8.4.4': 'DNS Google', '2001:4860:4860::8888': 'DNS Google', '9.9.9.9': 'DNS Quad9' };
const pingName = a => pingNames[a] ? `${pingNames[a]} (${a})` : a;
const msTo = l => l.target ? t('{0} ms to {1}', l.delay.toFixed(l.delay < 10 ? 1 : 0), pingNames[l.target] || l.target) : `${l.delay.toFixed(l.delay < 10 ? 1 : 0)} ms`;
// Behind the "i" next to a ping time: where the ping goes and where that is set.
function pingHelp(w) {
  const show = () => {
    const own = w.health?.monitor || [];
    const d = h('dialog', {}, h('form', { method: 'dialog' }, h('h3', {}, t('Ping of {0}', w.name)), h('div', { class: 'help-text' },
      w.health?.off ? h('p', {}, t('This WAN is not monitored: nothing is pinged. Only a pulled cable or a lost address counts as a failure.'))
        : [h('p', {}, t('AiSense pings the addresses below through this WAN. The time shown is how long they take to answer:')),
          h('ul', {}, (own.length ? own : ['1.1.1.1', '8.8.8.8', '2606:4700:4700::1111', '2001:4860:4860::8888']).map(a => h('li', {}, pingName(a)))),
          h('p', {}, own.length ? t('These were entered by hand.') : t('These are the automatic ones, of Cloudflare and Google. The IPv6 ones are used when the WAN has IPv6.')),
          h('p', {}, t('Once a second when there are several WANs, every 5 seconds when there is only one. A PPPoE line that connects on demand is not pinged.'))],
      h('p', {}, t('This time is to the servers above only. It does not apply to other servers: a game, a website or a meeting may answer faster or slower.')),
      h('p', {}, ...t('To change: Routing, {0}, the pencil of this WAN, Monitor IP. Then press Apply.', '\u0001').split('\u0001').flatMap((part, n) => n ? [h('button', { type: 'button', class: 'link', onclick: () => { d.close(); go('gateways'); } }, 'Gateways'), part] : [part]))),
    h('div', { class: 'row' }, h('button', { class: 'primary' }, t('Close')))));
    d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal();
  };
  return h('button', { type: 'button', class: 'info', 'aria-label': t('Where does the ping go?'), onclick: show }, 'i');
}
const lineBadge = l => badge(l.state === 'up' ? 'pass' : l.state === 'down' ? 'block' : '', l.state === 'up' ? t('Online') : l.state === 'down' ? t('Offline') : t('none'));
function gatewayDialog(w) {
  const g = w.health || {}, auto = (v, d) => v ? String(v) : d;
  dialog(t('Gateway of {0}', w.name), [
    ['monitor', t('Monitor IP'), 'rows', { add: t('Add an address'), hint: '1.1.1.1' }, t('AiSense pings these addresses through this WAN: once a second when there are several WANs, every 5 seconds when there is only one. It works as long as one of them answers. Empty: 1.1.1.1 and 8.8.8.8, and their IPv6 addresses. Your provider\'s own router is a poor choice: it still answers when the Internet behind it is gone.')],
    ['off', t('Do not monitor'), 'check', undefined, t('No pings. Only a pulled cable or a lost address then counts as a failure. For lines paid by volume, or providers that block ping. Never needed for PPPoE that connects on demand: that is not pinged anyway.')],
    ['force_down', t('Mark as down'), 'check', undefined, t('Treats this WAN as if it did not work, for example during repairs. Its interface stays on.')],
    ['down', t('Fails after (seconds)'), 'pick', { groups: [['', [['3', t('Fast: 3 seconds')], ['', t('Balanced: 6 seconds')], ['12', t('Slow: 12 seconds')]]]], other: t('Another number of seconds…'), hint: '20', blank: true }, t('How long no address may answer before another WAN takes over. Less reacts faster, but a short hiccup is then enough to interrupt games and calls. It is used again once it has worked for 5 seconds.')],
    ['loss', t('Packet loss limit (%)'), 'text', t('Not used'), t('Counts as not working when more pings than this are lost within 30 seconds, for example 20. Empty: only complete silence counts.')],
    ['delay', t('Latency limit (ms)'), 'text', t('Not used'), t('Counts as not working when answers take longer than this on average, for example 300. Empty: the delay does not matter. Do not set it too low: a full line also answers slowly.')]],
    { monitor: g.monitor || [], off: g.off, force_down: g.force_down, down: g.down === 6 ? '' : auto(g.down, ''), loss: auto(g.loss, ''), delay: auto(g.delay, '') },
    v => { for (const [k, n] of [['down', t('Fails after (seconds)')], ['loss', t('Packet loss limit (%)')], ['delay', t('Latency limit (ms)')]]) if (v[k] && !/^\d+$/.test(v[k])) throw new Error(t('{0} must be a number.', n));
      return edit(x => { x.interfaces.find(i => i.id === w.id).health = { monitor: v.monitor, off: v.off, force_down: v.force_down, down: +v.down || 0, loss: +v.loss || 0, delay: +v.delay || 0 }; }); },
    (k, v) => !['monitor', 'down', 'loss', 'delay'].includes(k) || !v.off);
}
function gatewaysTab(only) {
  const c = S.config, wans = wansOf(c), many = wans.length > 1, r = c.routing || {}, box = h('div', {}, t('Loading…')), log = h('div', {});
  const heads = [t('Name'), 'Gateway', t('State'), t('Latency'), t('Packet loss'), t('Monitor IP'), ''];
  watchWays(box, v => {
    box.replaceChildren(table(heads, wans.map(w => {
      const s = v.wans.find(x => x.id === w.id), lines = s ? [s.v4, s.v6].filter((l, n) => !n || l.state !== 'none') : [], each = f => lines.map(l => h('div', {}, f(l)));
      const family = l => h('span', { class: 'dim' }, l === s.v4 ? 'IPv4: ' : 'IPv6: ');
      // With both families every line says which one it is, not the address alone.
      const tagged = f => each(l => [lines.length > 1 ? family(l) : null, f(l)]);
      return h('tr', {}, td([h('button', { type: 'button', class: 'link', onclick: () => go('iface:' + w.id) }, w.name), s?.active ? h('div', { class: 'dim' }, t('in use')) : null]), td(each(l => [family(l), l.gateway || '–']), 'mono'),
        td(s ? tagged(l => [lineBadge(l), l.state === 'down' ? h('div', { class: 'dim' }, ts(l.why)) : null]) : h('span', { class: 'dim' }, t('Not in effect yet. Press Apply.'))), td(tagged(l => l.pinged && l.delay ? msTo(l) : '–')), td(tagged(l => l.pinged ? l.loss + '%' : '–')),
        td(h('span', {}, w.health?.off ? t('Not monitored') : w.health?.monitor?.join(', ') || t('Automatic'), pingHelp(w))), td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => gatewayDialog(w)))));
    })));
    log.replaceChildren(...(v.events.length ? [h('section', { class: 'panel' }, h('h3', {}, t('Recent changes')), table([t('Time'), t('Name'), t('State')], v.events.slice(0, 15).map(e => h('tr', {}, td(when(e.time)), td(e.name), td(e.up ? badge('pass', t('Online')) : [badge('block', t('Offline')), h('div', { class: 'dim' }, ts(e.why))])))))] : []));
  });
  const form = many ? settingsForm([['way', t('Default way to the Internet'), [
    ['default', t('Default gateway'), 'select', [['', t('Automatic: {0}', wans.map(w => w.name).join(', '))], ...(r.groups || []).map(g => [g.id, t('Group {0}', g.name)]), ...wans.map(w => [w.id, t('Only {0}', w.name)])], t('For everything no rule sends elsewhere. Automatic: the first WAN that works, in this order; back to the earlier one once it works again. A group: as set on the next tab, for example to share the load. Only: no other WAN takes over when it fails.')],
    ['sticky', t('Sticky connections'), 'check', t('When WANs share the load, keep each machine on one of them'), t('Some banks and games end a session when the address changes between two connections. Turn on if that happens. The load is then shared by machine, no longer by connection, so one machine never gets more than one line.')]]]],
    { default: r.default || '', sticky: r.sticky }, v => edit(x => { x.routing = { ...x.routing, default: v.default, sticky: v.sticky }; }), () => true, t('Saved to the draft. Press Apply to put it into effect.')) : null;
  return [h('section', { class: 'panel' }, box), only === true ? null : form, log];
}

function gatewayStatusPage() {
  return [head('Gateways'), ...gatewaysTab(true)];
}
function gatewayGroupsTab() {
  const c = S.config, wans = wansOf(c), list = c.routing?.groups || [], tier = n => t('Tier {0}', n);
  if (wans.length < 2) return h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('A group needs at least two WANs. Add another one under Interface assignments.')), btn(t('Interface assignments'), () => go('assign'), 'primary'));
  const open = g => dialog(g ? t('Edit gateway group') : t('Add gateway group'), [
    ['name', t('Name'), 'text', t('Both lines'), t('Shown in rules and as the default gateway.')],
    noteField, ...wans.flatMap((w, n) => [[null, w.name, 'title'], ['t_' + w.id, t('Tier of {0}', w.name), 'select', [['0', t('Not in this group')], ...[1, 2, 3, 4, 5].map(k => [String(k), tier(k)])], n ? '' : t('The lowest tier is used first. WANs in the same tier share the load. A higher tier takes over only when nothing below it works. So: tier 1 for both shares, tier 1 and 2 keeps the second in reserve.')],
      ['w_' + w.id, t('Weight of {0}', w.name), 'text', '1', n ? '' : t('Only for sharing: how many connections it gets compared with the others in its tier. A line of 300 Mbit/s and one of 100: weights 3 and 1. One download still uses one line only.')]])],
    Object.assign({ name: g?.name || '', description: g?.description || '' }, ...wans.map(w => { const m = g?.members.find(y => y.wan === w.id); return { ['t_' + w.id]: String(m ? m.tier : g ? 0 : 1), ['w_' + w.id]: String(m?.weight || 1) }; })),
    v => { for (const w of wans) if (!/^\d+$/.test(v['w_' + w.id] || '1')) throw new Error(t('{0} must be a number.', t('Weight of {0}', w.name)));
      // A WAN that is off is not asked about here and keeps its place.
      const members = [...(g?.members || []).filter(m => !wans.some(w => w.id === m.wan)), ...wans.filter(w => v['t_' + w.id] !== '0').map(w => ({ wan: w.id, tier: +v['t_' + w.id], weight: +v['w_' + w.id] || 1 }))];
      return edit(x => { x.routing ||= {}; x.routing.groups ||= []; const n = { id: g?.id || nextID('gw', 1, x.routing.groups), name: v.name, description: v.description, members }; if (g) x.routing.groups[x.routing.groups.findIndex(y => y.id === g.id)] = n; else x.routing.groups.push(n); }); },
    (k, v) => !k.startsWith('w_') || v['t_' + k.slice(2)] !== '0');
  const del = g => {
    const n = c.rules.filter(r => r.gateway === g.id).length;
    if (confirm(n ? t('Delete group {0}? The {1} rules that use it then take the default way; those that may only use it are deleted.', g.name, n) : t('Delete group {0}?', g.name))) act(() => edit(x => {
      x.routing.groups = x.routing.groups.filter(y => y.id !== g.id); if (x.routing.default === g.id) x.routing.default = '';
      x.rules = x.rules.filter(r => r.gateway !== g.id || !r.gateway_strict); for (const r of x.rules) if (r.gateway === g.id) r.gateway = '';
    }));
  };
  const now = new Map(list.map(g => [g.id, h('span', {}, '…')]));
  watchWays([...now.values()][0] || h('i'), v => { for (const [id, el] of now) el.textContent = v.groups[id] ? v.groups[id].map(ifName).join(', ') || t('none works') : t('Not in effect yet. Press Apply.'); });
  return listTab(t('Joins WANs so that they share the load or stand in for each other. Choose a group as the default gateway, or in a rule for the traffic it should carry.'),
    [t('Name'), t('Members'), t('In use now'), t('Description')], list.map(g => h('tr', {}, td([h('b', {}, g.name), c.routing.default === g.id ? h('div', { class: 'dim' }, t('Default gateway')) : null]), td([...g.members].sort((a, b) => a.tier - b.tier).map(m => h('div', {}, `${tier(m.tier)}: ${ifName(m.wan)}${m.weight > 1 ? ' ×' + m.weight : ''}`))), td(now.get(g.id)), td(g.description), tools(() => open(g), () => del(g)))), t('No gateway groups yet.'), () => open());
}
function staticTab() {
  const c = S.config, list = c.routing?.static || [], wans = wansOf(c);
  const open = s => dialog(s ? t('Edit static route') : t('Add static route'), [
    ['network', t('Destination network'), 'text', '10.20.0.0/16', t('The network, or one address, that should be reached this way.')],
    ['via', 'Gateway', 'pick', { groups: [['', wans.map(w => [w.id, w.name])]], other: t('Another router…'), hint: '192.168.1.2' }, t('A router in one of your networks that knows the way, or a WAN to always use for this destination. Machines behind another router need a rule of their own if they should reach the Internet through here.')],
    noteField, ['disabled', t('Turn off'), 'check', undefined, t('Keeps the route without using it.')]],
    s || { network: '', via: '' , disabled: false }, v => edit(x => { x.routing ||= {}; x.routing.static ||= []; if (s) Object.assign(x.routing.static.find(y => y.id === s.id), v); else x.routing.static.push({ id: newID(), ...v }); }));
  const bad = new Map(list.map(s => [s.id, h('div', { class: 'dim' })]));
  watchWays([...bad.values()][0] || h('i'), v => { for (const [id, el] of bad) el.textContent = v.problems?.[id] ? ts(v.problems[id]) : ''; });
  return listTab(t('For networks behind another router inside your network. Networks connected to this machine need no route.'),
    [t('Destination network'), 'Gateway', t('Description')], list.map(s => h('tr', { class: s.disabled ? 'off' : '' }, td([s.network, bad.get(s.id)], 'mono'), td(wans.find(w => w.id === s.via)?.name || s.via, 'mono'), td(s.description), tools(() => open(s), () => act(() => edit(x => { x.routing.static = x.routing.static.filter(y => y.id !== s.id); }))))), t('No static routes yet.'), () => open());
}

let serviceList = [];
const serviceName = s => s.names?.[lang] || ts(s.name);
const serviceState = { running: ['pass', t('Running')], failed: ['block', t('Failed')], stopped: ['warn', t('Stopped')], unused: ['', t('Not used')] };
function servicesPage() {
  const box = h('div', {}, t('Loading…'));
  const load = async () => {
    try { serviceList = await api('GET', 'services', undefined, true); } catch (e) { box.textContent = e.message; return; }
    box.replaceChildren(table([t('Services'), t('State'), t('What it does'), ''], serviceList.map(s => h('tr', {}, td(h('b', {}, serviceName(s)), 'nowrap'), td(badge(...serviceState[s.state])), td(ts(s.about)),
      td(h('span', { class: 'row tools' }, s.restart && S.user.admin ? [tool('restart', t('Restart the service'), () => act(() => api('POST', `services/${s.id}/restart`), t('Restarted {0}', serviceName(s))).then(load)),
        s.id === 'ssh' ? null : s.state === 'running' ? tool('stop', t('Stop the service'), () => confirm((s.id === 'dhcp' || s.id === 'dns' ? t('DHCP and DNS are one program: both stop.') + '\n\n' : '') + t('Stop {0}? It stays stopped until you start it, apply a change or restart the machine. The service watchdog starts it again if it watches it.', serviceName(s))) && act(() => api('POST', `services/${s.id}/stop`), t('Stopped')).then(load), { class: 'danger' })
          : tool('start', t('Start the service'), () => act(() => api('POST', `services/${s.id}/start`), t('Started')).then(load))] : null, tool('log', t('Logs'), () => openLog(s.id))))))));
  };
  load();
  return [head(t('Service status'), t('The services AiSense uses and the installed plugins. Restarting PPPoE interrupts the Internet for a few seconds.'), btn(t('Reload'), load)), h('section', { class: 'panel' }, box)];
}

let logTab = 'firewall';
// The logs are grouped as in pfSense; logTab is one source, or 'settings'.
function logs() {
  const groups = () => {
    const ids = serviceList.map(s => s.id), own = { system: ['aisense', 'web', 'network', 'ssh', 'time'], ppp: ['pppoe'], wireless: ['wifi'], dhcp: ['dhcp'], dns: ['dns', 'resolved'], vpn: ['openvpn', 'ipsec', 'wireguard'] };
    const taken = Object.values(own).flat();
    return [['firewall', t('Firewall'), ['firewall']], ['system', t('System'), own.system], ['ppp', 'PPP', own.ppp], ['wireless', 'Wireless', own.wireless], ['dhcp', 'DHCP', own.dhcp], ['dns', 'DNS', own.dns], ['vpn', 'VPN', own.vpn], ['machine', t('Hardware'), ['machine']],
      ['services', t('Services'), ids.filter(i => !taken.includes(i))], ['settings', t('Settings'), ['settings']]]
      .map(([k, n, l]) => [k, n, l.filter(i => i === 'firewall' || i === 'settings' || i === 'wireguard' || i === 'machine' || ids.includes(i))]).filter(g => g[2].length);
  };
  const body = h('div', {}), bar = h('div', { class: 'tabs', role: 'tablist' }), sub = h('div', { class: 'tabs', role: 'tablist' });
  const pick = k => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; logTab = k; draw(); };
  const draw = () => {
    if (page !== 'logs') return;
    const all = groups(), at = all.find(g => g[2].includes(logTab)) || all[0];
    bar.replaceChildren(...tabButtons(all.map(g => [g[0], g[1]]), at[0], k => pick(all.find(g => g[0] === k)[2][0])));
    sub.hidden = at[2].length < 2;
    sub.replaceChildren(...(sub.hidden ? [] : tabButtons(at[2].map(i => [i, i === 'wireguard' ? 'WireGuard' : serviceName(serviceList.find(s => s.id === i))]), logTab, pick)));
    body.replaceChildren(...[logTab === 'firewall' ? firewallLog() : logTab === 'settings' ? logSettings() : journal(logTab)].flat().filter(Boolean));
  };
  draw();
  api('GET', 'services', undefined, true).then(l => { const ids = x => x.map(s => s.id).join(); const same = ids(l) === ids(serviceList); serviceList = l; if (!same && page === 'logs' && bar.isConnected && !typing()) draw(); }, () => {});
  return [head(t('System Logs'), (S.config.logs || {}).oldest_first ? t('Oldest first.') : t('Newest first.')), bar, sub, body];
}
// What the logs take on this machine now.
function logsNow() {
  const box = h('section', { class: 'panel' }, h('h3', {}, t('Logs on this machine now')), h('p', {}, t('Loading…')));
  api('GET', 'logs/size', undefined, true).then(x => box.replaceChildren(...[
    box.firstChild,
    h('dl', { class: 'facts' }, [[t('All logs'), bytes(x.journal + x.ram + x.firewall + x.other)], [t('System log'), bytes(x.journal + x.ram)], [t('Firewall log'), bytes(x.firewall)], [t('Other files in /var/log'), bytes(x.other)],
      [t('Oldest line'), x.oldest && new Date(x.oldest).toLocaleString(locale)], [t('System log may grow to'), x.limit && bytes(x.limit) + (x.auto ? ` (${t('Automatic')})` : '')]].filter(([, v]) => v).map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v)))),
    x.ram > 0 && h('p', { class: 'warn' }, t('{0} of the system log is held in RAM and is lost at a restart. This happens after the disk was full; AiSense writes it to the disk again by itself once there is room.', bytes(x.ram))),
  ].filter(Boolean)), e => box.replaceChildren(box.firstChild, h('p', {}, e.message)));
  return box;
}
function logSettings() {
  const c = S.config, l = c.logs || {};
  const form = settingsForm([
    ['keep', t('Keeping and showing'), [
      ['days', t('Keep for (days)'), 'text', t('Until the space is full')],
      ['max_mb', t('Space for logs (MB)'), 'text', t('Automatic')],
      ['flush', t('Disk write interval'), 'text', t('Default: 5 seconds'), t('Firewall log lines are held in RAM for {0} seconds before they are written to the disk. A power cut loses the lines still in RAM.', l.flush_seconds || 5)],
      ['lines', t('Lines shown'), 'text', '500'],
      ['order', t('Order'), 'select', [['', t('Newest first')], ['old', t('Oldest first')]]],
      ['deny', t('Firewall log'), 'check', t('Log connections blocked by default')],
    ]],
    ['remote', t('Send to a log server'), [
      ['remote', t('Servers'), 'rows', { add: t('Add an address'), hint: '192.168.1.10:514' }],
      ['proto', t('Protocol'), 'select', [['', 'UDP'], ['tcp', 'TCP']]],
      ['send', t('What to send'), 'checks', [['firewall', t('Firewall log')], ['system', t('Everything else')]]],
    ]],
  ], { days: l.days || '', flush: l.flush_seconds || '', max_mb: l.max_mb || '', lines: l.lines || '', order: l.oldest_first ? 'old' : '', deny: c.log_default_deny, remote: l.remote || [], proto: l.remote_tcp ? 'tcp' : '', send: l.send || ['firewall', 'system'] },
  f => edit(x => { x.log_default_deny = f.deny; x.logs = { days: +f.days || 0, max_mb: +f.max_mb || 0, lines: +f.lines || 0, flush_seconds: +f.flush || 0, oldest_first: f.order === 'old', remote: f.remote.map(v => v.trim()).filter(Boolean), remote_tcp: f.proto === 'tcp', send: f.send }; }),
  () => true, t('Saved to the draft'));
  return [logsNow(), form, S.user.admin ? h('p', {}, btn(t('Clear all logs'), () => confirmDialog(t('Clear all logs'), h('div', {}, h('p', { class: 'gap' }, t('Every log on this machine is deleted: the system log, the firewall log, the files in /var/log and crash reports. This cannot be undone.')),
    h('p', { class: 'gap' }, t('Faults and attacks of the past can then no longer be looked up. Settings and rules stay as they are.'))), t('Clear all logs'), async () => { await api('POST', 'logs/clear'); toast(t('Logs cleared.')); }, true), 'danger')) : null];
}
let journalFilter = { minutes: '1440', text: '', level: 'normal', module: '' };
// One line as text for whoever looks for the fault: in English, with the place in the source.
const logLine = x => [new Date(x.time).toISOString(), x.level.toUpperCase(), x.code || x.unit.replace('.service', ''), x.raw, x.calls && `[${x.calls}]`].filter(Boolean).join('  ');
const spans = [['15', t('15 minutes')], ['60', t('1 hour')], ['1440', t('1 day')], ['10080', t('7 days')]];
const about = { machine: t('Errors Linux reports of the disk, the memory and other hardware.'), pppoe: t('The WAN PPPoE connection: finding the server, signing in, the IP received, why it dropped.'), dhcp: t('Which machines ask for and receive an IP, and Router Advertisement.'), dns: t('The DNS servers in use and name lookup errors. Errors in the settings of DHCP or DNS that stop both from starting are also here.'), network: t('Cables plugged in or out, the WAN getting its IP by DHCP.'), aisense: t('Everything the parts of AiSense write: sign-ins, configuration changes, connections, plugins. Below each line is the place in the source it comes from; send that along when you report a fault. Downloaded lines hold IP addresses and user names, but no passwords.') };
function journal(source) {
  const f = journalFilter, out = h('div', {}, t('Loading…'));
  let lines = [], shown = [];
  const module = h('select', { onchange: () => { f.module = module.value; show(); } });
  const show = () => {
    const q = f.text.toLowerCase(), names = [...new Set(lines.map(x => x.module).filter(Boolean))].sort(), l = shown = lines.filter(x => (!q || (x.text + ' ' + x.raw + ' ' + (x.code || '')).toLowerCase().includes(q)) && (!f.module || !names.includes(f.module) || x.module === f.module));
    module.replaceChildren(h('option', { value: '' }, t('All')), ...names.map(n => h('option', { value: n }, n))); module.value = names.includes(f.module) ? f.module : ''; module.parentElement.hidden = !names.length;
    out.replaceChildren(table([t('Time'), '', t('Message')], l.map(x => h('tr', {}, td(when(x.time), 'nowrap'), td(x.level === 'detail' ? h('span', { class: 'dim' }, t('Detail')) : x.level ? badge(x.level === 'error' ? 'block' : 'warn', x.level === 'error' ? t('Error') : t('Warning')) : ''), td([x.text, x.code ? h('div', { class: 'dim code' }, x.code + (x.calls && x.level ? ' ← ' + x.calls.replaceAll(' < ', ' ← ') : '')) : null], 'mono msg'))), t('No lines in this time span.')),
      lines.length === 500 ? h('p', { class: 'dim' }, t('Only the newest 500 lines are shown.')) : '');
  };
  const load = async () => { try { lines = (await api('GET', `journal/${encodeURIComponent(source)}?minutes=${f.minutes}&level=${f.level}`)).map(x => ({ ...x, raw: x.text, text: ts(x.text) })); show(); } catch (e) { out.textContent = e.message; } };
  load();
  const span = h('select', { onchange: () => { f.minutes = span.value; load(); } }, spans.map(([v, t]) => h('option', { value: v }, t)));
  span.value = f.minutes;
  const level = h('select', { onchange: () => { f.level = level.value; load(); } }, [['warning', t('Errors and warnings')], ['normal', t('Normal')], ['detail', t('Everything, for finding a fault')]].map(([v, n]) => h('option', { value: v }, n)));
  level.value = f.level;
  const find = h('input', { value: f.text, placeholder: t('A word, IP or MAC'), oninput: () => { f.text = find.value.trim(); show(); } });
  return [h('p', { class: 'lead gap' }, about[source] || serviceList.find(s => s.id === source && !source.startsWith('plugin:'))?.about.replace(/^.*$/s, ts) || t('What the plugin prints while running, including errors.')), h('div', { class: 'form four' }, h('label', {}, h('span', {}, t('Time span')), span), h('label', {}, h('span', {}, t('Level')), level), h('label', { hidden: true }, h('span', {}, t('Module')), module), h('label', {}, h('span', {}, t('Search the log')), find)), h('div', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Lines')), h('div', { class: 'row' }, btn(t('Download these lines'), () => { const a = h('a', { href: URL.createObjectURL(new Blob([`# AiSense ${S.aisense_version}, ${source}\n`, shown.toReversed().map(logLine).join('\n') + '\n'], { type: 'text/plain' })), download: `aisense-${source.replace(/\W/g, '-')}.log` }); a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 5000); }, 'small'), btn(t('Reload'), load, 'small'))), out)];
}

function firewallLog() {
  const out = h('div', {}, t('Loading…'));
  const f = logFilter;
  const load = async () => {
    try {
      const r = await api('GET', 'logs?' + new URLSearchParams(f));
      const names = Object.fromEntries([...[...S.config.rules, ...S.config.port_forwards].map(x => [x.id, t(x.description) || x.id]), ...(S.config.blocklists?.lists || []).map(l => ['list_' + l.id, l.name]), ['list_deny', t('Block lists')], ...(S.config.limited || []).map(l => ['lim_' + l.id, t('Device limit: {0}', l.name)])]);
      const list = (title, l, unit) => h('div', { class: 'panel' }, h('h3', {}, title), l.length ? l.slice(0, 5).map(x => h('div', { class: 'row between' }, h('span', { class: 'mono' }, x.key), h('span', {}, x.count + unit))) : h('span', { class: 'dim' }, t('None')));
      out.replaceChildren(h('div', { class: 'grid' }, list(t('Most blocked sources'), r.summary.top_blocked_sources, ''), list(t('Most blocked ports'), r.summary.top_blocked_ports, ''), list(t('Possible port scans'), r.summary.possible_port_scanners, ' ' + t('ports'))),
        h('div', { class: 'panel' }, h('div', { class: 'row between' }, h('p', { class: 'dim' }, r.total > 300 ? t('{0} matching lines, newest 300 shown', r.total.toLocaleString(locale)) : t('{0} matching lines', r.total)), btn(t('Reload'), load, 'small')),
          table([t('Time'), '', t('In'), t('Source'), t('Destination'), t('Protocol'), 'Rule', t('Country')], r.entries.map(e => h('tr', {}, td(when(e.time), 'nowrap'), td(e.action === 'match' ? badge('warn', t('Watched')) : badge(e.action, actionName[e.action] || e.action)), td(e.in, 'mono'),
            td(e.src + (e.src_port ? ':' + e.src_port : ''), 'mono'), td(e.dst + (e.dst_port ? ':' + e.dst_port : ''), 'mono'), td(e.proto + (e.flags ? ' ' + e.flags : '')),
            td({ default: t('Blocked by default'), private: t('Private source'), bogon: t('Bogon source'), guard: t('Attack protection') }[e.rule] || names[e.rule] || e.rule), td(countryName(e.country)))), t('No log entries match the filter.'))));
    } catch (e) { out.textContent = e.message; }
  };
  load();
  const field = (k, label, opts) => { const i = opts ? h('select', {}, opts.map(([v, t]) => h('option', { value: v }, t))) : h('input', {}); i.value = f[k]; i.addEventListener('change', () => { f[k] = i.value.trim(); load(); }); return h('label', {}, h('span', {}, label), i); };
  return [h('p', { class: 'lead gap' }, t('Connections blocked by default, and rules with logging on.')),
    h('div', { class: 'form four' }, field('minutes', t('Time span'), spans), field('action', t('Action'), [['', t('All')], ...Object.entries(actionName)]), field('src', t('Source IP')), field('dst', t('Destination IP')), field('port', t('Destination port'))),
    out];
}

function describe(o) {
  const r = o.rule, p = o.port_forward, a = o.alias;
  const known = S.config.rules.find(x => x.id === o.id) || S.config.port_forwards.find(x => x.id === o.id);
  const name = known ? `“${t(known.description) || known.id}”` : o.id;
  switch (o.op) {
    case 'add_rule': {
      const v = [actionName[r.action], protoName(r.proto), dialIn().find(([k]) => k === r.interface)?.[1] || ifName(r.interface), placeName(r.src), placeName(r.dst)];
      return (o.position === 'top' ? t('Add at the top: {0} {1} coming in on {2}, from {3} to {4}', ...v) : t('Add at the bottom: {0} {1} coming in on {2}, from {3} to {4}', ...v))
        + (hasPorts(r) && r.dst_port ? ', ' + t('port {0}', portName(r.dst_port)) : '')
        + (r.src_port ? '; ' + t('source port {0}', r.src_port) : '') + (r.log ? '; ' + t('logged') : '') + (r.enabled ? '' : '; ' + t('turned off'));
    }
    case 'delete_rule': return t('Delete rule {0}', name);
    case 'set_rule_enabled': return o.enabled ? t('Turn on rule {0}', name) : t('Turn off rule {0}', name);
    case 'set_alias': return t('Set alias {0} = {1}', a.name, a.values.join(', '));
    case 'delete_alias': return t('Delete alias {0}', o.id);
    case 'add_port_forward': return t('Open port {0} {1} on {2} to {3}, for {4}', p.proto, p.port, p.interface, p.target + (p.target_port ? ':' + p.target_port : ''), placeName(p.src)) + (p.enabled ? '' : '; ' + t('turned off'));
    case 'delete_port_forward': return t('Delete port NAT {0}', name);
    case 'set_setting': {
      let v; try { v = JSON.parse(o.value); } catch { /* shown without a name */ }
      return t('Settings: {0}', pageName_(settingPage(o.path))) + (v?.name || v?.description ? ' · ' + (v.name || v.description) : '');
    }
  }
  return JSON.stringify(o);
}

// The page of the menu where a setting is seen.
const settingPages = { limited: 'limited', guests: 'guests', port_forwards: 'nat', virtual_ips: 'vips', limits: 'shaper', blocklists: 'block', wake: 'wol', pppoe_server: 'pppoed', relay6: 'relay', openvpn_clients: 'openvpn',
  wireless: 'assign', vlans: 'assign', bridges: 'assign', laggs: 'assign', tunnels: 'assign', groups: 'assign', hostname: 'general', time: 'general', advanced: 'general', max_states: 'general', offload: 'general', log_default_deny: 'logs', auto_backup: 'autobackup', offbox: 'autobackup', notify: 'general' };
function settingPage(path) {
  const [part, id, sub] = path.split('/');
  if (part === 'interfaces') return sub === 'dhcp' ? 'dhcp' : id && id !== '-' ? 'iface:' + id : 'assign';
  if (part === 'vpn') return id === 'sites' ? 'site' : 'vpn';
  return settingPages[part] || (pages[part] ? part : 'home');
}
const pageName_ = key => key.startsWith('iface:') ? S.config.interfaces.find(i => i.id === key.slice(6))?.name || key.slice(6) : pages[key]?.[0] || key;
const opPage = o => o.op === 'set_setting' ? settingPage(o.path) : o.op.includes('alias') ? 'aliases' : o.op.includes('port_forward') ? 'nat' : 'rules';

let draftText = '';
let aiAsked = ''; // the question for permission that is or was on the screen
function ai() {
  const box = h('div', { class: 'msgs', 'aria-live': 'polite' }), props = h('div', {}), send = h('button', { class: 'primary' }, t('Send'));
  const input = h('textarea', { rows: 3, value: draftText, placeholder: t('For example: Why can\'t 192.168.1.50 reach port 8080?'), oninput: () => { draftText = input.value; } });
  const lead = h('p', { class: 'lead' });
  const who = { claude: ['Claude', 'Claude (Anthropic)', 'platform.claude.com'], openai: ['ChatGPT', 'ChatGPT (OpenAI)', 'platform.openai.com'], gemini: ['Gemini', 'Gemini (Google)', 'aistudio.google.com'] };
  const nokey = h('div', { hidden: true }, notice(t('Choose a provider and enter its API key with the Provider button to use the assistant.')));
  const models = h('select', { 'aria-label': 'Model', hidden: true, onchange: e => act(() => api('POST', 'ai/model', { Model: e.target.value })) });
  let listed = '';
  const listModels = async () => {
    const want = aiView.has_key ? aiView.provider : '';
    if (want !== listed) {
      listed = want; models.hidden = true;
      if (want) api('GET', 'ai/models').then(l => {
        models.replaceChildren(...[...new Set([aiView.model, ...l])].map(m => h('option', { value: m }, m))); models.value = aiView.model; models.hidden = false;
      }, e => toast(e.message));
    } else if (!models.hidden) models.value = aiView.model;
  };
  // What leaves the machine: agreed to once by each user before the first
  // question, and there to read again at any time.
  const privacy = () => {
    const to = aiView?.has_key ? who[aiView.provider][0] : t('the AI company you choose');
    return h('ul', { class: 'gap' }, [
      t('It works only when you press Send. It gives nobody a way into this machine.'),
      t('It changes nothing by itself and runs no commands: it drafts a proposal, and only your Apply puts it into effect. It cannot change accounts, web access, SSH, scheduled commands, certificates, the update source or plugins.'),
      t('To answer you, {0} receives your question and what it looks up: the network and firewall settings, the settings of plugins, the state of the machine and of the Internet lines.', to),
      t('The list of machines, their traffic, the VPN connections and the firewall log tell about people: you are asked before any of them is sent, once in each conversation.'),
      t('Removed before sending: passwords, the PPPoE account, API keys, tokens and VPN keys. IP addresses, MAC addresses and device names are still sent, so that it can answer. Do not type passwords into the question.'),
      t('Nothing is sent to the author of AiSense or anyone else. {0} handles what it receives under its own terms.', aiView?.has_key ? to : t('The AI company')),
    ].map(x => h('li', {}, x)));
  };
  const showPrivacy = () => {
    const d = h('dialog', {}, h('h3', {}, t('What the assistant sees and can do')), privacy(), h('div', { class: 'row' }, btn(t('Close'), () => d.close())));
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
  };
  // Data about people waits for a yes, which holds for the conversation.
  const permit = q => {
    aiAsked = q.id;
    const [what, items] = {
      machines: [t('information about the machines'), t('Names, IP and hardware addresses, makers, current speed and how much each machine downloaded and uploaded.')],
      connections: [t('who connected where'), t('The firewall log: which addresses connected, or tried to, when and to which port. The VPN devices and sites and the address they connect from.')],
    }[q.part] || [q.part, ''];
    let said = false;
    const answer = async yes => { said = true; d.close(); try { await api('POST', 'ai/allow', { ID: q.id, Yes: yes }); } catch (x) { toast(x.message); } };
    const d = h('dialog', {}, h('h3', {}, t('The assistant asks to see {0}', what)), h('p', {}, items),
      h('p', {}, t('It is sent to {0}. If you allow it, you are not asked about this again until you start a new conversation.', who[aiView.provider][0])),
      h('div', { class: 'row gap' }, btn(t('Allow'), () => answer(true), 'primary'), btn(t('Do not send'), () => answer(false))));
    d.addEventListener('close', () => { d.remove(); if (!said) answer(false); });
    document.body.append(d);
    d.showModal();
  };
  const ask = async () => { await api('POST', 'ai/chat', { Text: input.value }); input.value = draftText = ''; await load(); };
  const saveKey = async body => { await api('POST', 'ai/key', body); listed = ''; await load(); };
  const keyDialog = () => {
    const have = aiView?.keys || {};
    dialog(t('AI provider'), [['provider', t('Provider'), 'select', Object.entries(who).map(([v, x]) => [v, x[1] + (have[v] ? ' ✓' : '')]), t('Create the key at platform.claude.com, platform.openai.com or aistudio.google.com.')],
      ['key', t('New API key'), 'password', Object.values(have).some(Boolean) ? t('Empty: keep the saved key') : '', t('It is stored encrypted, never shown again, and used only when you ask the assistant.')]],
      { provider: aiView?.provider || 'claude' }, async v => { if (!v.key && !have[v.provider]) throw new Error(t('Enter the key.')); await saveKey({ Provider: v.provider, Key: v.key }); toast(t('Saved, the key is encrypted')); }, undefined, t('Save'));
    const steps = h('div', { class: 'gap' }), pick = document.querySelector('dialog select');
    const where = { claude: 'https://platform.claude.com/settings/keys', openai: 'https://platform.openai.com/api-keys', gemini: 'https://aistudio.google.com/apikey' };
    const guide = () => steps.replaceChildren(h('b', {}, t('How to get an API key')), h('ol', {},
      h('li', {}, t('Open'), ' ', h('a', { href: where[pick.value], target: '_blank', rel: 'noopener noreferrer' }, where[pick.value].slice(8)), ' ', t('and sign in.')),
      h('li', {}, t('Create a new API key and copy it. It is often shown only once.')),
      h('li', {}, t('Set a spending limit for it, if the provider offers one.')),
      h('li', {}, t('Paste it into the box above.'))));
    pick.addEventListener('change', guide); guide();
    document.querySelector('dialog .form').after(steps, h('p', { class: 'dim' }, t('Use a separate key for AiSense and give it a spending limit at the provider.')),
      have[aiView?.provider] ? h('p', {}, btn(t('Remove the key of {0}', who[aiView.provider][0]), () => act(() => saveKey({ Provider: aiView.provider, Remove: true }), t('API key removed')).then(() => document.querySelector('dialog')?.close()), 'small danger')) : '');
  };
  const draw = () => {
    if (!aiView) return;
    lead.textContent = t('Ask about the firewall and have changes to its settings drafted. You look at them on their page, and nothing changes until you press Apply.')
;
    listModels();
    box.replaceChildren(...aiView.messages.map(m => h('div', { class: 'msg ' + m.role }, m.role === 'error' ? ts(m.text) : m.text)), ...(aiView.busy ? [h('div', { class: 'dim' }, ts(aiView.activity) + '…')] : []));
    send.disabled = aiView.busy || !aiView.has_key;
    nokey.hidden = aiView.has_key;
    const st = { approved: t('Added to the draft'), rejected: t('Ignored') };
    props.replaceChildren(...(aiView.proposals.length ? aiView.proposals.toReversed().map(p => h('div', { class: 'panel' }, h('h3', {}, p.title), h('div', { class: 'msg' }, p.explanation),
      h('ul', { class: 'ops' }, p.operations.map(o => h('li', {}, describe(o)))),
      // What will differ, from the settings themselves and not from what the assistant says of it.
      (p.changes || []).length ? h('details', { open: p.status === 'open' }, h('summary', { class: 'dim' }, t('What changes exactly')),
        h('ul', { class: 'ops changes' }, p.changes.map(c => h('li', { class: 'mono' }, h('b', {}, c.path), ': ', c.old || t('(nothing)'), ' → ', c.new || t('(removed)'))))) : '',
      p.warnings.map(w => notice(ts(w))),
      p.status === 'open' ? h('div', { class: 'row' }, btn(t('Preview'), () => preview(p), 'primary'), btn(t('Ignore'), () => decide(p.id, 'reject')), btn(t('Delete'), () => drop(p.id), 'danger'))
        : h('div', { class: 'row' }, h('span', { class: 'dim' }, st[p.status]), p.status === 'approved' ? btn(t('Open page'), () => go(opPage(p.operations[0])), 'small') : null, btn(t('Delete'), () => drop(p.id), 'small danger')))) : [h('p', { class: 'dim' }, t('Proposed changes will appear here for you to approve.'))]));
  };
  const load = async () => {
    try { aiView = await api('GET', 'ai', undefined, true); } catch (e) { toast(e.message); return; }
    if (!box.isConnected && page !== 'ai') return;
    draw();
    if (aiView.ask && aiView.ask.id !== aiAsked) permit(aiView.ask);
    if (aiView.busy) setTimeout(() => { if (box.isConnected) load(); }, 1500);
  };
  const decide = async (id, verb) => { await act(() => api('POST', `ai/proposals/${id}/${verb}`), t('Ignored')); await load(); };
  const drop = async id => { await act(() => api('DELETE', `ai/proposals/${id}`), t('Deleted')); await load(); };
  // Into the draft, then to the page that shows it; Apply stays with the administrator.
  const take = async (p, secrets) => {
    await api('POST', `ai/proposals/${p.id}/approve`, { secrets });
    await act(async () => {});
    go(opPage(p.operations[0]));
    toast(t('This is the draft. Press Apply if it is right, or Discard.'));
  };
  const preview = p => {
    const needs = p.needs || [];
    if (!needs.length) return take(p, []).catch(e => toast(e.message));
    dialog(t('Type the passwords'), needs.map((n, i) => ['s' + i, `${pageName_(settingPage(n.path))}: ${{ password: t('Password'), psk: t('Pre-shared key'), token: t('Token'), url: t('Webhook address'), encrypt: t('Password that encrypts the files') }[n.field] || n.field}`, 'password', undefined, t('Typed by you, never sent to the assistant.')]), {},
      async v => { const secrets = p.operations.map(() => ({})); needs.forEach((n, i) => { secrets[n.op][n.field] = v['s' + i]; }); await take(p, secrets); }, undefined, t('Preview'));
  };
  draw(); load();
  return [h('div', { class: 'head' }, h('div', {}, h('h2', {}, t('AI assistant'), helpLink()), lead, h('button', { type: 'button', class: 'small', onclick: showPrivacy }, t('What is sent to the AI?')))),
    notice(t('After Apply, do not keep the configuration at once. First try that what you changed works and nothing else broke. If it does not, do nothing: AiSense goes back by itself.')),
    h('div', { class: 'chat' }, h('div', { class: 'panel' }, nokey, box, h('form', { onsubmit: async e => {
      e.preventDefault();
      if (!input.value.trim()) return;
      if (aiView && !aiView.agreed) return confirmDialog(t('What the assistant sees and can do'), privacy(), t('Agree and send'), async () => { await api('POST', 'ai/agree'); await ask(); });
      try { await ask(); } catch (x) { toast(x.message); }
    } }, h('label', {}, h('span', {}, t('Question or request')), input), // Beside Send, where the hand already is.
    h('div', { class: 'row ask' }, send, models, h('button', { type: 'button', onclick: keyDialog }, t('Provider')), h('button', { type: 'button', onclick: () => act(() => api('POST', 'ai/reset')) }, t('New conversation'))))), props)];
}

function general() {
  const tabs = [['machine', t('This machine')], ['time', t('Date & time')], ['cert', t('Certificate')], ['ssh', 'SSH'], ['notify', t('Notifications')], ['advanced', t('Advanced')]];
  const pick = k => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; generalTab = k; drawPage(); };
  return [head(t('General settings'), t('Name of this machine, clock, logging and remote administration.')), tabBar(tabs, generalTab, pick), generalTab === 'time' ? timePage() : generalTab === 'cert' ? certTab() : generalTab === 'ssh' ? sshTab() : generalTab === 'notify' ? notifyTab() : generalTab === 'advanced' ? advancedTab() : machineTab()];
}

// Settings most machines never need to change.
function advancedTab() {
  const off = S.config.offload || {}, num = n => (n || 0).toLocaleString(locale), adv = S.config.advanced || {};
  const secs = n => n ? String(n) : '', lans = S.config.interfaces.filter(i => i.type !== 'wan' && !i.disabled).map(i => [i.id, i.name]);
  const whole = v => { const x = v.trim(); if (x && !/^\d+$/.test(x)) throw new Error(t('{0} must be a number.', v)); return +x; };
  return settingsForm([['fw', t('Firewall'), [
    ['max_states', t('Open connections, at most'), 'text', t('Automatic: {0}', num(S.status.states_auto)), t('Empty: set from the {0} of memory in this machine, to {1}. Now: {2} open, {3} allowed. Type a number only to override it; each connection takes about 0.4 KB.', bytes(S.status.mem_total), num(S.status.states_auto), num(S.status.states), num(S.status.states_max))],
    ['optimization', t('Connection timeouts'), 'select', [['', t('Normal')], ['high-latency', t('High latency (satellite, mobile)')], ['aggressive', t('Short, saves memory')], ['conservative', t('Long, keeps quiet connections')]], t('How long a silent connection is remembered. Choose long if calls or games drop after a pause.')],
    ['tcp_idle', t('TCP, seconds'), 'text', t('Automatic')], ['udp_first', t('UDP, first packet, seconds'), 'text', t('Automatic')], ['udp_idle', t('UDP, in use, seconds'), 'text', t('Automatic')], ['icmp_idle', t('ICMP, seconds'), 'text', t('Automatic')],
    ['alias_minutes', t('Names in aliases, minutes between lookups'), 'text', '5'],
    ['same_interface', t('Static routes'), 'check', t('Do not filter traffic that comes and goes by the same interface'), t('For a network behind another router whose answers do not pass through AiSense.')],
  ]], ['pk', t('Packet handling'), [
    ['tftp', t('TFTP proxy'), 'checks', lans, t('Machines of these interfaces can use a TFTP server on the Internet side, as some phones do.')],
    ['random_id', 'IP ID', 'check', t('Make it random'), t('Hides how many machines send through this firewall.')],
  ]], ['nic', t('Network cards'), [
    ['no_checksum', t('Checksum offload'), 'check', t('Turn off'), t('Turn these off only when a card drops or damages traffic. The processor then does the work.')],
    ['no_tso', t('TCP segmentation offload'), 'check', t('Turn off')], ['no_lro', t('Large receive offload'), 'check', t('Turn off')],
  ]]], { max_states: S.config.max_states || '', optimization: adv.optimization || '', tcp_idle: secs(adv.tcp_idle), udp_first: secs(adv.udp_first), udp_idle: secs(adv.udp_idle), icmp_idle: secs(adv.icmp_idle), alias_minutes: secs(adv.alias_minutes), same_interface: !!adv.same_interface, tftp: adv.tftp || [], random_id: !!adv.random_id, no_checksum: !!off.no_checksum, no_tso: !!off.no_tso, no_lro: !!off.no_lro }, f => edit(c => { c.max_states = +f.max_states || 0; c.offload = { no_checksum: f.no_checksum, no_tso: f.no_tso, no_lro: f.no_lro };
    c.advanced = { optimization: f.optimization, tcp_idle: whole(f.tcp_idle), udp_first: whole(f.udp_first), udp_idle: whole(f.udp_idle), icmp_idle: whole(f.icmp_idle), alias_minutes: whole(f.alias_minutes), same_interface: f.same_interface, tftp: f.tftp, random_id: f.random_id }; }), () => true, t('Saved to the draft'));
}

function machineTab() {
  const web = S.config.web;
  return [
    h('div', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('General settings')), btn(t('Edit'), () => dialog(t('General settings'), [['hostname', t('Machine name'), 'text', '', t('The name of this firewall on the network. Letters, digits and hyphens.')], ['log', t('Log connections blocked by default'), 'check', undefined, t('Shows connections that matched no rule under Status, System Logs. Helps to find out why something does not work.')], ['wan', t('Open SSH and the admin page on WAN'), 'check', undefined, t('Dangerous: the whole Internet can then try to sign in. Leave off unless you have no other way in.')], ['allow', t('Only these addresses may administer'), 'text', '', t('Addresses or networks, separated by commas, for example 192.168.1.10, 192.168.5.0/24. Everyone else gets neither SSH nor this page, from any side. Empty: as before.')], ['count', t('Anonymous statistics'), 'check', t('Send the author a sign of life once a day'), t('Helps the author see how many machines run AiSense. Only a random number and the version are sent; the server notes the country and keeps no IP address.')], ['roam', t('Stay signed in when my address changes'), 'check', undefined, t('Normally a session ends when it is used from another address, so a copied session is worthless on another machine. Turn on only if you are signed out often because your phone or laptop keeps changing networks.')], ['powersave', t('Save power'), 'check', '', t('The processor rests between packets; traffic is not slowed. Untick only if this machine stutters or answers late when it is quiet. It then draws more power and runs warmer.')]],
      { powersave: !S.config.no_cpu_sleep, count: !S.config.no_count, roam: !!web.roam, allow: (web.allow || []).join(', '), hostname: S.config.hostname, log: S.config.log_default_deny, wan: web.wan_admin },
      v => edit(c => { c.hostname = v.hostname; c.log_default_deny = v.log; c.web.wan_admin = v.wan; c.web.roam = v.roam; c.web.allow = v.allow.split(/[\s,;]+/).filter(Boolean); c.no_count = !v.count; c.no_cpu_sleep = !v.powersave; })))),
    h('dl', { class: 'facts' }, [[t('Host name'), S.config.hostname], [t('Administration on WAN'), web.wan_admin ? t('open') : t('closed')], [t('Web port'), String(web.port)], [t('May administer'), (web.allow || []).join(', ') || t('Every address of the administration interfaces')], [t('Anonymous statistics'), S.config.no_count ? t('Off') : t('On')]].map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v)))),
      h('p', { class: 'dim' }, t('Once a day a random number and the version are sent to the author, to see how many machines run AiSense. The server notes the country and keeps no IP address. Nothing about your network, settings or traffic is sent. Press Edit to turn it off.')))];
}

const zoneField = () => ['zone', t('Time zone'), 'select', [['', t('Leave as it is')], ...['Etc/UTC', ...Intl.supportedValuesOf('timeZone').map(z => z === 'Asia/Saigon' ? 'Asia/Ho_Chi_Minh' : z)].map(z => [z, z])], t('Where this firewall is. Decides the time shown in the system logs.')];

function timePage() {
  const time = S.config.time || {}, box = h('div', {}, t('Loading…'));
  const ms = s => Math.abs(s) < 1 ? t('{0} ms', (s * 1000).toFixed(1)) : t('{0} s', s.toFixed(1));
  refreshing(box, () => 'time', s => {
    box.replaceChildren(h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Clock')), badge(s.synced ? 'pass' : 'warn', s.synced ? t('Synchronised') : t('Not synchronised'))),
      h('p', {}, h('b', {}, new Date(s.now).toLocaleString(locale, { hour12: false, timeZone: s.zone || undefined })), ' ', h('span', { class: 'dim' }, s.zone)),
      s.error ? notice(ts(s.error)) : s.synced ? h('p', { class: 'dim' }, t('Off from the true time by {0}.', ms(s.offset))) : null),
      h('section', { class: 'panel' }, h('h3', {}, t('Time servers in use')), table([t('Name'), t('State'), t('Difference')], s.sources.map(x => h('tr', {}, td(x.name, 'mono'),
        td(x.used ? badge('pass', t('In use')) : x.reached ? badge('', t('Answers')) : badge('warn', t('no answer'))), td(x.reached ? ms(x.offset) : ''))), t('No time server yet.'))));
  });
  return [box,
    settingsForm([['ntp', t('Settings'), [zoneField(),
      ['servers', t('Time servers'), 'text', t('Empty: those of Ubuntu'), t('Names or IP addresses, separated by spaces or commas, such as vn.pool.ntp.org. With servers of your own, those of Ubuntu are no longer asked.')],
      ['serve', t('Time server for the LAN'), 'check', t('Answer machines that ask this firewall for the time'), t('Machines that get their address from AiSense are told to ask here. The firewall rules of the interface must let them reach this firewall.')]],
      ['redirect', t('Every machine uses this clock'), 'check', t('Also answer those that ask another time server'), t('Nothing to set on the machines: what they ask of time.windows.com and the like is answered by this firewall. Needs the time server above.')]]],
    { zone: time.zone || '', servers: (time.servers || []).join(', '), serve: !!time.serve, redirect: !!time.redirect },
    v => edit(c => { c.time = { zone: v.zone, servers: v.servers.split(/[\s,]+/).filter(Boolean), serve: v.serve, redirect: v.serve && v.redirect }; }),
    (k, v) => k !== 'redirect' || v.serve, t('Saved to the draft. Press Apply to put it into effect.'))];
}

// Speed of each WAN line, so that one download or upload does not make
// everything else wait.
function shaperPage() {
  const c = S.config, wans = wansOf(c), of = id => (c.shaper || []).find(x => x.interface === id) || {};
  const box = h('section', { class: 'panel' }, t('Loading…'));
  refreshing(box, () => 'shaper', list => {
    const state = (on, set, drops) => !set ? h('span', { class: 'dim' }, t('Not limited')) : on ? [badge('pass', t('In effect')), drops ? h('div', { class: 'dim' }, t('{0} packets dropped', drops.toLocaleString(locale))) : null] : badge('warn', t('Not in effect'));
    box.replaceChildren(h('h3', {}, t('Now')), table([t('Name'), t('Download'), t('Upload')], wans.map(w => { const s = list.find(x => x.interface === w.id) || {}, o = of(w.id);
      return h('tr', {}, td(w.name), td(state(s.down, o.down, s.down_drops)), td(state(s.up, o.up, s.up_drops))); })));
  });
  const number = v => { const x = v.trim().replace(',', '.'); if (!x) return 0; if (!/^\d+(\.\d+)?$/.test(x)) throw new Error(t('{0} must be a number.', v)); return +x; };
  return [head(t('Bandwidth'), t('Shares the line fairly between machines and keeps games and calls quick while someone downloads or uploads.')), box,
    settingsForm(wans.map(w => [w.id, w.name, [
      [w.id + 'down', t('Download speed (Mbit/s)'), 'text', t('Not limited'), t('Measure the speed of the line first with a speed test, then enter about 90% of it. A higher figure does nothing: the queue then stays in the modem.')],
      [w.id + 'up', t('Upload speed (Mbit/s)'), 'text', t('Not limited'), t('The same for upload. This one matters most for games and calls.')]]]),
    Object.fromEntries(wans.flatMap(w => [[w.id + 'down', String(of(w.id).down || '')], [w.id + 'up', String(of(w.id).up || '')]])),
    v => { const l = wans.map(w => ({ interface: w.id, down: number(v[w.id + 'down']), up: number(v[w.id + 'up']) })).filter(x => x.down || x.up);
      return edit(x => { x.shaper = [...(x.shaper || []).filter(y => !wans.some(w => w.id === y.interface)), ...l]; }); },
    () => true, t('Saved to the draft. Press Apply to put it into effect.')), limitPanel()];
}

// Diagnostics. What was typed and found stays while moving between pages.
let toolTab = 'ping', tableTab = 'arp', stateFilter = '';
const toolInput = {}, toolOutput = {}, captureInput = {};
const cardOptions = () => [...S.config.interfaces.filter(i => !i.disabled).map(i => [i.id, i.name]), ...(S.config.vpn?.enabled ? [['vpn0', 'WireGuard']] : [])];

// A line of fields and a button, for something that is done at once.
function askForm(fields, values, label, run) {
  const out = fields.map(([k, name, opt, hint]) => {
    const i = opt ? h('select', {}, opt.map(([v, n]) => h('option', { value: v }, n))) : h('input', { placeholder: hint || '' });
    i.value = values[k] ?? (opt ? opt[0]?.[0] ?? '' : '');
    i.addEventListener('input', () => { values[k] = i.value; });
    return [k, i, h('label', {}, h('span', {}, name), i)];
  });
  const go = h('button', { class: 'primary' }, label), err = h('p', { class: 'error', role: 'alert' });
  return h('form', { class: 'ask', onsubmit: async e => { e.preventDefault(); go.disabled = true; err.textContent = '';
    try { await run(Object.fromEntries(out.map(([k, i]) => [k, i.value.trim()]))); } catch (x) { err.textContent = x.message; }
    go.disabled = false; } }, out.map(x => x[2]), go, err);
}

function toolsPage() {
  const tabs = [['ping', 'Ping'], ['trace', 'Traceroute'], ['lookup', t('DNS lookup')], ['port', t('Test port')]], k = toolTab;
  const values = toolInput[k] ||= {}, out = h('pre', { class: 'output', hidden: !toolOutput[k] }, toolOutput[k] || '');
  const host = ['host', t('Host name or IP address'), null, 'google.com'], via = ['device', t('Send through'), [['', t('Automatic')], ...cardOptions()]];
  const fields = { ping: [host, via], trace: [host, via], lookup: [host, ['server', t('DNS server'), null, t('Automatic')]], port: [host, ['port', t('Port'), null, '443']] }[k];
  return [head(t('Network tools')), tabBar(tabs, k, x => { toolTab = x; drawPage(); }),
    h('section', { class: 'panel' }, askForm(fields, values, t('Run'), async v => {
      out.hidden = false; out.textContent = t('Working…');
      try { out.textContent = toolOutput[k] = (await api('POST', 'diag/' + k, { ...v, port: Number(v.port) || 0, count: 4 })).join('\n'); } catch (e) { out.hidden = true; throw e; }
    }), out)];
}

function tablesPage() {
  const tabs = [['arp', 'ARP / NDP'], ['routes', t('Routes')], ['states', t('Connections')], ...(S.user.admin ? [['sockets', t('Sockets')], ['processes', t('Processes')], ['ruleset', t('Running rules')]] : [])], box = h('section', { class: 'panel' }, t('Loading…'));
  const nameOf = dev => S.config.interfaces.find(i => i.device === dev)?.name || dev;
  const draw = {
    arp: l => box.replaceChildren(table(['IP', t('Name'), 'MAC', t('Interface'), t('State')], l.map(n => h('tr', {}, td(n.dst, 'mono'), td(n.name || ''), td(n.lladdr, 'mono'), td(nameOf(n.dev)), td((n.state || []).join(' ').toLowerCase()))), t('Nothing yet.'))),
    routes: l => box.replaceChildren(table([t('Destination'), 'Gateway', t('Interface'), t('Table'), t('Metric')], l.map(r => h('tr', {}, td(r.dst, 'mono'), td(r.gateway || '–', 'mono'), td(nameOf(r.dev || '')), td(r.table || 'main'), td(String(r.metric || '')))), t('Nothing yet.'))),
    states: v => box.replaceChildren(h('p', { class: 'dim' }, t('{0} connections; the busiest {1} are shown.', v.total.toLocaleString(locale), v.list.length)),
      table([t('Protocol'), t('From'), t('To'), 'NAT', t('State'), t('Data')], v.list.map(s => h('tr', {}, td(s.proto), td(s.src, 'mono'), td(s.dst, 'mono'), td(s.nat || '', 'mono'), td(s.state || ''), td(bytes(s.bytes), 'nowrap'))), t('Nothing yet.'))),
  };
  const pre = l => box.replaceChildren(h('pre', { class: 'output' }, l.join('\n')));
  Object.assign(draw, { sockets: pre, ruleset: pre, processes: l => box.replaceChildren(table(['PID', t('Name'), t('Memory'), t('CPU time')], l.map(p => h('tr', {}, td(String(p.pid)), td(p.name, 'mono'), td(bytes(p.memory), 'nowrap'), td(t('{0} s', p.cpu_seconds.toFixed(1)), 'nowrap'))), t('Nothing yet.'))) });
  const path = () => ({ arp: 'neighbors', sockets: 'sockets', processes: 'processes', ruleset: 'running-rules', routes: 'routes', states: 'states?ip=' + encodeURIComponent(stateFilter) })[tableTab];
  const load = () => api('GET', path(), undefined, true).then(draw[tableTab], e => { box.textContent = e.message; });
  load();
  return [head(t('Network tables'), null, btn(t('Refresh'), load)), tabBar(tabs, tableTab, x => { tableTab = x; drawPage(); }),
    tableTab === 'states' ? h('section', { class: 'panel' }, askForm([['ip', t('Only this IP address'), null, '192.168.1.10']], { ip: stateFilter }, t('Filter'), async v => { stateFilter = v.ip; await api('GET', path()).then(draw.states); })) : null, box];
}

function capturePage() {
  const out = h('div', {});
  const form = askForm([['device', t('Interface'), cardOptions()], ['proto', t('Protocol'), [['', t('All')], ['tcp', 'TCP'], ['udp', 'UDP'], ['icmp', 'ICMP'], ['arp', 'ARP']]], ['host', t('IP address'), null, t('All')], ['port', t('Port'), null, t('All')],
    ['seconds', t('Duration'), [['5', t('{0} seconds', 5)], ['10', t('{0} seconds', 10)], ['30', t('{0} seconds', 30)]]]], captureInput, t('Capture'), async v => {
    out.replaceChildren(h('section', { class: 'panel' }, t('Working…')));
    try {
      const r = await api('POST', 'capture', { ...v, port: Number(v.port) || 0, seconds: Number(v.seconds) });
      const save = () => { const a = h('a', { href: URL.createObjectURL(new Blob([Uint8Array.from(atob(r.pcap), c => c.charCodeAt(0))], { type: 'application/vnd.tcpdump.pcap' })), download: 'aisense.pcap' }); a.click(); URL.revokeObjectURL(a.href); };
      out.replaceChildren(h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('{0} packets', r.count)), btn(t('Download for Wireshark'), save)), h('pre', { class: 'output' }, r.lines.join('\n'))));
    } catch (e) { out.replaceChildren(); throw e; }
  });
  return [head(t('Packet capture')), h('section', { class: 'panel' }, form), out];
}

function powerPage() {
  // Nothing happens before the second button, and the one in focus is Cancel, so
  // Enter or a double click cannot take the network down.
  const ask = (action, title, question, yes, done) => () => {
    const no = btn(t('Cancel'), () => d.close()), d = h('dialog', {}, h('h3', {}, title), h('p', {}, question),
      h('div', { class: 'row' }, btn(yes, () => { d.close(); act(async () => { await api('POST', 'power', { action }); if (action === 'reboot') waitBack('reboot'); }, done); }, 'danger'), no));
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
    no.focus();
  };
  return [head(t('Restart & shut down')), h('section', { class: 'panel' }, h('div', { class: 'row' },
    btn(t('Restart'), ask('reboot', t('Restart'), t('Restart this firewall now? The network is down until it is back.'), t('Confirm restart'), t('Restarting. This page works again in a minute or two.')), 'primary'),
    btn(t('Shut down'), ask('poweroff', t('Shut down'), t('Shut down this firewall now? It stays off until someone turns it on at the machine.'), t('Confirm shut down'), t('Shutting down.')), 'danger')))];
}

const sameNet = (ip, cidr) => { const [a, bits] = cidr.split('/'), m = +bits ? (0xffffffff << (32 - bits)) >>> 0 : 0; return /^\d+\./.test(ip) && ((num(ip) & m) >>> 0) === ((num(a) & m) >>> 0); };
// Wake-on-LAN: machines that are saved, and those that had an address lately.
function wolPage() {
  const c = S.config, list = c.wake || [], lans = c.interfaces.filter(i => i.type !== 'wan' && !i.disabled);
  const wake = (iface, mac) => btn(t('Wake'), () => act(() => api('POST', 'wake', { interface: iface, mac }), t('Sent. The machine takes a moment to start.')), 'small');
  const form = (n, w) => dialog(n < 0 ? t('Add a machine') : t('Edit the machine'), [['interface', t('Interface'), 'select', lans.map(i => [i.id, i.name])], ['mac', t('MAC address'), 'text', '00:11:22:33:44:55'], ['name', t('Name'), 'text', '']],
    { interface: lans[0]?.id, ...w }, v => edit(x => { x.wake ||= []; if (n < 0) x.wake.push(v); else x.wake[n] = v; }));
  const ifName = id => c.interfaces.find(i => i.id === id)?.name || id;
  const known = h('section', { class: 'panel' }, t('Loading…'));
  loadLeases().then(l => {
    const rows = l.filter(x => x.mac && !list.some(w => w.mac.toLowerCase() === x.mac.toLowerCase())).map(x => {
      const i = lans.find(i => i.address && sameNet(x.ip, i.address)) || lans[0];
      return h('tr', {}, td(x.name === '*' ? '' : x.name), td(x.ip, 'mono'), td(x.mac, 'mono'), td(h('span', { class: 'row tools' }, wake(i?.id, x.mac), btn(t('Save'), () => form(-1, { interface: i?.id, mac: x.mac, name: x.name === '*' ? '' : x.name }), 'small'))));
    });
    known.replaceChildren(h('h3', {}, t('Machines seen lately')), table([t('Name'), 'IP', 'MAC', ''], rows, t('Nothing yet.')));
  });
  return [head('Wake-on-LAN', null, btn(t('Add'), () => form(-1, {}), 'primary')),
    h('section', { class: 'panel' }, table([t('Name'), 'MAC', t('Interface'), ''], list.map((w, n) => h('tr', {}, td(w.name || ''), td(w.mac, 'mono'), td(ifName(w.interface)),
      td(h('span', { class: 'row tools' }, wake(w.interface, w.mac), tool('edit', t('Edit'), () => form(n, w)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', w.name || w.mac)) && act(() => edit(x => { x.wake.splice(n, 1); })))))))
      , t('No machines saved.'))), known];
}

// Machines that reach only chosen places of the Internet.
// New devices and guests. What a device is counts at once; what a guest may do
// is part of the settings.
// A network for guests, made in one step: VLAN or card, interface, address and DHCP.
// What guests may do there comes from the guest settings, with no rules to type.
function guestNetwork(cards) {
  const c = S.config, now = c.guests?.zone || '', main = c.interfaces.find(i => i.id === 'lan');
  const own = c.interfaces.filter(i => i.type === 'lan' && i.id !== 'lan' && i.mode === 'static');
  let third = 20; while (c.interfaces.some(i => overlap(i.address, `192.168.${third}.0/24`))) third += 10;
  // The network made here is changed here too: its fields show what it has now.
  const mine = c.guests?.made ? c.interfaces.find(i => i.id === now) : null;
  const vlanOf = i => (c.vlans || []).find(l => l.id === portOf(i));
  const blank = { name: 'GUEST', card: low(main?.mac || cards[0]?.mac), tag: '20', address: `192.168.${third}.1/24`, start: '', end: '' };
  const kept = mine && { name: mine.name, card: low(vlanOf(mine)?.card || portOf(mine)), tag: String(vlanOf(mine)?.tag || ''), address: mine.address, start: mine.dhcp?.start || '', end: mine.dhcp?.end || '' };
  const editing = use => !!mine && use === mine.id, open = use => use === 'new' || editing(use);
  // The fields show only while a network is being made, or is the one made here.
  const fresh = ['head', 'name', 'card', 'tag', 'address', 'start', 'end'];
  dialog(t('Guest network'), [
    ['use', t('Network'), 'select', [['', t('None')], ['new', t('A new network')], ...own.map(x => [x.id, x.name])], t('New one: network, DHCP and rules are made for you, and removed again when you choose another or none. One that exists: only the guest limits apply, and you add the allow rules yourself. Your rules never lift a guest limit: a printer to reach goes in the guest settings.')],
    ['head', t('Settings of the guest network'), 'title'],
    ['name', t('Network name'), 'text', 'GUEST', t('Letters without accents, digits, - and _, no spaces.')],
    ['card', t('Network card'), 'select', cards.filter(k => !k.wifi && !k.problem).map(k => [low(k.mac), cardLabel(k)])],
    ['tag', t('VLAN number'), 'text', t('None'), t('The switch or Wi-Fi has to use the same number. Empty: the whole card, which must be free.')],
    ['address', t('Address of this firewall there'), 'text', '192.168.20.1/24'],
    ['start', t('First IP to give'), 'text', t('Automatic')],
    ['end', t('Last IP to give'), 'text', t('Automatic')],
  ], { use: now || 'new', ...(kept || blank) }, v => {
    const make = v.use === 'new', name = v.name.trim(), tag = v.tag.trim();
    const change = editing(v.use), set = make || change;
    if (set && !(change && name === mine.name) && !/^[A-Za-z0-9_-]{1,32}$/.test(name)) throw new Error(t('Write the name without accents and without spaces: letters, digits, - and _.'));
    if (set && c.interfaces.some(i => i.id !== v.use && i.name.toLowerCase() === name.toLowerCase())) throw new Error(t('There is a network of that name already. Choose it above, or another name.'));
    if (set && tag && !(/^\d+$/.test(tag) && +tag >= 1 && +tag <= 4094)) throw new Error(t('The VLAN number must be between 1 and 4094.'));
    // The one made before goes when another, or none, is chosen.
    const old = c.guests?.made && c.guests.zone !== v.use ? c.interfaces.find(i => i.id === c.guests.zone) : null;
    if (old && !confirm(t('Remove {0} and its settings?', old.name))) return Promise.resolve();
    return edit(x => {
      x.guests ||= {};
      if (old) {
        const port = portOf(x.interfaces.find(i => i.id === old.id));
        dropIface(x, old.id);
        if (!onPort(x, port)) x.vlans = (x.vlans || []).filter(l => l.id !== port);
      }
      if (v.use !== x.guests.zone) x.guests.made = make;
      if (!v.use) { delete x.guests.zone; delete x.guests.made; return; }
      let i = x.interfaces.find(y => y.id === v.use);
      if (set) {
        let port = v.card;
        if (tag) {
          x.vlans ||= [];
          let l = x.vlans.find(y => low(y.card) === v.card && y.tag === +tag);
          if (!l) x.vlans.push(l = { id: nextID('vlan', 1, x.vlans), card: v.card, tag: +tag, priority: 0, description: name });
          port = l.id;
        }
        const used = onPort(x, port);
        if (used && used.id !== v.use) throw new Error(t('{0} already uses this port. Choose it above, or another VLAN number.', used.name));
        if (make) {
          i = { ...newLAN(x, name), address: v.address.trim() };
          setPort(i, port);
          x.interfaces.push(i);
        } else {
          const before = portOf(i);
          Object.assign(i, { name, address: v.address.trim() });
          if (port !== before) {
            setPort(i, port);
            if (!onPort(x, before)) x.vlans = (x.vlans || []).filter(l => l.id !== before);
          }
          // A range outside the new network would be refused: a fresh one.
          const r = freshRange(i.address), inside = a => a && overlap(a, i.address);
          if (i.dhcp?.enabled) Object.assign(i.dhcp, { start: inside(v.start.trim()) ? v.start.trim() : r.start, end: inside(v.end.trim()) ? v.end.trim() : r.end });
        }
      }
      if (!i.dhcp?.enabled) {
        const r = freshRange(i.address);
        i.dhcp = { static: [], ...i.dhcp, enabled: true, start: make && v.start.trim() || r.start, end: make && v.end.trim() || r.end, lease: '1h' };
      }
      x.guests.zone = i.id;
    });
  }, (k, v) => !fresh.includes(k) || open(v.use), undefined, { hide: fresh, wire: boxes => {
    const pick = boxes.get('use').querySelector('select');
    pick.addEventListener('change', () => { // what is there now, or what a new one starts with
      const from = editing(pick.value) ? kept : blank;
      for (const k of Object.keys(blank)) boxes.get(k).querySelector('input, select').value = from[k];
    });
  } });
}
let guestsAll = false;
function guestsPage() {
  const g = S.config.guests || {};
  const own = () => shown().filter(i => i.type !== 'wan').map(i => [i.id, i.name]);
  const settings = () => dialog(t('Guest settings'), [
    ['enabled', t('Watch for new devices'), 'check', undefined, t('Devices seen up to now count as internal.')],
    ['watch', t('Networks to watch'), 'checks', own(), t('None ticked: every network but WAN.')],
    ['tell', t('Send a message about a new device'), 'check', undefined, t('Only for a device that joins an internal network. Joining the guest network sends nothing.')],
    ['auto', t('Make a new device a guest at once'), 'check', undefined, t('An internal device that changes its address counts as new too.')],
    ['', t('What a guest may do'), 'title'],
    ['internet', t('Use the Internet'), 'check', undefined, t('Off: guests get an address but cannot go out.')],
    ['networks', t('Own networks it may reach'), 'checks', own(), t('Devices on the same switch or Wi-Fi still reach each other: that does not pass the firewall.')],
    ['except', t('Addresses it may reach'), 'lines', undefined, t('Such as a printer. One on each line.')],
    ['ports', t('Ports of the Internet'), 'text', t('All'), t('For example 80,443. Empty: every port.')],
    ['rate', t('Speed limit (Mbit/s)'), 'text', t('None'), t('For each guest device, in both directions. Empty: no limit.')],
    ['schedule', t('Internet hours'), 'select', [['', t('Always')], ...(S.config.schedules || []).map(s => [s.id, s.name])]],
    ['forget', t('Forget after days away'), 'text', t('Never'), t('Guests and devices not looked at yet.')],
  ], { enabled: !!g.enabled, watch: g.watch || [], tell: !g.quiet, auto: !!g.auto, internet: !g.no_internet, networks: g.networks || [], except: g.except || [], ports: g.ports || '', rate: g.rate ? String(g.rate) : '', schedule: g.schedule || '', forget: g.forget_days ? String(g.forget_days) : '' },
  v => edit(x => {
    const number = s => { const n = Number(s || 0); if (!Number.isInteger(n) || n < 0) throw new Error(t('Enter a whole number.')); return n; };
    x.guests = { zone: x.guests?.zone, made: x.guests?.made, enabled: v.enabled, watch: v.watch, quiet: !v.tell, auto: v.auto, no_internet: !v.internet, networks: v.networks, except: v.except, ports: v.ports.trim(), rate: number(v.rate), schedule: v.schedule, forget_days: number(v.forget) };
  }), undefined, undefined, { one: true });
  const kinds = { new: ['warn', t('New device')], guest: ['warn', t('Guest')], blocked: ['block', t('Blocked')], home: ['pass', t('Internal')] };
  const order = ['new', 'guest', 'blocked', 'home'];
  const box = h('section', { class: 'panel' }, t('Loading…'));
  const load = () => api('GET', 'guests').then(list => {
    const set = (d, status, name) => act(() => api('POST', `guests/${d.mac}`, { status, name }).then(load));
    const own = d => d.status === 'home' && !d.zone, many = list.filter(own).length;
    const rows = list.filter(d => guestsAll || !own(d)).sort((a, b) => order.indexOf(a.status) - order.indexOf(b.status)).map(d => {
      const name = d.name || (d.heard === '*' ? '' : d.heard) || '';
      return h('tr', {}, td(badge(...kinds[d.status])), td(h('div', {}, name || '—', h('small', { class: 'dim block' }, [d.maker, d.me ? t('this device') : ''].filter(Boolean).join(' · ')))),
        td(h('div', { class: 'mono' }, d.mac, h('small', { class: 'dim block' }, [d.ips[0], d.random ? t('random address') : ''].filter(Boolean).join(' · ')))), td(when(d.last)),
        td(!S.user.admin ? '' : h('span', { class: 'row tools' },
          d.zone && d.status === 'blocked' ? btn(t('Unblock'), () => set(d, 'guest'), 'small') : null,
          d.status !== 'home' && !d.zone ? btn(t('Internal'), () => set(d, 'home'), 'small') : null,
          !d.zone && d.status !== 'guest' && !d.me ? btn(t('Guest'), () => set(d, 'guest'), 'small') : null,
          d.status !== 'blocked' && !d.me && (g.enabled || !d.zone) ? btn(t('Block'), () => confirm(t('Block {0}?', name || d.mac)) && set(d, 'blocked'), 'small') : null,
          tool('edit', t('Rename'), () => { const x = prompt(t('Name'), name); if (x !== null) set(d, '', x); }),
          tool('del', t('Forget'), () => confirm(t('Delete {0}?', name || d.mac)) && set(d, 'forget')))));
    });
    box.replaceChildren(table([t('State'), t('Name'), 'MAC', t('Last seen'), ''], rows, g.enabled || g.zone ? t('No guest and no new device.') : t('Nothing yet.')),
      many ? h('div', { class: 'row end' }, btn(guestsAll ? t('Hide internal devices') : t('Show internal devices ({0})', many), () => { guestsAll = !guestsAll; load(); }, 'small')) : '');
  }).catch(e => box.replaceChildren(h('p', { class: 'empty' }, e.message)));
  load();
  const zone = S.config.interfaces.find(i => i.id === g.zone);
  const network = () => api('GET', 'cards').then(guestNetwork, e => toast(e.message));
  return [head(t('Guests'), null, ...(S.user.admin ? [btn(t('Guest network'), network), btn(t('Guest settings'), settings, 'primary')] : [])),
    zone ? h('p', { class: 'dim gap' }, g.made ? t('Guest network: {0} ({1}).', zone.name, zone.address) : t('Guest network: {0} ({1}). Guest limits apply there; what is allowed follows its own rules.', zone.name, zone.address)) : null,
    h('p', { class: 'dim gap' }, g.enabled ? t('A device never seen before is shown as new. A guest never opens the admin page or SSH.') : t('Watching for new devices is off.')), box];
}
function limitedPage() {
  const list = S.config.limited || [];
  const form = (n, w) => dialog(n < 0 ? t('Limit devices') : t('Edit'), [
    ['name', t('Name'), 'text', t('Cameras'), t('A name you will recognise, shown in the logs.')],
    ['machines', t('Devices'), 'lines', undefined, t('One on each line: a MAC address, which covers IPv4 and IPv6, or an IP address or network. With an IPv4 address the IPv6 of the device goes unchecked. Give devices limited by IP a fixed address.')],
    ['allow', t('Places they may reach'), 'lines', undefined, t('One on each line: a domain name, which covers the names below it, an IP address or a network. Empty: nothing on the Internet. Names work only for devices that use AiSense as their DNS server.')],
    ['ports', t('Ports of those places'), 'text', t('All'), t('For example 443, or 80,443. Empty: every port.')],
    ['watch', t('Log only'), 'check', undefined, t('Nothing is stopped: what would be stopped is written to the firewall log. Use it to find the places a device needs, then turn it off.')],
    ['enabled', t('On'), 'check'],
  ], { name: '', machines: [], allow: [], ports: '', watch: false, enabled: true, ...w }, v => edit(x => {
    const e = { id: w.id || newID(), name: v.name.trim(), machines: v.machines, allow: v.allow, ports: v.ports.trim(), watch: v.watch, enabled: v.enabled };
    x.limited ||= []; if (n < 0) x.limited.push(e); else x.limited[n] = e;
  }), undefined, undefined, { one: true });
  const known = h('section', { class: 'panel' }, t('Loading…'));
  loadLeases().then(l => {
    const rows = l.filter(x => x.mac && !list.some(e => (e.machines || []).some(m => m.toLowerCase() === x.mac.toLowerCase()))).map(x => h('tr', {}, td(x.name === '*' ? '' : x.name), td(x.ip, 'mono'), td(x.mac, 'mono'),
      td(!S.user.admin ? '' : btn(t('Limit'), () => form(-1, { name: x.name === '*' ? '' : x.name, machines: [x.mac] }), 'small'))));
    known.replaceChildren(h('h3', {}, t('Devices seen lately')), table([t('Name'), 'IP', 'MAC', ''], rows, t('Nothing yet.')));
  });
  return [head(t('Device limits'), null, btn(t('Add'), () => form(-1, {}), 'primary')),
    h('p', { class: 'dim gap' }, t('A device listed here reaches only these places of the Internet, whatever the rules allow. Your own networks are not affected.')),
    h('section', { class: 'panel' }, table([t('State'), t('Name'), t('Devices'), t('Places they may reach'), ''], list.map((e, n) => h('tr', { class: e.enabled ? '' : 'off' },
      td(!e.enabled ? badge('', t('Off')) : e.watch ? badge('warn', t('Log only')) : badge('pass', t('On'))), td(e.name), td((e.machines || []).join(', '), 'mono'), td((e.allow || []).join(', ') || t('None'), 'mono'),
      td(!S.user.admin ? '' : h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => form(n, e)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', e.name)) && act(() => edit(x => { x.limited.splice(n, 1); }))))))), t('No device is limited.'))), known];
}

// Dynamic DNS: names that follow the address of a WAN.
function ddnsPage() {
  const c = S.config, list = c.ddns || [], wans = wansOf(c);
  const providers = [['cloudflare', 'Cloudflare'], ['duckdns', 'DuckDNS'], ['noip', 'No-IP'], ['dynu', 'Dynu'], ['dyndns', 'DynDNS'], ['custom', t('Other')]];
  // As pfSense asks: the name of the machine and the domain it is in.
  const hostHelp = p => p === 'cloudflare' ? t('The part before the domain, for example office. Leave empty for the domain itself.') : t('The name you chose at the provider, for example myhome.');
  const domainHelp = p => p === 'cloudflare' ? t('Your domain at Cloudflare, for example example.com.') : p === 'duckdns' ? 'duckdns.org' : t('The domain the name is in, for example ddns.net.');
  const split = d => {
    if (!d.host) return { name: '', domain: d.provider === 'duckdns' ? 'duckdns.org' : '' };
    const parts = d.host.split('.'), domain = d.zone || (parts.length > 2 ? parts.slice(1).join('.') : d.host);
    return { name: d.host === domain ? '' : d.host.slice(0, -domain.length - 1), domain };
  };
  const passHelp = p => ({ cloudflare: t('An API token, not your password. At Cloudflare: My Profile, API Tokens, Create Token, "Edit zone DNS", choose the domain.'), duckdns: t('The token shown at the top of duckdns.org after signing in.'), noip: t('The password of your No-IP account, or of the DDNS key made there.'), dynu: t('The IP update password of Dynu, or the account password.'), dyndns: t('The updater client key or password of your account.'), custom: t('Only if the address needs one. {ip} and {host} can stand in the address.') })[p];
  // Where each provider is signed in to, and where its token or key is made.
  const keyPage = { cloudflare: 'https://dash.cloudflare.com/profile/api-tokens', duckdns: 'https://www.duckdns.org', noip: 'https://my.noip.com', dynu: 'https://www.dynu.com/en-US/ControlPanel/APICredentials', dyndns: 'https://account.dyn.com' };
  const passLink = p => passHelp(p) + (keyPage[p] ? ` [${t('Open that page')}](${keyPage[p]})` : '');
  const form = (n, d) => dialog(n < 0 ? t('Add a name') : t('Edit the name'), [['provider', t('Provider'), 'select', providers, t('The service that holds your name. It is told when your address changes.')], ['ipv6', t('Address kind'), 'select', [['', 'IPv4 (A)'], ['6', 'IPv6 (AAAA)']], t('For both kinds of one name, add it twice.')],
    ['interface', t('Interface'), 'select', c.interfaces.filter(i => !i.disabled).map(i => [i.id, i.name]), t('Whose address the name shall point to. For IPv4 choose a WAN. For IPv6 a LAN can be chosen too.')],
    ['suffix', t('End of the address'), 'text', '::10', t('Empty: the firewall itself. For a server in that network enter the fixed end of its IPv6 address, such as ::10; the start follows what your provider gives. A firewall rule on WAN is still needed to let people in.')],
    ['name', t('Host name'), 'text', 'home', hostHelp('cloudflare')], ['domain', t('Domain'), 'text', 'example.com', domainHelp('cloudflare')], ['url', t('Update address'), 'text', 'https://example.com/update?ip={ip}', t('From the instructions of your provider. {ip} and {host} are filled in.')],
    ['user', t('User name'), 'text', '', t('The user name of your account at the provider.')], ['password', t('Password or token'), 'password', saved('ddns:' + d.id) ? kept : '', passLink('cloudflare')], ['on', t('Enable'), 'check']],
    { provider: 'cloudflare', interface: wans[0]?.id, on: true, suffix: '', ...d, ipv6: d.ipv6 ? '6' : '', ...split(d), ...(n >= 0 && { on: !d.disabled }) },
    v => edit(x => { const domain = v.domain.trim().toLowerCase(), name = v.name.trim().toLowerCase();
      const e = { id: d.id || 'd' + Date.now().toString(36), provider: v.provider, interface: v.interface, ipv6: v.ipv6 === '6', suffix: v.ipv6 === '6' ? (v.suffix || '').trim() : '', host: name && name !== '@' ? name + '.' + domain : domain, zone: v.provider === 'cloudflare' ? domain : '',
      url: v.provider === 'custom' ? v.url : '', user: ['cloudflare', 'duckdns'].includes(v.provider) ? '' : v.user, password: v.password, disabled: !v.on }; x.ddns ||= []; if (n < 0) x.ddns.push(e); else x.ddns[n] = e; }),
    (k, v) => k === 'suffix' ? v.ipv6 === '6' : k === 'url' ? v.provider === 'custom' : k === 'user' ? !['cloudflare', 'duckdns'].includes(v.provider) : true, undefined,
    { two: true, hide: ['url', 'user', 'suffix'], help: (k, v) => k === 'name' ? hostHelp(v.provider) : k === 'domain' ? domainHelp(v.provider) : k === 'password' ? passLink(v.provider) : '' });
  const box = h('section', { class: 'panel' }, t('Loading…'));
  refreshing(box, () => 'ddns', states => box.replaceChildren(table([t('Name'), t('Provider'), t('Interface'), t('Address told'), t('State'), ''], list.map((d, n) => { const s = states.find(x => x.id === d.id);
    return h('tr', {}, td(h('span', {}, d.host, d.ipv6 ? h('span', { class: 'dim' }, ' IPv6') : null)), td(providers.find(p => p[0] === d.provider)?.[1]), td(ifName(d.interface)), td(s?.ip || '–', 'mono'),
      td(d.disabled ? badge('', t('Disabled')) : !s ? badge('warn', t('Not tried yet')) : s.error ? [badge('block', t('Failed')), h('div', { class: 'dim' }, ts(s.error))] : [badge('pass', t('In effect')), h('div', { class: 'dim' }, when(s.at))]),
      td(h('span', { class: 'row tools' }, btn(t('Update now'), () => act(() => api('POST', 'ddns/' + d.id), t('Asked. The result shows here shortly.')), 'small'), tool('edit', t('Edit'), () => form(n, d)),
        tool('del', t('Delete'), () => confirm(t('Delete {0}?', d.host)) && act(() => edit(x => { x.ddns.splice(n, 1); })))))); }), t('No names yet.'))));
  return [head('Dynamic DNS', null, btn(t('Add'), () => form(-1, {}), 'primary')), box];
}

// Schedules: times of the week for which rules count.
const dayNames = () => [1, 2, 3, 4, 5, 6, 0].map(d => [String(d), new Intl.DateTimeFormat(lang, { weekday: 'short', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, 0, 4 + d)))]);
// The marks of the places the project can be reached (from the MIT-licensed
// Bootstrap and Octicons sets); unlike our icons they are filled shapes.
const logos = {
  GitHub: 'M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z',
  Discord: 'M13.545 2.907a13.227 13.227 0 0 0-3.257-1.011.05.05 0 0 0-.052.025c-.141.25-.297.577-.406.833a12.19 12.19 0 0 0-3.658 0 8.258 8.258 0 0 0-.412-.833.051.051 0 0 0-.052-.025c-1.125.194-2.22.534-3.257 1.011a.041.041 0 0 0-.021.018C.356 6.024-.213 9.047.066 12.032c.001.014.01.028.021.037a13.276 13.276 0 0 0 3.995 2.02.05.05 0 0 0 .056-.019c.308-.42.582-.863.818-1.329a.05.05 0 0 0-.01-.059.051.051 0 0 0-.018-.011 8.875 8.875 0 0 1-1.248-.595.05.05 0 0 1-.02-.066.051.051 0 0 1 .015-.019c.084-.063.168-.129.248-.195a.05.05 0 0 1 .051-.007c2.619 1.196 5.454 1.196 8.041 0a.052.052 0 0 1 .053.007c.08.066.164.132.248.195a.051.051 0 0 1-.004.085 8.254 8.254 0 0 1-1.249.594.05.05 0 0 0-.03.03.052.052 0 0 0 .003.041c.24.465.515.909.817 1.329a.05.05 0 0 0 .056.019 13.235 13.235 0 0 0 4.001-2.02.049.049 0 0 0 .021-.037c.334-3.451-.559-6.449-2.366-9.106a.034.034 0 0 0-.02-.019Zm-8.198 7.307c-.789 0-1.438-.724-1.438-1.612 0-.889.637-1.613 1.438-1.613.807 0 1.45.73 1.438 1.613 0 .888-.637 1.612-1.438 1.612Zm5.316 0c-.788 0-1.438-.724-1.438-1.612 0-.889.637-1.613 1.438-1.613.807 0 1.451.73 1.438 1.613 0 .888-.631 1.612-1.438 1.612Z',
};
const logo = name => svg('svg', { class: 'logo', viewBox: '0 0 16 16', 'aria-hidden': 'true' }, svg('path', { d: logos[name] }));
// Small on the page; a click makes it large enough for a phone to read.
let qrBig = false;
function qrThumb() {
  const img = h('img', { src: 'donate-vietqr.png', alt: t('VietQR code'), width: 560, height: 560 });
  const hint = h('span', { class: 'dim' }), b = h('button', { type: 'button', onclick: () => { qrBig = !qrBig; draw(); } }, img, hint);
  const draw = () => { b.classList.toggle('big', qrBig); b.setAttribute('aria-expanded', String(qrBig)); hint.textContent = qrBig ? t('Scan with your banking app. Click to make it small.') : t('Click to enlarge and scan'); };
  draw();
  return b;
}
// What this firewall is, who makes it and what it learned from.
function aboutPage() {
  const link = to => h('a', { href: 'https://' + to, target: '_blank', rel: 'noopener noreferrer' }, to);
  const wallet = '0x2e9795d38ef3fdd8ad6debad3fddb0d2a61e6503', address = h('p', { class: 'mono wallet' }, wallet);
  return [head(t('About')),
    h('section', { class: 'panel' }, h('h3', {}, 'AiSense'),
      h('p', { class: 'motto' }, t('A firewall that is strong, light and easy to live with.')),
      h('p', {}, t('AiSense turns an ordinary computer running Ubuntu into a firewall and router for your company. Everything is done on this web page, which answers the moment you click.')),
      h('ul', { class: 'strengths' }, [
        [t('Safe to change'), t('A change that cuts you off undoes itself, and an update that fails goes back to the version before.')],
        [t('An assistant at your side'), t('Ask the AI in your own words. It drafts the settings, and nothing happens until you approve.')],
        [t('Every device protected'), t('Attackers, harmful addresses and advertising are stopped for the whole network.')],
        [t('Never only one road'), t('Several Internet lines that share the load or stand in for each other, and a second machine ready to take over.')],
        [t('Connected from anywhere'), t('WireGuard, OpenVPN and IPsec for your phone, your laptop and your other offices.')],
        [t('Yours to grow'), t('Add features with plugins, and bring your settings over from pfSense.')],
      ].map(([k, v]) => h('li', {}, h('b', {}, k), h('span', {}, v)))),
      h('p', { class: 'dim' }, t('Inspired by pfSense, AiSense is written entirely from scratch in Go, with the help of the AI assistant Claude in coding.')),
      h('dl', { class: 'facts' }, [[t('Version'), S.aisense_version], [t('Developed by'), 'VanThoi'], [t('Built on'), 'Ubuntu, nftables, Go']]
        .map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v))))),
    h('section', { class: 'panel' }, h('h3', {}, t('Help and community')),
      h('p', {}, h('button', { type: 'button', onclick: () => go('report') }, t('Report a problem'))),
      h('ul', { class: 'places' }, [['GitHub', 'github.com/vanthoi/AiSense'], ['Discord', 'discord.gg/gE9pJ86jUd']].map(([k, to]) => h('li', {}, logo(k), h('b', {}, k + ':'), link(to))))),
    h('section', { class: 'panel' }, h('h3', {}, t('Support AiSense')),
      h('p', {}, t('If AiSense keeps your network safe and running smoothly, buy its author a coffee. Every gift, however small, helps the project stay cared for and keep growing. Thank you!')),
      h('p', { class: 'coin' }, h('b', {}, t('USDT, BNB Smart Chain (BEP20) address'))),
      address, h('div', { class: 'row' }, btn(t('Copy address'), async () => { try { await navigator.clipboard.writeText(wallet); toast(t('Copied')); } catch { getSelection().selectAllChildren(address); } })),
      notice(t('Send only USDT over BNB Smart Chain (BEP20). Money sent any other way is lost.')),
      // A code of a Vietnamese bank: of use only to people with an account there.
      lang === 'vi' && h('div', { class: 'vietqr' }, h('h4', {}, t('Bank transfer in Vietnam (VietQR)')),
        qrThumb())),
    h('section', { class: 'panel' }, h('h3', {}, t('License and responsibility')),
      h('p', {}, t('AiSense is free of charge: you may use it for your own purposes or for your company. But you may not buy or sell it.')),
      h('p', {}, t('AiSense comes as it is, without warranty. You are responsible for your own firewall: set it up with care, keep a backup and test before real use.'))),
    h('p', { class: 'dim copyright' }, t('© 2026 VanThoi. All rights reserved. Other names and trademarks belong to their owners.'))];
}
// Reporting a fault: the person says which part fails, AiSense puts its log
// into one text they can read, copy or save, and attach to an issue on GitHub.
// Each part: [key, menu name, logs it needs, with the firewall log].
const faults = () => [
  ['other', t('Something else, or I am not sure'), ['aisense', 'web', 'network', 'dhcp', 'dns', 'machine']],
  ['security', t('Security hole (sent privately)'), ['aisense', 'web']],
  ['internet', t('Internet connection (WAN, PPPoE)'), ['network', 'pppoe', 'aisense']],
  ['rules', t('Firewall rules and NAT'), ['aisense'], true],
  ['block', t('Block lists'), ['aisense', 'dns'], true],
  ['protect', t('Attack protection'), ['aisense'], true],
  ['dhcp', 'DHCP', ['dhcp', 'aisense']],
  ['dns', 'DNS', ['dns', 'resolved', 'recursive', 'aisense']],
  ['wifi', 'Wi-Fi', ['wifi', 'network', 'aisense']],
  ['wireguard', 'WireGuard, Site-to-site', ['wireguard', 'aisense']],
  ['openvpn', 'OpenVPN', ['openvpn', 'aisense']],
  ['ipsec', 'IPsec', ['ipsec', 'aisense']],
  ['pppoed', 'PPPoE Server', ['pppoed', 'aisense']],
  ['ha', t('High availability (HA)'), ['aisense', 'network', 'web']],
  ['updates', t('Updates'), ['aisense'], false, ['self-update/log', 'ubuntu-update/log']],
  ['web', t('This web page'), ['web', 'aisense']],
  ['time', t('Time service'), ['time', 'aisense']],
  ['ssh', 'SSH', ['ssh']],
  ['snmp', 'SNMP', ['snmp', 'aisense']],
  ['upnp', 'UPnP IGD & PCP', ['upnp', 'aisense']],
  ['igmp', 'IGMP Proxy', ['igmp', 'aisense']],
  ['ups', 'UPS', ['ups', 'aisense']],
  ...S.plugin_pages.map(p => ['plugin:' + p.id, 'Plugin: ' + (p.names?.[lang] || p.name), ['plugin:' + p.id, 'aisense']]),
];
// What tells who or where: public addresses, hardware addresses, mail addresses
// and names typed into the settings. Private addresses stay, they say nothing
// outside and without them a fault cannot be followed.
function hideDetails(text) {
  const names = new Set();
  const walk = (v, k, path) => {
    if (v && typeof v === 'object') Object.entries(v).forEach(([key, x]) => walk(x, Array.isArray(v) ? k : key, path + '/' + key));
    else if ((/^(user|username|domain|host|hostname|email|ssid|chat_id|to|from)$/.test(k) || k === 'name' && /\/(users|peers|clients|devices)\//.test(path)) && typeof v === 'string' && v.length > 2 && !/^(admin|root|localhost|aisense|lan|wan\d?|opt\d)$|^\d\d:\d\d$|^home\.arpa$/i.test(v)) names.add(v);
  };
  walk(S.config, '', '');
  for (const n of [...names].sort((a, b) => b.length - a.length)) text = text.split(n).join('NAME');
  const seen = new Map(), label = (kind, v) => { if (!seen.has(v)) seen.set(v, `${kind}-${seen.size + 1}`); return seen.get(v); };
  const local = ip => /^(0|10|127|22[4-9]|2[3-5]\d)\.|^192\.168\.|^172\.(1[6-9]|2\d|3[01])\.|^169\.254\.|^100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.|^(1\.1\.1\.1|1\.0\.0\.1|8\.8\.8\.8|8\.8\.4\.4|9\.9\.9\.9)$/.test(ip);
  return text
    .replace(/\bfrom (?!admin@)[^\s@()]+(?=@[\da-f[])/g, 'from NAME')
    .replace(/[\w.+-]+@[\w-]+\.[\w.-]*[a-z]{2}\b/gi, v => /\.service$/.test(v) ? v : 'EMAIL')
    .replace(/\b([0-9a-f]{2}[:-]){5}[0-9a-f]{2}\b/gi, v => label('MAC', v.toLowerCase()))
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, ip => local(ip) ? ip : label('PUBLIC-IP', ip))
    .replace(/\b[23][0-9a-f]{3}:(?:[0-9a-f]{0,4}:){1,6}[0-9a-f]{0,4}/gi, v => label('PUBLIC-IPV6', v.toLowerCase()));
}
const issues = 'https://github.com/vanthoi/AiSense/issues/new';
const advisories = 'https://github.com/vanthoi/AiSense/security/advisories/new';
// Kept outside the page: the page is drawn anew when a warning arrives.
let fault = { part: 'other', minutes: '1440', what: '', hide: true, report: null, busy: false, draw: null };
// squeeze shows a line that comes again only once, with how often it came.
// The time, and what only numbers a question, do not tell lines apart; in the
// program logs (not the firewall's) neither do the port a caller happened to use
// and the count of restarts.
function squeeze(lines, logs) {
  const seen = new Map();
  for (const l of lines) {
    let k = l.replace(/^\S+\s+/, '').replace(/ \d+ (?=\S+\/\d+ )/, ' ').replace(/\/\d+ /, ' ');
    if (logs) k = k.replace(/(counter is at |\bport )\d+/g, '$1').replace(/((?:\d{1,3}\.){3}\d{1,3}|PUBLIC-IP(?:V6)?-\d+\]?):\d+/g, '$1');
    const x = seen.get(k);
    if (x) x.n++; else seen.set(k, { l, n: 1 });
  }
  return [...seen.values()].map(x => x.n > 1 ? `${x.l}  (x${x.n})` : x.l).join('\n');
}
function reportPage() {
  const out = h('div', {});
  const drop = () => { fault.report = null; out.replaceChildren(); };
  const make = async () => {
    const [key, name, sources, wall, extra] = faults().find(f => f[0] === fault.part) || faults()[0];
    fault.report = null; fault.busy = true; fault.draw();
    // The report is in English, whatever language the page is in.
    const english = faultNames[key] || name, m = S.status?.machine || {};
    const part = async (title, get) => { try { return `\n## ${title}\n${(await get()) || 'No lines.'}\n`; } catch (e) { return `\n## ${title}\nCould not be read: ${e.message}\n`; } };
    const services = api('GET', 'services', undefined, true), have = (await services.catch(() => [])).map(x => x.id);
    const read = path => api('GET', path, undefined, true);
    const clean = v => fault.hide ? hideDetails(v) : v;
    const top = `# AiSense problem report\nAiSense: ${S.aisense_version}\nPart: ${english}\nSystem: ${[m.system, m.kernel && 'kernel ' + m.kernel].filter(Boolean).join(', ')}\nMade: ${new Date().toISOString()}, last ${fault.minutes} minutes\n\n## What happened\n${clean(fault.what) || '(not described)'}\n`;
    // All at once: each log takes a moment to read.
    const logs = (await Promise.all([
      part('Services', async () => (await services).filter(x => x.state !== 'unused').map(x => `${x.id}: ${x.state}`).join('\n')),
      ...sources.filter(x => x === 'machine' || x === 'wireguard' || have.includes(x)).map(source => part('Log: ' + source, async () => squeeze((await read(`journal/${encodeURIComponent(source)}?minutes=${fault.minutes}&level=detail`)).toReversed().map(x => logLine({ ...x, raw: x.text })), true))),
      wall && part('Firewall log', async () => squeeze((await read('logs?minutes=' + fault.minutes)).entries.filter(e => key !== 'block' || e.rule.startsWith('list_')).slice(0, 200).map(e => [new Date(e.time).toISOString(), e.action, e.rule, e.in, `${e.src}:${e.src_port || ''} > ${e.dst}:${e.dst_port || ''}`, e.proto].join('  ')))),
      ...(S.user.admin ? extra || [] : []).map(path => part(path.split('/')[0] + ' log', async () => (await read(path)).split('\n').slice(-300).join('\n'))),
    ].filter(Boolean))).join('');
    fault.report = { text: top + clean(logs), key, english }; fault.busy = false;
    fault.draw();
    document.querySelector('textarea.report')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
  };
  const show = () => {
    if (fault.busy) return out.replaceChildren(h('section', { class: 'panel' }, t('Collecting the logs, this can take a minute…')));
    if (!fault.report) return out.replaceChildren();
    const { text, key, english } = fault.report;
    const box = h('textarea', { rows: 18, class: 'report mono', spellcheck: false, value: text, oninput: () => { fault.report.text = box.value; } });
    const file = `aisense-report-${key.replace(/\W/g, '-')}.txt`;
    const save = () => { const a = h('a', { href: URL.createObjectURL(new Blob([box.value], { type: 'text/plain' })), download: file }); document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 5000); };
    const short = (fault.hide ? hideDetails(fault.what) : fault.what).slice(0, 1500);
    // A hole is told to the author alone: what stands in an issue, all can read.
    const hole = key === 'security', send = hole ? t('Report privately on GitHub') : t('Open an issue on GitHub');
    const url = hole ? advisories : `${issues}?title=${encodeURIComponent(`[${english}] ${short.split('\n')[0].slice(0, 80)}`)}&body=${encodeURIComponent(`AiSense ${S.aisense_version}, ${english}\n\nWhat happened:\n${short}\n\nReport: drag the file ${file} into this box.\n`)}`;
    out.replaceChildren(h('section', { class: 'panel' }, h('h3', {}, t('Your report')),
      notice(hole ? t('This goes to the author alone. Do not post a security hole in an issue: everyone can read it.') : t('Issues on GitHub can be read by everyone. Look through the report and delete what you do not want to show.')),
      box,
      h('div', { class: 'row' }, btn(t('Download the report'), save, 'primary'), btn(t('Copy'), async () => { try { await navigator.clipboard.writeText(box.value); toast(t('Copied')); } catch { box.select(); } }),
        h('a', { class: 'button', href: url, target: '_blank', rel: 'noopener noreferrer' }, send)),
      h('ol', { class: 'steps' }, (hole ? [t('Download the report.'), t('Open the private report on GitHub (a free GitHub account is needed).'), t('Describe the hole there, paste what you need from the report, then press Submit.')] : [t('Download the report.'), t('Open an issue on GitHub (a free GitHub account is needed).'), t('Drag the downloaded file into the text box there, then press Submit.')]).map(x => h('li', {}, x)))));
  };
  fault.draw = show; show();
  const select = (key, list) => { const e = h('select', { onchange: () => { fault[key] = e.value; drop(); } }, list.map(([v, n]) => h('option', { value: v }, n))); e.value = fault[key]; return e; };
  const what = h('textarea', { rows: 4, value: fault.what, placeholder: t('What you did, what you expected, what happened instead, and since when'), oninput: () => { fault.what = what.value; drop(); } });
  const hide = h('input', { type: 'checkbox', checked: fault.hide, onchange: () => { fault.hide = hide.checked; drop(); } });
  return [head(t('Report a problem'), t('Choose what does not work. AiSense collects its log for you to send to the author.')),
    h('section', { class: 'panel' },
      h('div', { class: 'form four' }, h('label', {}, h('span', {}, t('What does not work')), select('part', faults())), h('label', {}, h('span', {}, t('Time span')), select('minutes', spans))),
      h('label', {}, h('span', {}, t('Describe the problem')), what),
      h('label', { class: 'check' }, hide, h('span', {}, t('Hide public IP addresses, hardware addresses, e-mail and user names'))),
      h('div', { class: 'row' }, btn(t('Make the report'), make, 'primary'))),
    out];
}
// The names of the parts in the report, which the author reads.
const faultNames = { other: 'Other', security: 'Security', internet: 'Internet connection', rules: 'Firewall rules and NAT', block: 'Block lists', protect: 'Attack protection', ha: 'High availability', updates: 'Updates', web: 'Web page', time: 'Time service' };

function schedulesPage() {
  const c = S.config, list = c.schedules || [], used = id => c.rules.filter(r => r.schedule === id).length;
  const form = (n, s) => dialog(n < 0 ? t('Add a schedule') : t('Edit the schedule'), [['name', t('Name'), 'text', t('Night')], ['days', t('Days'), 'checks', dayNames()],
    ['from', t('From'), 'text', '22:00'], ['to', t('Until'), 'text', '06:00', t('Earlier than From means it runs past midnight. The same as From means all day.')]],
    { name: s.name || '', from: s.from || '', to: s.to || '', days: dayNames().map(([d]) => d).filter(d => !s.days || s.days.includes(Number(d))) },
    v => edit(x => { const e = { id: s.id || 's' + Date.now().toString(36), name: v.name, days: v.days.map(Number), from: v.from, to: v.to }; x.schedules ||= []; if (n < 0) x.schedules.push(e); else x.schedules[n] = e; }));
  return [head(t('Schedules'), t('Choose a schedule in a rule to have it count only at these times.'), btn(t('Add'), () => form(-1, {}), 'primary')),
    h('section', { class: 'panel' }, table([t('Name'), t('Days'), t('Time'), t('Rules'), ''], list.map((s, n) => h('tr', {}, td(s.name), td(dayNames().filter(([d]) => s.days.includes(Number(d))).map(x => x[1]).join(', ')), td(s.from === s.to ? t('All day') : s.from + ' – ' + s.to, 'nowrap'), td(String(used(s.id))),
      td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => form(n, s)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', s.name)) && act(() => edit(x => { x.schedules.splice(n, 1); })))))))
      , t('No schedules yet.')))];
}

// Speed limits of single machines or networks.
function limitPanel() {
  leasesFor('shaper');
  const c = S.config, list = c.limits || [];
  const number = v => { const x = v.trim().replace(',', '.'); if (x && !/^\d+(\.\d+)?$/.test(x)) throw new Error(t('{0} must be a number.', v)); return Number(x); };
  const form = (n, l) => dialog(n < 0 ? t('Add a limit') : t('Edit the limit'), [['name', t('Name'), 'text', ''], ['target', t('Machine or network'), 'pick', limitPick, t('A machine, a whole network or an alias. A machine should have a fixed address, under Status, DHCP leases.')],
    ['down', t('Download speed (Mbit/s)'), 'text', t('Not limited'), t('The most the machine may receive. Empty: not limited.')], ['up', t('Upload speed (Mbit/s)'), 'text', t('Not limited'), t('The most it may send. Empty: not limited.')],
    ['shared', t('Together'), 'check', t('All addresses share this speed'), t('Off: every machine of the network gets this speed for itself.')], ['on', t('Enable'), 'check']],
    { ...(l.target && { target: l.target }), name: l.name || '', down: String(l.down || ''), up: String(l.up || ''), shared: !!l.shared, on: !l.disabled },
    v => edit(x => { const e = { id: l.id || 'l' + Date.now().toString(36), target: v.target, name: v.name, down: number(v.down), up: number(v.up), shared: v.shared, disabled: !v.on }; x.limits ||= []; if (n < 0) x.limits.push(e); else x.limits[n] = e; }), undefined, undefined, { two: true });
  return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Limits per machine')), btn(t('Add'), () => form(-1, {}), 'small')),
    table([t('Name'), t('Machine or network'), t('Download'), t('Upload'), ''], list.map((l, n) => h('tr', { class: l.disabled ? 'off' : '' }, td(l.name || ''), td([named(placeName(l.target), l.target), l.shared ? h('div', { class: 'dim' }, t('shared')) : null]),
      td(l.down ? l.down + ' Mbit/s' : '–'), td(l.up ? l.up + ' Mbit/s' : '–'), td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => form(n, l)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', l.name || l.target)) && act(() => edit(x => { x.limits.splice(n, 1); })))))))
      , t('No machine is limited.')));
}

// A certificate browsers accept without a warning, from Let's Encrypt.
function letsEncrypt() {
  const a = S.config.acme || {};
  const form = settingsForm([['main', "Let's Encrypt", [
    ['enabled', t('Automatic certificate'), 'check', t('Enable'), t('Gets a certificate browsers accept, and renews it by itself. The name is proven with a DNS record, so no port is opened to the Internet.')],
    ['domain', t('Name of this firewall'), 'text', 'firewall.example.com', t('A name in a domain of yours. Inside your network it must lead to this firewall: add it under DNS, host names.')],
    ['email', t('E-mail for warnings'), 'text', t('Optional')],
    ['provider', t('DNS of the domain is at'), 'select', [['cloudflare', 'Cloudflare'], ['duckdns', 'DuckDNS'], ['custom', t('Another, by its web address')]]],
    ['zone', t('Domain at Cloudflare'), 'text', 'example.com'],
    ['token', t('Token of the DNS provider'), 'password', saved('acme') ? kept : ''],
    ['url', t('Address that writes the record'), 'text', 'https://…?do={action}&name={name}&value={value}', t('{action} is set or clear, {name} the record, {value} its text, {token} the token above.')],
    ['server', t('Certificate server'), 'select', [['', "Let's Encrypt"], ['staging', t("Let's Encrypt, for trying out (browsers warn)")], ['other', t('Another ACME server')]]],
    ['directory', t('Address of its directory'), 'text', 'https://…/directory'],
  ]]], { ...a, provider: a.provider || 'cloudflare', server: a.server || '' },
  async v => { await edit(x => { x.acme = v; }); }, (k, v) => k === 'main' || k === 'enabled' || v.enabled && (k === 'zone' ? v.provider === 'cloudflare' : k === 'url' ? v.provider === 'custom' : k === 'directory' ? v.server === 'other' : true), t('Saved to the draft'));
  if (!a.enabled) return [form];
  const state = h('section', { class: 'panel' });
  const load = () => api('GET', 'letsencrypt', undefined, true).then(s => state.replaceChildren(h('h3', {}, t('Status')),
    h('p', {}, s.working ? badge('warn', t('Asking for a certificate, this takes a few minutes')) : s.error ? badge('block', t('Failed')) : s.expires ? badge('pass', t('Valid until {0}', when(s.expires))) : badge('warn', t('Waiting'))),
    s.error ? notice(ts(s.error)) : '',
    h('div', { class: 'row' }, btn(t('Refresh'), load), btn(t('Try now'), () => act(() => api('POST', 'letsencrypt'), t('Asked, this takes a few minutes')))),
    h('p', { class: 'dim' }, t('It is renewed when a third of its life is left. After a failure AiSense waits 6 hours, as certificate servers lock out whoever asks too often.'))), e => { state.textContent = e.message; });
  load();
  return [state, form];
}

// The certificate the admin page is shown with.
function certTab() {
  const box = h('section', { class: 'panel' }, t('Loading…'));
  const send = (body, done) => act(() => api('POST', 'certificate', body), done);
  api('GET', 'certificate', undefined, true).then(c => box.replaceChildren(h('h3', {}, t('In use')), h('dl', { class: 'facts' },
    [[t('Name'), c.subject], [t('Issued by'), c.own ? t('AiSense itself') : c.issuer], [t('Valid for'), c.names.join(', ')], [t('Expires'), when(c.expires)]].map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v))))), e => { box.textContent = e.message; });
  if (!S.user.admin) return [box];
  const auto = letsEncrypt();
  if (S.config.acme?.enabled) return [box, ...auto];
  const cert = h('textarea', { rows: 6, placeholder: '-----BEGIN CERTIFICATE-----' }), key = h('textarea', { rows: 6, placeholder: '-----BEGIN PRIVATE KEY-----' });
  const wait = t('Done. The page restarts with it in a few seconds: reload it and accept the certificate.');
  return [box, ...auto, h('section', { class: 'panel' }, h('h3', {}, t('Use your own')),
    h('label', {}, h('span', {}, t('Certificate (PEM, with the chain)')), cert), h('label', {}, h('span', {}, t('Private key (PEM, without password)')), key),
    h('div', { class: 'row' }, btn(t('Install'), () => { if (!cert.value.trim() || !key.value.trim()) return toast(t('Paste both the certificate and the key.')); send({ cert: cert.value.trim() + '\n', key: key.value.trim() + '\n' }, wait); }, 'primary'),
      btn(t('Make a new one'), () => confirm(t('Replace the certificate with a new one made by AiSense?')) && send({}, wait))))];
}

// How far something that takes minutes has come.
const progress = (percent, text) => h('div', { class: 'gap', role: 'status' }, h('div', {}, text, ' ', h('b', {}, percent + '%')),
  h('div', { class: 'meter', role: 'progressbar', 'aria-valuenow': percent }, svg('svg', { 'aria-hidden': 'true' }, svg('rect', { width: percent + '%', height: 6 }))));

// Newer packages of Ubuntu: listed, installed from here, and what to do after.
// The list last read, shown at once when the page is drawn again.
let ubuntuList;
// A check of one panel redraws that panel only, never the whole page.
const only = f => async () => { try { await f(); } catch (e) { toast(e.message); } };
function updatesPage() {
  const box = h('div', {}, t('Loading…')), how = h('div', {}), actions = h('span', { class: 'row' }), buttons = h('span', { class: 'row' });
  let found = [], state = {};
  const draw = () => {
    // The button to update only when there is something to do: newer packages,
    // or a run that did not finish.
    const can = found.length || state.ended && !state.ok;
    actions.replaceChildren(...(S.user.admin && !state.running ? [btn(t('Check now'), only(async () => { toast(t('Checking what is new…')); list(await api('POST', 'updates/check')); }), can ? '' : 'primary'),
      ...(can ? [btn(t('Update Ubuntu'), () => confirm(t('Install the updates of Ubuntu now? It can take several minutes. Save a backup of the settings first if you have none.')) && act(() => api('POST', 'ubuntu-update'), '').then(watch), 'primary')] : [])] : []));
  };
  const list = l => {
    found = ubuntuList = l;
    box.replaceChildren(h('p', { class: 'gap' }, l.length ? t('{0} packages can be updated', l.length) : badge('pass', t('Everything is up to date'))),
      ...(l.length ? [h('div', { class: 'scrollbox' }, table([t('Name'), t('Installed'), t('New')], l.map(u => h('tr', {}, td(u.name, 'mono'), td(u.old, 'mono'), td(u.new, 'mono')))))] : []));
    draw();
  };
  const load = () => api('GET', 'updates', undefined, true).then(list, e => { box.textContent = e.message; });
  let ran = false;
  const show = s => {
    const next = [];
    if (s.running) next.push(progress(s.percent || 0, s.phase === 'installing' ? t('Installing {0} packages…', s.packages) : s.phase === 'downloading' ? t('Downloading {0} packages…', s.packages) : t('Checking what is new…')), h('p', { class: 'dim' }, t('Ubuntu is being updated. This can take several minutes. The network keeps working; do not switch the machine off. This page may ask you to sign in again: come back to Updates to see the result.')));
    else if (s.ended && !s.ok) next.push(h('p', { class: 'warn' }, t('The update did not finish. Nothing needs to be done at once. Read the log below, check the Internet connection and the free space, then run it again.')));
    else if (s.ended && s.reboot) next.push(h('p', { class: 'warn' }, t('Updated on {0}. One step is left: restart the machine. The network stops for about a minute, so pick a quiet moment. After it is back, look at the Overview: WAN connected and no new warning at the bell.', when(s.ended))), h('p', { class: 'row' }, btn(t('Open the page Power'), () => { location.hash = 'power'; })));
    else if (s.ended) next.push(h('p', { class: 'dim' }, t('Updated on {0}. Nothing else needs to be done.', when(s.ended))));
    else if (s.reboot) next.push(h('p', { class: 'warn' }, t('Ubuntu waits for a restart of the machine to finish an earlier update.')), h('p', { class: 'row' }, btn(t('Open the page Power'), () => { location.hash = 'power'; })));
    if (S.config.ha?.enabled) next.push(h('p', { class: 'dim' }, t('This machine is one of a pair: update and restart the backup first, check it, then the master.')));
    state = s;
    draw();
    how.replaceChildren(...next);
    own_.className = s.auto ? 'gap' : 'warn';
    own_.textContent = s.auto ? t('Security fixes of Ubuntu install by themselves. Other updates, such as libraries, are installed by the administrator with the button below.') : t('Automatic security fixes are switched off in this Ubuntu: install updates with the button below.');
  };
  const watch = () => api('GET', 'ubuntu-update', undefined, true).then(s => {
    show(s);
    if (ran && !s.running) load();
    ran = s.running;
    if (s.running) setTimeout(() => how.isConnected && watch(), 4000);
  }, () => setTimeout(() => how.isConnected && watch(), 4000));
  // What Ubuntu does by itself, and the switch to let it take the rest too.
  const tick = h('input', { type: 'checkbox', checked: !!S.config.ubuntu_all_updates, disabled: !S.user.admin, onchange: () => edit(x => { x.ubuntu_all_updates = tick.checked || undefined; }) });
  const own_ = h('p', { class: 'gap' });
  const auto = h('div', {}, own_, h('label', { class: 'row' }, tick, t('Install the other updates of Ubuntu by themselves too')),
    h('p', { class: 'dim' }, t('Not recommended: an update at a busy time, or a faulty library, can slow or stop the firewall. The machine is never restarted by itself.')));
  const ubuntu = h('section', { class: 'panel' }, h('h3', {}, 'Ubuntu'), auto, how, S.user.admin ? logBox('ubuntu-update/log', 'aisense-ubuntu-update.log', t('Update log'), t('No update has been made from here yet.'), actions) : null, box);
  if (ubuntuList) list(ubuntuList);
  load(); watch();
  let mine;
  const own = () => {
    const rel = S.release || {};
    return h('section', { class: 'panel' }, h('h3', {}, 'AiSense ' + S.aisense_version), rel.newer ? releaseNotice() : rel.reached ? h('p', { class: 'gap' }, badge('pass', t('This is the newest version'))) : null,
      selfUpdatePanel(only(async () => { toast(t('Checking what is new…')); S.release = await api('POST', 'release'); const next = own(); mine.replaceWith(next); mine = next; })));
  };
  mine = own();
  return [head(t('Updates'), t('Ubuntu checks by itself every day; Check now asks again at once.')), mine, ubuntu];
}

// Installing a new version of AiSense, and how the last one went.
function selfUpdatePanel(again) {
  const box = h('div', {}), actions = h('span', { class: 'row' }), rel = S.release || {};
  const check = S.user.admin ? btn(t('Check now'), again, rel.newer ? '' : 'primary') : null;
  let was = '', seen = false;
  // With PPPoE in use, the dialog also offers to start it on the new version.
  const ppp = S.config.pppoe_server?.enabled || wansOf(S.config).some(w => w.mode === 'pppoe');
  const start = () => {
    const words = t('Download and install AiSense {0}? The network may stop for a few seconds. If the new version does not work, the one that runs now comes back by itself.', rel.version);
    const pair = S.config.ha?.enabled ? t('This machine is one of a pair: update the backup first, try it, then the master.') : '';
    dialog(t('Update AiSense'), ppp ? [['pppoe', t('Also restart PPPoE'), 'check', undefined, t('PPPoE restarts by itself only when the new version changed it; otherwise the connection keeps running untouched. Ticked, it is restarted in any case: the Internet is away for a few seconds, and an address that is not fixed may change.')]] : [],
      {}, async v => { await api('POST', 'self-update', { pppoe: !!v.pppoe }); watch(); }, undefined, t('Update'), { more: h('p', {}, words, pair ? ' ' + pair : '') });
  };
  const show = s => {
    const last = s.last;
    box.replaceChildren(...[
      s.stage ? progress(s.stage === 'downloading' ? 10 : [20, 30, 40, 60, 80][s.step || 0], s.stage === 'downloading' ? t('Downloading the new version from {0}…', 'github.com/' + (S.config.update_source || 'vanthoi/AiSense')) :
        [t('Starting…'), t('Step 1 of 4: checking the package'), t('Step 2 of 4: keeping the version that runs now'), t('Step 3 of 4: installing the new version'), t('Step 4 of 4: trying the new version; it goes back by itself if it does not work')][s.step || 0]) : null,
      s.stage === 'installing' ? h('p', { class: 'dim' }, t('This takes a few minutes; this page may stop answering for a while.')) : null,
      s.error ? h('p', { class: 'warn' }, t(s.error)) : null,
      !s.stage && last ? h('p', { class: last.ok ? 'dim' : 'warn' }, last.ok ? t('Version {0} was installed on {1}.', last.to, when(last.time * 1000)) : t('The update to {0} did not work ({1}), so version {2} is back.', last.to, t(last.why), last.from)) : null,
    ].filter(Boolean));
    actions.replaceChildren(...[!s.stage && rel.newer && rel.package && S.user.admin ? btn(t('Update now'), start, 'primary') : null, check].filter(Boolean));
  };
  const watch = () => api('GET', 'self-update', undefined, true).then(s => {
    // A new program brings a new page.
    if (seen && was && !s.stage && s.last?.ok) return location.reload();
    seen = true; was = s.stage; show(s);
    if (s.stage) setTimeout(() => box.isConnected && watch(), 3000);
  }, () => setTimeout(() => box.isConnected && watch(), 3000));
  watch();
  return S.user.admin ? h('div', {}, box, logBox('self-update/log', 'aisense-update.log', t('Update log'), t('No update has been made from here yet.'), actions)) : box;
}

// A log kept in a file: shown under its button, or saved. Not through act(),
// which draws the page again and would close what has just been opened.
// actions stand in the same row, before the two of the log: what one came to do
// is first.
function logBox(path, file, title, none, actions) {
  const text = h('pre', { class: 'mono', style: 'white-space:pre-wrap;max-height:420px;overflow:auto', hidden: true });
  const read = () => api('GET', path, undefined, true);
  const tell = f => () => f().catch(e => toast(e.message));
  const save = v => { const a = h('a', { href: URL.createObjectURL(new Blob([v], { type: 'text/plain' })), download: file }); a.click(); URL.revokeObjectURL(a.href); };
  return h('div', { class: 'logbox' }, h('p', { class: 'row' }, actions,
    btn(title, tell(async () => { if (!text.hidden) { text.hidden = true; return; } text.textContent = await read() || none; text.hidden = false; }), actions ? '' : 'small'),
    btn(t('Download the log'), tell(async () => save(await read())), actions ? '' : 'small')), text);
}

// A newer version has been published.
function releaseNotice() {
  const r = S.release;
  return h('div', { class: 'notice' }, icon('alert'), h('span', {}, t('AiSense {0} is available.', r.version), r.url ? [' ', h('a', { href: r.url, target: '_blank', rel: 'noopener noreferrer' }, t('What is new, and download'))] : null));
}

// Graphs of the past: one measure in each, one scale, and its figures below.
let monitorHours = 1, monitorKind = 'system';
// What the disk holds, part by part. Measured when asked for: it takes a moment.
function diskPanel() {
  const box = h('div', {}, t('Measuring…'));
  const names = { system: t('Ubuntu and programs'), kernel: t('Linux kernels and drivers'), packages: t('Downloaded update packages'),
    lists: t('Lists of available packages'), logs: t('Logs'), aisense: t('AiSense settings and backups'), home: t('Files of the accounts'), other: t('Other') };
  const load = () => api('GET', 'disk', undefined, true).then(d => {
    // As on the Overview, a swap file is not data: it stands for memory.
    const swap = d.parts.find(p => p.id === 'swap')?.bytes || 0, used = d.used - swap;
    box.replaceChildren(...[h('p', {}, t('{0} used of {1}, {2} free', bytes(used), bytes(d.total), bytes(d.free))),
      swap ? h('p', { class: 'dim' }, t('Besides, {0} is set aside as swap, memory overflow. It is not counted here.', bytes(swap))) : null,
      table([t('What'), t('Size'), t('Share of what is used'), ''], d.parts.filter(p => p.id !== 'swap' && p.bytes >= 1 << 20).sort((a, b) => b.bytes - a.bytes).map(p => h('tr', {}, td(names[p.id] || p.id), td(bytes(p.bytes), 'num'),
        td(Math.round(100 * p.bytes / used) + '%', 'num'),
        td(p.id === 'packages' && p.bytes >= 10 << 20 && S.user.admin ? btn(t('Delete'), () => confirmDialog(t('Delete the downloaded update packages'), h('div', {}, h('p', { class: 'gap' }, t('These are the files updates were installed from. Nothing that is installed is removed, and the network goes on.')),
          h('p', { class: 'gap' }, t('Installing one of them again later means downloading it again, which needs the Internet.'))), t('Delete'), async () => { await api('POST', 'disk/clean'); await load(); toast(t('Deleted')); }), 'small') : null))))].filter(Boolean));
  }, e => { box.textContent = e.message; });
  load();
  return h('section', { class: 'panel' }, h('h3', {}, t('What is on the disk')), box);
}

function monitorPage() {
  const c = S.config, box = h('div', {}, t('Loading…'));
  const percent = v => v.toFixed(1) + '%', count = v => Math.round(v).toLocaleString(locale), rate = v => bits(v), ms = v => t('{0} ms', v.toFixed(1)), degrees = v => v.toFixed(1) + ' °C';
  const kinds = {
    system: [['cpu', 'CPU', percent, 100], ['mem', t('Memory'), percent, 100], ['states', t('Open connections'), count], ['procs', t('Processes'), count], ['disk', t('Disk'), percent, 100], ['temp', t('Temperature'), degrees]],
    traffic: c.interfaces.filter(i => !i.disabled).flatMap(i => [['rx:' + i.id, t('{0}: received', i.name), rate], ['tx:' + i.id, t('{0}: sent', i.name), rate]]),
    gateway: wansOf(c).flatMap(w => [['lat:' + w.id, t('{0}: latency', w.name), ms], ['loss:' + w.id, t('{0}: packet loss', w.name), percent, 10]]),
  };
  const extra = [['cpu_user', t('CPU: programs'), percent], ['cpu_system', t('CPU: kernel'), percent], ['cpu_irq', t('CPU: interrupts'), percent]];
  const graph = (title, rows, key, show, top, stat) => {
    const W = 600, H = 120, max = Math.max(top || 0, stat.max, 1), t0 = rows[0].t, span = Math.max(rows.at(-1).t - t0, 1);
    const have = rows.filter(r => key in r.v), x = r => (W * (r.t - t0) / span).toFixed(1), y = r => (H - 2 - (H - 6) * r.v[key] / max).toFixed(1);
    // A gap in time is a gap in the line: the machine was off then.
    const step = span / rows.length * 3 + 90, path = smooth(have.map(r => [+x(r), +y(r), r.t]), step, H - 1);
    const value = h('b', {}, show(stat.last)), at = h('small', { class: 'dim' }, t('now'));
    const mark = svg('line', { x1: -9, x2: -9, y1: 0, y2: H });
    const plot = svg('svg', { class: 'graph', viewBox: `0 0 ${W} ${H}`, preserveAspectRatio: 'none', role: 'img', 'aria-label': `${title}, ${t('at most {0}', show(stat.max))}` }, fades(), svg('line', { x1: 0, x2: W, y1: H - 1, y2: H - 1 }), svg('path', { class: 'wash', fill: 'url(#fade-one)', d: path.area }), svg('path', { d: path.line }), mark);
    plot.addEventListener('pointermove', e => { const want = t0 + span * (e.offsetX / plot.clientWidth), r = have.reduce((a, b) => Math.abs(b.t - want) < Math.abs(a.t - want) ? b : a); value.textContent = show(r.v[key]); at.textContent = when(r.t * 1000); mark.setAttribute('x1', x(r)); mark.setAttribute('x2', x(r)); });
    plot.addEventListener('pointerleave', () => { value.textContent = show(stat.last); at.textContent = t('now'); mark.setAttribute('x1', -9); mark.setAttribute('x2', -9); });
    return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, title), h('span', {}, value, ' ', at)), h('small', { class: 'dim' }, t('highest: {0}', show(stat.max))), plot);
  };
  const load = () => api('GET', 'metrics?hours=' + monitorHours, undefined, true).then(r => {
    const rows = r.samples, list = kinds[monitorKind].filter(([k]) => r.stats[k]);
    if (rows.length < 2 || !list.length) { box.replaceChildren(h('section', { class: 'panel' }, t('Values are collected every minute. Come back in a few minutes.'))); return; }
    const figures = [...list, ...(monitorKind === 'system' ? extra.filter(([k]) => r.stats[k]) : [])];
    box.replaceChildren(h('div', { class: 'graphs' }, list.map(([k, n, show, top]) => graph(n, rows, k, show, top, r.stats[k]))),
      h('section', { class: 'panel' }, h('h3', {}, t('Summary')), r.hourly ? h('p', { class: 'dim' }, t('Over these periods each value is the average of an hour.')) : null,
        h('div', { class: 'zebra' }, table([t('Name'), t('Minimum'), t('Average'), t('Maximum'), t('Last'), t('95th percentile')], figures.map(([k, n, show]) => h('tr', {}, td(n), ['min', 'avg', 'max', 'last', 'p95'].map(f => td(show(r.stats[k][f]), 'num'))))))));
  }, e => { box.textContent = e.message; });
  const tabs = tabBar([['system', t('System')], ['traffic', t('Traffic')], ['gateway', 'Gateway'], ['devices', t('Devices')], ...(S.user.admin ? [['sites', t('Sites and apps')]] : [])], monitorKind, k => { monitorKind = k; drawPage(); });
  if (monitorKind === 'devices') return [head(t('Monitoring')), tabs, ...devicesView()];
  if (monitorKind === 'sites' && S.user.admin) return sitesView(tabs);
  load();
  return [head(t('Monitoring'), null, btn(t('Refresh'), load)), tabs,
    tabBar([['1', t('1 hour')], ['24', t('1 day')], ['168', t('7 days')], ['720', t('30 days')], ['8760', t('1 year')]], String(monitorHours), k => { monitorHours = Number(k); drawPage(); }), box,
    monitorKind === 'system' ? diskPanel() : null];
}

// The maker's name without the company's long tail.
const maker = v => (v || '').replace(/[,.]? *(Co\b|Inc\b|Ltd\b|LTD\b|Corp|Company|Limited|LLC\b|GmbH|Technolog|Electronics|Communications).*$/i, '').slice(0, 24);
// A device that calls itself by the name of its network part has no name: its
// maker and the end of its address tell it apart.
const calledBy = d => d.name && !/^(wlan\d*|eth\d*|lwip\d*|localhost|\*)$/i.test(d.name) ? d.name : d.vendor ? `${maker(d.vendor)} ${(d.key || '').slice(-5)}` : d.name || d.ip || d.key;

// What a device is, as a picture: drawn on a square of 24.
const kindShapes = {
  computer: 'M4 5h16v11H4zM2 19h20',
  phone: 'M8 3h8a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H8a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1zM11 18h2',
  tv: 'M3 6h18v12H3zM8 21h8M9 3l3 3 3-3',
  iot: 'M7 7h10v10H7zM10 3v4M14 3v4M10 17v4M14 17v4M3 10h4M3 14h4M17 10h4M17 14h4',
  network: 'M3 14h18v6H3zM7 17h.01M11 17h.01M12 14v-3M8.5 8.5a5 5 0 0 1 7 0M6 6a8.5 8.5 0 0 1 12 0',
  other: 'M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 .8-1 1.7M12 17h.01',
};
const kindName = k => ({ computer: t('Computer'), phone: t('Phone'), tv: t('TV'), iot: t('Smart device'), network: t('Wi-Fi / network'), other: t('Other') })[k] || t('Other');
const kindIcon = (k, at = {}) => svg('svg', { class: 'kind', viewBox: '0 0 24 24', width: 20, height: 20, role: 'img', 'aria-label': kindName(k), ...at }, svg('path', { d: kindShapes[k] || kindShapes.other }));

// The devices now: a map with dots running as fast as each one moves data, a
// table, and the days of the one tapped.
let deviceOf = '', deviceTimer, deviceShow = 'map';
// On a wide screen the two in the middle of the map stay in sight however long
// it is; the drawing sets how.
let mapFollow;

// The note on the two hubs of the map. It lives beside the page, so that
// drawing the map again does not take it away.
let tip;
const hideTip = () => { tip?.remove(); tip = undefined; };
const internetTip = () => [h('b', {}, 'Internet'), h('p', {}, t('The way out to the Internet for your network behind the firewall.'))];
const firewallTip = () => {
  const list = S.alerts || [];
  return [h('b', {}, `AiSense · ${t('Firewall')}`), h('p', {}, t('All traffic between your network and the Internet passes through here.')),
    ...list.length ? [h('p', { class: 'count' }, t('Warnings: {0}', list.length)), h('ul', {}, list.map(a => h('li', {}, ts(a.text)))), h('p', { class: 'dim' }, t('Click the icon to see the details.'))]
      : [h('p', { class: 'dim' }, t('No warnings.'))]];
};
addEventListener('pointerover', e => {
  const over = e.target.closest?.('.netmap g.device');
  if (!over?.tip) return hideTip();
  hideTip();
  tip = h('div', { class: 'maptip' + (over.tip === firewallTip && S.alerts?.length ? ' alarm' : ''), role: 'tooltip' }, over.tip());
  document.body.append(tip);
  // Under the icon, and inside the window.
  const r = over.getBoundingClientRect(), box = tip.getBoundingClientRect();
  tip.style.left = `${Math.max(8, Math.min(innerWidth - box.width - 8, r.left + r.width / 2 - box.width / 2))}px`;
  tip.style.top = `${r.bottom + box.height + 10 > innerHeight ? Math.max(8, r.top - box.height - 10) : r.bottom + 10}px`;
});
addEventListener('scroll', hideTip, { capture: true, passive: true });
addEventListener('hashchange', hideTip);
for (const what of ['scroll', 'resize']) addEventListener(what, () => mapFollow?.(), { capture: true, passive: true });
function devicesView() {
  const map = h('section', { class: 'panel' }, t('Loading…')), list = h('section', { class: 'panel devlist striped' });
  const narrow = matchMedia('(max-width: 640px)').matches;
  // How many the map draws, as chosen in this browser. A company has too many
  // to draw them all.
  let most = +localStorage.getItem('mapDevices') || 20;
  const many = h('select', { class: 'fit', 'aria-label': t('Devices on the map'), onchange: () => { most = +many.value; localStorage.setItem('mapDevices', most); drawn = undefined; step(); } },
    [10, 20, 50, 100, 200, 500].map(n => h('option', { value: n }, t('{0} devices', n))));
  many.value = String(most);
  const find = h('input', { type: 'search', placeholder: t('Name, IP or MAC address'), 'aria-label': t('Find a device'), oninput: () => sift() });
  const sift = () => { const q = find.value.trim().toLowerCase(); for (const tr of list.querySelectorAll('tbody tr')) tr.hidden = !!q && !tr.dataset.find.includes(q); };
  // How thick a line is, by what goes through it: each ten times adds as much.
  const thick = d => !level(d.down) && !level(d.up) ? 2 : Math.round(Math.min(18, Math.max(3, 3 * Math.log10((d.down + d.up) || 1) - 4)));
  let drawn, listed, cells = new Map(), texts = [];
  // The busiest first, by what each did lately. The order is taken anew only
  // now and then, so that the rows do not jump about.
  const lately = new Map(), place = new Map();
  let ordered = 0, members = '';
  const named = calledBy;
  // By the digits of the speed; 0, no dots, for what an idle device says by itself.
  const level = v => v < 125 ? 0 : Math.min(7, Math.floor(Math.log10(v)) + 1); // from 1 Kbit/s on
  const rates = d => [`↓ ${bits(d.down)}`, `↑ ${bits(d.up)}`];
  // A line and the dots on it. The dots start where they would be by now, so
  // that drawing the map again does not make them jump.
  const link = (path, d) => [svg('path', { d: path, class: 'base' + (level(d.down) || level(d.up) ? '' : ' idle'), 'stroke-width': thick(d) }), ...[[d.down, 'down'], [d.up, 'up']].map(([v, way]) => {
    const n = level(v);
    if (!n) return '';
    const secs = 4 - n * .45;
    // Set as properties: the page forbids style attributes.
    const dots = svg('path', { d: path, class: 'flow ' + way, 'stroke-width': Math.max(2, thick(d) * .5) });
    dots.style.animationDuration = `${secs}s`;
    dots.style.animationDelay = `-${(performance.now() / 1000) % secs}s`;
    return dots;
  })];
  const label = (x, y, d, name, at = 'start') => {
    const down = svg('tspan', { class: 'down' }), up = svg('tspan', { class: 'up', dx: 10 });
    texts.push([d.key, down, up]);
    return [svg('text', { x, y, class: 'name', 'text-anchor': at }, name), svg('text', { x, y: y + 14, class: 'speed', 'text-anchor': at }, down, up)];
  };
  // The Internet, a globe whose lines of longitude turn, and the firewall, a
  // wall with a fire on it, drawn as on the web site. Both run by the clock, so
  // that drawing the map again does not start them over.
  const running = (el, every, shift = 0) => { el.style.animationDelay = `-${(performance.now() / 1000 + shift) % every}s`; return el; };
  const globe = (x, y, r) => svg('svg', { class: 'earth', x: x - r - 1, y: y - r - 1, width: 2 * r + 2, height: 2 * r + 2, viewBox: '354 16 92 92' },
    svg('circle', { cx: 400, cy: 62, r: 44 }), ...[0, 1, 2].map(n => running(svg('ellipse', { class: 'meridian', cx: 400, cy: 62, rx: 44, ry: 44, 'vector-effect': 'non-scaling-stroke' }), 4, n * 4 / 3)),
    svg('path', { d: 'M356 62h88M362 40h76M362 84h76' }));
  const firewall = (x, y, w) => svg('svg', { class: 'fw', x: x - w / 2, y: y - w * .82, width: w, height: w * 1.14, viewBox: '350 138 100 114', overflow: 'visible' },
    running(svg('path', { class: 'flame', d: 'M400 140c16 18 26 26 26 42a26 22 0 0 1-52 0c0-10 6-15 10-22c3 7 6 9 9 10c-4-12 2-20 7-30z' }), 1.8),
    running(svg('path', { class: 'flame core', d: 'M401 162c9 11 14 17 14 27a15 14 0 0 1-30 0c0-7 4-10 6-14c2 4 4 5 6 6c-2-7 1-12 4-19z' }), 1.8, .6),
    svg('rect', { class: 'bricks', x: 352, y: 190, width: 96, height: 60, rx: 4 }),
    svg('path', { class: 'mortar', d: 'M352 206h96M352 222h96M352 238h96M376 190v16M424 190v16M360 206v16M400 206v16M440 206v16M376 222v16M424 222v16M360 238v12M400 238v12M440 238v12' }));
  const picture = (shown, all) => {
    texts = [];
    const n = Math.max(shown.length, 1), W = narrow ? 390 : 1000, H = narrow ? 190 + n * 54 : Math.max(180, n * 52 + 30), mid = H / 2 - 20;
    // The lines that start at those two, and how each runs for a given height.
    const moving = [], hung = (run, d) => { const l = link(run(mid), d); moving.push([l, run]); return l; };
    const parts = narrow ? link('M40,40 V130', all) : hung(m => `M90,${m} H300`, all), middle = [];
    shown.forEach((d, i) => {
      const y = narrow ? 200 + i * 54 : (H - n * 52) / 2 + 24 + i * 52;
      parts.push(...narrow ? link(`M40,130 V${y - 25} Q40,${y} 70,${y} H110`, d) : hung(m => `M300,${m} C450,${m} 470,${y} 620,${y} H730`, d));
      // The address and hardware address show on pointing at it.
      const box = svg('g', { class: 'device' }, svg('title', {}, `${named(d)} (${kindName(d.kind)})\nIP: ${d.ip}\nMAC: ${d.key}${d.vendor ? '\n' + d.vendor : ''}`), svg('rect', { class: 'hit', x: narrow ? 100 : 720, y: y - 22, width: narrow ? 290 : 280, height: 44 }), svg('rect', { x: narrow ? 110 : 730, y: y - 12, width: 28, height: 24, rx: 6 }), kindIcon(d.kind, { x: narrow ? 116 : 736, y: y - 8, width: 16, height: 16 }), ...label(narrow ? 148 : 768, y - 2, d, named(d)));
      box.addEventListener('click', () => history(d));
      parts.push(box);
    });
    const at = narrow ? [[40, 40, 80, 36, 'start'], [40, 130, 80, 126, 'start']] : [[90, mid, 90, mid + 52, 'middle'], [300, mid, 300, mid + 52, 'middle']];
    for (const [i, name] of ['Internet', 'AiSense'].entries()) {
      const [cx, cy, x, y, anchor] = at[i];
      const sign = i ? firewall(cx, cy, narrow ? 48 : 68) : globe(cx, cy, narrow ? 24 : 32);
      if (i && S.alerts?.length) sign.classList.add('ringing'); // as the bell does
      // What it is, on pointing at it or tapping it (see mapTip).
      const one = svg('g', { class: 'device', 'aria-label': i ? t('Firewall') : 'Internet' }, sign);
      one.tip = i ? firewallTip : internetTip;
      one.addEventListener('click', () => { if (i && S.alerts?.length) { hideTip(); showAlerts(); } });
      middle.push(one, ...label(x, y, all, name, anchor));
    }
    const two = svg('g', {}, ...middle);
    parts.push(two);
    const drawing = svg('svg', { class: 'netmap', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': t('Device map') }, ...parts.filter(Boolean));
    // Never larger than drawn: a wide screen would blow everything up.
    drawing.style.maxWidth = `${W}px`;
    // The middle of what is on the screen of the map, in its own measure.
    mapFollow = narrow ? undefined : () => {
      const r = drawing.getBoundingClientRect();
      if (!r.width) return;
      const seen = (Math.max(r.top, 0) + Math.min(r.bottom, innerHeight)) / 2 - r.top;
      const m = Math.max(30, Math.min(H - 70, seen * W / r.width));
      two.setAttribute('transform', `translate(0 ${m - mid})`);
      for (const [l, run] of moving) for (const path of l) if (path) path.setAttribute('d', run(m));
    };
    return drawing;
  };
  const history = async d => {
    if (deviceOf === d.key) return;
    deviceOf = d.key;
    try {
      const r = await api('GET', 'usage?device=' + encodeURIComponent(d.key), undefined, true);
      if (deviceOf !== d.key) return;
      deviceOf = '';
      const top = Math.max(1, ...r.days.map(x => x.down + x.up)), W = 600, H = 120, w = W / r.days.length;
      // Whose it is and what it is, for what cannot be guessed.
      const called = h('input', { type: 'text', value: d.name || '', maxLength: 60, placeholder: t('For example: Lan\'s phone') });
      const kind = h('select', {}, h('option', { value: '' }, t('Guessed from the name')), Object.keys(kindShapes).map(k => h('option', { value: k }, kindName(k))));
      kind.value = d.kind_set || '';
      const keep = h('form', { class: 'devname', onsubmit: async e => {
        e.preventDefault();
        const body = { mac: d.key, kind: kind.value, ...(called.value === (d.name || '') ? {} : { name: called.value }) };
        try { await api('POST', 'devices/kind', body); drawn = listed = undefined; box.close(); step(); toast(t('Saved')); } catch (e) { toast(e.message); }
      } }, h('label', {}, h('span', {}, t('Name or user')), called), h('label', {}, h('span', {}, `${t('Type')}: ${kindName(d.kind)}`), kind), h('div', { class: 'row' }, h('button', { class: 'primary' }, t('Save'))));
      const box = h('dialog', {}, h('h3', {}, t('{0}: the last 31 days', named(d))), h('p', { class: 'dim' }, [d.ip, d.key, d.net, d.vendor].filter(Boolean).join(' · ')), S.user.admin ? keep : null, h('small', { class: 'dim' }, t('top of the graph: {0}', bytes(top))),
        svg('svg', { class: 'graph days', viewBox: `0 0 ${W} ${H}`, preserveAspectRatio: 'none' }, ...r.days.map((x, i) => svg('rect', { x: i * w + 2, width: w - 4, y: H - (x.down + x.up) * H / top, height: (x.down + x.up) * H / top, rx: 2 },
          svg('title', {}, `${x.date}: ↓ ${bytes(x.down)} ↑ ${bytes(x.up)}`)))), h('div', { class: 'row' }, btn(t('Close'), () => box.close())));
      box.addEventListener('close', () => box.remove());
      document.body.append(box);
      box.showModal();
    } catch (e) { deviceOf = ''; toast(e.message); }
  };
  const step = async () => {
    if (page !== 'monitor' || monitorKind !== 'devices' || !map.isConnected && drawn !== undefined) return clearInterval(deviceTimer);
    try {
      const l = await api('GET', 'devices', undefined, true);
      for (const d of l) lately.set(d.key, (lately.get(d.key) ?? d.down + d.up) * .7 + (d.down + d.up) * .3);
      const set = l.map(d => d.key).sort().join();
      if (set !== members || Date.now() - ordered >= 10000) {
        [members, ordered] = [set, Date.now()];
        // Idle ones are all alike now: today's total tells them apart.
        const now = d => { const v = lately.get(d.key); return v < 1000 ? 0 : v; };
        place.clear();
        [...l].sort((a, b) => now(b) - now(a) || (b.today_down + b.today_up) - (a.today_down + a.today_up)).forEach((d, i) => place.set(d.key, i));
      }
      l.sort((a, b) => place.get(a.key) - place.get(b.key));
      const shown = l.slice(0, most), all = { key: '', down: l.reduce((s, d) => s + d.down, 0), up: l.reduce((s, d) => s + d.up, 0) };
      const now = JSON.stringify([!!S.alerts?.length, ...[all, ...shown].map(d => [d.key, d.name, d.kind, level(d.down), level(d.up), thick(d)])]);
      if (now !== drawn) {
        drawn = now;
        map.replaceChildren(...[h('div', { class: 'row between' }, h('h3', {}, t('Device map')), many), picture(shown, all), l.length > most ? h('p', { class: 'dim' }, t('{0} more are in the list.', l.length - most)) : null].filter(Boolean));
        mapFollow?.();
      }
      const by = new Map([all, ...shown].map(d => [d.key, d]));
      for (const [key, down, up] of texts) [down.textContent, up.textContent] = rates(by.get(key));
      if (total !== l.length) { total = l.length; show(deviceShow); }
      const who = JSON.stringify(l.map(d => [d.key, d.ip, d.name, d.net, d.kind]));
      if (who !== listed) {
        listed = who;
        cells = new Map();
        list.replaceChildren(h('div', { class: 'row between' }, h('h3', {}, `${t('Connected devices')} (${l.length})`), find), h('div', { class: 'scrollbox' }, table([t('Device'), t('Download'), t('Upload'), t('Today'), t('Network')], l.map(d => {
          const now = [td(''), td(''), td('')];
          cells.set(d.key, now);
          return h('tr', { 'data-find': `${d.name || ''} ${d.ip} ${d.key} ${d.vendor || ''} ${kindName(d.kind)}`.toLowerCase() }, td([h('button', { type: 'button', class: 'small', title: `IP: ${d.ip}\nMAC: ${d.key}`, onclick: () => history(d) }, kindIcon(d.kind), ' ', named(d)), h('div', { class: 'dim mono' }, d.ip), d.vendor ? h('small', { class: 'dim block' }, maker(d.vendor)) : null]), ...now, td(d.net));
        }), t('No device is connected.'))));
        sift();
      }
      for (const d of l) [bits(d.down), bits(d.up), bytes(d.today_down + d.today_up)].forEach((v, i) => { cells.get(d.key)[i].textContent = v; });
    } catch (e) { map.textContent = e.message; drawn = undefined; }
  };
  // The map and the list each have a tab: a long list under the map is a lot of
  // scrolling.
  let total;
  const tabs = h('div', {});
  const show = k => {
    deviceShow = k;
    map.hidden = k !== 'map';
    list.hidden = k !== 'list';
    tabs.replaceChildren(tabBarSmall([['map', t('Map')], ['list', total === undefined ? t('List') : `${t('List')} (${total})`]], k, show));
  };
  clearInterval(deviceTimer);
  deviceTimer = setInterval(step, 2000);
  step();
  show(deviceShow);
  return [tabs, map, list];
}

// The marks of well known brands, from Simple Icons (CC0); the brands are their
// owners'. Each is [domain, colour, shape in a 24 by 24 box].
const brandMarks = {
  "YouTube": ['youtube.com', '#FF0000', 'M23.498 6.186a3.016 3.016 0 0 0-2.122-2.136C19.505 3.545 12 3.545 12 3.545s-7.505 0-9.377.505A3.017 3.017 0 0 0 .502 6.186C0 8.07 0 12 0 12s0 3.93.502 5.814a3.016 3.016 0 0 0 2.122 2.136c1.871.505 9.376.505 9.376.505s7.505 0 9.377-.505a3.015 3.015 0 0 0 2.122-2.136C24 15.93 24 12 24 12s0-3.93-.502-5.814zM9.545 15.568V8.432L15.818 12l-6.273 3.568z'],
  "Facebook": ['facebook.com', '#0866FF', 'M9.101 23.691v-7.98H6.627v-3.667h2.474v-1.58c0-4.085 1.848-5.978 5.858-5.978.401 0 .955.042 1.468.103a8.68 8.68 0 0 1 1.141.195v3.325a8.623 8.623 0 0 0-.653-.036 26.805 26.805 0 0 0-.733-.009c-.707 0-1.259.096-1.675.309a1.686 1.686 0 0 0-.679.622c-.258.42-.374.995-.374 1.752v1.297h3.919l-.386 2.103-.287 1.564h-3.246v8.245C19.396 23.238 24 18.179 24 12.044c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.628 3.874 10.35 9.101 11.647Z'],
  "Messenger": ['messenger.com', '#00B2FF', 'M.001 11.639C.001 4.949 5.241 0 12.001 0S24 4.95 24 11.639c0 6.689-5.24 11.638-12 11.638-1.21 0-2.38-.16-3.47-.46a.96.96 0 00-.64.05l-2.39 1.05a.96.96 0 01-1.35-.85l-.07-2.14a.97.97 0 00-.32-.68A11.39 11.389 0 01.002 11.64zm8.32-2.19l-3.52 5.6c-.35.53.32 1.139.82.75l3.79-2.87c.26-.2.6-.2.87 0l2.8 2.1c.84.63 2.04.4 2.6-.48l3.52-5.6c.35-.53-.32-1.13-.82-.75l-3.79 2.87c-.25.2-.6.2-.86 0l-2.8-2.1a1.8 1.8 0 00-2.61.48z'],
  "Instagram": ['instagram.com', '#FF0069', 'M7.0301.084c-1.2768.0602-2.1487.264-2.911.5634-.7888.3075-1.4575.72-2.1228 1.3877-.6652.6677-1.075 1.3368-1.3802 2.127-.2954.7638-.4956 1.6365-.552 2.914-.0564 1.2775-.0689 1.6882-.0626 4.947.0062 3.2586.0206 3.6671.0825 4.9473.061 1.2765.264 2.1482.5635 2.9107.308.7889.72 1.4573 1.388 2.1228.6679.6655 1.3365 1.0743 2.1285 1.38.7632.295 1.6361.4961 2.9134.552 1.2773.056 1.6884.069 4.9462.0627 3.2578-.0062 3.668-.0207 4.9478-.0814 1.28-.0607 2.147-.2652 2.9098-.5633.7889-.3086 1.4578-.72 2.1228-1.3881.665-.6682 1.0745-1.3378 1.3795-2.1284.2957-.7632.4966-1.636.552-2.9124.056-1.2809.0692-1.6898.063-4.948-.0063-3.2583-.021-3.6668-.0817-4.9465-.0607-1.2797-.264-2.1487-.5633-2.9117-.3084-.7889-.72-1.4568-1.3876-2.1228C21.2982 1.33 20.628.9208 19.8378.6165 19.074.321 18.2017.1197 16.9244.0645 15.6471.0093 15.236-.005 11.977.0014 8.718.0076 8.31.0215 7.0301.0839m.1402 21.6932c-1.17-.0509-1.8053-.2453-2.2287-.408-.5606-.216-.96-.4771-1.3819-.895-.422-.4178-.6811-.8186-.9-1.378-.1644-.4234-.3624-1.058-.4171-2.228-.0595-1.2645-.072-1.6442-.079-4.848-.007-3.2037.0053-3.583.0607-4.848.05-1.169.2456-1.805.408-2.2282.216-.5613.4762-.96.895-1.3816.4188-.4217.8184-.6814 1.3783-.9003.423-.1651 1.0575-.3614 2.227-.4171 1.2655-.06 1.6447-.072 4.848-.079 3.2033-.007 3.5835.005 4.8495.0608 1.169.0508 1.8053.2445 2.228.408.5608.216.96.4754 1.3816.895.4217.4194.6816.8176.9005 1.3787.1653.4217.3617 1.056.4169 2.2263.0602 1.2655.0739 1.645.0796 4.848.0058 3.203-.0055 3.5834-.061 4.848-.051 1.17-.245 1.8055-.408 2.2294-.216.5604-.4763.96-.8954 1.3814-.419.4215-.8181.6811-1.3783.9-.4224.1649-1.0577.3617-2.2262.4174-1.2656.0595-1.6448.072-4.8493.079-3.2045.007-3.5825-.006-4.848-.0608M16.953 5.5864A1.44 1.44 0 1 0 18.39 4.144a1.44 1.44 0 0 0-1.437 1.4424M5.8385 12.012c.0067 3.4032 2.7706 6.1557 6.173 6.1493 3.4026-.0065 6.157-2.7701 6.1506-6.1733-.0065-3.4032-2.771-6.1565-6.174-6.1498-3.403.0067-6.156 2.771-6.1496 6.1738M8 12.0077a4 4 0 1 1 4.008 3.9921A3.9996 3.9996 0 0 1 8 12.0077'],
  "WhatsApp": ['whatsapp.com', '#25D366', 'M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413Z'],
  "TikTok": ['tiktok.com', '#000000', 'M12.525.02c1.31-.02 2.61-.01 3.91-.02.08 1.53.63 3.09 1.75 4.17 1.12 1.11 2.7 1.62 4.24 1.79v4.03c-1.44-.05-2.89-.35-4.2-.97-.57-.26-1.1-.59-1.62-.93-.01 2.92.01 5.84-.02 8.75-.08 1.4-.54 2.79-1.35 3.94-1.31 1.92-3.58 3.17-5.91 3.21-1.43.08-2.86-.31-4.08-1.03-2.02-1.19-3.44-3.37-3.65-5.71-.02-.5-.03-1-.01-1.49.18-1.9 1.12-3.72 2.58-4.96 1.66-1.44 3.98-2.13 6.15-1.72.02 1.48-.04 2.96-.04 4.44-.99-.32-2.15-.23-3.02.37-.63.41-1.11 1.04-1.36 1.75-.21.51-.15 1.07-.14 1.61.24 1.64 1.82 3.02 3.5 2.87 1.12-.01 2.19-.66 2.77-1.61.19-.33.4-.67.41-1.06.1-1.79.06-3.57.07-5.36.01-4.03-.01-8.05.02-12.07z'],
  "Zalo": ['zalo.me', '#0068FF', 'M12.49 10.2722v-.4496h1.3467v6.3218h-.7704a.576.576 0 01-.5763-.5729l-.0006.0005a3.273 3.273 0 01-1.9372.6321c-1.8138 0-3.2844-1.4697-3.2844-3.2823 0-1.8125 1.4706-3.2822 3.2844-3.2822a3.273 3.273 0 011.9372.6321l.0006.0005zM6.9188 7.7896v.205c0 .3823-.051.6944-.2995 1.0605l-.03.0343c-.0542.0615-.1815.206-.2421.2843L2.024 14.8h4.8948v.7682a.5764.5764 0 01-.5767.5761H0v-.3622c0-.4436.1102-.6414.2495-.8476L4.8582 9.23H.1922V7.7896h6.7266zm8.5513 8.3548a.4805.4805 0 01-.4803-.4798v-7.875h1.4416v8.3548H15.47zM20.6934 9.6C22.52 9.6 24 11.0807 24 12.9044c0 1.8252-1.4801 3.306-3.3066 3.306-1.8264 0-3.3066-1.4808-3.3066-3.306 0-1.8237 1.4802-3.3044 3.3066-3.3044zm-10.1412 5.253c1.0675 0 1.9324-.8645 1.9324-1.9312 0-1.065-.865-1.9295-1.9324-1.9295s-1.9324.8644-1.9324 1.9295c0 1.0667.865 1.9312 1.9324 1.9312zm10.1412-.0033c1.0737 0 1.945-.8707 1.945-1.9453 0-1.073-.8713-1.9436-1.945-1.9436-1.0753 0-1.945.8706-1.945 1.9436 0 1.0746.8697 1.9453 1.945 1.9453z'],
  "Shopee": ['shopee.vn', '#EE4D2D', 'M15.9414 17.9633c.229-1.879-.981-3.077-4.1758-4.0969-1.548-.528-2.277-1.22-2.26-2.1719.065-1.056 1.048-1.825 2.352-1.85a5.2898 5.2898 0 0 1 2.8838.89c.116.072.197.06.263-.039.09-.145.315-.494.39-.62.051-.081.061-.187-.068-.281-.185-.1369-.704-.4149-.983-.5319a6.4697 6.4697 0 0 0-2.5118-.514c-1.909.008-3.4129 1.215-3.5389 2.826-.082 1.1629.494 2.1078 1.73 2.8278.262.152 1.6799.716 2.2438.892 1.774.552 2.695 1.5419 2.478 2.6969-.197 1.047-1.299 1.7239-2.818 1.7439-1.2039-.046-2.2878-.537-3.1278-1.19l-.141-.11c-.104-.08-.218-.075-.287.03-.05.077-.376.547-.458.67-.077.108-.035.168.045.234.35.293.817.613 1.134.775a6.7097 6.7097 0 0 0 2.8289.727 4.9048 4.9048 0 0 0 2.0759-.354c1.095-.465 1.8029-1.394 1.9449-2.554zM11.9986 1.4009c-2.068 0-3.7539 1.95-3.8329 4.3899h7.6657c-.08-2.44-1.765-4.3899-3.8328-4.3899zm7.8516 22.5981-.08.001-15.7843-.002c-1.074-.04-1.863-.91-1.971-1.991l-.01-.195L1.298 6.2858a.459.459 0 0 1 .45-.494h4.9748C6.8448 2.568 9.1607 0 11.9996 0c2.8388 0 5.1537 2.5689 5.2757 5.7898h4.9678a.459.459 0 0 1 .458.483l-.773 15.5883-.007.131c-.094 1.094-.979 1.9769-2.0709 2.0059z'],
  "Netflix": ['netflix.com', '#E50914', 'M5.398 0v.006c3.028 8.556 5.37 15.175 8.348 23.596 2.344.058 4.85.398 4.854.398-2.8-7.924-5.923-16.747-8.487-24zm8.489 0v9.63L18.6 22.951c-.043-7.86-.004-15.913.002-22.95zM5.398 1.05V24c1.873-.225 2.81-.312 4.715-.398v-9.22z'],
  "Spotify": ['spotify.com', '#1ED760', 'M12 0C5.4 0 0 5.4 0 12s5.4 12 12 12 12-5.4 12-12S18.66 0 12 0zm5.521 17.34c-.24.359-.66.48-1.021.24-2.82-1.74-6.36-2.101-10.561-1.141-.418.122-.779-.179-.899-.539-.12-.421.18-.78.54-.9 4.56-1.021 8.52-.6 11.64 1.32.42.18.479.659.301 1.02zm1.44-3.3c-.301.42-.841.6-1.262.3-3.239-1.98-8.159-2.58-11.939-1.38-.479.12-1.02-.12-1.14-.6-.12-.48.12-1.021.6-1.141C9.6 9.9 15 10.561 18.72 12.84c.361.181.54.78.241 1.2zm.12-3.36C15.24 8.4 8.82 8.16 5.16 9.301c-.6.179-1.2-.181-1.38-.721-.18-.601.18-1.2.72-1.381 4.26-1.26 11.28-1.02 15.721 1.621.539.3.719 1.02.419 1.56-.299.421-1.02.599-1.559.3z'],
  "Telegram": ['telegram.org', '#26A5E4', 'M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z'],
  "X": ['x.com', '#000000', 'M18.901 1.153h3.68l-8.04 9.19L24 22.846h-7.406l-5.8-7.584-6.638 7.584H.474l8.6-9.83L0 1.154h7.594l5.243 6.932ZM17.61 20.644h2.039L6.486 3.24H4.298Z'],
  "Discord": ['discord.com', '#5865F2', 'M20.317 4.3698a19.7913 19.7913 0 00-4.8851-1.5152.0741.0741 0 00-.0785.0371c-.211.3753-.4447.8648-.6083 1.2495-1.8447-.2762-3.68-.2762-5.4868 0-.1636-.3933-.4058-.8742-.6177-1.2495a.077.077 0 00-.0785-.037 19.7363 19.7363 0 00-4.8852 1.515.0699.0699 0 00-.0321.0277C.5334 9.0458-.319 13.5799.0992 18.0578a.0824.0824 0 00.0312.0561c2.0528 1.5076 4.0413 2.4228 5.9929 3.0294a.0777.0777 0 00.0842-.0276c.4616-.6304.8731-1.2952 1.226-1.9942a.076.076 0 00-.0416-.1057c-.6528-.2476-1.2743-.5495-1.8722-.8923a.077.077 0 01-.0076-.1277c.1258-.0943.2517-.1923.3718-.2914a.0743.0743 0 01.0776-.0105c3.9278 1.7933 8.18 1.7933 12.0614 0a.0739.0739 0 01.0785.0095c.1202.099.246.1981.3728.2924a.077.077 0 01-.0066.1276 12.2986 12.2986 0 01-1.873.8914.0766.0766 0 00-.0407.1067c.3604.698.7719 1.3628 1.225 1.9932a.076.076 0 00.0842.0286c1.961-.6067 3.9495-1.5219 6.0023-3.0294a.077.077 0 00.0313-.0552c.5004-5.177-.8382-9.6739-3.5485-13.6604a.061.061 0 00-.0312-.0286zM8.02 15.3312c-1.1825 0-2.1569-1.0857-2.1569-2.419 0-1.3332.9555-2.4189 2.157-2.4189 1.2108 0 2.1757 1.0952 2.1568 2.419 0 1.3332-.9555 2.4189-2.1569 2.4189zm7.9748 0c-1.1825 0-2.1569-1.0857-2.1569-2.419 0-1.3332.9554-2.4189 2.1569-2.4189 1.2108 0 2.1757 1.0952 2.1568 2.419 0 1.3332-.946 2.4189-2.1568 2.4189Z'],
  "Zoom": ['zoom.us', '#0B5CFF', 'M5.033 14.649H.743a.74.74 0 0 1-.686-.458.74.74 0 0 1 .16-.808L3.19 10.41H1.06A1.06 1.06 0 0 1 0 9.35h3.957c.301 0 .57.18.686.458a.74.74 0 0 1-.161.808L1.51 13.59h2.464c.585 0 1.06.475 1.06 1.06zM24 11.338c0-1.14-.927-2.066-2.066-2.066-.61 0-1.158.265-1.537.686a2.061 2.061 0 0 0-1.536-.686c-1.14 0-2.066.926-2.066 2.066v3.311a1.06 1.06 0 0 0 1.06-1.06v-2.251a1.004 1.004 0 0 1 2.013 0v2.251c0 .586.474 1.06 1.06 1.06v-3.311a1.004 1.004 0 0 1 2.012 0v2.251c0 .586.475 1.06 1.06 1.06zM16.265 12a2.728 2.728 0 1 1-5.457 0 2.728 2.728 0 0 1 5.457 0zm-1.06 0a1.669 1.669 0 1 0-3.338 0 1.669 1.669 0 0 0 3.338 0zm-4.82 0a2.728 2.728 0 1 1-5.458 0 2.728 2.728 0 0 1 5.457 0zm-1.06 0a1.669 1.669 0 1 0-3.338 0 1.669 1.669 0 0 0 3.338 0z'],
  "Steam": ['steampowered.com', '#000000', 'M11.979 0C5.678 0 .511 4.86.022 11.037l6.432 2.658c.545-.371 1.203-.59 1.912-.59.063 0 .125.004.188.006l2.861-4.142V8.91c0-2.495 2.028-4.524 4.524-4.524 2.494 0 4.524 2.031 4.524 4.527s-2.03 4.525-4.524 4.525h-.105l-4.076 2.911c0 .052.004.105.004.159 0 1.875-1.515 3.396-3.39 3.396-1.635 0-3.016-1.173-3.331-2.727L.436 15.27C1.862 20.307 6.486 24 11.979 24c6.627 0 11.999-5.373 11.999-12S18.605 0 11.979 0zM7.54 18.21l-1.473-.61c.262.543.714.999 1.314 1.25 1.297.539 2.793-.076 3.332-1.375.263-.63.264-1.319.005-1.949s-.75-1.121-1.377-1.383c-.624-.26-1.29-.249-1.878-.03l1.523.63c.956.4 1.409 1.5 1.009 2.455-.397.957-1.497 1.41-2.454 1.012H7.54zm11.415-9.303c0-1.662-1.353-3.015-3.015-3.015-1.665 0-3.015 1.353-3.015 3.015 0 1.665 1.35 3.015 3.015 3.015 1.663 0 3.015-1.35 3.015-3.015zm-5.273-.005c0-1.252 1.013-2.266 2.265-2.266 1.249 0 2.266 1.014 2.266 2.266 0 1.251-1.017 2.265-2.266 2.265-1.253 0-2.265-1.014-2.265-2.265z'],
  "Twitch": ['twitch.tv', '#9146FF', 'M11.571 4.714h1.715v5.143H11.57zm4.715 0H18v5.143h-1.714zM6 0L1.714 4.286v15.428h5.143V24l4.286-4.286h3.428L22.286 12V0zm14.571 11.143l-3.428 3.428h-3.429l-3 3v-3H6.857V1.714h13.714Z'],
  "Roblox": ['roblox.com', '#000000', 'M18.926 23.998 0 18.892 5.075.002 24 5.108ZM15.348 10.09l-5.282-1.453-1.414 5.273 5.282 1.453z'],
  "Xiaomi": ['xiaomi.com', '#FF6900', 'M12 0C8.016 0 4.756.255 2.493 2.516.23 4.776 0 8.033 0 12.012c0 3.98.23 7.235 2.494 9.497C4.757 23.77 8.017 24 12 24c3.983 0 7.243-.23 9.506-2.491C23.77 19.247 24 15.99 24 12.012c0-3.984-.233-7.243-2.502-9.504C19.234.252 15.978 0 12 0zM4.906 7.405h5.624c1.47 0 3.007.068 3.764.827.746.746.827 2.233.83 3.676v4.54a.15.15 0 0 1-.152.147h-1.947a.15.15 0 0 1-.152-.148V11.83c-.002-.806-.048-1.634-.464-2.051-.358-.36-1.026-.441-1.72-.458H7.158a.15.15 0 0 0-.151.147v6.98a.15.15 0 0 1-.152.148H4.906a.15.15 0 0 1-.15-.148V7.554a.15.15 0 0 1 .15-.149zm12.131 0h1.949a.15.15 0 0 1 .15.15v8.892a.15.15 0 0 1-.15.148h-1.949a.15.15 0 0 1-.151-.148V7.554a.15.15 0 0 1 .151-.149zM8.92 10.948h2.046c.083 0 .15.066.15.147v5.352a.15.15 0 0 1-.15.148H8.92a.15.15 0 0 1-.152-.148v-5.352a.15.15 0 0 1 .152-.147Z'],
  "Apple": ['apple.com', '#000000', 'M12.152 6.896c-.948 0-2.415-1.078-3.96-1.04-2.04.027-3.91 1.183-4.961 3.014-2.117 3.675-.546 9.103 1.519 12.09 1.013 1.454 2.208 3.09 3.792 3.039 1.52-.065 2.09-.987 3.935-.987 1.831 0 2.35.987 3.96.948 1.637-.026 2.676-1.48 3.676-2.948 1.156-1.688 1.636-3.325 1.662-3.415-.039-.013-3.182-1.221-3.22-4.857-.026-3.04 2.48-4.494 2.597-4.559-1.429-2.09-3.623-2.324-4.39-2.376-2-.156-3.675 1.09-4.61 1.09zM15.53 3.83c.843-1.012 1.4-2.427 1.245-3.83-1.207.052-2.662.805-3.532 1.818-.78.896-1.454 2.338-1.273 3.714 1.338.104 2.715-.688 3.559-1.701'],
  "Google": ['google.com', '#4285F4', 'M12.48 10.92v3.28h7.84c-.24 1.84-.853 3.187-1.787 4.133-1.147 1.147-2.933 2.4-6.053 2.4-4.827 0-8.6-3.893-8.6-8.72s3.773-8.72 8.6-8.72c2.6 0 4.507 1.027 5.907 2.347l2.307-2.307C18.747 1.44 16.133 0 12.48 0 5.867 0 .307 5.387.307 12s5.56 12 12.173 12c3.573 0 6.267-1.173 8.373-3.36 2.16-2.16 2.84-5.213 2.84-7.667 0-.76-.053-1.467-.173-2.053H12.48z'],
  "Claude": ['claude.ai', '#D97757', 'm4.7144 15.9555 4.7174-2.6471.079-.2307-.079-.1275h-.2307l-.7893-.0486-2.6956-.0729-2.3375-.0971-2.2646-.1214-.5707-.1215-.5343-.7042.0546-.3522.4797-.3218.686.0608 1.5179.1032 2.2767.1578 1.6514.0972 2.4468.255h.3886l.0546-.1579-.1336-.0971-.1032-.0972L6.973 9.8356l-2.55-1.6879-1.3356-.9714-.7225-.4918-.3643-.4614-.1578-1.0078.6557-.7225.8803.0607.2246.0607.8925.686 1.9064 1.4754 2.4893 1.8336.3643.3035.1457-.1032.0182-.0728-.164-.2733-1.3539-2.4467-1.445-2.4893-.6435-1.032-.17-.6194c-.0607-.255-.1032-.4674-.1032-.7285L6.287.1335 6.6997 0l.9957.1336.419.3642.6192 1.4147 1.0018 2.2282 1.5543 3.0296.4553.8985.2429.8318.091.255h.1579v-.1457l.1275-1.706.2368-2.0947.2307-2.6957.0789-.7589.3764-.9107.7468-.4918.5828.2793.4797.686-.0668.4433-.2853 1.8517-.5586 2.9021-.3643 1.9429h.2125l.2429-.2429.9835-1.3053 1.6514-2.0643.7286-.8196.85-.9046.5464-.4311h1.0321l.759 1.1293-.34 1.1657-1.0625 1.3478-.8804 1.1414-1.2628 1.7-.7893 1.36.0729.1093.1882-.0183 2.8535-.607 1.5421-.2794 1.8396-.3157.8318.3886.091.3946-.3278.8075-1.967.4857-2.3072.4614-3.4364.8136-.0425.0304.0486.0607 1.5482.1457.6618.0364h1.621l3.0175.2247.7892.522.4736.6376-.079.4857-1.2142.6193-1.6393-.3886-3.825-.9107-1.3113-.3279h-.1822v.1093l1.0929 1.0686 2.0035 1.8092 2.5075 2.3314.1275.5768-.3218.4554-.34-.0486-2.2039-1.6575-.85-.7468-1.9246-1.621h-.1275v.17l.4432.6496 2.3436 3.5214.1214 1.0807-.17.3521-.6071.2125-.6679-.1214-1.3721-1.9246L14.38 17.959l-1.1414-1.9428-.1397.079-.674 7.2552-.3156.3703-.7286.2793-.6071-.4614-.3218-.7468.3218-1.4753.3886-1.9246.3157-1.53.2853-1.9004.17-.6314-.0121-.0425-.1397.0182-1.4328 1.9672-2.1796 2.9446-1.7243 1.8456-.4128.164-.7164-.3704.0667-.6618.4008-.5889 2.386-3.0357 1.4389-1.882.929-1.0868-.0062-.1579h-.0546l-6.3385 4.1164-1.1293.1457-.4857-.4554.0608-.7467.2307-.2429 1.9064-1.3114Z'],
  "ChatGPT": ['chatgpt.com', '#412991', 'M22.2819 9.8211a5.9847 5.9847 0 0 0-.5157-4.9108 6.0462 6.0462 0 0 0-6.5098-2.9A6.0651 6.0651 0 0 0 4.9807 4.1818a5.9847 5.9847 0 0 0-3.9977 2.9 6.0462 6.0462 0 0 0 .7427 7.0966 5.98 5.98 0 0 0 .511 4.9107 6.051 6.051 0 0 0 6.5146 2.9001A5.9847 5.9847 0 0 0 13.2599 24a6.0557 6.0557 0 0 0 5.7718-4.2058 5.9894 5.9894 0 0 0 3.9977-2.9001 6.0557 6.0557 0 0 0-.7475-7.0729zm-9.022 12.6081a4.4755 4.4755 0 0 1-2.8764-1.0408l.1419-.0804 4.7783-2.7582a.7948.7948 0 0 0 .3927-.6813v-6.7369l2.02 1.1686a.071.071 0 0 1 .038.052v5.5826a4.504 4.504 0 0 1-4.4945 4.4944zm-9.6607-4.1254a4.4708 4.4708 0 0 1-.5346-3.0137l.142.0852 4.783 2.7582a.7712.7712 0 0 0 .7806 0l5.8428-3.3685v2.3324a.0804.0804 0 0 1-.0332.0615L9.74 19.9502a4.4992 4.4992 0 0 1-6.1408-1.6464zM2.3408 7.8956a4.485 4.485 0 0 1 2.3655-1.9728V11.6a.7664.7664 0 0 0 .3879.6765l5.8144 3.3543-2.0201 1.1685a.0757.0757 0 0 1-.071 0l-4.8303-2.7865A4.504 4.504 0 0 1 2.3408 7.872zm16.5963 3.8558L13.1038 8.364 15.1192 7.2a.0757.0757 0 0 1 .071 0l4.8303 2.7913a4.4944 4.4944 0 0 1-.6765 8.1042v-5.6772a.79.79 0 0 0-.407-.667zm2.0107-3.0231l-.142-.0852-4.7735-2.7818a.7759.7759 0 0 0-.7854 0L9.409 9.2297V6.8974a.0662.0662 0 0 1 .0284-.0615l4.8303-2.7866a4.4992 4.4992 0 0 1 6.6802 4.66zM8.3065 12.863l-2.02-1.1638a.0804.0804 0 0 1-.038-.0567V6.0742a4.4992 4.4992 0 0 1 7.3757-3.4537l-.142.0805L8.704 5.459a.7948.7948 0 0 0-.3927.6813zm1.0976-2.3654l2.602-1.4998 2.6069 1.4998v2.9994l-2.5974 1.4997-2.6067-1.4997Z'],
  Cloudflare: ['cloudflare.com', '#F38020', 'M16.5088 16.8447c.1475-.5068.0908-.9707-.1553-1.3154-.2246-.3164-.6045-.499-1.0615-.5205l-8.6592-.1123a.1559.1559 0 0 1-.1333-.0713c-.0283-.042-.0351-.0986-.021-.1553.0278-.084.1123-.1484.2036-.1562l8.7359-.1123c1.0351-.0489 2.1601-.8868 2.5537-1.9136l.499-1.3013c.0215-.0561.0293-.1128.0147-.168-.5625-2.5463-2.835-4.4453-5.5499-4.4453-2.5039 0-4.6284 1.6177-5.3876 3.8614-.4927-.3658-1.1187-.5625-1.794-.499-1.2026.119-2.1665 1.083-2.2861 2.2856-.0283.31-.0069.6128.0635.894C1.5683 13.171 0 14.7754 0 16.752c0 .1748.0142.3515.0352.5273.0141.083.0844.1475.1689.1475h15.9814c.0909 0 .1758-.0645.2032-.1553l.12-.4268zm2.7568-5.5634c-.0771 0-.1611 0-.2383.0112-.0566 0-.1054.0415-.127.0976l-.3378 1.1744c-.1475.5068-.0918.9707.1543 1.3164.2256.3164.6055.498 1.0625.5195l1.8437.1133c.0557 0 .1055.0263.1329.0703.0283.043.0351.1074.0214.1562-.0283.084-.1132.1485-.204.1553l-1.921.1123c-1.041.0488-2.1582.8867-2.5527 1.914l-.1406.3585c-.0283.0713.0215.1416.0986.1416h6.5977c.0771 0 .1474-.0489.169-.126.1122-.4082.1757-.837.1757-1.2803 0-2.6025-2.125-4.727-4.7344-4.727'],
  "Avast": ['avast.com', '#FF7800', 'M10.2941 2.991a3.0286 3.0286 0 0 1 4.4499 1.2039l7.0018 14.8042a11.937 11.937 0 0 0 2.2539-6.9131C24.0464 5.4569 18.7112.047 12.0834.0004 5.4556-.0463.047 5.2889.0004 11.9167a11.9356 11.9356 0 0 0 2.2213 7.0344l.2813-.0613 4.5692-1.008c.1287-.0286.1967.1454.084.2127L3.3736 20.337a11.9563 11.9563 0 0 0 8.5431 3.6625c3.76.0267 7.1258-1.68 9.3444-4.3705L9.8095 7.5735a3.0272 3.0272 0 0 1 .4846-4.5826zm2.1493 13.6089-7.3731.64a1.302 1.302 0 1 1 .1866-2.5666l7.2031 1.6972c.1287.0314.114.2174-.0166.2294zM9.03 10.116l8.9404 7.2324c.102.0827.01.2447-.1133.198L7.1035 13.4713a1.9593 1.9593 0 1 1 1.9266-3.3552z'],
  "Samsung": ['samsung.com', '#1428A0', 'M19.8166 10.2808l.0459 2.6934h-.023l-.7793-2.6934h-1.2837v3.3925h.8481l-.0458-2.785h.023l.8366 2.785h1.2264v-3.3925zm-16.149 0l-.6418 3.427h.9284l.4699-3.1175h.0229l.4585 3.1174h.9169l-.6304-3.4269zm5.1805 0l-.424 2.6132h-.023l-.424-2.6132H6.5788l-.0688 3.427h.8596l.023-3.0832h.0114l.573 3.0831h.8711l.5731-3.083h.023l.0228 3.083h.8596l-.0802-3.4269zm-7.2664 2.4527c.0343.0802.0229.1949.0114.2522-.0229.1146-.1031.2292-.3324.2292-.2177 0-.3438-.126-.3438-.3095v-.3323H0v.2636c0 .7679.6074.9971 1.2493.9971.6189 0 1.1346-.2178 1.2149-.7794.0458-.298.0114-.4928 0-.5616-.1605-.722-1.467-.9283-1.5588-1.3295-.0114-.0688-.0114-.1375 0-.1834.023-.1146.1032-.2292.3095-.2292.2063 0 .321.126.321.3095v.2063h.8595v-.2407c0-.745-.6762-.8596-1.1576-.8596-.6074 0-1.1117.2063-1.2034.7564-.023.149-.0344.2866.0114.4585.1376.7106 1.364.9169 1.5358 1.3524m11.152 0c.0343.0803.0228.1834.0114.2522-.023.1146-.1032.2292-.3324.2292-.2178 0-.3438-.126-.3438-.3095v-.3323h-.917v.2636c0 .7564.596.9857 1.2379.9857.6189 0 1.1232-.2063 1.2034-.7794.0459-.298.0115-.4814 0-.5616-.1375-.7106-1.4327-.9284-1.5243-1.318-.0115-.0688-.0115-.1376 0-.1835.0229-.1146.1031-.2292.3094-.2292.1948 0 .321.126.321.3095v.2063h.848v-.2407c0-.745-.6647-.8596-1.146-.8596-.6075 0-1.1004.1948-1.192.7564-.023.149-.023.2866.0114.4585.1376.7106 1.341.9054 1.513 1.3524m2.8882.4585c.2407 0 .3094-.1605.3323-.2522.0115-.0343.0115-.0917.0115-.126v-2.533h.871v2.4642c0 .0688 0 .1948-.0114.2292-.0573.6419-.5616.8482-1.192.8482-.6303 0-1.1346-.2063-1.192-.8482 0-.0344-.0114-.1604-.0114-.2292v-2.4642h.871v2.533c0 .0458 0 .0916.0115.126 0 .0917.0688.2522.3095.2522m7.1518-.0344c.2522 0 .3324-.1605.3553-.2522.0115-.0343.0115-.0917.0115-.126v-.4929h-.3553v-.5043H24v.917c0 .0687 0 .1145-.0115.2292-.0573.6303-.596.8481-1.2034.8481-.6075 0-1.1461-.2178-1.2034-.8481-.0115-.1147-.0115-.1605-.0115-.2293v-1.444c0-.0574.0115-.172.0115-.2293.0802-.6419.596-.8482 1.2034-.8482s1.1347.2063 1.2034.8482c.0115.1031.0115.2292.0115.2292v.1146h-.8596v-.1948s0-.0803-.0115-.1261c-.0114-.0802-.0802-.2521-.3438-.2521-.2521 0-.321.1604-.3438.2521-.0115.0458-.0115.1032-.0115.1605v1.5702c0 .0458 0 .0916.0115.126 0 .0917.0917.2522.3323.2522'],
  "Huawei": ['huawei.com', '#FF0000', 'M3.67 6.14S1.82 7.91 1.72 9.78v.35c.08 1.51 1.22 2.4 1.22 2.4 1.83 1.79 6.26 4.04 7.3 4.55 0 0 .06.03.1-.01l.02-.04v-.04C7.52 10.8 3.67 6.14 3.67 6.14zM9.65 18.6c-.02-.08-.1-.08-.1-.08l-7.38.26c.8 1.43 2.15 2.53 3.56 2.2.96-.25 3.16-1.78 3.88-2.3.06-.05.04-.09.04-.09zm.08-.78C6.49 15.63.21 12.28.21 12.28c-.15.46-.2.9-.21 1.3v.07c0 1.07.4 1.82.4 1.82.8 1.69 2.34 2.2 2.34 2.2.7.3 1.4.31 1.4.31.12.02 4.4 0 5.54 0 .05 0 .08-.05.08-.05v-.06c0-.03-.03-.05-.03-.05zM9.06 3.19a3.42 3.42 0 00-2.57 3.15v.41c.03.6.16 1.05.16 1.05.66 2.9 3.86 7.65 4.55 8.65.05.05.1.03.1.03a.1.1 0 00.06-.1c1.06-10.6-1.11-13.42-1.11-13.42-.32.02-1.19.23-1.19.23zm8.299 2.27s-.49-1.8-2.44-2.28c0 0-.57-.14-1.17-.22 0 0-2.18 2.81-1.12 13.43.01.07.06.08.06.08.07.03.1-.03.1-.03.72-1.03 3.9-5.76 4.55-8.64 0 0 .36-1.4.02-2.34zm-2.92 13.07s-.07 0-.09.05c0 0-.01.07.03.1.7.51 2.85 2 3.88 2.3 0 0 .16.05.43.06h.14c.69-.02 1.9-.37 3-2.26l-7.4-.25zm7.83-8.41c.14-2.06-1.94-3.97-1.94-3.98 0 0-3.85 4.66-6.67 10.8 0 0-.03.08.02.13l.04.01h.06c1.06-.53 5.46-2.77 7.28-4.54 0 0 1.15-.93 1.21-2.42zm1.52 2.14s-6.28 3.37-9.52 5.55c0 0-.05.04-.03.11 0 0 .03.06.07.06 1.16 0 5.56 0 5.67-.02 0 0 .57-.02 1.27-.29 0 0 1.56-.5 2.37-2.27 0 0 .73-1.45.17-3.14z'],
  "OPPO": ['oppo.com', '#2D683D', 'M2.85 12.786h-.001C1.639 12.774.858 12.2.858 11.321s.781-1.452 1.99-1.465c1.21.013 1.992.588 1.992 1.465s-.782 1.453-1.99 1.465zm.034-3.638h-.073C1.156 9.175 0 10.068 0 11.32s1.156 2.147 2.811 2.174h.073c1.655-.027 2.811-.921 2.811-2.174S4.54 9.175 2.885 9.148zm18.27 3.638c-1.21-.012-1.992-.587-1.992-1.465s.782-1.452 1.991-1.465c1.21.013 1.991.588 1.991 1.465s-.781 1.453-1.99 1.465zm.035-3.638h-.073c-1.655.027-2.811.92-2.811 2.173s1.156 2.147 2.81 2.174h.074C22.844 13.468 24 12.574 24 11.32s-1.156-2.146-2.811-2.173zm-6.126 3.638c-1.21-.012-1.99-.587-1.99-1.465s.78-1.452 1.99-1.465c1.21.013 1.991.588 1.991 1.465s-.781 1.453-1.99 1.465zm.036-3.638h-.073c-.789.013-1.464.222-1.955.574v-.37h-.857v5.5h.857v-1.931c.49.351 1.166.56 1.954.574h.074c1.655-.027 2.81-.921 2.81-2.174s-1.155-2.146-2.81-2.173zm-6.144 3.638c-1.21-.012-1.99-.587-1.99-1.465s.78-1.452 1.99-1.465c1.21.013 1.991.588 1.991 1.465s-.781 1.453-1.99 1.465zm.037-3.638H8.92c-.789.013-1.464.222-1.955.574v-.37h-.856v5.5h.856v-1.931c.491.351 1.166.56 1.955.574a3.728 3.728 0 0 0 .073 0c1.655-.027 2.811-.921 2.811-2.174s-1.156-2.146-2.81-2.173z'],
  "vivo": ['vivo.com', '#415FFF', 'M19.604 14.101c-1.159 0-1.262-.95-1.262-1.24 0-.29.103-1.242 1.262-1.242h2.062c1.16 0 1.263.951 1.263 1.242 0 .29-.104 1.24-1.263 1.24m-2.062-3.527c-2.142 0-2.333 1.752-2.333 2.287 0 .535.19 2.286 2.333 2.286h2.062c2.143 0 2.334-1.751 2.334-2.286 0-.535-.19-2.287-2.334-2.287m-5.477.107c-.286 0-.345.05-.456.213-.11.164-2.022 3.082-2.022 3.082-.06.09-.126.126-.206.126-.08 0-.145-.036-.206-.126 0 0-1.912-2.918-2.022-3.082-.11-.164-.17-.213-.456-.213h-.668c-.154 0-.224.12-.127.267l2.283 3.467c.354.521.614.732 1.196.732s.842-.21 1.196-.732l2.284-3.467c.096-.146.026-.267-.128-.267m-8.876.284c0-.203.08-.284.283-.284h.505c.203 0 .283.08.283.283v3.9c0 .202-.08.283-.283.283h-.505c-.203 0-.283-.08-.283-.283zm-1.769-.285c-.287 0-.346.05-.456.213-.11.164-2.022 3.082-2.022 3.082-.061.09-.126.126-.206.126-.08 0-.145-.036-.206-.126 0 0-1.912-2.918-2.023-3.082-.11-.164-.169-.213-.455-.213H.175c-.171 0-.224.12-.127.267l2.283 3.467c.355.521.615.732 1.197.732.582 0 .842-.21 1.196-.732l2.283-3.467c.097-.146.044-.267-.127-.267m1.055-.893c-.165-.164-.165-.295 0-.46l.351-.351c.165-.165.296-.165.46 0l.352.351c.165.165.165.296 0 .46l-.352.352c-.164.165-.295.165-.46 0z'],
  "Sony": ['sony.com', '#000000', 'M8.5505 9.8881c.921 0 1.6574.2303 2.2209.7423.3848.3485.5999.8454.5939 1.3665a1.9081 1.9081 0 0 1-.5939 1.3726c-.5272.4848-1.3483.7423-2.221.7423-.8725 0-1.6785-.2575-2.2148-.7423-.3908-.3485-.609-.8484-.603-1.3726 0-.518.2182-1.015.603-1.3665.5-.4545 1.3847-.7423 2.2149-.7423zm.003 3.6692c.4606 0 .8878-.1606 1.1878-.4575.2999-.2999.4332-.6605.4332-1.1029 0-.4242-.1484-.821-.4333-1.1029-.2938-.2908-.7332-.4545-1.1877-.4545s-.8938.1637-1.1907.4545c-.2848.2818-.4333.6787-.4333 1.103-.006.409.1485.806.4333 1.1029.2969.2939.7332.4575 1.1907.4575zm-4.8418-1.9665c.1605.0424.315.094.4666.1636a1.352 1.352 0 0 1 .3787.2576c.197.206.309.4817.306.7665a.9643.9643 0 0 1-.3787.7788 2.0662 2.0662 0 0 1-.709.3485 3.7231 3.7231 0 0 1-1.1938.1697c-.352 0-.5467-.0406-.8138-.0962l-.077-.016c-.294-.0666-.5817-.1575-.8575-.2787a.0695.0695 0 0 0-.0424-.0121c-.0454 0-.0818.0394-.0818.0848v.203H.1212v-1.4786h.5242a.7559.7559 0 0 0 .1363.418c.2121.2607.4394.3607.6575.4395.3666.1212.7514.1848 1.1362.1969.5526 0 .8756-.134.9455-.163l.009-.0037.0062-.0023c.0616-.0226.3119-.1143.3119-.3916 0-.2743-.2338-.334-.387-.373l-.022-.0058c-.1708-.046-.562-.0872-.9897-.1323l-.1526-.016c-.4848-.0515-.9696-.1273-1.1968-.1758-.4977-.1097-.6942-.2917-.816-.4045l-.0082-.0076A1.0192 1.0192 0 0 1 0 11.1608c0-.497.3394-.797.7575-.9817.4454-.2.9756-.288 1.4392-.288.8211.0031 1.4877.2697 1.727.394.097.0515.1455-.0121.1455-.0606v-.1484h.5272v1.2876h-.4727a.9056.9056 0 0 0-.2939-.4909 1.289 1.289 0 0 0-.297-.1787c-.3968-.1667-.821-.2515-1.2513-.2455-.4423 0-.8665.085-1.0786.2153-.1333.0818-.2.1848-.2.306 0 .1727.1454.2424.2182.2636.1967.0597.6328.103.972.1369.0736.0073.1426.0142.2036.0206.3272.0334 1.012.1243 1.315.2zm18.1673-.9966v-.4787H24v.4696h-.4757c-.1727 0-.2424.0334-.3727.1788l-1.4271 1.63a.098.098 0 0 0-.0182.0698v.7423a1.106 1.106 0 0 0 .0121.103.1496.1496 0 0 0 .1.0909.9368.9368 0 0 0 .1303.009h.4848v.4698h-2.5724v-.4697h.4606a.9343.9343 0 0 0 .1302-.0091.1627.1627 0 0 0 .1031-.091.5626.5626 0 0 0 .009-.1v-.7422c0-.0242 0-.0242-.0333-.0636a606.7592 606.7592 0 0 0-1.4119-1.6028c-.0758-.0788-.2061-.2061-.406-.2061h-.4576v-.4696h2.5876v.4696h-.3121c-.0697 0-.1182.0697-.0576.1455 0 0 .8696 1.0392.8787 1.0513.0091.0122.0152.0122.0273.003.0121-.009.8938-1.0453.8999-1.0543a.0912.0912 0 0 0-.0182-.1273.1095.1095 0 0 0-.0606-.0182zm-6.284-.0031h.4848c.2212 0 .2606.0848.2636.2909l.0273 1.5664-2.5815-2.324H11.944v.4697h.412c.297 0 .3182.1636.3182.309v2.2138c.0004.1285.0009.295-.1818.295h-.506v.4667h2.1634v-.4697h-.5273c-.212 0-.2211-.097-.2242-.303v-1.8816l2.9724 2.6511h.7575l-.0394-2.9966c.003-.218.0182-.2908.2424-.2908h.4726v-.4697H15.595Z'],
  "LG": ['lg.com', '#A50034', 'M14.522 14.078h3.27v1.33h-4.847v-6.83h1.577v5.5zm6.74-1.274h1.284v1.195c-.236.09-.698.18-1.137.18-1.42 0-1.893-.721-1.893-2.186 0-1.398.45-2.221 1.869-2.221.791 0 1.24.248 1.612.722l.982-.903c-.6-.855-1.646-1.114-2.629-1.114-2.208 0-3.368 1.205-3.368 3.504 0 2.288 1.047 3.528 3.358 3.528 1.06 0 2.096-.27 2.66-.665V11.53h-2.739v1.274zM5.291 6.709a5.29 5.29 0 1 1 0 10.582 5.291 5.291 0 1 1 0-10.582m3.16 8.457a4.445 4.445 0 0 0 1.31-3.161v-.242l-.22.001H6.596v.494h2.662l-.001.015a3.985 3.985 0 0 1-3.965 3.708 3.95 3.95 0 0 1-2.811-1.165 3.952 3.952 0 0 1-1.164-2.811c0-1.061.414-2.059 1.164-2.81a3.951 3.951 0 0 1 2.81-1.164l.252.003v-.495l-.251-.003a4.475 4.475 0 0 0-4.47 4.469c0 1.194.465 2.316 1.309 3.161a4.444 4.444 0 0 0 3.16 1.31 4.444 4.444 0 0 0 3.162-1.31m-2.91-1.297V9.644H5.04v4.72h1.556v-.495H5.543zm-1.265-3.552a.676.676 0 1 0-.675.674.676.676 0 0 0 .675-.674'],
  "GitHub": ['github.com', '#181717', 'M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12'],
  "LinkedIn": ['linkedin.com', '#0A66C2', 'M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433c-1.144 0-2.063-.926-2.063-2.065 0-1.138.92-2.063 2.063-2.063 1.14 0 2.064.925 2.064 2.063 0 1.139-.925 2.065-2.064 2.065zm1.782 13.019H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z'],
  "Pinterest": ['pinterest.com', '#BD081C', 'M12.017 0C5.396 0 .029 5.367.029 11.987c0 5.079 3.158 9.417 7.618 11.162-.105-.949-.199-2.403.041-3.439.219-.937 1.406-5.957 1.406-5.957s-.359-.72-.359-1.781c0-1.663.967-2.911 2.168-2.911 1.024 0 1.518.769 1.518 1.688 0 1.029-.653 2.567-.992 3.992-.285 1.193.6 2.165 1.775 2.165 2.128 0 3.768-2.245 3.768-5.487 0-2.861-2.063-4.869-5.008-4.869-3.41 0-5.409 2.562-5.409 5.199 0 1.033.394 2.143.889 2.741.099.12.112.225.085.345-.09.375-.293 1.199-.334 1.363-.053.225-.172.271-.401.165-1.495-.69-2.433-2.878-2.433-4.646 0-3.776 2.748-7.252 7.92-7.252 4.158 0 7.392 2.967 7.392 6.923 0 4.135-2.607 7.462-6.233 7.462-1.214 0-2.354-.629-2.758-1.379l-.749 2.848c-.269 1.045-1.004 2.352-1.498 3.146 1.123.345 2.306.535 3.55.535 6.607 0 11.985-5.365 11.985-11.987C23.97 5.39 18.592.026 11.985.026L12.017 0z'],
  "Wikipedia": ['wikipedia.org', '#000000', 'M12.09 13.119c-.936 1.932-2.217 4.548-2.853 5.728-.616 1.074-1.127.931-1.532.029-1.406-3.321-4.293-9.144-5.651-12.409-.251-.601-.441-.987-.619-1.139-.181-.15-.554-.24-1.122-.271C.103 5.033 0 4.982 0 4.898v-.455l.052-.045c.924-.005 5.401 0 5.401 0l.051.045v.434c0 .119-.075.176-.225.176l-.564.031c-.485.029-.727.164-.727.436 0 .135.053.33.166.601 1.082 2.646 4.818 10.521 4.818 10.521l.136.046 2.411-4.81-.482-1.067-1.658-3.264s-.318-.654-.428-.872c-.728-1.443-.712-1.518-1.447-1.617-.207-.023-.313-.05-.313-.149v-.468l.06-.045h4.292l.113.037v.451c0 .105-.076.15-.227.15l-.308.047c-.792.061-.661.381-.136 1.422l1.582 3.252 1.758-3.504c.293-.64.233-.801.111-.947-.07-.084-.305-.22-.812-.24l-.201-.021c-.052 0-.098-.015-.145-.051-.045-.031-.067-.076-.067-.129v-.427l.061-.045c1.247-.008 4.043 0 4.043 0l.059.045v.436c0 .121-.059.178-.193.178-.646.03-.782.095-1.023.439-.12.186-.375.589-.646 1.039l-2.301 4.273-.065.135 2.792 5.712.17.048 4.396-10.438c.154-.422.129-.722-.064-.895-.197-.172-.346-.273-.857-.295l-.42-.016c-.061 0-.105-.014-.152-.045-.043-.029-.072-.075-.072-.119v-.436l.059-.045h4.961l.041.045v.437c0 .119-.074.18-.209.18-.648.03-1.127.18-1.443.421-.314.255-.557.616-.736 1.067 0 0-4.043 9.258-5.426 12.339-.525 1.007-1.053.917-1.503-.031-.571-1.171-1.773-3.786-2.646-5.71l.053-.036z'],
  "Canva": ['canva.com', '#00C4CC', 'M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12S18.627 0 12 0zM6.962 7.68c.754 0 1.337.549 1.405 1.2.069.583-.171 1.097-.822 1.406-.343.171-.48.172-.549.069-.034-.069 0-.137.069-.206.617-.514.617-.926.548-1.508-.034-.378-.308-.618-.583-.618-1.2 0-2.914 2.674-2.674 4.629.103.754.549 1.646 1.509 1.646.308 0 .65-.103.96-.24.5-.264.799-.47 1.097-.8-.073-.885.704-2.046 1.851-2.046.515 0 .926.205.96.583.068.514-.377.582-.514.582s-.378-.034-.378-.17c-.034-.138.309-.07.275-.378-.035-.206-.24-.274-.446-.274-.72 0-1.131.994-1.029 1.611.035.275.172.549.447.549.205 0 .514-.31.617-.755.068-.308.343-.514.583-.514.102 0 .17.034.205.171v.138c-.034.137-.137.548-.102.651 0 .069.034.171.17.171.092 0 .436-.18.777-.459.117-.59.253-1.298.253-1.357.034-.24.137-.48.617-.48.103 0 .171.034.205.171v.138l-.136.617c.445-.583 1.097-.994 1.508-.994.172 0 .309.102.309.274 0 .103 0 .274-.069.446-.137.377-.309.96-.412 1.474 0 .137.035.274.207.274.171 0 .685-.206 1.096-.754l.007-.004c-.002-.068-.007-.134-.007-.202 0-.411.035-.754.104-.994.068-.274.411-.514.617-.514.103 0 .205.069.205.171 0 .035 0 .103-.034.137-.137.446-.24.857-.24 1.269 0 .24.034.582.102.788 0 .034.035.069.07.069.068 0 .548-.445.89-1.028-.308-.206-.48-.549-.48-.96 0-.72.446-1.097.858-1.097.343 0 .617.24.617.72 0 .308-.103.65-.274.96h.102a.77.77 0 0 0 .584-.24.293.293 0 0 1 .134-.117c.335-.425.83-.74 1.41-.74.48 0 .924.205.959.582.068.515-.378.618-.515.618l-.002-.002c-.138 0-.377-.035-.377-.172 0-.137.309-.068.274-.376-.034-.206-.24-.275-.446-.275-.686 0-1.13.891-1.028 1.611.034.275.171.583.445.583.206 0 .515-.308.652-.754.068-.274.343-.514.583-.514.103 0 .17.034.205.171 0 .069 0 .206-.137.652-.17.308-.171.48-.137.617.034.274.171.48.309.583.034.034.068.102.068.102 0 .069-.034.138-.137.138-.034 0-.068 0-.103-.035-.514-.205-.72-.548-.789-.891-.205.24-.445.377-.72.377-.445 0-.89-.411-.96-.926a1.609 1.609 0 0 1 .075-.649c-.203.13-.422.203-.623.203h-.17c-.447.652-.927 1.098-1.27 1.303a.896.896 0 0 1-.377.104c-.068 0-.171-.035-.205-.104-.095-.152-.156-.392-.193-.667-.481.527-1.145.805-1.453.805-.343 0-.548-.206-.582-.55v-.376c.102-.754.377-1.2.377-1.337a.074.074 0 0 0-.069-.07c-.24 0-1.028.824-1.166 1.373l-.103.445c-.068.309-.377.515-.582.515-.103 0-.172-.035-.206-.172v-.137l.046-.233c-.435.31-.87.508-1.075.508-.308 0-.48-.172-.514-.412-.206.274-.445.412-.754.412-.352 0-.696-.24-.862-.593-.244.275-.523.553-.852.764-.48.309-1.028.549-1.68.549-.582 0-1.097-.309-1.371-.583-.412-.377-.651-.96-.686-1.509-.205-1.68.823-3.84 2.4-4.8.378-.205.755-.343 1.132-.343zm9.77 3.291c-.104 0-.172.172-.172.343 0 .274.137.583.309.755a1.74 1.74 0 0 0 .102-.583c0-.343-.137-.515-.24-.515z'],
  "Binance": ['binance.com', '#F0B90B', 'M16.624 13.9202l2.7175 2.7154-7.353 7.353-7.353-7.352 2.7175-2.7164 4.6355 4.6595 4.6356-4.6595zm4.6366-4.6366L24 12l-2.7154 2.7164L18.5682 12l2.6924-2.7164zm-9.272.001l2.7163 2.6914-2.7164 2.7174v-.001L9.2721 12l2.7164-2.7154zm-9.2722-.001L5.4088 12l-2.6914 2.6924L0 12l2.7164-2.7164zM11.9885.0115l7.353 7.329-2.7174 2.7154-4.6356-4.6356-4.6355 4.6595-2.7174-2.7154 7.353-7.353z'],
  "TradingView": ['tradingview.com', '#131622', 'M15.8654 8.2789c0 1.3541-1.0978 2.4519-2.452 2.4519-1.354 0-2.4519-1.0978-2.4519-2.452 0-1.354 1.0978-2.4518 2.452-2.4518 1.3541 0 2.4519 1.0977 2.4519 2.4519zM9.75 6H0v4.9038h4.8462v7.2692H9.75Zm8.5962 0H24l-5.1058 12.173h-5.6538z'],
  "Kaspersky": ['kaspersky.com', '#006D5C', 'M10.812 12.014c0 .91-.555 1.34-1.25 1.34h-.424v-.546h.392c.419 0 .698-.226.698-.794 0-.563-.264-.844-.71-.844-.43 0-.738.265-.738.833v2.282H8.2v-3.589h.58v.309h.082a.94.94 0 0 1 .776-.375c.64 0 1.174.463 1.174 1.384zm-3.804-.237l-.386-.039c-.304-.027-.464-.11-.464-.287 0-.21.204-.33.497-.33.303 0 .496.143.512.347h.557c-.022-.518-.424-.838-1.064-.838-.645 0-1.08.342-1.08.843 0 .42.264.69.865.75l.392.039c.237.022.397.072.397.298 0 .204-.15.352-.54.352-.361 0-.539-.163-.601-.382H5.49c.06.5.481.89 1.203.89.678 0 1.12-.359 1.12-.888 0-.469-.31-.706-.805-.755zm6.047.753c-.091.208-.308.366-.616.366-.425 0-.739-.276-.739-.871 0-.568.292-.882.744-.882.403 0 .634.242.657.606h-1.043v.42h1.61v-.277c0-.766-.507-1.262-1.23-1.262-.672 0-1.317.457-1.317 1.395 0 .937.645 1.395 1.318 1.395.615 0 1.054-.38 1.19-.89zm-9.127-1.9c-.634 0-1.108.33-1.163.838h.623c.044-.188.215-.325.54-.325.42 0 .557.22.557.49v.91c-.237.27-.513.397-.788.397-.287 0-.486-.138-.486-.386 0-.237.155-.386.452-.386h.464v-.419h-.48c-.662 0-1.031.331-1.031.838 0 .474.358.833.948.833.331 0 .623-.133.838-.292h.083v.226h.579v-1.776c0-.656-.447-.948-1.136-.948zM0 13.354h.579v-3.64H0zm2.432-2.658h-.706l-.844 1.108v.348l.866 1.202h.717L1.45 11.975zm20.928 0l-.474 1.053c-.116.254-.226.502-.259.667h-.083c-.033-.165-.148-.408-.264-.661l-.474-1.059h-.64l1.114 2.387-.552 1.202h.618L24 10.696zm-2.322 0h-.706l-.843 1.108v.348l.865 1.202h.717l-1.015-1.379zm-3.625 1.08l-.386-.038c-.303-.027-.463-.11-.463-.287 0-.21.204-.33.496-.33.303 0 .496.143.513.347h.557c-.022-.518-.425-.838-1.064-.838-.645 0-1.081.342-1.081.843 0 .42.265.69.866.75l.391.039c.237.022.397.072.397.298 0 .204-.149.352-.54.352-.36 0-.538-.163-.6-.382h-.603c.06.5.481.89 1.203.89.678 0 1.12-.359 1.12-.888 0-.469-.31-.706-.806-.755zm1.193 1.578h.58v-3.64h-.58zm-3.817-2.35h-.083v-.308h-.579v2.658h.579v-1.39c0-.474.219-.75.65-.75h.367v-.584h-.212c-.4 0-.57.15-.722.375z'],
  "Epic Games": ['epicgames.com', '#313131', 'M3.537 0C2.165 0 1.66.506 1.66 1.879V18.44a4.262 4.262 0 00.02.433c.031.3.037.59.316.92.027.033.311.245.311.245.153.075.258.13.43.2l8.335 3.491c.433.199.614.276.928.27h.002c.314.006.495-.071.928-.27l8.335-3.492c.172-.07.277-.124.43-.2 0 0 .284-.211.311-.243.28-.33.285-.621.316-.92a4.261 4.261 0 00.02-.434V1.879c0-1.373-.506-1.88-1.878-1.88zm13.366 3.11h.68c1.138 0 1.688.553 1.688 1.696v1.88h-1.374v-1.8c0-.369-.17-.54-.523-.54h-.235c-.367 0-.537.17-.537.539v5.81c0 .369.17.54.537.54h.262c.353 0 .523-.171.523-.54V8.619h1.373v2.143c0 1.144-.562 1.71-1.7 1.71h-.694c-1.138 0-1.7-.566-1.7-1.71V4.82c0-1.144.562-1.709 1.7-1.709zm-12.186.08h3.114v1.274H6.117v2.603h1.648v1.275H6.117v2.774h1.74v1.275h-3.14zm3.816 0h2.198c1.138 0 1.7.564 1.7 1.708v2.445c0 1.144-.562 1.71-1.7 1.71h-.799v3.338h-1.4zm4.53 0h1.4v9.201h-1.4zm-3.13 1.235v3.392h.575c.354 0 .523-.171.523-.54V4.965c0-.368-.17-.54-.523-.54zm-3.74 10.147a1.708 1.708 0 01.591.108 1.745 1.745 0 01.49.299l-.452.546a1.247 1.247 0 00-.308-.195.91.91 0 00-.363-.068.658.658 0 00-.28.06.703.703 0 00-.224.163.783.783 0 00-.151.243.799.799 0 00-.056.299v.008a.852.852 0 00.056.31.7.7 0 00.157.245.736.736 0 00.238.16.774.774 0 00.303.058.79.79 0 00.445-.116v-.339h-.548v-.565H7.37v1.255a2.019 2.019 0 01-.524.307 1.789 1.789 0 01-.683.123 1.642 1.642 0 01-.602-.107 1.46 1.46 0 01-.478-.3 1.371 1.371 0 01-.318-.455 1.438 1.438 0 01-.115-.58v-.008a1.426 1.426 0 01.113-.57 1.449 1.449 0 01.312-.46 1.418 1.418 0 01.474-.309 1.58 1.58 0 01.598-.111 1.708 1.708 0 01.045 0zm11.963.008a2.006 2.006 0 01.612.094 1.61 1.61 0 01.507.277l-.386.546a1.562 1.562 0 00-.39-.205 1.178 1.178 0 00-.388-.07.347.347 0 00-.208.052.154.154 0 00-.07.127v.008a.158.158 0 00.022.084.198.198 0 00.076.066.831.831 0 00.147.06c.062.02.14.04.236.061a3.389 3.389 0 01.43.122 1.292 1.292 0 01.328.17.678.678 0 01.207.24.739.739 0 01.071.337v.008a.865.865 0 01-.081.382.82.82 0 01-.229.285 1.032 1.032 0 01-.353.18 1.606 1.606 0 01-.46.061 2.16 2.16 0 01-.71-.116 1.718 1.718 0 01-.593-.346l.43-.514c.277.223.578.335.9.335a.457.457 0 00.236-.05.157.157 0 00.082-.142v-.008a.15.15 0 00-.02-.077.204.204 0 00-.073-.066.753.753 0 00-.143-.062 2.45 2.45 0 00-.233-.062 5.036 5.036 0 01-.413-.113 1.26 1.26 0 01-.331-.16.72.72 0 01-.222-.243.73.73 0 01-.082-.36v-.008a.863.863 0 01.074-.359.794.794 0 01.214-.283 1.007 1.007 0 01.34-.185 1.423 1.423 0 01.448-.066 2.006 2.006 0 01.025 0zm-9.358.025h.742l1.183 2.81h-.825l-.203-.499H8.623l-.198.498h-.81zm2.197.02h.814l.663 1.08.663-1.08h.814v2.79h-.766v-1.602l-.711 1.091h-.016l-.707-1.083v1.593h-.754zm3.469 0h2.235v.658h-1.473v.422h1.334v.61h-1.334v.442h1.493v.658h-2.255zm-5.3.897l-.315.793h.624zm-1.145 5.19h8.014l-4.09 1.348z'],
  "PlayStation": ['playstation.com', '#0070D1', 'M8.984 2.596v17.547l3.915 1.261V6.688c0-.69.304-1.151.794-.991.636.18.76.814.76 1.505v5.875c2.441 1.193 4.362-.002 4.362-3.152 0-3.237-1.126-4.675-4.438-5.827-1.307-.448-3.728-1.186-5.39-1.502zm4.656 16.241l6.296-2.275c.715-.258.826-.625.246-.818-.586-.192-1.637-.139-2.357.123l-4.205 1.5V14.98l.24-.085s1.201-.42 2.913-.615c1.696-.18 3.785.03 5.437.661 1.848.601 2.04 1.472 1.576 2.072-.465.6-1.622 1.036-1.622 1.036l-8.544 3.107V18.86zM1.807 18.6c-1.9-.545-2.214-1.668-1.352-2.32.801-.586 2.16-1.052 2.16-1.052l5.615-2.013v2.313L4.205 17c-.705.271-.825.632-.239.826.586.195 1.637.15 2.343-.12L8.247 17v2.074c-.12.03-.256.044-.39.073-1.939.331-3.996.196-6.038-.479z'],
  "NVIDIA": ['nvidia.com', '#76B900', 'M8.948 8.798v-1.43a6.7 6.7 0 0 1 .424-.018c3.922-.124 6.493 3.374 6.493 3.374s-2.774 3.851-5.75 3.851c-.398 0-.787-.062-1.158-.185v-4.346c1.528.185 1.837.857 2.747 2.385l2.04-1.714s-1.492-1.952-4-1.952a6.016 6.016 0 0 0-.796.035m0-4.735v2.138l.424-.027c5.45-.185 9.01 4.47 9.01 4.47s-4.08 4.964-8.33 4.964c-.37 0-.733-.035-1.095-.097v1.325c.3.035.61.062.91.062 3.957 0 6.82-2.023 9.593-4.408.459.371 2.34 1.263 2.73 1.652-2.633 2.208-8.772 3.984-12.253 3.984-.335 0-.653-.018-.971-.053v1.864H24V4.063zm0 10.326v1.131c-3.657-.654-4.673-4.46-4.673-4.46s1.758-1.944 4.673-2.262v1.237H8.94c-1.528-.186-2.73 1.245-2.73 1.245s.68 2.412 2.739 3.11M2.456 10.9s2.164-3.197 6.5-3.533V6.201C4.153 6.59 0 10.653 0 10.653s2.35 6.802 8.948 7.42v-1.237c-4.84-.6-6.492-5.936-6.492-5.936z'],
  "Intel": ['intel.com', '#0071C5', 'M20.42 7.345v9.18h1.651v-9.18zM0 7.475v1.737h1.737V7.474zm9.78.352v6.053c0 .513.044.945.13 1.292.087.34.235.618.44.828.203.21.475.359.803.451.334.093.754.136 1.255.136h.216v-1.533c-.24 0-.445-.012-.593-.037a.672.672 0 0 1-.39-.173.693.693 0 0 1-.173-.377 4.002 4.002 0 0 1-.037-.606v-2.182h1.193v-1.416h-1.193V7.827zm-3.505 2.312c-.396 0-.76.08-1.082.241-.327.161-.6.384-.822.668l-.087.117v-.902H2.658v6.256h1.639v-3.214c.018-.588.16-1.02.433-1.299.29-.297.642-.445 1.044-.445.476 0 .841.149 1.082.433.235.284.359.686.359 1.2v3.324h1.663V12.97c.006-.89-.229-1.595-.686-2.09-.458-.495-1.1-.742-1.917-.742zm10.065.006a3.252 3.252 0 0 0-2.306.946c-.29.29-.525.637-.692 1.033a3.145 3.145 0 0 0-.254 1.273c0 .452.08.878.241 1.274.161.395.39.742.674 1.032.284.29.637.526 1.045.693.408.173.86.26 1.342.26 1.397 0 2.262-.637 2.782-1.23l-1.187-.904c-.248.297-.841.699-1.583.699-.464 0-.847-.105-1.138-.321a1.588 1.588 0 0 1-.593-.872l-.019-.056h4.915v-.587c0-.451-.08-.872-.235-1.267a3.393 3.393 0 0 0-.661-1.033 3.013 3.013 0 0 0-1.02-.692 3.345 3.345 0 0 0-1.311-.248zm-16.297.118v6.256h1.651v-6.256zm16.278 1.286c1.132 0 1.664.797 1.664 1.255l-3.32.006c0-.458.525-1.255 1.656-1.261zm7.073 3.814a.606.606 0 0 0-.606.606.606.606 0 0 0 .606.606.606.606 0 0 0 .606-.606.606.606 0 0 0-.606-.606zm-.008.105a.5.5 0 0 1 .002 0 .5.5 0 0 1 .5.501.5.5 0 0 1-.5.5.5.5 0 0 1-.5-.5.5.5 0 0 1 .498-.5zm-.233.155v.699h.13v-.285h.093l.173.285h.136l-.18-.297a.191.191 0 0 0 .118-.056c.03-.03.05-.074.05-.136 0-.068-.02-.117-.063-.154-.037-.038-.105-.056-.185-.056zm.13.099h.154c.019 0 .037.006.056.012a.064.064 0 0 1 .037.031c.013.013.012.031.012.056a.124.124 0 0 1-.012.055.164.164 0 0 1-.037.031c-.019.006-.037.013-.056.013h-.154Z'],
  "HP": ['hp.com', '#0096D6', 'M12.0069 24h-.3572l2.459-6.7453h3.3796c.5907 0 1.2364-.4533 1.4424-1.0166l2.6652-7.3085c.4396-1.1952-.2473-2.1706-1.525-2.1706h-4.6983l-3.929 10.798-2.2255 6.127C3.929 22.434 0 17.6806 0 12.007 0 6.498 3.7092 1.8546 8.7647.4396L6.4705 6.759 2.6514 17.2547h2.5415L8.4488 8.339h1.9095l-3.2558 8.9158H9.644l3.0223-8.3251c.4396-1.1952-.2473-2.1706-1.525-2.1706h-2.143l2.459-6.7453C11.636 0 11.8145 0 11.9931 0 18.6285 0 24 5.3715 24 12.007c.0137 6.6216-5.3578 11.993-11.9931 11.993zM19.2742 8.325h-1.9096l-2.6789 7.336h1.9096l2.6789-7.336z'],
  "Dell": ['dell.com', '#007DB8', 'M17.963 14.6V9.324h1.222v4.204h2.14v1.07h-3.362zm-9.784-3.288l2.98-2.292c.281.228.56.458.841.687l-2.827 2.14.611.535 2.827-2.216c.281.228.56.458.841.688a295.83 295.83 0 0 1-2.827 2.216l.61.536 2.83-2.295-.001-1.986h1.223v4.204h2.216v1.07h-3.362v-1.987c-.995.763-1.987 1.529-2.981 2.292l-2.981-2.292c-.144.729-.653 1.36-1.312 1.694-.285.147-.597.24-.915.276-.183.022-.367.017-.551.017H3.516V9.325H5.69a2.544 2.544 0 0 1 1.563.557c.454.36.778.872.927 1.43m-3.516-.917v3.21l.953-.001a1.377 1.377 0 0 0 1.036-.523 1.74 1.74 0 0 0 .182-1.889 1.494 1.494 0 0 0-.976-.766c-.166-.04-.338-.03-.507-.032h-.688zM11.82 0h.337a11.94 11.94 0 0 1 5.405 1.373 12.101 12.101 0 0 1 4.126 3.557A11.93 11.93 0 0 1 24 11.82v.36a11.963 11.963 0 0 1-3.236 8.033A11.967 11.967 0 0 1 12.182 24h-.361a11.993 11.993 0 0 1-4.145-.806 12.04 12.04 0 0 1-4.274-2.836A12.057 12.057 0 0 1 .576 15.67 12.006 12.006 0 0 1 0 12.181v-.361a11.924 11.924 0 0 1 1.992-6.396 12.211 12.211 0 0 1 4.71-4.172A11.875 11.875 0 0 1 11.82 0m-.153 1.23a10.724 10.724 0 0 0-6.43 2.375 10.78 10.78 0 0 0-3.319 4.573 10.858 10.858 0 0 0 .193 8.12 10.788 10.788 0 0 0 3.546 4.421 10.698 10.698 0 0 0 4.786 1.946c1.456.209 2.955.124 4.376-.26a10.756 10.756 0 0 0 5.075-3.062 10.742 10.742 0 0 0 2.686-5.28 10.915 10.915 0 0 0-.122-4.682 10.77 10.77 0 0 0-7.098-7.626 10.78 10.78 0 0 0-3.693-.525z'],
  "Lenovo": ['lenovo.com', '#E2231A', 'M21.044 12.288c0 .5-.343.867-.815.867-.464 0-.827-.38-.827-.867 0-.51.343-.868.815-.868.464 0 .827.381.827.868zm-14.305-.92a.787.787 0 0 0-.651.307.991.991 0 0 0-.172.738l1.479-.614a.708.708 0 0 0-.656-.43zm6.963.052c-.472 0-.816.358-.816.868 0 .486.364.867.828.867.472 0 .815-.368.815-.867 0-.487-.363-.868-.827-.868zM24 7.997v8.006H0V7.997h24zM5.01 13.05H3.088V9.825H2.23v4.003h2.78v-.777zm1.137-.094l2.163-.897a1.667 1.667 0 0 0-.37-.86c-.284-.33-.704-.505-1.216-.505-.931 0-1.633.686-1.633 1.593 0 .93.704 1.593 1.726 1.593.572 0 1.158-.272 1.432-.589l-.535-.411c-.357.264-.56.326-.885.326-.292 0-.52-.09-.682-.25zm5.57-1.039c0-.709-.507-1.223-1.252-1.223a1.28 1.28 0 0 0-1.005.494v-.442h-.846v3.081h.846v-1.753c0-.316.245-.651.698-.651.35 0 .712.243.712.651v1.753h.847v-1.91zm3.647.37c0-.904-.725-1.593-1.65-1.593-.933 0-1.663.7-1.663 1.593 0 .903.726 1.592 1.651 1.592.932 0 1.662-.7 1.662-1.592zm2.066 1.54l1.268-3.081h-.967l-.765 2.099-.765-2.1h-.966l1.268 3.081h.927zm4.449-1.54c0-.904-.725-1.593-1.65-1.593-.932 0-1.662.7-1.662 1.593 0 .903.725 1.592 1.65 1.592.932 0 1.662-.7 1.662-1.592z'],
  "Snapchat": ['snapchat.com', '#FFFC00', 'M12.206.793c.99 0 4.347.276 5.93 3.821.529 1.193.403 3.219.299 4.847l-.003.06c-.012.18-.022.345-.03.51.075.045.203.09.401.09.3-.016.659-.12 1.033-.301.165-.088.344-.104.464-.104.182 0 .359.029.509.09.45.149.734.479.734.838.015.449-.39.839-1.213 1.168-.089.029-.209.075-.344.119-.45.135-1.139.36-1.333.81-.09.224-.061.524.12.868l.015.015c.06.136 1.526 3.475 4.791 4.014.255.044.435.27.42.509 0 .075-.015.149-.045.225-.24.569-1.273.988-3.146 1.271-.059.091-.12.375-.164.57-.029.179-.074.36-.134.553-.076.271-.27.405-.555.405h-.03c-.135 0-.313-.031-.538-.074-.36-.075-.765-.135-1.273-.135-.3 0-.599.015-.913.074-.6.104-1.123.464-1.723.884-.853.599-1.826 1.288-3.294 1.288-.06 0-.119-.015-.18-.015h-.149c-1.468 0-2.427-.675-3.279-1.288-.599-.42-1.107-.779-1.707-.884-.314-.045-.629-.074-.928-.074-.54 0-.958.089-1.272.149-.211.043-.391.074-.54.074-.374 0-.523-.224-.583-.42-.061-.192-.09-.389-.135-.567-.046-.181-.105-.494-.166-.57-1.918-.222-2.95-.642-3.189-1.226-.031-.063-.052-.15-.055-.225-.015-.243.165-.465.42-.509 3.264-.54 4.73-3.879 4.791-4.02l.016-.029c.18-.345.224-.645.119-.869-.195-.434-.884-.658-1.332-.809-.121-.029-.24-.074-.346-.119-1.107-.435-1.257-.93-1.197-1.273.09-.479.674-.793 1.168-.793.146 0 .27.029.383.074.42.194.789.3 1.104.3.234 0 .384-.06.465-.105l-.046-.569c-.098-1.626-.225-3.651.307-4.837C7.392 1.077 10.739.807 11.727.807l.419-.015h.06z'],
  "Viber": ['viber.com', '#7360F2', 'M11.4 0C9.473.028 5.333.344 3.02 2.467 1.302 4.187.696 6.7.633 9.817.57 12.933.488 18.776 6.12 20.36h.003l-.004 2.416s-.037.977.61 1.177c.777.242 1.234-.5 1.98-1.302.407-.44.972-1.084 1.397-1.58 3.85.326 6.812-.416 7.15-.525.776-.252 5.176-.816 5.892-6.657.74-6.02-.36-9.83-2.34-11.546-.596-.55-3.006-2.3-8.375-2.323 0 0-.395-.025-1.037-.017zm.058 1.693c.545-.004.88.017.88.017 4.542.02 6.717 1.388 7.222 1.846 1.675 1.435 2.53 4.868 1.906 9.897v.002c-.604 4.878-4.174 5.184-4.832 5.395-.28.09-2.882.737-6.153.524 0 0-2.436 2.94-3.197 3.704-.12.12-.26.167-.352.144-.13-.033-.166-.188-.165-.414l.02-4.018c-4.762-1.32-4.485-6.292-4.43-8.895.054-2.604.543-4.738 1.996-6.173 1.96-1.773 5.474-2.018 7.11-2.03zm.38 2.602c-.167 0-.303.135-.304.302 0 .167.133.303.3.305 1.624.01 2.946.537 4.028 1.592 1.073 1.046 1.62 2.468 1.633 4.334.002.167.14.3.307.3.166-.002.3-.138.3-.304-.014-1.984-.618-3.596-1.816-4.764-1.19-1.16-2.692-1.753-4.447-1.765zm-3.96.695c-.19-.032-.4.005-.616.117l-.01.002c-.43.247-.816.562-1.146.932-.002.004-.006.004-.008.008-.267.323-.42.638-.46.948-.008.046-.01.093-.007.14 0 .136.022.27.065.4l.013.01c.135.48.473 1.276 1.205 2.604.42.768.903 1.5 1.446 2.186.27.344.56.673.87.984l.132.132c.31.308.64.6.984.87.686.543 1.418 1.027 2.186 1.447 1.328.733 2.126 1.07 2.604 1.206l.01.014c.13.042.265.064.402.063.046.002.092 0 .138-.008.31-.036.627-.19.948-.46.004 0 .003-.002.008-.005.37-.33.683-.72.93-1.148l.003-.01c.225-.432.15-.842-.18-1.12-.004 0-.698-.58-1.037-.83-.36-.255-.73-.492-1.113-.71-.51-.285-1.032-.106-1.248.174l-.447.564c-.23.283-.657.246-.657.246-3.12-.796-3.955-3.955-3.955-3.955s-.037-.426.248-.656l.563-.448c.277-.215.456-.737.17-1.248-.217-.383-.454-.756-.71-1.115-.25-.34-.826-1.033-.83-1.035-.137-.165-.31-.265-.502-.297zm4.49.88c-.158.002-.29.124-.3.282-.01.167.115.312.282.324 1.16.085 2.017.466 2.645 1.15.63.688.93 1.524.906 2.57-.002.168.13.306.3.31.166.003.305-.13.31-.297.025-1.175-.334-2.193-1.067-2.994-.74-.81-1.777-1.253-3.05-1.346h-.024zm.463 1.63c-.16.002-.29.127-.3.287-.008.167.12.31.288.32.523.028.875.175 1.113.422.24.245.388.62.416 1.164.01.167.15.295.318.287.167-.008.295-.15.287-.317-.03-.644-.215-1.178-.58-1.557-.367-.378-.893-.574-1.52-.607h-.018z'],
  "LINE": ['line.me', '#00C300', 'M19.365 9.863c.349 0 .63.285.63.631 0 .345-.281.63-.63.63H17.61v1.125h1.755c.349 0 .63.283.63.63 0 .344-.281.629-.63.629h-2.386c-.345 0-.627-.285-.627-.629V8.108c0-.345.282-.63.63-.63h2.386c.346 0 .627.285.627.63 0 .349-.281.63-.63.63H17.61v1.125h1.755zm-3.855 3.016c0 .27-.174.51-.432.596-.064.021-.133.031-.199.031-.211 0-.391-.09-.51-.25l-2.443-3.317v2.94c0 .344-.279.629-.631.629-.346 0-.626-.285-.626-.629V8.108c0-.27.173-.51.43-.595.06-.023.136-.033.194-.033.195 0 .375.104.495.254l2.462 3.33V8.108c0-.345.282-.63.63-.63.345 0 .63.285.63.63v4.771zm-5.741 0c0 .344-.282.629-.631.629-.345 0-.627-.285-.627-.629V8.108c0-.345.282-.63.63-.63.346 0 .628.285.628.63v4.771zm-2.466.629H4.917c-.345 0-.63-.285-.63-.629V8.108c0-.345.285-.63.63-.63.348 0 .63.285.63.63v4.141h1.756c.348 0 .629.283.629.63 0 .344-.282.629-.629.629M24 10.314C24 4.943 18.615.572 12 .572S0 4.943 0 10.314c0 4.811 4.27 8.842 10.035 9.608.391.082.923.258 1.058.59.12.301.079.766.038 1.08l-.164 1.02c-.045.301-.24 1.186 1.049.645 1.291-.539 6.916-4.078 9.436-6.975C23.176 14.393 24 12.458 24 10.314'],
  "WeChat": ['wechat.com', '#07C160', 'M8.691 2.188C3.891 2.188 0 5.476 0 9.53c0 2.212 1.17 4.203 3.002 5.55a.59.59 0 0 1 .213.665l-.39 1.48c-.019.07-.048.141-.048.213 0 .163.13.295.29.295a.326.326 0 0 0 .167-.054l1.903-1.114a.864.864 0 0 1 .717-.098 10.16 10.16 0 0 0 2.837.403c.276 0 .543-.027.811-.05-.857-2.578.157-4.972 1.932-6.446 1.703-1.415 3.882-1.98 5.853-1.838-.576-3.583-4.196-6.348-8.596-6.348zM5.785 5.991c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178A1.17 1.17 0 0 1 4.623 7.17c0-.651.52-1.18 1.162-1.18zm5.813 0c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178 1.17 1.17 0 0 1-1.162-1.178c0-.651.52-1.18 1.162-1.18zm5.34 2.867c-1.797-.052-3.746.512-5.28 1.786-1.72 1.428-2.687 3.72-1.78 6.22.942 2.453 3.666 4.229 6.884 4.229.826 0 1.622-.12 2.361-.336a.722.722 0 0 1 .598.082l1.584.926a.272.272 0 0 0 .14.047c.134 0 .24-.111.24-.247 0-.06-.023-.12-.038-.177l-.327-1.233a.582.582 0 0 1-.023-.156.49.49 0 0 1 .201-.398C23.024 18.48 24 16.82 24 14.98c0-3.21-2.931-5.837-6.656-6.088V8.89c-.135-.01-.27-.027-.407-.03zm-2.53 3.274c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.97-.982zm4.844 0c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.969-.982z'],
  "Dropbox": ['dropbox.com', '#0061FF', 'M6 1.807L0 5.629l6 3.822 6.001-3.822L6 1.807zM18 1.807l-6 3.822 6 3.822 6-3.822-6-3.822zM0 13.274l6 3.822 6.001-3.822L6 9.452l-6 3.822zM18 9.452l-6 3.822 6 3.822 6-3.822-6-3.822zM6 18.371l6.001 3.822 6-3.822-6-3.822L6 18.371z'],
  "PayPal": ['paypal.com', '#003087', 'M7.016 19.198h-4.2a.562.562 0 0 1-.555-.65L5.093.584A.692.692 0 0 1 5.776 0h7.222c3.417 0 5.904 2.488 5.846 5.5-.006.25-.027.5-.066.747A6.794 6.794 0 0 1 12.071 12H8.743a.69.69 0 0 0-.682.583l-.325 2.056-.013.083-.692 4.39-.015.087zM19.79 6.142c-.01.087-.01.175-.023.261a7.76 7.76 0 0 1-7.695 6.598H9.007l-.283 1.795-.013.083-.692 4.39-.134.843-.014.088H6.86l-.497 3.15a.562.562 0 0 0 .555.65h3.612c.34 0 .63-.249.683-.585l.952-6.031a.692.692 0 0 1 .683-.584h2.126a6.793 6.793 0 0 0 6.707-5.752c.306-1.95-.466-3.744-1.89-4.906z'],
  "Ubuntu": ['ubuntu.com', '#E95420', 'M17.61.455a3.41 3.41 0 0 0-3.41 3.41 3.41 3.41 0 0 0 3.41 3.41 3.41 3.41 0 0 0 3.41-3.41 3.41 3.41 0 0 0-3.41-3.41zM12.92.8C8.923.777 5.137 2.941 3.148 6.451a4.5 4.5 0 0 1 .26-.007 4.92 4.92 0 0 1 2.585.737A8.316 8.316 0 0 1 12.688 3.6 4.944 4.944 0 0 1 13.723.834 11.008 11.008 0 0 0 12.92.8zm9.226 4.994a4.915 4.915 0 0 1-1.918 2.246 8.36 8.36 0 0 1-.273 8.303 4.89 4.89 0 0 1 1.632 2.54 11.156 11.156 0 0 0 .559-13.089zM3.41 7.932A3.41 3.41 0 0 0 0 11.342a3.41 3.41 0 0 0 3.41 3.409 3.41 3.41 0 0 0 3.41-3.41 3.41 3.41 0 0 0-3.41-3.41zm2.027 7.866a4.908 4.908 0 0 1-2.915.358 11.1 11.1 0 0 0 7.991 6.698 11.234 11.234 0 0 0 2.422.249 4.879 4.879 0 0 1-.999-2.85 8.484 8.484 0 0 1-.836-.136 8.304 8.304 0 0 1-5.663-4.32zm11.405.928a3.41 3.41 0 0 0-3.41 3.41 3.41 3.41 0 0 0 3.41 3.41 3.41 3.41 0 0 0 3.41-3.41 3.41 3.41 0 0 0-3.41-3.41z'],
  "Android": ['android.com', '#34A853', 'M18.4395 5.5586c-.675 1.1664-1.352 2.3318-2.0274 3.498-.0366-.0155-.0742-.0286-.1113-.043-1.8249-.6957-3.484-.8-4.42-.787-1.8551.0185-3.3544.4643-4.2597.8203-.084-.1494-1.7526-3.021-2.0215-3.4864a1.1451 1.1451 0 0 0-.1406-.1914c-.3312-.364-.9054-.4859-1.379-.203-.475.282-.7136.9361-.3886 1.5019 1.9466 3.3696-.0966-.2158 1.9473 3.3593.0172.031-.4946.2642-1.3926 1.0177C2.8987 12.176.452 14.772 0 18.9902h24c-.119-1.1108-.3686-2.099-.7461-3.0683-.7438-1.9118-1.8435-3.2928-2.7402-4.1836a12.1048 12.1048 0 0 0-2.1309-1.6875c.6594-1.122 1.312-2.2559 1.9649-3.3848.2077-.3615.1886-.7956-.0079-1.1191a1.1001 1.1001 0 0 0-.8515-.5332c-.5225-.0536-.9392.3128-1.0488.5449zm-.0391 8.461c.3944.5926.324 1.3306-.1563 1.6503-.4799.3197-1.188.0985-1.582-.4941-.3944-.5927-.324-1.3307.1563-1.6504.4727-.315 1.1812-.1086 1.582.4941zM7.207 13.5273c.4803.3197.5506 1.0577.1563 1.6504-.394.5926-1.1038.8138-1.584.4941-.48-.3197-.5503-1.0577-.1563-1.6504.4008-.6021 1.1087-.8106 1.584-.4941z'],
  "Firefox": ['mozilla.org', '#FF7139', 'M20.452 3.445a11.002 11.002 0 00-2.482-1.908C16.944.997 15.098.093 12.477.032c-.734-.017-1.457.03-2.174.144-.72.114-1.398.292-2.118.56-1.017.377-1.996.975-2.574 1.554.583-.349 1.476-.733 2.55-.992a10.083 10.083 0 013.729-.167c2.341.34 4.178 1.381 5.48 2.625a8.066 8.066 0 011.298 1.587c1.468 2.382 1.33 5.376.184 7.142-.85 1.312-2.67 2.544-4.37 2.53-.583-.023-1.438-.152-2.25-.566-2.629-1.343-3.021-4.688-1.118-6.306-.632-.136-1.82.13-2.646 1.363-.742 1.107-.7 2.816-.242 4.028a6.473 6.473 0 01-.59-1.895 7.695 7.695 0 01.416-3.845A8.212 8.212 0 019.45 5.399c.896-1.069 1.908-1.72 2.75-2.005-.54-.471-1.411-.738-2.421-.767C8.31 2.583 6.327 3.061 4.7 4.41a8.148 8.148 0 00-1.976 2.414c-.455.836-.691 1.659-.697 1.678.122-1.445.704-2.994 1.248-4.055-.79.413-1.827 1.668-2.41 3.042C.095 9.37-.2 11.608.14 13.989c.966 5.668 5.9 9.982 11.843 9.982C18.62 23.971 24 18.591 24 11.956a11.93 11.93 0 00-3.548-8.511z'],
  "Opera": ['opera.com', '#FF1B2D', 'M8.051 5.238c-1.328 1.566-2.186 3.883-2.246 6.48v.564c.061 2.598.918 4.912 2.246 6.479 1.721 2.236 4.279 3.654 7.139 3.654 1.756 0 3.4-.537 4.807-1.471C17.879 22.846 15.074 24 12 24c-.192 0-.383-.004-.57-.014C5.064 23.689 0 18.436 0 12 0 5.371 5.373 0 12 0h.045c3.055.012 5.84 1.166 7.953 3.055-1.408-.93-3.051-1.471-4.81-1.471-2.858 0-5.417 1.42-7.14 3.654h.003zM24 12c0 3.556-1.545 6.748-4.002 8.945-3.078 1.5-5.946.451-6.896-.205 3.023-.664 5.307-4.32 5.307-8.74 0-4.422-2.283-8.075-5.307-8.74.949-.654 3.818-1.703 6.896-.205C22.455 5.25 24 8.445 24 12z'],
  "Brave": ['brave.com', '#FB542B', 'M15.68 0l2.096 2.38s1.84-.512 2.709.358c.868.87 1.584 1.638 1.584 1.638l-.562 1.381.715 2.047s-2.104 7.98-2.35 8.955c-.486 1.919-.818 2.66-2.198 3.633-1.38.972-3.884 2.66-4.293 2.916-.409.256-.92.692-1.38.692-.46 0-.97-.436-1.38-.692a185.796 185.796 0 01-4.293-2.916c-1.38-.973-1.712-1.714-2.197-3.633-.247-.975-2.351-8.955-2.351-8.955l.715-2.047-.562-1.381s.716-.768 1.585-1.638c.868-.87 2.708-.358 2.708-.358L8.321 0h7.36zm-3.679 14.936c-.14 0-1.038.317-1.758.69-.72.373-1.242.637-1.409.742-.167.104-.065.301.087.409.152.107 2.194 1.69 2.393 1.866.198.175.489.464.687.464.198 0 .49-.29.688-.464.198-.175 2.24-1.759 2.392-1.866.152-.108.254-.305.087-.41-.167-.104-.689-.368-1.41-.741-.72-.373-1.617-.69-1.757-.69zm0-11.278s-.409.001-1.022.206-1.278.46-1.584.46c-.307 0-2.581-.434-2.581-.434S4.119 7.152 4.119 7.849c0 .697.339.881.68 1.243l2.02 2.149c.192.203.59.511.356 1.066-.235.555-.58 1.26-.196 1.977.384.716 1.042 1.194 1.464 1.115.421-.08 1.412-.598 1.776-.834.364-.237 1.518-1.19 1.518-1.554 0-.365-1.193-1.02-1.413-1.168-.22-.15-1.226-.725-1.247-.95-.02-.227-.012-.293.284-.851.297-.559.831-1.304.742-1.8-.089-.495-.95-.753-1.565-.986-.615-.232-1.799-.671-1.947-.74-.148-.068-.11-.133.339-.175.448-.043 1.719-.212 2.292-.052.573.16 1.552.403 1.632.532.079.13.149.134.067.579-.081.445-.5 2.581-.541 2.96-.04.38-.12.63.288.724.409.094 1.097.256 1.333.256s.924-.162 1.333-.256c.408-.093.329-.344.288-.723-.04-.38-.46-2.516-.541-2.961-.082-.445-.012-.45.067-.579.08-.129 1.059-.372 1.632-.532.573-.16 1.845.009 2.292.052.449.042.487.107.339.175-.148.069-1.332.508-1.947.74-.615.233-1.476.49-1.565.986-.09.496.445 1.241.742 1.8.297.558.304.624.284.85-.02.226-1.026.802-1.247.95-.22.15-1.413.804-1.413 1.169 0 .364 1.154 1.317 1.518 1.554.364.236 1.355.755 1.776.834.422.079 1.08-.4 1.464-1.115.384-.716.039-1.422-.195-1.977-.235-.555.163-.863.355-1.066l2.02-2.149c.341-.362.68-.546.68-1.243 0-.697-2.695-3.96-2.695-3.96s-2.274.436-2.58.436c-.307 0-.972-.256-1.585-.461-.613-.205-1.022-.206-1.022-.206z'],
  "Microsoft": ['microsoft.com', ['#f25022', '#7fba00', '#00a4ef', '#ffb900'], 'M1 1h10v10H1zM13 1h10v10H13zM1 13h10v10H1zM13 13h10v10H13z'],
  "TP-Link": ['tp-link.com', '#4ACBD6', 'M15.185 0C10.218 0 6.25 3.984 6.25 8.903V10.8h4.99V8.903c0-2.135 1.736-3.863 3.946-3.863 2.187 0 3.708 1.536 3.708 3.815 0 2.257-1.64 3.912-3.827 3.912h-1.878v5.039h1.878c4.874 0 8.819-4.007 8.819-8.952C23.885 3.72 20.2 0 15.185 0zM.115 12.6v4.103c0 .624.523 1.248 1.236 1.248h4.753v4.801c0 .624.523 1.248 1.236 1.248h4.065V12.6Z'],
  "Bosch": ['bosch.com', '#EA0016', 'M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12C23.996 5.374 18.626.004 12 0zm0 22.88C5.991 22.88 1.12 18.009 1.12 12S5.991 1.12 12 1.12 22.88 5.991 22.88 12c-.006 6.006-4.874 10.874-10.88 10.88zm4.954-18.374h-.821v4.108h-8.24V4.506h-.847a8.978 8.978 0 0 0 0 14.988h.846v-4.108h8.24v4.108h.822a8.978 8.978 0 0 0 0-14.988zM6.747 17.876a7.86 7.86 0 0 1 0-11.752v11.752zm9.386-3.635h-8.24V9.734h8.24v4.507zm1.12 3.61V6.124a7.882 7.882 0 0 1 0 11.727z'],
  "Ubiquiti": ['ui.com', '#0559C9', 'M23.1627 0h-1.4882v1.4882h1.4882zm-5.2072 10.4226V7.4409l.0007.001h2.9755v2.9762h2.9756v.9433c0 1.0906-.0927 2.3827-.306 3.3973-.1194.5672-.3004 1.1308-.5127 1.672-.2175.5537-.468 1.0841-.7408 1.5595a11.6795 11.6795 0 0 1-1.2456 1.7762l-.0253.0294-.0417.0488c-.1148.1347-.2283.2679-.3531.398a11.7612 11.7612 0 0 1-.4494.4492c-1.9046 1.8343-4.3861 2.98-6.9808 3.243-.3122.032-.939.0652-1.2519.0652-.3139-.001-.9397-.0331-1.252-.0651-2.5946-.263-5.0761-1.4097-6.9806-3.243a11.75 11.75 0 0 1-.4495-.4494c-.131-.1356-.249-.2748-.3683-.4154l-.0006-.0004-.0512-.0603a11.6576 11.6576 0 0 1-1.2456-1.7762c-.2727-.4763-.5233-1.0058-.7408-1.5595-.2123-.5414-.3933-1.1048-.5128-1.6718C.1854 13.743.0927 12.452.0927 11.3616V.1864h5.9518v10.2362s0 .7847.0099 1.0415l.0022.0599v.0004c.0127.332.0247.6575.0594.9812.098.919.3014 1.7913.7203 2.5288.1213.213.2443.42.3915.616.8953 1.1939 2.2577 2.0901 3.9573 2.3398.2022.0294.6108.0552.8149.0552.204 0 .6125-.0258.8149-.0552 1.6996-.2497 3.062-1.146 3.9573-2.3398.148-.196.2701-.403.3914-.616.419-.7375.6224-1.6095.7204-2.5288.0346-.3243.047-.6503.0594-.9831l.0022-.0584c.0099-.2568.0099-1.0415.0099-1.0415zm.7427-8.19h2.2326v2.2319h2.9764v2.9764h-2.9764V4.4654h-2.2326V2.2328Z'],
  "ASUS": ['asus.com', '#000000', 'M23.904 10.788V9.522h-4.656c-.972 0-1.41.6-1.482 1.182v.018-1.2h-1.368v1.266h1.362zm-6.144.456l-1.368-.078v1.458c0 .456-.228.594-1.02.594H14.28c-.654 0-.93-.186-.93-.594v-1.596l-1.386-.102v1.812h-.03c-.078-.528-.276-1.14-1.596-1.23L6 11.22c0 .666.474 1.062 1.218 1.14l3.024.306c.24.018.414.09.414.288 0 .216-.18.24-.456.24H5.946V11.22l-1.386-.09v3.348h5.646c1.26 0 1.662-.654 1.722-1.2h.03c.156.864.912 1.2 2.19 1.2h1.41c1.494 0 2.202-.456 2.202-1.524zm4.398.258l-4.338-.258c0 .666.438 1.11 1.182 1.17l3.09.24c.24.018.384.078.384.276 0 .186-.168.258-.516.258h-4.212v1.29h4.302c1.356 0 1.95-.474 1.95-1.554 0-.972-.534-1.338-1.842-1.422zm-10.194-1.98h1.386v1.266h-1.386zM3.798 11.07l-1.506-.15L0 14.478h1.686zm7.914-1.548h-4.23c-.984 0-1.416.612-1.518 1.2v-1.2H3.618c-.33 0-.486.102-.642.33l-.648.936h9.384Z'],
  "MediaTek": ['mediatek.com', '#EC9430', 'M3.863 8.996c-.296 0-.664.21-.815.467L.064 14.537c-.15.257-.029.467.267.467h19.805c.297 0 .665-.21.816-.467l2.983-5.074c.15-.257.03-.467-.268-.467zm3.41 1.975h1.09l-.232.402h-.776c-.238 0-.312.093-.312.338v.807h1.37l-.233.402H6.502v-1.197c0-.589.307-.752.771-.752zm1.444 0h.937c.703 0 1.002.27 1.002.959 0 .73-.301.99-.976.99h-.963zm7.832 0h1.09l-.233.402h-.775c-.239 0-.313.093-.313.338-.004.264-.002.539-.002.807h1.372l-.233.402h-1.678v-1.197c0-.589.308-.752.772-.752zm-11.567.004v.986l.569-.984.65-.002v1.941h-.547v-1.191l-.672 1.191h-.546v-1.191l-.688 1.19h-.535l1.121-1.938zm5.98 0h.546v1.941h-.545zm1.798 0h.781v1.941h-.553v-1.383l-.797 1.383h-.552zm1.256 0h1.714l-.232.404h-.504v1.537h-.533v-1.537h-.68zm3.873 0h.547v1.941h-.547zm1.345 0h.545l-.558.968-.002.004h.002l.558.969h-.545l-.56-.97zm-9.994.398v1.145h.297c.432 0 .567-.104.567-.586 0-.483-.135-.559-.567-.559zm-1.847.416h.87l-.185.318h-.86zm9.255 0h.872l-.186.318h-.86Z'],
  "Espressif": ['espressif.com', '#E7352C', 'M12.926 19.324a7.6 7.6 0 00-2.983-6.754 7.44 7.44 0 00-3.828-1.554.697.697 0 01-.606-.731.674.674 0 01.743-.617 8.97 8.97 0 018 9.805 7.828 7.828 0 01-.298 1.542l1.989.56a11.039 11.039 0 001.714-.651 12.159 12.159 0 00.217-2.343A12.57 12.57 0 007.212 6.171a5.53 5.53 0 00-2 0 4.354 4.354 0 00-2.16 1.337 4.274 4.274 0 001.909 6.856 9.896 9.896 0 001.074.195 4.011 4.011 0 013.337 3.954 3.965 3.965 0 01-.64 2.16l1.371.88a10.182 10.182 0 002.057.342 7.52 7.52 0 00.754-2.628m.16 4.73A13.073 13.073 0 01.001 10.983 12.982 12.982 0 013.83 1.737l.743.697a12.067 12.067 0 000 17.141 12.067 12.067 0 0017.141 0l.697.697a12.97 12.97 0 01-9.336 3.726M24 10.993A10.993 10.993 0 0012.949 0c-.389 0-.766 0-1.143.057l-.252.732a18.912 18.912 0 0111.588 11.576l.731-.263c0-.366.069-.732.069-1.143m-1.269 5.165A17.53 17.53 0 007.818 1.27a11.119 11.119 0 00-2.457 1.77v1.635A13.919 13.919 0 0119.268 18.57h1.634a11.713 11.713 0 001.771-2.446M7.92 17.884a1.691 1.691 0 11-1.69-1.691 1.691 1.691 0 011.69 1.691'],
  "Amazon": ['amazon.com', '#FF9900', 'M.045 18.02c.072-.116.187-.124.348-.022 3.636 2.11 7.594 3.166 11.87 3.166 2.852 0 5.668-.533 8.447-1.595l.315-.14c.138-.06.234-.1.293-.13.226-.088.39-.046.525.13.12.174.09.336-.12.48-.256.19-.6.41-1.006.654-1.244.743-2.64 1.316-4.185 1.726a17.617 17.617 0 01-10.951-.577 17.88 17.88 0 01-5.43-3.35c-.1-.074-.151-.15-.151-.22 0-.047.021-.09.051-.13zm6.565-6.218c0-1.005.247-1.863.743-2.577.495-.71 1.17-1.25 2.04-1.615.796-.335 1.756-.575 2.912-.72.39-.046 1.033-.103 1.92-.174v-.37c0-.93-.105-1.558-.3-1.875-.302-.43-.78-.65-1.44-.65h-.182c-.48.046-.896.196-1.246.46-.35.27-.575.63-.675 1.096-.06.3-.206.465-.435.51l-2.52-.315c-.248-.06-.372-.18-.372-.39 0-.046.007-.09.022-.15.247-1.29.855-2.25 1.82-2.88.976-.616 2.1-.975 3.39-1.05h.54c1.65 0 2.957.434 3.888 1.29.135.15.27.3.405.48.12.165.224.314.283.45.075.134.15.33.195.57.06.254.105.42.135.51.03.104.062.3.076.615.01.313.02.493.02.553v5.28c0 .376.06.72.165 1.036.105.313.21.54.315.674l.51.674c.09.136.136.256.136.36 0 .12-.06.226-.18.314-1.2 1.05-1.86 1.62-1.963 1.71-.165.135-.375.15-.63.045a6.062 6.062 0 01-.526-.496l-.31-.347a9.391 9.391 0 01-.317-.42l-.3-.435c-.81.886-1.603 1.44-2.4 1.665-.494.15-1.093.227-1.83.227-1.11 0-2.04-.343-2.76-1.034-.72-.69-1.08-1.665-1.08-2.94l-.05-.076zm3.753-.438c0 .566.14 1.02.425 1.364.285.34.675.512 1.155.512.045 0 .106-.007.195-.02.09-.016.134-.023.166-.023.614-.16 1.08-.553 1.424-1.178.165-.28.285-.58.36-.91.09-.32.12-.59.135-.8.015-.195.015-.54.015-1.005v-.54c-.84 0-1.484.06-1.92.18-1.275.36-1.92 1.17-1.92 2.43l-.035-.02zm9.162 7.027c.03-.06.075-.11.132-.17.362-.243.714-.41 1.05-.5a8.094 8.094 0 011.612-.24c.14-.012.28 0 .41.03.65.06 1.05.168 1.172.33.063.09.099.228.099.39v.15c0 .51-.149 1.11-.424 1.8-.278.69-.664 1.248-1.156 1.68-.073.06-.14.09-.197.09-.03 0-.06 0-.09-.012-.09-.044-.107-.12-.064-.24.54-1.26.806-2.143.806-2.64 0-.15-.03-.27-.087-.344-.145-.166-.55-.257-1.224-.257-.243 0-.533.016-.87.046-.363.045-.7.09-1 .135-.09 0-.148-.014-.18-.044-.03-.03-.036-.047-.02-.077 0-.017.006-.03.02-.063v-.06z'],
  "Baidu": ['baidu.com', '#2932E1', 'M9.154 0C7.71 0 6.54 1.658 6.54 3.707c0 2.051 1.171 3.71 2.615 3.71 1.446 0 2.614-1.659 2.614-3.71C11.768 1.658 10.6 0 9.154 0zm7.025.594C14.86.58 13.347 2.589 13.2 3.927c-.187 1.745.25 3.487 2.179 3.735 1.933.25 3.175-1.806 3.422-3.364.252-1.555-.995-3.364-2.362-3.674a1.218 1.218 0 0 0-.261-.03zM3.582 5.535a2.811 2.811 0 0 0-.156.008c-2.118.19-2.428 3.24-2.428 3.24-.287 1.41.686 4.425 3.297 3.864 2.617-.561 2.262-3.68 2.183-4.362-.125-1.018-1.292-2.773-2.896-2.75zm16.534 1.753c-2.308 0-2.617 2.119-2.617 3.616 0 1.43.121 3.425 2.988 3.362 2.867-.063 2.553-3.238 2.553-3.988 0-.745-.62-2.99-2.924-2.99zm-8.264 2.478c-1.424.014-2.708.925-3.323 1.947-1.118 1.868-2.863 3.05-3.112 3.363-.25.309-3.61 2.116-2.864 5.42.746 3.301 3.365 3.237 3.365 3.237s1.93.19 4.171-.31c2.24-.495 4.17.123 4.17.123s5.233 1.748 6.665-1.616c1.43-3.364-.808-5.109-.808-5.109s-2.99-2.306-4.736-4.798c-1.072-1.665-2.348-2.268-3.528-2.257zm-2.234 3.84l1.542.024v8.197H7.758c-1.47-.291-2.055-1.292-2.13-1.462-.072-.173-.488-.976-.268-2.343.635-2.049 2.447-2.196 2.447-2.196h1.81zm3.964 2.39v3.881c.096.413.612.488.612.488h1.614v-4.343h1.689v5.782h-3.915c-1.517-.39-1.59-1.465-1.59-1.465v-4.317zm-5.458 1.147c-.66.197-.978.708-1.05.928-.076.22-.247.78-.1 1.269.294 1.095 1.248 1.144 1.248 1.144h1.37v-3.34z'],
  "Alibaba": ['alibaba.com', '#FF6A00', 'M14.391 16.22c-.963.044-.865-.459-.302-1.234 1.32-1.768 3.82-4.236 3.906-5.982.151-2.283-2.143-3.026-4.501-3.004-1.645.022-3.344.492-4.501.906C5 8.315 2.489 10.576.909 13.076-.768 15.554-.216 17.923 3.322 18c2.716-.109 4.48-.862 6.32-1.802.01 0-5.086 1.453-6.958.383l-.008-.002c-.193-.11-.404-.264-.457-.683-.012-.885 1.46-1.802 2.283-2.097v-1.533a5.374 5.374 0 0 0 1.955.366 5.378 5.378 0 0 0 3.472-1.265c.037.13.056.278.044.447h.371c.048-.394-.172-.706-.172-.706-.333-.529-.915-.52-.915-.52s.315.137.529.466a4.953 4.953 0 0 1-4.665.932l1.21-1.2-.336-.874c2.435-.852 4.48-1.507 7.812-2.085l-.746-.624.389-.24c2.01.568 3.325.985 3.253 2.051a2.672 2.672 0 0 1-.202.611c-.584 1.158-2.326 3.09-3.029 3.898-.465.535-.92 1.06-1.245 1.562-.335.503-.54.971-.551 1.42.043 3.504 10.334-1.64 12.324-3.003-2.943 1.266-6.113 2.489-9.609 2.718Z'],
  "AliExpress": ['aliexpress.com', '#FF4747', 'M5.166 9.096a.022.022 0 0 0-.022.021c0 .396-.32.717-.713.717a.021.021 0 0 0-.021.022c0 .012.01.021.021.021.394 0 .713.322.713.718 0 .012.01.021.022.021.011 0 .021-.01.021-.021A.717.717 0 0 1 5.9 9.88a.021.021 0 0 0 0-.043.716.716 0 0 1-.713-.718v-.002a.021.021 0 0 0-.006-.015.022.022 0 0 0-.015-.006zm-3.693.526L0 13.462h.48l.355-.922h1.782l.354.922h.481L1.98 9.622zm2.264.002v3.838h.491V9.624zm2.375 0v3.838h2.413v-.502H6.613v-1.19H8.19v-.477H6.613v-1.166h1.773v-.502zm-4.386.592l.698 1.82H1.028zm14.689.402a1.466 1.466 0 0 0-.966.366V10.7h-.491v2.763h.49c.002-.477 0-.955.002-1.433a.969.969 0 0 1 .965-.918zm4.18.007c-.053 0-.105.003-.158.01-.315.031-.606.175-.753.377a.689.689 0 0 0-.14.465c.007.2.066.357.233.496.184.147.42.2.657.259.311.067.426.095.546.186.08.07.133.127.136.27 0 .25-.221.372-.42.41a.89.89 0 0 1-.894-.344l-.371.288c.33.382.777.505 1.09.5.54-.01.891-.217 1.029-.534.066-.153.063-.309.063-.38a.677.677 0 0 0-.267-.545c-.228-.177-.583-.228-.636-.242-.437-.078-.658-.196-.697-.341-.043-.192.102-.35.297-.411a.76.76 0 0 1 .857.277l.367-.247a1.166 1.166 0 0 0-.939-.494zm2.387 0c-.052 0-.105.003-.157.01-.316.031-.607.175-.753.377a.689.689 0 0 0-.14.465c.006.2.065.357.233.496.183.147.42.2.657.259.31.067.426.095.545.186.081.07.134.127.136.27.001.25-.221.372-.42.41a.89.89 0 0 1-.894-.344l-.371.288c.33.382.777.505 1.09.5.541-.01.891-.217 1.03-.534.065-.153.062-.309.062-.38a.677.677 0 0 0-.267-.545c-.227-.177-.583-.228-.636-.242-.437-.078-.658-.196-.696-.341-.043-.192.101-.35.297-.411a.76.76 0 0 1 .857.277l.367-.247a1.167 1.167 0 0 0-.94-.494zm-9.84.002a1.461 1.461 0 0 0-1.42 1.117 1.305 1.305 0 0 0-.041.327v2.833h.491v-1.813c.17.18.487.42.96.454a1.447 1.447 0 0 0 1.208-.627 1.457 1.457 0 0 0-1.199-2.292zm4.804 0a1.448 1.448 0 0 0-1.288 2.08c.255.53.811.87 1.412.833a1.452 1.452 0 0 0 1.012-.51l-.363-.291a.968.968 0 0 1-1.106.273 1.01 1.01 0 0 1-.602-.69h2.239l.002-.427a1.295 1.295 0 0 0-1.306-1.268zm-9.2.08l1.062 1.377-1.062 1.378h.581l.779-1.01.778 1.01h.581l-1.062-1.378 1.062-1.378h-.581l-.778 1.01-.779-1.01zm-3.825.015v2.74h.49v-2.74zm8.233.37a.96.96 0 0 1 .95.993.963.963 0 0 1-.863.998.962.962 0 0 1-1.034-.739c-.074-.382 0-.746.307-1.019a.959.959 0 0 1 .64-.233zm4.79.015a.823.823 0 0 1 .819.755h-1.76a.964.964 0 0 1 .94-.755z'],
  // Not in Simple Icons: its name in its colour, drawn here.
  "Tuya": ['tuya.com', '#FF4800', 'M.6 6.2h1.9v2.3h1.7v1.7H2.5v4.4c0 .7.4 1 1.1 1h.6V17H3C1.5 17 .6 16.100.6 14.600zM5.200 8.500h1.800v5.300c0 1 .5 1.600 1.300 1.600s1.400-.6 1.400-1.600V8.500h1.800V17H9.800v-1c-.4.7-1.100 1.200-2.100 1.200-1.600 0-2.500-1.200-2.500-3zM11.400 8.500h1.900l1.500 5.400 1.500-5.400h1.800l-2.900 9.600c-.5 1.700-1.400 2.300-3 2.100v-1.6c.9.1 1.300-.2 1.500-.9l.1-.4zM20.700 8.300c.9 0 1.600.4 1.900 1v-.8h1.700V17h-1.7v-.9c-.3.700-1 1.100-1.900 1.100-1.900 0-3.100-1.800-3.100-4.450S18.800 8.300 20.700 8.300zM21 10c-1 0-1.700 1.100-1.700 2.750S20 15.500 21 15.500s1.700-1.100 1.700-2.750S22 10 21 10z'],
};
// By domain too: what was counted before an app was known went by its domain.
const markOf = name => brandMarks[name] || Object.values(brandMarks).find(b => b[0] === name);

// Where it went: each name with its address, the address alone where there is
// no name.
const hostRow = a => h('div', { class: 'host' }, h('span', { class: a.name ? 'domain' : 'domain mono', title: a.name || a.ip }, a.name || a.ip), h('span', { class: 'mono dim' }, a.name ? a.ip : ''), h('span', {}, bytes(a.bytes)));

// The mark of an app, which shows its domain when pointed at or tapped; the
// name itself for one without a mark.
const brand = (name, text) => {
  const l = markOf(name);
  if (!l) return h('b', { class: 'domain', title: text }, text);
  const [domain, colour, shape] = l;
  const e = svg('svg', { class: 'brand', viewBox: '-4 -4 32 32', role: 'img', 'aria-label': text }, svg('title', {}, domain), svg('rect', { x: -4, y: -4, width: 32, height: 32, rx: 7 }), ...(Array.isArray(colour) ? shape.match(/M[^M]+/g).map((d, i) => svg('path', { d, fill: colour[i] })) : [svg('path', { d: shape, fill: colour })]));
  e.addEventListener('click', () => toast(domain));
  return e;
};

// Which sites and apps each device asks for. Off until an administrator turns
// it on; only counts are kept.
let sitesPeriod = 'today', sitesOf = '', sitesFind = '', sitesShown = 25, sitesAllApps = false;
function sitesView(main) {
  const box = h('div', {}, t('Loading…')), periods = h('div', {});
  const pick = k => { sitesPeriod = k; drawPage(); };
  // By a device's name or addresses, or by what it used.
  const find = h('input', { type: 'search', value: sitesFind, placeholder: t('Name, IP, MAC or app'), 'aria-label': t('Find a device'), oninput: () => { sitesFind = find.value; sift(); } });
  // On a phone a list inside a page that scrolls is hard to move: show its
  // start and a button for the rest.
  const phone = matchMedia('(max-width: 640px)').matches;
  const sift = () => {
    const q = sitesFind.trim().toLowerCase();
    box.querySelectorAll('.sitelist tbody tr').forEach((tr, n) => { tr.hidden = q ? !(tr.dataset.find || '').includes(q) : phone && n >= sitesShown; });
  };
  const more = (all, n, set) => h('div', { class: 'row end' }, btn(all ? t('Show less') : t('Show all ({0})', n), () => { set(!all); load(); }, 'small'));
  // Only the periods there is something of, and the settings.
  const tabs = keep => {
    const list = [['today', t('Today')], ['week', t('{0} days', Math.min(keep, 7))], ['month', t('{0} days', keep)]].slice(0, keep > 7 ? 3 : keep > 1 ? 2 : 1);
    if (sitesPeriod !== 'settings' && !list.some(([k]) => k === sitesPeriod)) sitesPeriod = 'today';
    periods.replaceChildren(tabBar([...list, ['settings', t('Settings')]], sitesPeriod, pick, t('Sites and apps')));
  };
  const settings = r => [settingsForm([
    ['sites', t('Settings'), [
      ['enabled', t('Collection'), 'check', t('Measure sites and apps'), t('This shows what people in your network do on the Internet. Tell them, and keep to the law where you are.')],
      ['warn', t('Warn about a device'), 'select', [['-1', t('Off')], ...[200, 500, 1000, 2000, 5000, 20000].map(n => [String(n), t('Sending over {0} MB an hour', n)])], t('Rings the bell, and sends a message if set up, when a device sends this much, or talks to over 200 addresses without a name, within an hour. A backup or file sharing can look like that too. Works while sites and apps are measured.')],
      ['days', t('Keep for'), 'select', [1, 7, 14, 31].map(n => [String(n), t('{0} days', n)]), t('Kept: one sum for each device, site and day. It takes little disk space.') + ' ' + t('Disk used: {0}.', bytes(r.size))],
    ]],
  ], { enabled: r.enabled, days: String(r.keep_days), warn: String(r.warn_upload_mb) }, f => api('POST', 'activity', { enabled: f.enabled, keep_days: +f.days, warn_upload_mb: +f.warn }), () => true, t('Saved')),
    h('section', { class: 'panel' }, h('p', { class: 'dim gap' }, t('Page addresses and contents are not seen.') + ' ' + t('Time of use counts only the minutes with real data, not what an idle device does by itself. A device behind a VPN shows as not identified.')),
      btn(t('Delete what was counted'), () => confirmDialog(t('Delete what was counted'), h('p', { class: 'gap' }, t('Everything counted here is deleted and cannot be brought back.')), t('Delete'), () => api('DELETE', 'activity'), true), 'danger'))];
  const blockList = r => r.blocks.length ? h('section', { class: 'panel' }, h('h3', {}, t('Blocked')), r.blocks.map(b => h('div', { class: 'row between' }, h('span', {}, `${b.name || b.mac} · ${b.site} · ${b.from === b.to ? t('All day') : b.from + '–' + b.to}${b.until ? ' · ' + t('until {0}', new Date(b.until * 1000).toLocaleString(locale)) : ''}`),
    btn(t('Unblock'), async () => { await api('DELETE', 'activity/block?id=' + encodeURIComponent(b.id)); load(); }, 'small')))) : null;
  const load = () => api('GET', `activity?period=${sitesPeriod === 'settings' ? 'today' : sitesPeriod}&device=${encodeURIComponent(sitesOf)}`, undefined, true).then(r => {
    tabs(r.keep_days);
    if (sitesPeriod === 'settings') { box.replaceChildren(...[...settings(r), blockList(r)].filter(Boolean)); return; }
    if (!r.enabled && !r.devices.length) {
      box.replaceChildren(h('section', { class: 'panel' }, h('p', { class: 'gap' }, badge('warn', t('Off'))), btn(t('Turn on in Settings'), () => pick('settings'), 'primary')));
      return;
    }
    const chosen = r.devices.find(d => d.key === sitesOf) || r.devices[0];
    const named = calledBy;
    // Known brands first, then other names, the unnamed last; each group stays
    // ordered by size.
    const rank = x => markOf(x.name) ? 0 : x.name[0] === '(' ? 2 : 1;
    for (const d of r.devices) d.sites.sort((a, b) => rank(a) - rank(b));
    const top = Math.max(1, ...(chosen?.sites || []).map(s => (s.down || 0) + (s.up || 0)));
    const total = s => (s.down || 0) + (s.up || 0);
    const label = s => s.name === '(other)' ? t('Others') : s.name === '(unknown)' ? t('Not identified') : s.name;
    const clock = x => new Date(x * 1000).toLocaleString(locale, { hour: '2-digit', minute: '2-digit', ...(sitesPeriod === 'today' ? {} : { day: '2-digit', month: '2-digit' }) });
    const blockOf = s => chosen && r.blocks.find(b => b.mac === chosen.key && b.site === s);
    const ends = b => b.until ? ' · ' + t('until {0}', new Date(b.until * 1000).toLocaleString(locale, { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' })) : '';
    const when = b => (b.from === b.to ? t('All day') : `${b.from}–${b.to}`) + (b.days.length < 7 ? ' · ' + dayNames().filter(([d]) => b.days.includes(Number(d))).map(x => x[1]).join(', ') : '');
    const lift = b => btn(t('Unblock'), async () => { await api('DELETE', 'activity/block?id=' + encodeURIComponent(b.id)); toast(t('Unblocked')); load(); }, 'small');
    const block = site => dialog(t('Block {0} for {1}', label({ name: site }), named(chosen)), [['minutes', t('Block for'), 'select', [['30', t('30 minutes')], ['60', t('1 hour')], ['120', t('{0} hours', 2)], ['240', t('{0} hours', 4)], ['-1', t('The rest of today')], ['0', t('Until unblocked')]], t('It opens by itself when the time is up.')], ['days', t('Days'), 'checks', dayNames()], ['from', t('From'), 'text', '08:00'], ['to', t('Until'), 'text', '17:00', t('Earlier than From means it runs past midnight. The same as From means all day.') + ' ' + t('A device behind a VPN is not held by this. Sites that share an address may be caught together.')]],
      { minutes: '60', days: dayNames().map(([d]) => d), from: '00:00', to: '00:00' },
      async v => { await api('POST', 'activity/block', { mac: chosen.key, site, minutes: +v.minutes, days: v.days.map(Number), from: v.from, to: v.to }); load(); });
    // Everything known of one site before anything is done about it: blocking
    // is offered only here, under what would be cut off.
    const closer = s => {
      const d = h('dialog', {}, h('h3', {}, `${named(chosen)} · ${label(s)}`),
        h('p', {}, `${t('Download')}: ${bytes(s.down || 0)} · ${t('Upload')}: ${bytes(s.up || 0)}`),
        h('p', { class: 'dim' }, `${t('Time of use')}: ${time(s.minutes)} · ${t('Visits')}: ${(s.visits || 0).toLocaleString(locale)}` + (s.first ? ` · ${t('First')}: ${clock(s.first)} · ${t('Last')}: ${clock(s.last)}` : '')),
        s.addresses?.length ? h('div', { class: 'hosts all' }, s.addresses.map(hostRow)) : null,
        h('div', { class: 'row' }, s.name[0] === '(' || blockOf(s.name) ? null : btn(t('Block…'), () => { d.close(); block(s.name); }, 'danger'), btn(t('Close'), () => d.close())));
      d.addEventListener('close', () => d.remove());
      document.body.append(d);
      d.showModal();
    };
    const time = m => !m ? '—' : m < 60 ? t('{0} min', m) : t('{0} h {1} min', Math.floor(m / 60), m % 60);
    // The hours of the day as bars; one tapped tells what was used in it.
    const hourly = () => {
      if (!chosen?.hours?.length) return null;
      const by = new Map(chosen.hours.map(x => [x.hour, x])), most = Math.max(...chosen.hours.map(x => x.bytes)), out = h('div', { class: 'hourinfo dim' }, t('Tap a bar to see what was used then.'));
      const show = x => out.replaceChildren(h('b', {}, `${x.hour}:00–${x.hour + 1}:00 · ${bytes(x.bytes)}`), ...x.sites.map(p => h('div', { class: 'row between' }, brand(p.name, label(p)), h('span', {}, bytes(p.bytes)))));
      return h('div', { class: 'site' }, h('div', { class: 'hours' }, Array.from({ length: 24 }, (_, n) => {
        const x = by.get(n), bar = h('span', {});
        bar.style.height = x ? Math.max(4, 100 * x.bytes / most) + '%' : '0';
        return h('button', { type: 'button', title: `${n}:00 · ${bytes(x?.bytes || 0)}`, 'aria-label': `${n}:00 · ${bytes(x?.bytes || 0)}`, onclick: () => x && show(x) }, bar);
      })), h('div', { class: 'row between dim' }, ['0h', '6h', '12h', '18h', '24h'].map(x => h('small', {}, x))), out);
    };
    box.replaceChildren(...[
      r.enabled ? null : h('p', {}, badge('warn', t('Off'))),
      h('section', { class: 'panel striped sitelist' }, h('div', { class: 'row between' }, h('h3', {}, t('Devices')), find), h('div', { class: 'scrollbox' }, table([t('Device'), t('Download'), t('Upload'), t('Visits'), t('Most used')], r.devices.map(d => h('tr', { 'data-find': [d.name, d.vendor, d.ip, d.key, ...d.sites.map(s => s.name)].join(' ').toLowerCase() },
        td([h('button', { type: 'button', class: 'small', onclick: () => { sitesOf = d.key; sitesAllApps = false; load().then(() => box.querySelector('.detail')?.scrollIntoView({ behavior: 'smooth', block: 'start' })); } }, named(d)), h('div', { class: 'dim mono' }, d.ip || d.key)]),
        td(bytes(d.down)), td(bytes(d.up)), td(d.sites.reduce((n, s) => n + (s.visits || 0), 0).toLocaleString(locale)), td([h('span', { class: 'brands' }, d.sites.filter(s => s.name !== '(unknown)').slice(0, 4).map(s => brand(s.name, label(s)))), d.unnamed?.length && d.sites.every(x => x.name[0] === '(') ? h('div', { class: 'dim mono unnamed' }, d.unnamed[0]) : d.sites.every(x => x.name[0] === '(') ? h('span', { class: 'dim' }, t('Not identified')) : null]))), t('Nothing has been counted yet.'))), phone && r.devices.length > 25 ? h('div', { class: 'row end' },
        sitesShown > 25 ? btn(t('Show less'), () => { sitesShown = 25; load(); }, 'small') : null,
        sitesShown < r.devices.length ? btn(t('Show more ({0} left)', r.devices.length - sitesShown), () => { sitesShown += 50; load(); }, 'small') : null) : null),
      chosen ? h('section', { class: 'panel striped detail' }, h('h3', {}, named(chosen)), hourly(), chosen.sites.slice(0, sitesAllApps ? undefined : 10).map(s => h('div', { class: 'site' },
        h('div', { class: 'top' }, markOf(s.name) ? brand(s.name, label(s)) : null,
          h('div', { class: 'what' }, h('b', { title: label(s) }, label(s)),
            h('small', { class: 'dim' }, [`${t('Time of use')}: ${time(s.minutes)}`, `${t('Visits')}: ${(s.visits || 0).toLocaleString(locale)}`, `↓ ${bytes(s.down || 0)} ↑ ${bytes(s.up || 0)}`, s.first ? `${clock(s.first)} → ${clock(s.last)}` : ''].filter(Boolean).join(' · '))),
          h('b', { class: 'size' }, bytes(total(s))), btn(t('Details'), () => closer(s), 'small')),
        h('div', { class: 'meter', style: `width:${Math.max(1, 100 * total(s) / top)}%` }),
        blockOf(s.name) ? h('div', { class: 'row' }, badge('block', t('Blocked') + ': ' + when(blockOf(s.name)) + ends(blockOf(s.name))), lift(blockOf(s.name))) : null)), chosen.sites.length > 10 ? more(sitesAllApps, chosen.sites.length, v => { sitesAllApps = v; }) : null) : null].filter(Boolean));
    sift();
  }, e => { box.textContent = e.message; });
  load();
  return [head(t('Monitoring'), null, btn(t('Refresh'), load)), main, periods, box];
}

// Traffic graph: the speed of one interface now, and who is using it.
let trafficOf = '', trafficFilter = 'local', trafficSort = 'down', trafficShow = 'name', trafficTimer;
const trafficPast = {}; // by interface: the last five minutes of this page
function trafficPage() {
  const c = S.config, cards = c.interfaces.filter(i => !i.disabled);
  if (!cards.some(i => i.id === trafficOf)) trafficOf = (cards.find(i => i.type === 'lan') || cards[0])?.id;
  const pick = (label, value, options, set) => { const s = h('select', {}, options.map(([v, n]) => h('option', { value: v }, n))); s.value = value; s.onchange = () => { set(s.value); drawPage(); }; return h('label', {}, h('span', {}, label), s); };
  const graph = h('section', { class: 'panel' }, t('Loading…')), hosts = h('section', { class: 'panel' });
  let before, hover; // hover: where the pointer is, 0 to 1 across the graph
  const draw = () => {
    const past = trafficPast[trafficOf] || [], top = Math.max(1000, ...past.flatMap(p => [p.rx, p.tx])), W = 600, H = 160, now = Date.now();
    const rx = smooth(past.map(p => [W * (1 - (now - p.t) / 300000), H - 2 - (H - 6) * p.rx / top, p.t]), 15000, H - 1);
    const tx = smooth(past.map(p => [W * (1 - (now - p.t) / 300000), H - 2 - (H - 6) * p.tx / top, p.t]), 15000, H - 1);
    // The point under the pointer, else the newest. Redrawing keeps it.
    const near = () => { const want = now - 300000 * (1 - hover); return past.reduce((x, y) => Math.abs(y.t - want) < Math.abs(x.t - want) ? y : x, past[0]); };
    const down = h('span', {}), up = h('span', {}), at = h('small', { class: 'dim' }), mark = svg('line', { x1: -9, x2: -9, y1: 0, y2: H });
    const show = () => {
      const p = (hover !== undefined && past.length ? near() : past.at(-1)) || { rx: 0, tx: 0 };
      down.textContent = `${t('Received')} ${bits(p.rx)}`; up.textContent = `${t('Sent')} ${bits(p.tx)}`;
      at.textContent = hover !== undefined && p.t ? new Date(p.t).toLocaleTimeString(locale) : t('now');
      const x = hover !== undefined && p.t ? W * (1 - (now - p.t) / 300000) : -9;
      mark.setAttribute('x1', x); mark.setAttribute('x2', x);
    };
    const plot = svg('svg', { class: 'graph two', viewBox: `0 0 ${W} ${H}`, preserveAspectRatio: 'none', role: 'img', 'aria-label': t('Traffic graph') }, fades(), svg('line', { x1: 0, x2: W, y1: H - 1, y2: H - 1 }), svg('path', { class: 'wash', fill: 'url(#fade-up)', d: tx.area }), svg('path', { class: 'wash', fill: 'url(#fade-down)', d: rx.area }), svg('path', { class: 'up', d: tx.line }), svg('path', { class: 'down', d: rx.line }), mark);
    plot.addEventListener('pointermove', e => { hover = e.offsetX / plot.clientWidth; show(); });
    plot.addEventListener('pointerleave', e => { if (e.target.isConnected) { hover = undefined; show(); } });
    show();
    graph.replaceChildren(h('div', { class: 'row between' }, h('h3', {}, ifName(trafficOf)), h('div', { class: 'legend' }, h('span', { class: 'key' }, h('i', { class: 'down' }), down), h('span', { class: 'key' }, h('i', { class: 'up' }), up), at)),
      h('small', { class: 'dim' }, t('top of the graph: {0}', bits(top))), plot);
  };
  const step = async () => {
    if (page !== 'traffic' || !graph.isConnected && before) return clearInterval(trafficTimer);
    try {
      const s = (await api('GET', 'state', undefined, true)).status.interfaces.find(i => i.id === trafficOf), at = Date.now();
      if (s && before && at > before.t) {
        const past = trafficPast[trafficOf] ||= [];
        past.push({ t: at, rx: Math.max(0, s.rx_bytes - before.rx) * 1000 / (at - before.t), tx: Math.max(0, s.tx_bytes - before.tx) * 1000 / (at - before.t) });
        while (past.length && at - past[0].t > 300000) past.shift();
      }
      if (s) before = { t: at, rx: s.rx_bytes, tx: s.tx_bytes };
      draw();
      const l = await api('GET', `traffic?interface=${trafficOf}&filter=${trafficFilter}`, undefined, true);
      l.sort((a, b) => b[trafficSort] - a[trafficSort]);
      hosts.replaceChildren(h('h3', {}, t('Who is using it')), table([t('Machine or address'), t('Download'), t('Upload')], l.map(x => h('tr', {}, td(trafficShow === 'name' && x.name ? [x.name, h('div', { class: 'dim mono' }, x.ip)] : h('span', { class: 'mono' }, x.ip)), td(bits(x.down), 'num'), td(bits(x.up), 'num'))), t('Nothing is being sent right now.')));
    } catch (e) { graph.textContent = e.message; }
  };
  clearInterval(trafficTimer);
  trafficTimer = setInterval(step, 2000);
  step();
  return [head(t('Traffic graph')), h('section', { class: 'panel' }, h('div', { class: 'ask' },
    pick(t('Interface'), trafficOf, cards.map(i => [i.id, i.name]), v => { trafficOf = v; }),
    pick(t('Addresses'), trafficFilter, [['local', t('Machines on this side')], ['remote', t('Addresses on the other side')]], v => { trafficFilter = v; }),
    pick(t('Sort by'), trafficSort, [['down', t('Download')], ['up', t('Upload')]], v => { trafficSort = v; }),
    pick(t('Show'), trafficShow, [['name', t('Names')], ['ip', t('IP address')]], v => { trafficShow = v; }))), h('div', { class: 'split' }, graph, hosts)];
}
// Device traffic: how much every device used of the Internet, by day.
let usagePeriod = 'today', usageOf = '', usageName = '', usageFind = '';
function usagePage() {
  const chart = h('section', { class: 'panel' }, t('Loading…')), list = h('section', { class: 'panel' });
  const size = n => bytes(n);
  const named = r => r.key === 'others' ? t('Other devices') : r.name || (r.key.split(':').length === 6 ? t('No name') : r.key);
  // The addresses in use now, one family to a line.
  const addresses = x => [['IPv4', x.v4], ['IPv6', x.v6]].filter(([, a]) => a).map(([f, a]) => h('div', { class: 'dim' }, f + ': ', h('span', { class: 'mono' }, a)));
  const draw = hist => {
    const days = hist.days, W = 620, H = 160, slot = W / days.length, top = Math.max(1, ...days.flatMap(d => [d.up, d.down]));
    const at = h('small', { class: 'dim' }, t('Point at a day for its figures.'));
    const say = d => `${d.date}: ${t('Download')} ${size(d.down)}, ${t('Upload')} ${size(d.up)}`;
    const plot = svg('svg', { class: 'graph two bars', viewBox: `0 0 ${W} ${H}`, preserveAspectRatio: 'none', role: 'img', 'aria-label': t('Traffic of the last 31 days') }, svg('line', { x1: 0, x2: W, y1: H - 1, y2: H - 1 }),
      ...days.map((d, i) => {
        const bar = (v, x, cls) => v ? svg('rect', { class: cls, x: (i * slot + x).toFixed(1), width: (slot / 2 - 2).toFixed(1), y: (H - 1 - Math.max(2, (H - 6) * v / top)).toFixed(1), height: Math.max(2, (H - 6) * v / top).toFixed(1) }) : null;
        const g = svg('g', {}, svg('rect', { class: 'hit', x: (i * slot).toFixed(1), y: 0, width: slot.toFixed(1), height: H }), ...[bar(d.down, 1, 'down'), bar(d.up, slot / 2, 'up')].filter(Boolean));
        g.addEventListener('pointerenter', () => { at.textContent = say(d); });
        g.addEventListener('pointerdown', () => { at.textContent = say(d); });
        return g;
      }));
    const months = hist.months.filter(m => m.up || m.down).reverse();
    chart.replaceChildren(h('div', { class: 'row between' }, h('h3', {}, usageOf ? usageName : t('All devices')), h('div', { class: 'legend' }, h('span', { class: 'key' }, h('i', { class: 'down' }), t('Download')), h('span', { class: 'key' }, h('i', { class: 'up' }), t('Upload')), usageOf ? btn(t('All devices'), () => { usageOf = ''; load(); }) : null)),
      h('small', { class: 'dim' }, t('top of the graph: {0}', size(top))), plot, h('div', { class: 'row between ends' }, h('small', { class: 'dim' }, days[0].date), at, h('small', { class: 'dim' }, days.at(-1).date)),
      table([t('Month'), t('Download'), t('Upload'), t('Total')], months.map(m => h('tr', {}, td(m.date, 'mono'), td(size(m.down), 'num'), td(size(m.up), 'num'), td(size(m.up + m.down), 'num'))), t('Nothing has been counted yet.')));
  };
  const load = () => Promise.all([api('GET', 'usage?period=' + usagePeriod), api('GET', 'usage?device=' + encodeURIComponent(usageOf))]).then(([r, hist]) => {
    draw(hist);
    const all = r.rows.reduce((a, x) => ({ up: a.up + x.up, down: a.down + x.down }), { up: 0, down: 0 });
    // Hundreds of devices: they scroll in a box of their own, and can be searched.
    const rows = r.rows.map(x => {
      const open = h('button', { type: 'button', class: 'link' }, named(x));
      open.onclick = () => { usageOf = x.key; usageName = named(x); load().then(() => chart.scrollIntoView({ behavior: 'smooth' })); };
      const tr = h('tr', {}, td(h('div', {}, open, x.key.split(':').length === 6 ? h('div', { class: 'dim' }, 'MAC: ', h('span', { class: 'mono' }, x.key)) : null, addresses(x))), td(size(x.down), 'num'), td(size(x.up), 'num'), td(size(x.up + x.down), 'num'));
      tr.dataset.find = [named(x), x.key, ...x.ips].join(' ').toLowerCase();
      return tr;
    });
    const count = h('small', { class: 'dim' });
    const sift = () => {
      usageFind = find.value;
      const q = usageFind.trim().toLowerCase();
      for (const tr of rows) tr.hidden = !tr.dataset.find.includes(q);
      count.textContent = t('{0} of {1} devices', rows.filter(tr => !tr.hidden).length, rows.length);
    };
    const find = h('input', { type: 'search', value: usageFind, placeholder: t('Name, IP or MAC address'), 'aria-label': t('Find a device'), oninput: () => sift() });
    list.replaceChildren(h('div', { class: 'row between' }, h('h3', {}, t('Devices')), h('div', { class: 'row' }, count, find)),
      h('p', { class: 'dim' }, `${r.from === r.to ? r.from : r.from + ' – ' + r.to}: ${t('Download')} ${size(all.down)}, ${t('Upload')} ${size(all.up)}`),
      h('div', { class: 'scrollbox' }, table([t('Device'), t('Download'), t('Upload'), t('Total')], rows, t('Nothing has been counted yet.'))));
    sift();
  }, e => { chart.textContent = e.message; });
  load();
  const wipe = () => confirm(t('Delete all traffic counted for every device?')) && act(async () => { await api('DELETE', 'usage'); usageOf = ''; await load(); });
  return [head(t('Device traffic'), t('What went to and from the Internet. Counted every minute.'), btn(t('Refresh'), load), S.user.admin ? btn(t('Clear'), wipe) : null),
    tabBar([['today', t('Today')], ['yesterday', t('Yesterday')], ['week', t('7 days')], ['30days', t('30 days')], ['month', t('This month')], ['lastmonth', t('Last month')]], usagePeriod, k => { usagePeriod = k; usageOf = ''; drawPage(); }), list, chart];
}

// Virtual IP: more addresses on an interface, for example several public ones.
function vipPage() {
  const c = S.config, list = c.virtual_ips || [], can = c.interfaces.filter(i => ['static', 'dhcp'].includes(i.mode) && !i.disabled), ifName = id => c.interfaces.find(i => i.id === id)?.name || id;
  const form = (n, v) => dialog(n < 0 ? t('Add a virtual IP') : t('Edit the virtual IP'), [['interface', t('Interface'), 'select', can.map(i => [i.id, i.name]), t('The port that gets the extra address, usually WAN.')], ['address', t('Address and network size'), 'text', '203.0.113.10/32', t('An address your provider gave you, or a free one of this network. /32 for a single address.')], ['note', t('Description'), 'text', '']],
    { interface: can[0]?.id, ...v }, x => edit(cfg => { cfg.virtual_ips ||= []; if (n < 0) cfg.virtual_ips.push(x); else cfg.virtual_ips[n] = x; }));
  return [head('Virtual IP', t('More addresses on an interface. A port forward can be given to one of them.'), btn(t('Add'), () => form(-1, {}), 'primary')),
    h('section', { class: 'panel' }, table([t('Address'), t('Interface'), t('Description'), ''], list.map((v, n) => h('tr', {}, td(v.address, 'mono'), td(ifName(v.interface)), td(v.note || ''),
      td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => form(n, v)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', v.address)) && act(() => edit(cfg => { cfg.virtual_ips.splice(n, 1); })))))))
      , t('No virtual IPs.')))];
}

// A service that is not installed is only fetched once the admin switches it on.
// ensureNeeded installs what the draft switches on. The pages ask when something
// is switched on there; a draft of the assistant, of a backup or of an import
// did not come that way.
async function ensureNeeded(c) {
  const on = list => (list || []).some(x => !x.disabled);
  for (const [wanted, service, what] of [
    [c.upnp?.igd || c.upnp?.pcp, 'upnp', 'miniupnpd'], [c.dns?.recursive, 'recursive', 'unbound'], [c.ups?.enabled, 'ups', 'NUT'],
    [c.snmp?.enabled, 'snmp', 'snmpd'], [c.igmp?.enabled, 'igmp', 'igmpproxy'], [c.openvpn?.enabled || on(c.openvpn_clients), 'openvpn', 'openvpn'],
    [c.ipsec?.mobile?.enabled || on(c.ipsec?.tunnels), 'ipsec', 'IPsec'], [c.ha?.enabled, 'ha', 'keepalived'],
    [c.offbox?.enabled && ['ftp', 'smb', 'cloud'].includes(c.offbox.kind), 'rclone', 'rclone']]) {
    if (wanted) await ensureInstalled(service, what);
  }
  if (on(c.wireless) && !(await api('GET', 'wifi')).ready) {
    if (!S.user.admin) throw new Error(t('An administrator has to install {0} first.', 'hostapd'));
    if (!confirm(t('{0} is not installed yet. Download and install it from Ubuntu now? This needs the Internet and takes about a minute.', 'hostapd'))) throw new Error(t('Nothing was changed.'));
    toast(t('Installing…'));
    await api('POST', 'wifi/install');
  }
}

async function ensureInstalled(service, what) {
  if ((await api('GET', 'packages'))[service]) return;
  if (!S.user.admin) throw new Error(t('An administrator has to install {0} first.', what));
  if (!confirm(t('{0} is not installed yet. Download and install it from Ubuntu now? This needs the Internet and takes about a minute.', what))) throw new Error(t('Nothing was changed.'));
  toast(t('Installing…'));
  await api('POST', 'packages/' + service);
  toast(t('Installed'));
}

function snmpPage() {
  const c = S.config, m = c.snmp || {}, cards = c.interfaces.filter(i => i.type !== 'wan' && !i.disabled), secret = id => saved('snmp:' + id) ? kept : '';
  const form = settingsForm([['main', 'SNMP', [
    ['enabled', 'SNMP', 'check', t('Enable'), t('Monitoring software, such as Zabbix, PRTG or LibreNMS, reads the load, memory, disk and traffic of this machine. It cannot change anything.')],
    ['version', t('Version'), 'select', [['', t('Version 3 (recommended)')], ['2c', 'Version 2c']], t('Version 3 signs in with a name and password and encrypts. Version 2c is for software that cannot do that: its word travels unencrypted.')],
    ['user', t('User name'), 'text', 'monitor'],
    ['password', t('Password'), 'password', secret('password'), t('At least 8 characters. Authentication: SHA-256.')],
    ['privacy', t('Encryption password'), 'password', secret('privacy'), t('At least 8 characters. Encryption: AES. Enter both passwords in the monitoring software.')],
    ['community', t('Community'), 'password', secret('community'), t('A word the monitoring software has to know, not public or private.')],
    ['interfaces', t('Answer in these networks'), 'checks', cards.map(i => [i.id, i.name]), t('Where the monitoring software is. It never answers on WAN.')],
    ['location', t('Location'), 'text', '', t('Shown by the monitoring software, for example: server room, 2nd floor.')],
    ['contact', t('Contact'), 'text', '', t('Who looks after this machine.')],
  ]]], { ...m, version: m.version || '', password: '', privacy: '', community: '', interfaces: m.interfaces || cards.filter(i => i.type === 'lan').slice(0, 1).map(i => i.id) },
  async v => {
    if (v.enabled) await ensureInstalled('snmp', 'snmpd');
    await edit(x => { x.snmp = { ...v, user: v.user.trim(), location: v.location.trim(), contact: v.contact.trim() }; });
  }, (k, v) => k === 'main' || k === 'enabled' || v.enabled && (k === 'community' ? v.version === '2c' : !['user', 'password', 'privacy'].includes(k) || v.version !== '2c'), t('Saved to the draft'));
  return [head('SNMP', null), form];
}

function upnpPage() {
  const c = S.config, u = c.upnp || {}, lans = c.interfaces.filter(i => i.type === 'lan' && !i.disabled);
  const form = settingsForm([['main', 'UPnP IGD & PCP', [
    ['igd', 'UPnP IGD', 'check', t('Enable'), t('Games and programs open the ports they need by themselves. Any program on the network can do so: leave it off if you do not need it.')],
    ['pcp', 'NAT-PMP / PCP', 'check', t('Enable'), t('The same, as Apple devices and newer programs ask for it.')],
    ['wan', 'WAN', 'select', [['', t('The first WAN')], ...wansOf(c).map(w => [w.id, w.name])]],
    ['interfaces', t('For the machines of'), 'checks', lans.map(i => [i.id, i.name])],
  ]], ['access', t('Who may open what'), [
    ['default_deny', t('Only what a rule allows'), 'check', t('Refuse everything else')],
    ['rules', t('Rules'), 'lines', null, t('One a line, the first that fits decides: allow or deny, outside ports, address, inside ports. Example: {0}', 'allow 1024-65535 192.168.1.0/24 1024-65535')],
    ['others', t('For other machines'), 'check', t('A machine may open ports for another one'), t('Some old programs need this. Off is safer.')],
  ]]], { wan: '', ...u, interfaces: u.interfaces || lans.slice(0, 1).map(i => i.id) },
  async v => {
    if (v.igd || v.pcp) await ensureInstalled('upnp', 'miniupnpd');
    await edit(x => { x.upnp = v.igd || v.pcp ? v : undefined; });
  }, (k, v) => k === 'main' || k === 'igd' || k === 'pcp' || v.igd || v.pcp, t('Saved to the draft'));
  return [head('UPnP IGD & PCP', null), form];
}

function upnpStatusPage() {
  const box = h('section', { class: 'panel' }, t('Loading…'));
  const load = () => api('GET', 'upnp').then(s => {
    const state = !S.config.upnp ? badge('warn', t('Turned off')) : !s.installed ? badge('block', t('Not installed')) : s.running ? badge('pass', t('Running')) : badge('block', t('Not running'));
    box.replaceChildren(h('p', {}, state), table([t('Protocol'), t('Outside port'), t('Machine or address'), t('Inside port'), t('Program'), t('Until')],
      s.mappings.map(m => h('tr', {}, td(m.proto), td(m.port, 'num'), td(m.ip, 'mono'), td(m.in_port, 'num'), td(m.program), td(m.until ? when(m.until * 1000) : t('Until restart')))), t('No port is open for any program.')));
  }, e => { box.textContent = e.message; });
  load();
  return [head('UPnP IGD & PCP', null, btn(t('Refresh'), load), btn(t('Close all'), () => confirm(t('Close every port that programs have opened?')) && act(() => api('POST', 'upnp/clear'), t('Done')).then(load))), box];
}

function upsPage() {
  const c = S.config, u = c.ups || {};
  const drivers = [['usbhid-ups', t('usbhid-ups: most UPSes, such as APC, CyberPower, Eaton')], ['blazer_usb', t('blazer_usb: many low-priced UPSes')], ['nutdrv_qx', 'nutdrv_qx'], ['bcmxcp_usb', 'bcmxcp_usb'], ['tripplite_usb', 'tripplite_usb'], ['richcomm_usb', 'richcomm_usb'], ['riello_usb', 'riello_usb']];
  const form = settingsForm([['main', 'UPS', [
    ['enabled', 'UPS', 'check', t('Enable'), t('Watches a battery backup with NUT and shuts this machine down before the battery is empty.')],
    ['source', t('Connected'), 'select', [['usb', t('By USB cable to this machine')], ['network', t('To another computer that runs a NUT server')]]],
    ['driver', t('Driver'), 'select', drivers],
    ['server', t('NUT server'), 'text', '192.168.1.10'], ['name', t('Name of the UPS on it'), 'text', 'ups'],
    ['percent', t('Shut down at battery, percent'), 'text', '0', t('0: only when the UPS itself reports a low battery, which always counts.')],
    ['minutes', t('Shut down after minutes on battery'), 'text', '0', t('0: no limit by time.')],
  ]]], { ...u, source: u.source || 'usb', driver: u.driver || 'usbhid-ups', percent: String(u.percent || 0), minutes: String(u.minutes || 0) },
  async v => {
    const n = x => { const y = x.trim() || '0'; if (!/^\d+$/.test(y)) throw new Error(t('{0} must be a number.', x)); return +y; };
    if (v.enabled) await ensureInstalled('ups', 'NUT');
    await edit(x => { x.ups = v.enabled ? { ...v, percent: n(v.percent), minutes: n(v.minutes) } : undefined; });
  }, (k, v) => k === 'main' || k === 'enabled' || v.enabled && (k === 'driver' ? v.source === 'usb' : k === 'server' || k === 'name' ? v.source === 'network' : true), t('Saved to the draft'));
  const state = h('section', { class: 'panel' });
  const load = () => api('GET', 'ups').then(s => {
    const f = s.status.flags || [], num = (x, unit) => x < 0 ? '-' : x + unit;
    state.replaceChildren(h('h3', {}, t('Status')), h('p', {}, !S.config.ups ? badge('warn', t('Turned off')) : !s.installed ? badge('block', t('Not installed')) : !s.known ? badge('block', t('No answer from the UPS'))
      : f.includes('OB') ? badge('warn', t('On battery for {0} seconds', s.on_battery_seconds)) : badge('pass', t('On mains power'))),
      s.known ? h('dl', { class: 'facts' }, [[t('Model'), s.status.model || '-'], [t('Battery'), num(s.status.charge, ' %')], [t('Time left'), s.status.runtime < 0 ? '-' : t('{0} minutes', Math.round(s.status.runtime / 60))], [t('Load'), num(s.status.load, ' %')]].flatMap(([k, v]) => [h('dt', {}, k), h('dd', {}, v)])) : '',
      h('p', { class: 'dim' }, t('So that the machine starts again when power returns, set its BIOS to "power on after power loss".')));
  }, e => { state.textContent = e.message; });
  load();
  return [head('UPS', null, btn(t('Refresh'), load)), form, state];
}

function igmpPage() {
  const c = S.config, m = c.igmp || {}, cards = c.interfaces.filter(i => !i.disabled), lans = cards.filter(i => i.type === 'lan');
  const form = settingsForm([['main', 'IGMP Proxy', [
    ['enabled', 'IGMP Proxy', 'check', t('Enable'), t('Passes multicast, for example the IPTV of your provider, from WAN to your networks.')],
    ['upstream', t('Streams come in on'), 'select', cards.map(i => [i.id, i.name])],
    ['downstream', t('Send them to'), 'checks', lans.map(i => [i.id, i.name])],
    ['sources', t('Networks of the source'), 'lines', null, t('One a line, such as {0}. Needed when the streams are sent from another network than that of the interface; your provider can tell you.', '10.0.0.0/8')],
  ]]], { ...m, upstream: m.upstream || wansOf(c)[0]?.id, downstream: m.downstream || lans.slice(0, 1).map(i => i.id) },
  async v => {
    if (v.enabled) await ensureInstalled('igmp', 'igmpproxy');
    await edit(x => { x.igmp = v.enabled ? v : undefined; });
  }, (k, v) => k === 'main' || k === 'enabled' || v.enabled, t('Saved to the draft'));
  const state = h('section', { class: 'panel' });
  const load = () => api('GET', 'igmp').then(s => {
    state.replaceChildren(h('h3', {}, t('Status')), h('p', {}, !S.config.igmp ? badge('warn', t('Turned off')) : !s.installed ? badge('block', t('Not installed')) : s.running ? badge('pass', t('Running')) : badge('block', t('Not running'))),
      table([t('Multicast group'), t('Source'), t('Packets'), t('Data')], s.streams.map(x => h('tr', {}, td(x.group, 'mono'), td(x.source, 'mono'), td(x.packets.toLocaleString(locale), 'num'), td(bytes(x.bytes), 'num'))), t('No stream is being passed on.')));
  }, e => { state.textContent = e.message; });
  load();
  return [head('IGMP Proxy', null, btn(t('Refresh'), load)), form, state];
}

// Cron: commands run at set times, as root.
function cronPage() {
  const list = S.config.cron || [], box = h('section', { class: 'panel' });
  const often = { '* * * * *': t('Every minute'), '@hourly': t('Every hour'), '@daily': t('Every day at midnight'), '@weekly': t('Every week, Sunday at midnight'), '@monthly': t('Every month, on the 1st') };
  const form = (n, j) => dialog(n < 0 ? t('Add a task') : t('Edit the task'), [['name', t('Name'), 'text', ''],
    ['when', t('When'), 'text', '30 2 * * *', t('Minute, hour, day, month, weekday, as in crontab. {0} is 2:30 every night, {1} every 5 minutes. {2}, {3}, {4} and {5} work too.', '30 2 * * *', '*/5 * * * *', '@hourly', '@daily', '@weekly', '@monthly')],
    ['command', t('Command'), 'text', '', t('It runs as root, with all rights on this machine.')], ['on', t('Enable'), 'check']],
    { when: '@daily', ...j, on: !j.disabled }, v => edit(x => { const e = { id: j.id || 'c' + Date.now().toString(36).slice(-8), name: v.name, when: v.when.trim(), command: v.command, disabled: !v.on }; x.cron ||= []; if (n < 0) x.cron.push(e); else x.cron[n] = e; }));
  const draw = runs => box.replaceChildren(table([t('Name'), t('When'), t('Command'), t('Last run'), ''], list.map((j, n) => {
    const r = runs[j.id];
    const last = !r ? t('Not run yet') : [badge(r.running ? 'warn' : r.ok ? 'pass' : 'block', r.running ? t('Running') : r.ok ? t('Succeeded') : t('Failed')), ' ', when(r.start * 1000), r.output ? h('details', {}, h('summary', {}, t('Output')), h('pre', { class: 'output' }, r.output)) : null];
    return h('tr', { class: j.disabled ? 'off' : '' }, td(j.name || ''), td(often[j.when] || j.when, often[j.when] ? '' : 'mono'), td(j.command, 'mono'), td(last),
      td(h('span', { class: 'row tools' }, S.user.admin ? btn(t('Run now'), () => act(() => api('POST', `cron/${j.id}/run`), t('Started')).then(() => setTimeout(load, 1500)), 'small') : null,
        tool('edit', t('Edit'), () => form(n, j)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', j.name || j.command)) && act(() => edit(x => { x.cron.splice(n, 1); }))))));
  }), t('No tasks.')));
  const load = () => S.user.admin ? api('GET', 'cron').then(draw, () => draw({})) : draw({});
  draw({});
  load();
  return [head('Cron', null, btn(t('Refresh'), load), S.user.admin ? btn(t('Add'), () => form(-1, {}), 'primary') : null), box];
}

// Notifications: where AiSense says what goes wrong.
function notifyTab() {
  const c = S.config, n = c.notify || {}, e = n.email || {}, tg = n.telegram || {}, wh = n.webhook || {};
  const kinds = [['internet', t('Internet: a WAN goes down, comes back or keeps failing, its address changes; encrypted DNS stops working')], ['services', t('A service stops or runs again: DHCP and DNS, PPPoE, Wi-Fi, IPsec and OpenVPN, SSH, admin page, time, SNMP, UPnP, IGMP, UPS')], ['resources', t('This machine: disk, memory or connection table almost full, processor very hot, drive failing, Ubuntu needs a restart')], ['security', t('Security: attacks and password guessing blocked, a device cut off, a device sending unusually much, an SSH key not managed by AiSense')], ['devices', t('An unknown device on an internal network, not the guest network')], ['system', t('AiSense: a new version, a restart, things it repaired, a certificate or a backup that failed')], ['power', t('UPS: power failed or back, shutting down')]];
  const span = m => ({ 1: t('1 minute'), 5: t('5 minutes'), 15: t('15 minutes'), 30: t('30 minutes'), 60: t('1 hour'), 360: t('6 hours'), 1440: t('1 day') })[m] || t('{0} minutes', m);
  const often = (l, v, name, none) => [...[...new Set(v > 0 ? [...l, v] : l)].sort((a, b) => a - b).map(x => [String(x), name(x)]), ['-1', none]];
  const form = settingsForm([
    ['what', t('What to report'), [
      ['kinds', t('Report'), 'checks', kinds],
      ['language', t('Language of the messages'), 'select', [['vi', 'Ti\u1ebfng Vi\u1ec7t'], ['', 'English']]],
    ]],
    ['often', t('How often'), [
      ['gap', t('At least between two messages'), 'select', often([1, 5, 15, 30, 60], n.gap_minutes || 5, span, t('No limit')), t('The first is sent at once. What happens during the wait goes together in the next one.')],
      ['per_day', t('Messages a day at most'), 'select', often([10, 24, 50, 100], n.per_day || 24, String, t('No limit')), t('When reached, the rest is kept and sent later.')],
      ['remind', t('While an attack goes on'), 'select', often([15, 60, 360, 1440], n.remind_minutes || 60, m => t('Again every {0}', span(m)), t('Only when it starts and ends'))],
    ]],
    ['email', 'E-mail', [
      ['em_on', t('Enable'), 'check', t('Send messages this way')],
      ['em_host', t('Mail server'), 'text', 'smtp.gmail.com'],
      ['em_security', t('Encryption'), 'select', [['', 'STARTTLS (587)'], ['tls', 'TLS (465)'], ['none', t('None (25)')]]],
      ['em_port', t('Port'), 'text', t('Automatic')],
      ['em_user', t('User name'), 'text', 'you@gmail.com'],
      ['em_password', t('Password'), 'password', saved('notify:email') ? kept : '', t('For Gmail use an app password, not the password of your account. It is stored encrypted.')],
      ['em_from', t('Sender'), 'text', t('The user name')],
      ['em_to', t('Send to'), 'rows', { add: t('Add an address'), hint: 'you@example.com' }],
    ]],
    ['telegram', 'Telegram', [
      ['tg_on', t('Enable'), 'check', t('Send messages this way')],
      ['tg_token', t('Token of the bot'), 'password', saved('notify:telegram') ? kept : '', t('Talk to @BotFather in Telegram, create a bot and copy its token here. Then send your bot any message.')],
      ['tg_chat', 'Chat ID', 'text', '123456789', t('The number of your chat; @userinfobot in Telegram tells you yours.')],
    ]],
    ['webhook', 'Webhook (Slack, Discord, …)', [
      ['wh_on', t('Enable'), 'check', t('Send messages this way')],
      ['wh_url', t('Address'), 'password', saved('notify:webhook') ? kept : '', t('The webhook address your chat service gave you. It is stored encrypted.')],
    ]],
  ], { em_on: e.enabled, em_host: e.host, em_security: e.security || '', em_port: e.port || '', em_user: e.user, em_from: e.from, em_to: e.to, tg_on: tg.enabled, tg_chat: tg.chat, wh_on: wh.enabled, kinds: kinds.map(k => k[0]).filter(k => !(n.off || []).includes(k)), language: c.notify ? n.language || '' : lang === 'vi' ? 'vi' : '', gap: String(n.gap_minutes || 5), per_day: String(n.per_day || 24), remind: String(n.remind_minutes || 60) },
  v => edit(x => { x.notify = {
    email: { enabled: v.em_on, host: v.em_host, security: v.em_security, port: +v.em_port || 0, user: v.em_user, password: v.em_password, from: v.em_from, to: v.em_to },
    telegram: { enabled: v.tg_on, token: v.tg_token, chat: v.tg_chat }, webhook: { enabled: v.wh_on, url: v.wh_url },
    language: v.language, gap_minutes: +v.gap, per_day: +v.per_day, remind_minutes: +v.remind, off: kinds.map(k => k[0]).filter(k => !v.kinds.includes(k)) }; }),
  (k, v) => k.startsWith('em_') && k !== 'em_on' ? v.em_on : k.startsWith('tg_') && k !== 'tg_on' ? v.tg_on : k === 'wh_url' ? v.wh_on : true, t('Saved to the draft'));
  // The three ways of sending stand side by side below.
  const trio = h('div', { class: 'trio' });
  const panels = [...form.querySelectorAll(':scope > .settings')];
  trio.append(...panels.slice(2));
  panels[1].after(trio);
  const trouble = h('div', {});
  api('GET', 'notify', undefined, true).then(f => trouble.replaceChildren(...Object.entries(f).map(([k, why]) => notice(`${k}: ${ts(why)}`))), () => {});
  const test = ch => btn(t('Test {0}', ch === 'email' ? 'E-mail' : ch === 'telegram' ? 'Telegram' : 'Webhook'), () => act(() => api('POST', 'notify/test/' + ch), t('Sent. Check that it arrived.')));
  const on = [e.enabled && 'email', tg.enabled && 'telegram', wh.enabled && 'webhook'].filter(Boolean);
  return [trouble, S.user.admin && on.length ? h('p', { class: 'row' }, on.map(test)) : null, form];
}

// S.M.A.R.T.: what the drives say about their own health.
function smartPage() {
  const box = h('div', {}, t('Loading…'));
  const health = d => d.health === 'good' ? badge('pass', t('Healthy')) : d.health === 'failing' ? badge('block', t('Failing')) : d.health === 'watch' ? badge('warn', t('Keep an eye on it')) : badge('', t('Does not say'));
  const load = () => api('GET', 'smart').then(s => {
    box.replaceChildren(s.installed ? '' : h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('The program that reads the health of drives is not installed.')), btn(t('Install it'), () => act(() => ensureInstalled('smart', 'smartmontools')).then(load), 'primary')),
      ...s.disks.map(d => h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, `${d.name} · ${d.model || t('Unknown')}`), s.installed ? health(d) : null),
        h('dl', { class: 'facts' }, [[t('Size'), bytes(d.size)], [t('Serial number'), d.serial], [t('Temperature'), d.temp ? d.temp + ' °C' : ''], [t('Hours switched on'), d.hours ? d.hours.toLocaleString(locale) : ''], [t('Life used'), d.wear ? d.wear + '%' : ''], [t('Last self test'), d.test]].filter(([, v]) => v).map(([k, v]) => h('div', {}, h('dt', {}, k), h('dd', {}, v)))),
        (d.problems || []).map(p => notice(ts(p))), s.installed && d.health ? btn(t('Run a short test'), () => act(() => api('POST', `smart/${d.name}/test`), t('Started. It takes about two minutes; then press Refresh.')), 'small') : null)),
      s.disks.length ? '' : h('section', { class: 'panel' }, t('No drive was found.')));
  }, e => { box.textContent = e.message; });
  load();
  return [head('S.M.A.R.T. Status', null, btn(t('Refresh'), load)), box];
}

// OpenVPN: people outside come in with a file they import once.
// The network offered for a VPN that has none: preferred, or the next one like
// it that no network configured here touches. own is what is stored for it.
function freeNet(own, preferred) {
  if (own) return own;
  const c = S.config, num = a => a.split('.').reduce((n, x) => n * 256 + +x, 0);
  const used = [...(c.interfaces || []).map(i => i.address), ...(c.virtual_ips || []).map(v => v.address), ...(c.routing?.static || []).map(r => r.network),
    ...(c.vpn?.sites || []).flatMap(x => x.networks || []), ...(c.ipsec?.tunnels || []).flatMap(x => [...(x.remote || []), ...(x.local || [])]),
    c.pppoe_server?.address, c.vpn?.address, c.openvpn?.address, c.ipsec?.mobile?.network]
    .map(x => /^(\d+\.\d+\.\d+\.\d+)(?:\/(\d+))?$/.exec(x || '')).filter(m => m && +(m[2] ?? 32) >= 8).map(m => [num(m[1]), +(m[2] ?? 32)]);
  const [ip, bits] = preferred.split('/'), b = ip.split('.');
  for (let n = +b[1]; n < 250; n++) {
    const a = `10.${n}.${b[2]}.${b[3]}`, x = num(a);
    if (!used.some(([u, l]) => { const size = 2 ** (32 - Math.min(l, +bits)); return Math.floor(u / size) === Math.floor(x / size); })) return `${a}/${bits}`;
  }
  return '';
}

// The same for IPv6: the next /64 nothing else has.
function freeNet6(preferred) {
  const c = S.config, used = JSON.stringify([(c.interfaces || []).map(i => i.ipv6?.address), c.vpn?.address6, c.openvpn?.address6, c.ipsec?.mobile?.network6,
    (c.virtual_ips || []).map(v => v.address), (c.routing?.static || []).map(r => r.network), (c.ipsec?.tunnels || []).map(x => x.remote)]).toLowerCase();
  const [, head, n, tail] = /^(.*:)(\d+)(::1\/64)$/.exec(preferred);
  for (let k = +n; ; k++) if (!used.includes(`${head}${k}::`)) return `${head}${k}${tail}`;
}

// A box that hides the rows of a list not matching what is typed, for lists that
// can grow to hundreds. kept remembers the text while the page is drawn anew.
const findKept = {};
function findRows(key, list) {
  const find = h('input', { type: 'search', value: findKept[key] || '', placeholder: t('Name or IP address'), 'aria-label': t('Find') });
  const sift = () => { findKept[key] = find.value; for (const tr of list.querySelectorAll('tbody tr')) tr.hidden = !tr.textContent.toLowerCase().includes(find.value.trim().toLowerCase()); };
  find.oninput = sift;
  queueMicrotask(sift);
  return find;
}

// Who is connected, apart from the settings: those lists get long.
let vpnTab = 'WireGuard';
function vpnStatusPage() {
  const box = h('div', {});
  // One kind at a time: each can have hundreds of people.
  const part = (title, on, running, rows, columns) => ({ title, online: rows.filter(r => r.online).length, draw: () => {
    const list = h('div', { class: 'scrollbox' }, table(columns, rows.map(r => r.tr), t('Nobody yet.')));
    return h('section', { class: 'panel' }, h('div', { class: 'row between' },
      h('p', {}, badge(on && running ? 'pass' : 'warn', !on ? t('Turned off') : running ? t('Running') : t('Not running')), ' ', on ? t('{0} of {1} connected', rows.filter(r => r.online).length, rows.length) : ''),
      findRows('status' + title, list)), list);
  } });
  const show = parts => {
    const now = parts.find(x => x.title === vpnTab) || parts[0];
    box.replaceChildren(tabBar(parts.map(x => [x.title, x.online ? `${x.title} (${x.online})` : x.title]), now.title, x => { vpnTab = x; show(parts); }), now.draw());
  };
  const first = rows => rows.sort((a, b) => b.online - a.online || a.name.localeCompare(b.name));
  const load = () => Promise.all([api('GET', 'vpn', undefined, true), api('GET', 'openvpn', undefined, true), api('GET', 'ipsec', undefined, true)]).then(([wg, ov, ip]) => {
    const c = S.config, peers = c.vpn?.peers || [], users = c.openvpn?.users || [];
    const w = first(peers.map(p => {
      const x = wg.peers.find(y => y.id === p.id), seen = x && !x.handshake.startsWith('0001');
      return { name: p.name, online: !!x?.online, tr: h('tr', { class: p.disabled ? 'off' : '' }, td(h('b', {}, p.name)),
        td(p.disabled ? badge('', t('Off')) : !x ? badge('warn', t('Not applied yet')) : x.online ? badge('pass', t('Connected')) : seen ? t('Last seen {0}', when(x.handshake)) : t('Never connected')),
        td(h('div', {}, p.ip || '', x?.ip6 ? h('div', { class: 'dim' }, x.ip6) : null), 'mono'), td(x?.online ? x.endpoint : '', 'mono'),
        // The device receives what we send.
        td(x ? bytes(x.sent) : '', 'num'), td(x ? bytes(x.received) : '', 'num')) };
    }));
    const o = first(users.map(u => {
      const x = ov.clients.find(y => y.id === u.id || y.id === u.cn);
      return { name: u.name, online: !!x, tr: h('tr', { class: u.disabled ? 'off' : '' }, td(h('b', {}, u.name)),
        td(u.disabled ? badge('', t('Off')) : x ? [badge('pass', t('Connected')), h('div', { class: 'dim' }, t('Since') + ' ' + when(x.since * 1000))] : t('Not connected')),
        td(x?.ip || u.ip || '', 'mono'), td(x?.from || '', 'mono'), td(x ? bytes(x.down) : '', 'num'), td(x ? bytes(x.up) : '', 'num')) };
    }));
    const columns = [t('Name'), t('State'), t('Address in the VPN'), t('Connected from'), t('Received'), t('Sent')];
    // One person can be connected from several devices at once.
    const mobile = c.ipsec?.mobile || {}, sas = ip.sas.filter(x => x.name === 'mobile');
    const i = first((mobile.users || []).map(u => {
      const x = sas.filter(y => y.user === u.name), sum = k => x.reduce((n, y) => n + y[k], 0);
      return { name: u.name, online: !!x.length, tr: h('tr', { class: u.disabled ? 'off' : '' }, td(h('b', {}, u.name)),
        td(u.disabled ? badge('', t('Off')) : x.length ? badge('pass', t('Connected')) : t('Not connected')),
        td(h('div', {}, x.map(y => h('div', {}, y.remote))), 'mono'), td(x.length ? bytes(sum('out')) : '', 'num'), td(x.length ? bytes(sum('in')) : '', 'num')) };
    }));
    show([part('WireGuard', c.vpn?.enabled, wg.running, w, columns), part('OpenVPN', c.openvpn?.enabled, ov.running, o, columns),
      part('IPsec', mobile.enabled, ip.running, i, [t('Name'), t('State'), t('Connected from'), t('Received'), t('Sent')])]);
  }, e => { box.textContent = e.message; });
  load();
  return [head('VPN', t('Who is connected now.'), btn(t('Refresh'), load)), box];
}

// A name typed by a person as part of a file name: Vietnamese letters lose
// their marks instead of being dropped.
const plainName = n => n.normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/\u0111/g, 'd').replace(/\u0110/g, 'D').replace(/[^A-Za-z0-9_]+/g, '-').replace(/^-+|-+$/g, '');

function openvpnPage() {
  const c = S.config, v = c.openvpn || {}, users = v.users || [], state = h('section', { class: 'panel' });
  const save = change => edit(x => { x.openvpn ||= {}; change(x.openvpn); });
  const form = settingsForm([['main', t('Server'), [
    ['enabled', 'OpenVPN', 'check', t('Enable')],
    ['proto', t('Protocol'), 'select', [['', 'UDP'], ['tcp', 'TCP']], t('UDP is faster. TCP gets through some networks that block the rest.')],
    ['port', t('Port'), 'text', '1194'],
    ['host', t('Address people connect to'), 'text', t('Automatic'), t('Leave empty to use your Dynamic DNS name, or the IP of WAN if there is none. No domain of your own is needed: DuckDNS, No-IP and Dynu give a free name (Services, Dynamic DNS), and it keeps working when the provider changes your IP.')],
    ['address', t('Network of the VPN'), 'text', t('Automatic'), t('Chosen for you so that it matches no internal network on AiSense.')],
    ['ipv6', t('IPv6 for devices'), 'select', [['', t('No, IPv4 only')], ['own', t('Own addresses (recommended)')], ['wan', t('Addresses from WAN')]], t('Addresses, open port and rules are made by themselves.')],
    ['host6', t('IPv6 address to connect to'), 'text', t('Empty: the IPv6 address of WAN'), t('Used by users set to connect over IPv6. Empty: the address WAN has now; a name from Dynamic DNS keeps working when the provider changes it.')],
  ]], ['crypto', t('Encryption'), [
    ['cipher', t('Encryption'), 'select', [['', t('Automatic (modern ones)')], ['AES-256-GCM', 'AES-256-GCM'], ['AES-128-GCM', 'AES-128-GCM'], ['CHACHA20-POLY1305', 'CHACHA20-POLY1305'], ['AES-256-CBC', t('AES-256-CBC (old programs)')]]],
    ['digest', t('Hash'), 'select', [['', 'SHA256'], ['SHA384', 'SHA384'], ['SHA512', 'SHA512'], ['SHA1', 'SHA1']]],
    ['tls_min', t('Lowest TLS version'), 'select', [['', 'TLS 1.2'], ['1.3', 'TLS 1.3']]],
    ['rekey', t('New key every (seconds)'), 'text', '3600', t('After changing these, people need their file again.')],
  ]]], { enabled: v.enabled, proto: v.proto || '', port: v.port || '', host: v.host || '', address: freeNet(v.address, '10.78.0.1/24'), ipv6: v.address6 === 'wan' ? 'wan' : v.address6 ? 'own' : '', host6: v.host6 || '', cipher: v.cipher || '', digest: v.digest || '', tls_min: v.tls_min || '', rekey: v.rekey || '' },
  async f => {
    if (f.enabled) await ensureInstalled('openvpn', 'openvpn');
    await save(o => Object.assign(o, { address6: f.ipv6 === 'wan' ? 'wan' : !f.ipv6 ? '' : o.address6 && o.address6 !== 'wan' ? o.address6 : freeNet6('fd10:78::1/64'), host6: f.host6.trim(),
      users: o.users?.map(({ family, via, ...u }) => ({ ...u, ...(f.ipv6 && family ? { family } : {}), ...(via ? { via } : {}) })),
      enabled: f.enabled, proto: f.proto, port: +f.port || 0, host: f.host, address: f.address, cipher: f.cipher, digest: f.digest, tls_min: f.tls_min, rekey: +f.rekey || 0 }));
  }, (k, f) => k === 'main' || k === 'enabled' || f.enabled, t('Saved to the draft'));
  const userForm = (n, u) => dialog(n < 0 ? t('Add a user') : t('Edit the user'), [['name', t('Name'), 'text', t('For example: phone of Lan'), t('One entry for each person or device.')],
    ['access', t('May reach'), 'select', [['home', t('Only the networks here')], ['all', t('The Internet through here as well')]], t('Only the networks here: the device keeps its own Internet. The Internet through here as well: all it does goes through this firewall, safer on public Wi-Fi.')],
    ['admin', t('May open the admin page and SSH'), 'check', undefined, t('Tick only for your own devices: they can then manage this firewall from outside.')],
    ['ask_password', t('Ask for a password too'), 'check', undefined, t('Not ticked: whoever has the file gets in. Ticked: the program also asks for this password and the firewall checks it, so a lost file is not enough. After ticking or unticking, download the file again; a changed password needs no new file.')],
    ['password', t('New password'), 'password', (S.secrets || []).includes('ovpnuser:' + u.id) ? '••••••••' : t('At least 10 characters')],
    ...(v.address6 ? [['family', t('Addresses'), 'select', [['', t('IPv4 and IPv6')], ['ipv4', t('IPv4 only')], ['ipv6', t('IPv6 through the VPN, IPv4 outside it')], ['ipv6only', t('IPv6 only, IPv4 cut off')]], t('After a change connect again.')]] : []),
    ['via', t('Connects over'), 'select', [['', 'IPv4'], ['ipv6', 'IPv6']], t('After a change download the file again.')],
    ['on', t('Enable'), 'check']],
    { access: 'home', family: '', via: '', ...u, password: '', on: !u.disabled }, f => save(o => { const e = { ...u, id: u.id || 'u' + Date.now().toString(36).slice(-8), name: f.name, access: f.access, admin: f.admin, disabled: !f.on };
      if (f.ask_password) { e.ask_password = true; e.password = f.password; } else { delete e.ask_password; delete e.password; }
      if (f.ask_password && !f.password && !(S.secrets || []).includes('ovpnuser:' + u.id)) throw new Error(t('Enter a password of at least 10 characters.'));
      if (f.password && f.password.length < 10) throw new Error(t('Enter a password of at least 10 characters.'));
      if (v.address6) { delete e.family; if (f.family) e.family = f.family; }
      { delete e.via; if (f.via) e.via = f.via; } o.users ||= []; if (n < 0) o.users.push(e); else o.users[n] = e; }));
  const download = u => act(async () => { const f = await api('GET', 'openvpn/users/' + u.id), a = h('a', { href: URL.createObjectURL(new Blob([f.text], { type: 'application/x-openvpn-profile' })), download: (plainName(u.name) || u.id) + '.ovpn' }); document.body.append(a); a.click(); a.remove(); URL.revokeObjectURL(a.href); }, t('Saved. This file holds a key: give it only to this person.'));
  const load = () => api('GET', 'openvpn', undefined, true).then(s => {
    const name = id => users.find(u => u.id === id)?.name || id;
    state.replaceChildren(h('h3', {}, t('Status')), h('p', {}, !v.enabled ? badge('warn', t('Turned off')) : !s.installed ? badge('block', t('Not installed')) : s.running ? badge('pass', t('Running')) : badge('block', t('Not running'))),
      h('p', {}, btn(t('Who is connected'), () => go('vpnstat'))));
    for (const [id, cell] of linkState) { const l = (s.links || []).find(x => x.id === id), own = links.find(x => x.id === id); if (l && !own.disabled) cell.replaceChildren(l.ip ? badge('pass', t('Connected')) : badge('block', t('Not connected')), l.ip ? ' ' + l.ip : ''); }
  }, e => { state.textContent = e.message; });
  const list = h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Users')), h('span', { class: 'row' }, users.length > 5 ? findRows('ovset', { querySelectorAll: q => list.querySelectorAll(q) }) : null, btn(t('Add'), () => userForm(-1, {}), 'primary'))),
    table([t('Name'), t('May reach'), t('Address in the VPN'), ''], users.map((u, n) => h('tr', { class: u.disabled ? 'off' : '' }, td(u.name), td(u.access === 'all' ? t('The Internet through here as well') : t('Only the networks here')), td(u.ip || '', 'mono'),
      td(h('span', { class: 'row tools' }, S.user.admin ? btn(t('Download file'), () => download(u), 'small') : null, tool('edit', t('Edit'), () => userForm(n, u)), tool('del', t('Delete'), () => confirm(t('Delete {0}? Their file stops working.', u.name)) && act(() => save(o => { o.users.splice(n, 1); }))))))), t('No users yet. Add one, apply, then download their file.')));
  // Connections this firewall makes to servers elsewhere.
  const links = c.openvpn_clients || [], linkState = new Map(), has = k => (S.secrets || []).includes(k);
  const saveLinks = change => edit(x => { x.openvpn_clients ||= []; change(x.openvpn_clients); });
  const linkForm = (n, l) => {
    let text = '';
    const file = h('input', { type: 'file', accept: '.ovpn,.conf' });
    file.onchange = async () => { text = file.files[0] ? await file.files[0].text() : ''; };
    dialog(n < 0 ? t('Add a connection') : t('Edit the connection'), [['name', t('Name'), 'text', t('For example: head office')],
      ['user', t('User name'), 'text', t('Only if the server asks'), t('User name and password of your account at that server, if it has them.')], ['password', t('Password'), 'password', l.id && has('ovpnpass:' + l.id) ? '••••••••' : ''],
      ['on', t('Enable'), 'check']], { ...l, password: '', on: !l.disabled }, async f => {
      if (n < 0 && !text) throw new Error(t('Choose the .ovpn file.'));
      if (f.on) await ensureInstalled('openvpn', 'openvpn');
      await saveLinks(o => { const e = { id: l.id || 'c' + Date.now().toString(36).slice(-8), name: f.name, user: f.user, password: f.password, profile: text, disabled: !f.on }; if (n < 0) o.push(e); else o[n] = e; });
    }, undefined, undefined, { more: h('label', { class: 'wide' }, h('span', {}, t('File from the server (.ovpn)')), file) });
  };
  const linkList = h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Connections to other servers')), btn(t('Add'), () => linkForm(-1, {}), 'primary')),
    table([t('Name'), t('Status'), ''], links.map((l, n) => { const cell = h('td', {}, l.disabled ? badge('warn', t('Turned off')) : '…'); linkState.set(l.id, cell); return h('tr', { class: l.disabled ? 'off' : '' }, td(l.name), cell,
      td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => linkForm(n, l)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', l.name)) && act(() => saveLinks(o => { o.splice(n, 1); })))))); }), t('No connections.')));
  load();
  return [head('OpenVPN', null, btn(t('Refresh'), load)), form, list, state, linkList];
}

// IPsec: tunnels to other networks, and the VPN built into phones and computers.
function ipsecPage() {
  const c = S.config, v = c.ipsec || {}, tunnels = v.tunnels || [], m = v.mobile || {}, users = m.users || [];
  const has = k => (S.secrets || []).includes(k), state = h('section', { class: 'panel' }), cells = new Map();
  const save = change => edit(x => { x.ipsec ||= {}; change(x.ipsec); });
  const nets = s => s.split(/[\s,]+/).filter(Boolean);
  const list = l => l.map(x => [x, x]);
  const enc = [['', 'AES 256'], ...list(['aes192', 'aes128', 'aes256gcm16', 'aes128gcm16'])], hash = [['', 'SHA256'], ...list(['sha384', 'sha512', 'sha1'])];
  const dh = list(['modp3072', 'modp4096', 'ecp256', 'ecp384', 'ecp521', 'curve25519', 'modp1536', 'modp1024']);
  const tunnelForm = (n, x) => dialog(n < 0 ? t('Add a tunnel') : t('Edit the tunnel'), [['name', t('Name'), 'text', t('For example: head office')],
    ['peer', t('Address of the other side'), 'text', t('Empty: it connects to us'), t('The public name or IP of the second machine.')],
    ['psk', t('Pre-shared key'), 'password', x.id && has('ipsecpsk:' + x.id) ? '••••••••' : t('The same on both sides'), t('A long random password. Type the same one on the second machine.')],
    ['remote', t('Networks of the other side'), 'text', '10.0.0.0/24', t('The LANs behind the second machine. Several: separate with spaces.')], ['local', t('Our networks'), 'text', t('All LANs'), t('What the second machine may reach here. Empty: all LANs.')],
    ['admin', t('May open the admin page and SSH'), 'check', undefined, t('Ticked: machines behind the other side can manage this firewall. Tick it only when you trust that whole network.')], ['on', t('Enable'), 'check'],
    ['version', t('Key exchange'), 'select', [['', 'IKEv2'], ['ikev1', 'IKEv1']], t('Keep IKEv2. IKEv1 is only for old devices.')],
    ['local_id', t('Our identifier'), 'text', t('Our address')], ['remote_id', t('Identifier of the other side'), 'text', t('Its address'), t('Only if the second machine asks for particular identifiers.')],
    ['enc', t('Encryption'), 'select', enc, t('Encryption, hash and groups must match the settings of the second machine. Two AiSense machines match as they are.')], ['hash', t('Hash'), 'select', hash], ['dh', t('DH group'), 'select', [['', 'modp2048 (14)'], ...dh], t('How the two sides agree on a key. A higher number is stronger and a little slower.')],
    ['pfs', t('PFS group'), 'select', [['', t('Same as DH group')], ['off', t('Turned off')], ['modp2048', 'modp2048 (14)'], ...dh], t('A fresh key exchange for the data, so that one leaked key does not open what was sent before. Leave as it is unless the other side differs.')],
    ['life1', t('Lifetime of phase 1 (seconds)'), 'text', '28800', t('How long the login between the two sides lasts before it is made again. Empty: 28800.')], ['life2', t('Lifetime of phase 2 (seconds)'), 'text', '3600', t('How long the key of the data lasts before a new one. Empty: 3600.')]],
    { ...x, psk: '', remote: (x.remote || []).join(' '), local: (x.local || []).join(' '), life1: x.life1 || '', life2: x.life2 || '', on: !x.disabled },
    async f => {
      if (f.on) await ensureInstalled('ipsec', 'IPsec');
      await save(o => { const e = { id: x.id || 't' + Date.now().toString(36).slice(-8), name: f.name, peer: f.peer.trim(), psk: f.psk, remote: nets(f.remote), local: nets(f.local), version: f.version, local_id: f.local_id.trim(), remote_id: f.remote_id.trim(), enc: f.enc, hash: f.hash, dh: f.dh, pfs: f.pfs, life1: +f.life1 || 0, life2: +f.life2 || 0, admin: f.admin, disabled: !f.on }; o.tunnels ||= []; if (n < 0) o.tunnels.push(e); else o.tunnels[n] = e; });
    }, undefined, undefined, { two: true, fold: 'version', info: [t('A tunnel joins the networks here with those behind another firewall over the Internet, encrypted. Set up the same tunnel on the second machine, with the networks the other way round.'), t('At least one side needs an address or a name the other can reach: fill it in there, and leave it empty on the side that only waits.'), t('When it does not connect, compare on both sides: pre-shared key, key exchange, encryption, hash and groups. The log of IPsec says what does not match.')] });
  const tunnelList = h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Tunnels to other networks')), btn(t('Add'), () => tunnelForm(-1, {}), 'primary')),
    table([t('Name'), t('Address of the other side'), t('Networks of the other side'), t('Status'), ''], tunnels.map((x, n) => { const cell = h('td', {}, x.disabled ? badge('warn', t('Turned off')) : '…'); cells.set('t-' + x.id, cell); return h('tr', { class: x.disabled ? 'off' : '' }, td(x.name), td(x.peer || t('It connects to us'), x.peer ? 'mono' : ''), td((x.remote || []).join(', '), 'mono'), cell,
      td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => tunnelForm(n, x)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', x.name)) && act(() => save(o => { o.tunnels.splice(n, 1); })))))); }), t('No tunnels.')));
  const form = settingsForm([['mobile', t('Phones and computers (IKEv2)'), [
    ['enabled', t('Mobile clients'), 'check', t('Enable')],
    ['host', t('Address people connect to'), 'text', t('Automatic'), t('Leave empty to use your Dynamic DNS name, or the IP of WAN if there is none. No domain of your own is needed: DuckDNS, No-IP and Dynu give a free name (Services, Dynamic DNS), and it keeps working when the provider changes your IP.')],
    ['network', t('Network of the VPN'), 'text', t('Automatic'), t('Chosen for you so that it matches no internal network on AiSense.')],
    ['ipv6', t('IPv6 for devices'), 'select', [['', t('No, IPv4 only')], ['own', t('Own addresses (recommended)')], ['wan', t('Addresses from WAN')]], t('Addresses, open port and rules are made by themselves.')],
    ['access', t('May reach'), 'select', [['home', t('Only the networks here')], ['all', t('The Internet through here as well')]]],
    ['enc', t('Encryption'), 'select', [['', t('Automatic (modern ones)')], ['aes256', 'AES 256'], ['aes128', 'AES 128'], ['aes256gcm16', 'aes256gcm16'], ['aes128gcm16', 'aes128gcm16']]],
    ['hash', t('Hash'), 'select', [['', 'SHA256'], ['sha384', 'SHA384']]],
    ['dh', t('DH group'), 'select', [['', 'modp2048 (14)'], ['ecp256', 'ecp256 (19)'], ['ecp384', 'ecp384 (20)']]],
  ]]], { enabled: m.enabled, host: m.host || '', network: freeNet(m.network, '10.79.0.0/24'), ipv6: m.network6 === 'wan' ? 'wan' : m.network6 ? 'own' : '', access: m.access || 'home', enc: m.enc || '', hash: m.hash || '', dh: m.dh || '' },
  async f => {
    if (f.enabled) await ensureInstalled('ipsec', 'IPsec');
    await save(o => { o.mobile = { ...o.mobile, network6: f.ipv6 === 'wan' ? 'wan' : !f.ipv6 ? '' : o.mobile?.network6 && o.mobile.network6 !== 'wan' ? o.mobile.network6 : freeNet6('fd10:79::1/64'), enabled: f.enabled, host: f.host.trim(), network: f.network, access: f.access, enc: f.enc, hash: f.hash, dh: f.dh }; });
  }, (k, f) => k === 'mobile' || k === 'enabled' || f.enabled, t('Saved to the draft'));
  const userForm = (n, u) => dialog(n < 0 ? t('Add a user') : t('Edit the user'), [['name', t('User name'), 'text', 'lan'],
    ['password', t('Password'), 'password', u.id && has('ipsecpass:' + u.id) ? '••••••••' : t('At least 8 characters')], ['on', t('Enable'), 'check']],
    { ...u, password: '', on: !u.disabled }, f => save(o => { o.mobile ||= {}; o.mobile.users ||= []; const e = { id: u.id || 'm' + Date.now().toString(36).slice(-8), name: f.name.trim(), password: f.password, disabled: !f.on }; if (n < 0) o.mobile.users.push(e); else o.mobile.users[n] = e; }));
  const fetchFile = (key, name) => act(async () => { const f = await api('GET', 'ipsec/client'), a = h('a', { href: URL.createObjectURL(new Blob([f[key]])), download: name }); document.body.append(a); a.click(); a.remove(); URL.revokeObjectURL(a.href); });
  const userList = h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Users')), h('span', { class: 'row' }, users.length > 5 ? findRows('ipsecset', { querySelectorAll: q => userList.querySelectorAll(q) }) : null, m.enabled ? [btn(t('Certificate'), () => fetchFile('ca', 'aisense-ca.crt'), 'small'), btn(t('Script for Windows'), () => fetchFile('windows', 'aisense-vpn.ps1'), 'small')] : null, btn(t('Add'), () => userForm(-1, {}), 'primary'))),
    table([t('User name'), ''], users.map((u, n) => h('tr', { class: u.disabled ? 'off' : '' }, td(u.name), td(h('span', { class: 'row tools' }, tool('edit', t('Edit'), () => userForm(n, u)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', u.name)) && act(() => save(o => { o.mobile.users.splice(n, 1); }))))))), t('No users yet.')));
  const load = () => api('GET', 'ipsec', undefined, true).then(s => {
    for (const [name, cell] of cells) { const x = tunnels.find(y => 't-' + y.id === name), sa = s.sas.find(y => y.name === name); if (!x.disabled) cell.replaceChildren(sa && sa.children ? badge('pass', t('Connected')) : badge('block', t('Not connected')), sa && sa.children ? ` ↓${bytes(sa.in)} ↑${bytes(sa.out)}` : ''); }
    state.replaceChildren(h('h3', {}, t('Status')), h('p', {}, !(tunnels.some(x => !x.disabled) || m.enabled) ? badge('warn', t('Turned off')) : !s.installed ? badge('block', t('Not installed')) : s.running ? badge('pass', t('Running')) : badge('block', t('Not running'))),
      ...(m.enabled ? [h('p', {}, btn(t('Who is connected'), () => go('vpnstat')))] : []));
  }, e => { state.textContent = e.message; });
  load();
  return [head('IPsec', null, btn(t('Refresh'), load)), tunnelList, form, userList, state];
}

function integrity() {
  const rs = h('pre', { class: 'mono' });
  return [head(t('Rule check'), t('Compares the rules in the kernel with your configuration and repairs them.')),
    h('div', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Rule integrity check')), btn(t('Check now'), () => act(() => api('POST', 'audit'), t('Checked')))),
      h('p', {}, S.audit.last.startsWith('0001') ? t('Not checked yet.') : S.audit.ok ? t('Last check {0}: the rules in the kernel match the configuration. Checked every minute.', when(S.audit.last)) : t('Last check {0}: a problem could not be repaired. Checked every minute.', when(S.audit.last))),
      S.audit.foreign_tables?.length ? notice(t('Other software has nftables tables: {0}', S.audit.foreign_tables.join(', '))) : null,
      table([t('Time'), t('Incident'), t('Details'), t('Result')], S.audit.incidents.map(i => h('tr', {}, td(when(i.time), 'nowrap'), td(ts(i.what)), td(h('div', { class: 'msg mono' }, ts(i.detail))), td(i.fixed ? badge('pass', t('Restored')) : badge('warn', t('Needs review'))))), t('No unauthorized change found.'))),
    h('div', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Running nftables rules')), btn(t('Show'), async () => { try { rs.textContent = await api('GET', 'ruleset'); } catch (e) { toast(e.message); } })), rs)];
}

let usersTab = 'users';
function usersPage() {
  // Only an administrator sees the servers, so only they get the tabs.
  const bar = S.user.admin ? tabBar([['users', t('Users')], ['servers', t('Authentication servers')]], usersTab, k => { usersTab = k; drawPage(); }) : null;
  const top = add => head(t('Users'), t('One list of accounts for the web page and for services added later. Changes take effect at once.'), add);
  if (bar && usersTab === 'servers') return [top(null), bar, authServers()];
  const box = h('div', {}, t('Loading…'));
  let info = null;
  const web = u => ['web-admin', 'web-view'].find(x => u.access.includes(x)) || '';
  const labels = id => ts(info.services.find(s => s.id === id)?.label || id);
  const open = u => {
    const others = info.services.filter(s => !s.id.startsWith('web-'));
    dialog(u ? t('Edit user {0}', u.name) : t('Add user'), [...(u ? [] : [['name', t('User name'), 'text', 'lan.nguyen', t('Used to sign in. It cannot be changed later.')]]), ['full_name', t('Full name'), 'text', '', t('Only shown in this list.')],
      ['password', t('Password'), 'password', u ? kept : t('At least 10 characters')], ['again', t('Repeat the password'), 'password'],
      ['web', t('Web page'), 'select', [['', t('No access')], ['web-view', t('View only')], ['web-admin', t('Full control')]], t('View only can see everything but change nothing. Full control is the same as the main account.')], ...others.map(s => [s.id, ts(s.label), 'check', undefined, s.id === 'pppoe' ? t('May dial in to the PPPoE Server. Type the password when ticking this: CHAP and MS-CHAPv2 need it, kept encrypted.') : undefined]), ['pppoe_ip', t('PPPoE address'), 'text', '', t('Empty: the next free one. It must lie in the network of the PPPoE Server.')], ['enabled', t('Account is active'), 'check', undefined, t('Turn off to lock this person out without deleting the account.')]],
      u ? { ...u, web: web(u), ...Object.fromEntries(others.map(s => [s.id, u.access.includes(s.id)])) } : { enabled: true, web: '' }, async v => {
        if (v.password !== v.again) throw new Error(t('The two entries do not match.'));
        await api(u ? 'PUT' : 'POST', 'users' + (u ? '/' + encodeURIComponent(u.name) : ''), { name: v.name, full_name: v.full_name, password: v.password, enabled: v.enabled, pppoe_ip: v.pppoe ? v.pppoe_ip.trim() : '', access: [v.web, ...others.filter(s => v[s.id]).map(s => s.id)].filter(Boolean) });
        await load();
      }, (k, v) => k !== 'pppoe_ip' || v.pppoe, t('Save'), { two: true, hide: ['pppoe_ip'] });
  };
  const ownPassword = () => dialog(t('Change password of {0}', S.user.name), [['old', t('Current password'), 'password'], ['next', t('New password'), 'password', t('At least 10 characters')], ['again', t('Repeat the new password'), 'password']], {}, async v => {
    if (v.next !== v.again) throw new Error(t('The two entries do not match.'));
    await api('POST', 'password', { Old: v.old, New: v.next });
    toast(t('Password changed, please sign in again'));
  }, undefined, t('Change password'));
  const load = async () => {
    try { info = await api('GET', 'users', undefined, true); } catch (e) { box.textContent = e.message; return; }
    const row = (name, full, access, state, tools) => h('tr', {}, td(h('b', {}, name), 'nowrap'), td(full), td(access), td(state), td(h('span', { class: 'row tools' }, tools)));
    box.replaceChildren(table([t('User name'), t('Full name'), t('May use'), t('State'), ''], [!S.user.admin ? null : row(info.builtin, t('Main account, created at installation'), labels('web-admin'), badge('pass', t('Enabled')), S.user.name === info.builtin ? btn(t('Edit'), ownPassword, 'small') : null),
      ...info.users.map(u => row(u.name, u.full_name, [u.access.map(labels).join(', ') || t('Nothing yet'), u.access.includes('pppoe') && !u.pppoe_stored ? h('div', { class: 'dim' }, t('PPPoE with PAP only: type the password again for CHAP and MS-CHAPv2')) : null], badge(...(u.enabled ? ['pass', t('Enabled')] : ['', t('Disabled')])), !S.user.admin ? btn(t('Edit'), ownPassword, 'small') : [btn(t('Edit'), () => open(u), 'small'),
        btn(t('Delete'), () => confirmDialog(t('Delete user {0}', u.name), h('p', { class: 'gap' }, t('The user is signed out at once and can no longer use any service.')), t('Delete'), async () => { await api('DELETE', 'users/' + encodeURIComponent(u.name)); await load(); }, true), 'small danger')]))]));
  };
  load();
  return [top(S.user.admin ? h('button', { type: 'button', class: 'primary', onclick: () => info && open() }, t('Add user')) : null), bar, h('section', { class: 'panel' }, box)];
}

// Accounts kept elsewhere, as pfSense's Authentication Servers. Unlike the
// users above they are part of the configuration: Apply puts them into effect.
// Merging shows what would be added and asks about everything it cannot decide.
// Nothing changes before the administrator has seen it and answered.
// An entry of a merge as a person reads it: "Rule: guests", not "rules: guests".
function entryName(s) {
  const kinds = { rules: t('Rule'), aliases: 'Alias', 'dns/hosts': t('DNS name'), 'dns/domains': t('Domain'), port_forwards: t('Port forward'), virtual_ips: 'Virtual IP', schedules: t('Schedule'), accounts: t('Account'), 'nat/rules': 'Outbound NAT', 'nat/one_to_one': 'NAT 1:1', auth_servers: t('Authentication server') };
  return s.replace(/^[a-z0-9_/]+(?=: |$)/, k => kinds[k] || k);
}
// Of two versions of an entry, only what is not the same in both.
function differing(a, b) {
  let x, y;
  try { x = JSON.parse(a); y = JSON.parse(b); } catch { return a; }
  if (!x || !y || typeof x !== 'object' || typeof y !== 'object') return a;
  const show = v => v === undefined || v === '' ? '-' : typeof v === 'object' ? JSON.stringify(v) : String(v);
  return [...new Set([...Object.keys(x), ...Object.keys(y)])].filter(k => JSON.stringify(x[k]) !== JSON.stringify(y[k])).map(k => `${k}: ${show(x[k])}`).join(', ') || a;
}
async function mergeHA() {
  const p = await api('POST', 'ha/resolve', { keep: 'merge' });
  const answers = {};
  const what = { changed: t('Changed on the secondary'), removed: t('Removed on the secondary'), back: t('Removed here, changed on the secondary'), setting: t('Setting changed on the secondary'), same: t('The same was already made here'), clash: t('One made here covers the same and decides otherwise') };
  const choice = q => h('div', { class: 'gap' }, h('p', {}, h('b', {}, entryName(q.label)), ' ', badge('warn', what[q.kind])),
    q.here ? h('p', { class: 'help mono' }, t('Here: {0}', differing(q.here, q.there))) : null, q.there ? h('p', { class: 'help mono' }, t('There: {0}', differing(q.there, q.here))) : null,
    ...[[false, t('Keep it as it is here')], [true, t('Take it as on the secondary')]].map(([v, label]) => h('label', { class: 'check' }, h('input', { type: 'radio', name: q.key, required: true, onchange: () => { answers[q.key] = v; } }), h('span', {}, label))));
  confirmDialog(t('Merge the two'), h('div', {},
    p.added?.length ? h('div', {}, h('p', {}, t('New on the secondary, to be added:')), h('ul', {}, p.added.map(a => h('li', {}, entryName(a))))) : h('p', {}, t('Nothing new on the secondary.')),
    p.ask?.length ? h('div', {}, h('p', {}, t('Decide each of these:')), p.ask.map(choice)) : null,
    h('p', { class: 'help' }, t('New entries go to the end of their lists; check the order of rules before you press Apply. Accounts are taken over at once.'))),
  t('Merge'), async () => {
    const r = await api('POST', 'ha/resolve', { keep: 'merge', confirm: true, seen: p.seen, theirs: answers });
    if (r.preview) throw new Error(t('The secondary changed meanwhile. Close this and press Merge again.'));
    await act(async () => {});
    toast(r.waits ? t('This is the draft. Press Apply if it is right, or Discard.') : t('Merged'));
  });
}

// Two machines as one: the one in charge holds the shared addresses.
function haPage() {
  const c = S.config, m = c.ha || {};
  const fixed = c.interfaces.filter(i => i.mode === 'static' && !i.disabled), lans = fixed.filter(i => i.type === 'lan');
  // Never the LAN by itself: it is the one that needs a shared address most.
  const link = m.interface || lans.find(i => /sync/i.test(i.name))?.id || lans.filter(i => i.id !== 'lan').pop()?.id || '';
  // The group number must be the same on both machines, so it follows from the interface.
  const group = id => { const n = +(id.match(/\d+$/)?.[0] || 0); return id === 'wan' ? 1 : id === 'lan' ? 2 : id.startsWith('wan') ? 10 + n : id.startsWith('opt') ? 100 + n : 200; };
  const shared = Object.fromEntries((m.addresses || []).map(a => [a.interface, a.address]));
  // The same list as config.SyncParts.
  const parts = [['rules', t('Rules and interface groups')], ['aliases', 'Alias'], ['nat', 'NAT'], ['schedules', t('Schedules')], ['shaper', t('Bandwidth')],
    ['dhcp', t('DHCP server and relay')], ['dns', 'DNS'], ['routing', t('Routing')], ['users', t('Users and authentication servers')], ['vpn', 'VPN'],
    ['block', t('Block lists and attack protection')], ['services', 'Dynamic DNS, Wake-on-LAN, UPnP, IGMP, Captive Portal, PPPoE Server']];
  const form = settingsForm([['main', t('High availability'), [
    ['enabled', t('Enable'), 'check', t('Work as a pair with a second machine')],
    ['role', t('This machine is'), 'select', [['primary', t('The primary')], ['secondary', t('The secondary')]]],
    ['interface', t('Link between the two'), 'select', [['', t('Choose…')], ...lans.map(i => [i.id, `${i.name} (${i.address})`])], t('A card of its own, joined only to the other machine. Add it with a static address under [Assignments](#assign) first.')],
    ['peer', t('Address of the other machine'), 'text', '10.255.255.2', t('Its address on that link.')],
    ['peer_key', t('Code of the other machine'), 'text', 'ABCD-EFGH-…', t('Open this page on the other machine, copy the code it shows as its own, and paste it here. Do the same the other way round.')],
    ['two_way', t('Direction of copying'), 'select', [['', t('One way: primary to secondary')], ['yes', t('Both ways, after your approval')]], t('Set on the primary. One way: nothing is ever taken from the secondary, so a secondary that was tampered with cannot change the primary. Both ways: when the secondary was changed, you may keep or merge its changes after looking at them.')],
    ['preempt', t('Take back over'), 'check', t('The primary takes over again when it is back'), t('Off: the one in charge stays in charge, so there is only one change-over.')],
  ]], ['copy', t('Settings to copy'), [['copy', t('Copy to the secondary'), 'checks', parts, t('Sent over the link a few seconds after you keep a change here. Addresses, cards, name, admin and these HA settings stay as each machine has them. Change the copied parts only on the primary.')]]],
  ['addresses', t('Shared addresses'), fixed.map(i => ['a_' + i.id, i.name, 'text', i.address.replace(/\d+\//, '1/'), t('Own address of this machine: {0}. Machines behind use the shared one as gateway.', i.address)])]],
  { enabled: !!m.enabled, role: m.role || 'primary', interface: link, peer: m.peer || '', peer_key: m.peer_key || '', two_way: m.two_way ? 'yes' : '', preempt: !!m.preempt, copy: m.enabled ? m.copy || [] : parts.map(x => x[0]), ...Object.fromEntries(fixed.map(i => ['a_' + i.id, shared[i.id] || ''])) },
  async v => {
    if (v.enabled) await ensureInstalled('ha', 'keepalived');
    await edit(x => {
      x.ha = { enabled: v.enabled, role: v.role, interface: v.interface, peer: v.peer.trim(), peer_key: v.peer_key.trim().toUpperCase(), two_way: v.role === 'primary' && v.two_way === 'yes', preempt: v.preempt, copy: v.role === 'primary' ? v.copy : [],
        addresses: fixed.filter(i => i.id !== v.interface && v['a_' + i.id]?.trim()).map(i => ({ interface: i.id, address: v['a_' + i.id].trim(), group: group(i.id) })) };
    });
  }, (k, v) => k === 'main' || k === 'enabled' || (k === 'copy' || k === 'two_way' ? v.enabled && v.role === 'primary' : v.enabled && k !== 'a_' + v.interface), t('Saved to the draft. Press Apply to put it into effect.'));
  const state = h('section', { class: 'panel' });
  const load = () => api('GET', 'ha', undefined, true).then(s => {
    const on = S.config.ha?.enabled, role = m => m ? badge('pass', t('In charge')) : badge('warn', t('Standing by'));
    const line = (name, ...what) => h('p', {}, h('b', {}, name), ' ', what);
    const maintain = () => act(() => api('POST', 'ha/maintenance', { on: !s.maintenance }).then(load), s.maintenance ? t('Maintenance mode is off') : t('Maintenance mode is on'));
    state.replaceChildren(...[h('h3', {}, t('Status')),
      s.code ? line(t('Code of this machine:'), h('span', { class: 'mono' }, s.code), ' ', btn(t('Copy'), async () => { try { await navigator.clipboard.writeText(s.code); toast(t('Copied')); } catch { toast(s.code); } }, 'small')) : null,
      on && !S.config.ha.peer_key ? h('p', {}, badge('block', t('Not paired')), ' ', t('Put the code of the other machine in below, and this code on the other machine. Until then nothing is copied.')) : null,
      on && s.differ.length ? h('div', {}, h('p', {}, badge('warn', t('The two differ')), ' ', t('These were changed on the secondary: {0}. Nothing is copied until you choose.', s.differ.map(id => parts.find(p => p[0] === id)?.[1] || id).join(', '))),
        S.config.ha.two_way ? null : h('p', {}, t('Copying goes one way, so nothing is taken from the secondary. If you did not make these changes yourself, check that machine before you overwrite them.')),
        S.user.admin ? h('div', { class: 'row' }, S.config.ha.two_way ? [btn(t('Merge'), () => act(mergeHA)),
          btn(t('Keep the secondary\'s'), () => confirmDialog(t('Keep the secondary\'s settings'), t('Only the parts listed are taken: they are put into the draft here for you to look at and apply. Users are taken over at once. What was changed only on this machine stays. A copy of the settings here is kept under History first.'), t('Keep the secondary\'s'), async () => { await api('POST', 'ha/resolve', { keep: 'theirs' }); await act(async () => {}); toast(t('This is the draft. Press Apply if it is right, or Discard.')); }))] : null,
          btn(t('Keep this machine\'s'), () => confirmDialog(t('Keep this machine\'s settings'), t('They are written over the secondary. It keeps a copy of its own settings under History first.'), t('Keep this machine\'s'), async () => { await api('POST', 'ha/resolve', { keep: 'mine' }); await load(); })))
          : null) : null,
      !on ? h('p', {}, badge('warn', t('Turned off'))) : line(t('This machine:'), !s.installed ? badge('block', t('Not installed')) : !s.running || !s.sync ? badge('block', t('Not running')) : role(s.state === 'master')),
      on ? line(t('Other machine:'), s.peer_answers ? [role(s.peer.master), s.peer.maintenance ? [' ', badge('warn', t('Maintenance mode'))] : null] : badge('block', t('Does not answer'))) : null,
      on && s.maintenance ? h('p', {}, badge('warn', t('Maintenance mode')), ' ', t('The other machine holds the shared addresses, as long as it works.')) : null,
      on && s.wan_lost ? h('p', {}, badge('block', t('WAN down')), ' ', t('A WAN of this machine has no signal, so the other one takes over.')) : null,
      on && s.copy_error ? h('p', {}, badge('block', t('Settings not copied')), ' ', ts(s.copy_error)) : null,
      on && !s.copy_error && s.copied && !s.copied.startsWith('0001') ? h('p', {}, S.config.ha.role === 'primary' ? t('Settings last copied to the secondary: {0}', when(s.copied)) : t('Settings last received from the primary: {0}', when(s.copied))) : null,
      on && S.user.admin ? h('p', {}, btn(s.maintenance ? t('Leave maintenance mode') : t('Enter maintenance mode'), maintain)) : null].flat().filter(Boolean));
  }, e => { state.textContent = e.message; });
  load();
  return [head(t('High availability'), t('A second machine takes over when this one fails.'), btn(t('Refresh'), load)), form, state];
}

// Chosen settings alike at different places. The source offers, the others
// fetch: nothing flows back.
function siteSyncPage() {
  const m = S.config.site_sync || {};
  const parts = [['rules', t('Rules marked "For other places"')], ['aliases', 'Alias'], ['schedules', t('Schedules')], ['names', t('DNS names')], ['blocklists', t('Block lists')], ['users', t('Users and authentication servers')],
    ['nat', t('Port forwards')], ['shaper', t('Bandwidth')], ['dhcp', t('DHCP server')], ['lan', t('LAN and VLAN addresses')]];
  const form = settingsForm([['main', t('Sync between places'), [
    ['role', t('This machine'), 'select', [['', t('Takes no part')], ['source', t('Is the source')], ['receiver', t('Fetches from a source')]], t('For example two offices: the head office is the source, the branch fetches. Each keeps its own WAN, VPN and routing. For two machines side by side use [High availability](#ha).')],
    ['source', t('Address of the source'), 'text', '10.8.0.1', t('Its address as this machine reaches it, best through a [tunnel between the two places](#site).')],
    ['source_key', t('Code of the source'), 'text', 'ABCD-EFGH-…', t('Open this page on the source, copy the code of that machine and paste it here.')],
    ['what', t('What to take from the source'), 'note', '', t('Entries of the source are added, changed and removed here with it. Entries made here stay. Addresses move into the networks of this machine. Where both sides changed one, you are always asked.')],
    ...parts.map(([id, label]) => ['p_' + id, label, 'select', [['', t('Do not take')], ['ask', t('After I look at it')], ['auto', t('By itself')]]]),
    ['receivers', t('Places that may fetch'), 'rows', { hint: t('name = code of its machine'), add: t('Add a place') }, t('One line each, for example: branch = ABCD-EFGH-…. The code is shown on this page of the other machine. Port 3782 opens inside and through tunnels; from WAN only if you add a rule for it.')],
  ]]], { role: m.role || '', source: m.source || '', source_key: m.source_key || '', ...Object.fromEntries(parts.map(([id]) => ['p_' + id, (m.auto || []).includes(id) ? 'auto' : (m.parts || []).includes(id) ? 'ask' : ''])), receivers: (m.receivers || []).map(r => `${r.name} = ${r.key}`) },
  async v => edit(c => {
    c.site_sync = v.role === 'source' ? { role: v.role, receivers: v.receivers.filter(x => x.trim()).map(x => { const at = x.lastIndexOf('='); return { name: x.slice(0, at).trim(), key: x.slice(at + 1).trim().toUpperCase() }; }) }
      : v.role === 'receiver' ? { map: c.site_sync?.map, role: v.role, source: v.source.trim(), source_key: v.source_key.trim().toUpperCase(), parts: parts.map(x => x[0]).filter(id => v['p_' + id]), auto: parts.map(x => x[0]).filter(id => v['p_' + id] === 'auto') } : {};
  }), (k, v) => k === 'main' || k === 'role' || (k === 'receivers' ? v.role === 'source' : v.role === 'receiver'), t('Saved to the draft. Press Apply to put it into effect.'));
  const state = h('section', { class: 'panel' });
  // Which network here stands for each one of the source.
  const pairing = s => h('div', {}, h('h3', {}, t('Which network is which')),
    h('p', { class: 'help' }, t('Rules, DHCP and addresses of a network of the source go to the network chosen here. Those with the same name are chosen already. A choice counts after you press Apply.')),
    table([t('At the source'), t('Here')], s.networks.map(n => h('tr', {}, td([h('b', {}, n.name), ' ', h('span', { class: 'mono dim' }, n.address || '')]),
      td(Object.assign(h('select', { 'aria-label': n.name, disabled: !S.user.admin, onchange: e => act(async () => { await edit(c => { c.site_sync.map = { ...c.site_sync.map, [n.id]: e.target.value }; }); await load(); }, t('Saved to the draft. Press Apply to put it into effect.')) },
        h('option', { value: '-' }, t('Do not take')), S.config.interfaces.filter(i => i.type === 'lan').map(i => h('option', { value: i.id }, `${i.name} (${i.address})`))), { value: s.pairs[n.id] || '-' }))))));
  const load = () => api('GET', 'site', undefined, true).then(s => {
    const role = S.config.site_sync?.role;
    const answers = {}, decline = new Set();
    const what = { changed: t('Changed at both'), removed: t('Removed at the source, changed here'), back: t('Removed here, changed at the source'), setting: t('Setting changed here'), same: t('The same was already made here'), clash: t('One made here covers the same and decides otherwise') };
    const does = { add: t('Add'), update: t('Change'), remove: t('Remove') };
    const seen = Object.entries(s.seen || {});
    const waiting = role === 'receiver' && (s.pending.length || s.questions.length);
    state.replaceChildren(...[h('h3', {}, t('Status')),
      h('p', {}, h('b', {}, t('Code of this machine:')), ' ', h('span', { class: 'mono' }, s.code), ' ', btn(t('Copy'), async () => { try { await navigator.clipboard.writeText(s.code); toast(t('Copied')); } catch { toast(s.code); } }, 'small')),
      role === 'source' ? (seen.length ? h('ul', {}, seen.map(([n, at]) => h('li', {}, t('{0} fetched: {1}', n, when(at))))) : h('p', {}, t('No place has fetched since AiSense started.'))) : null,
      role === 'receiver' && s.error ? h('p', {}, badge('block', t('Settings not fetched')), ' ', ts(s.error)) : null,
      role === 'receiver' && s.at && !s.at.startsWith('0001') ? h('p', {}, t('Last looked at the source: {0}', when(s.at))) : null,
      role === 'receiver' && s.networks.length ? pairing(s) : null,
      role === 'receiver' && s.skipped.length ? h('div', {}, h('p', {}, badge('warn', t('Left out, it does not fit here'))), h('ul', {}, s.skipped.map(x => h('li', {}, ts(x))))) : null,
      role === 'receiver' && !waiting && !s.error ? h('p', {}, badge('pass', t('Nothing new from the source'))) : null,
      waiting ? h('div', {}, s.pending.length ? h('div', {}, h('p', {}, badge('warn', t('Waiting for you')), ' ', t('Untick what you do not want.')),
        s.pending.map(c => h('label', { class: 'check' }, h('input', { type: 'checkbox', checked: true, onchange: e => { if (e.target.checked) decline.delete(c.key); else decline.add(c.key); } }), h('span', {}, `${does[c.kind]}: ${entryName(c.label)}`)))) : null,
      s.questions.length ? h('div', {}, h('p', {}, badge('warn', t('Decide each of these:'))), s.questions.map(q => h('div', { class: 'gap' }, h('p', {}, h('b', {}, entryName(q.label)), ' ', what[q.kind]),
        q.here ? h('p', { class: 'help mono' }, t('Here: {0}', differing(q.here, q.there))) : null, q.there ? h('p', { class: 'help mono' }, t('There: {0}', differing(q.there, q.here))) : null,
        ...[[false, t('Keep it as it is here')], [true, t('Take it as at the source')]].map(([v, label]) => h('label', { class: 'check' }, h('input', { type: 'radio', name: q.key, onchange: () => { answers[q.key] = v; } }), h('span', {}, label)))))) : null,
      S.user.admin ? h('p', {}, btn(t('Put into the draft'), () => act(async () => { await api('POST', 'site/take', { seen: s.version, theirs: answers, decline: [...decline] }); await load(); }, t('This is the draft. Press Apply if it is right, or Discard.')), 'primary')) : null,
      h('p', { class: 'help' }, t('Accounts are taken over at once; everything else counts only after you press Apply.'))) : null,
      role === 'receiver' && S.user.admin ? h('p', {}, btn(t('Fetch now'), () => act(async () => { await api('POST', 'site/sync'); await load(); }))) : null].flat().filter(Boolean));
  }, e => { state.textContent = e.message; });
  load();
  return [head(t('Sync between places'), t('Chosen settings alike at different sites.'), btn(t('Refresh'), load)), form, state];
}

// Devices dial in with a user name and password, as to an Internet provider.
function pppoeServerPage() {
  const c = S.config, p = c.pppoe_server || {}, cards = c.interfaces.filter(i => i.type === 'lan' && !i.disabled);
  const servers = (c.auth_servers || []).filter(a => !a.disabled);
  const form = settingsForm([['pppoed', 'PPPoE Server', [
    ['enabled', t('Enable'), 'check', t('Let devices dial in')],
    ['interface', t('Network card'), 'select', cards.map(i => [i.id, i.name]), t('Devices on this card dial in. A card of its own is best: on a shared one they can also just use the network without dialling.')],
    ['address', t('Address and network of the clients'), 'text', '10.64.0.1/24', t('This firewall takes the address written; clients get the others of this network.')],
    ['auth', t('Ways to sign in'), 'checks', [['mschap2', 'MS-CHAPv2'], ['chap', 'CHAP'], ['pap', 'PAP']], t('Windows uses MS-CHAPv2, routers mostly CHAP, old devices PAP. PAP sends the password unencrypted over the local cable.')],
    ['accounts', t('Accounts come from'), 'select', [['', t('AiSense users')], ...servers.map(a => [a.id, `${a.name} (${a.kind.toUpperCase()})`])], t('AiSense users: those given "PPPoE" on the [Users](#users:users) page. [Authentication servers](#users:servers) are added there too; LDAP can only check PAP.')],
    ['service', t('Service name'), 'text', '', t('Usually empty. Set it only when clients ask for a name.')],
    ['max', t('Connections at once'), 'number', '32'],
    ['dns', t('DNS servers for clients'), 'text', '1.1.1.1 9.9.9.9', t('Empty: this firewall. At most two, with a space between.')],
    ['internet', t('Internet'), 'check', t('Clients reach the Internet'), t('Off: only what the [rules for PPPoE clients](#rules:pppoesrv) let through.')]]]],
    { enabled: !!p.enabled, interface: p.interface || cards[cards.length - 1]?.id, address: p.address || '10.64.0.1/24', auth: p.auth || ['mschap2', 'chap', 'pap'], accounts: p.accounts || '', service: p.service || '', max: p.max || 32, dns: (p.dns || []).join(' '), internet: !p.closed },
    v => edit(x => { x.pppoe_server = { enabled: v.enabled, interface: v.interface, address: v.address.trim(), auth: v.auth, accounts: v.accounts, service: v.service.trim(), max: Number(v.max) || 0, dns: v.dns.split(/[\s,]+/).filter(Boolean), closed: !v.internet }; }),
    () => true, t('Saved to the draft. Press Apply to put it into effect.'));
  const box = h('div', {}, t('Loading…'));
  api('GET', 'pppoe', undefined, true).then(l => box.replaceChildren(table([t('User name'), 'IP', 'MAC', t('Connected since')], l.map(x => h('tr', {}, td(h('b', {}, x.user)), td(x.ip, 'mono'), td(x.mac, 'mono'), td(when(x.since)))), t('Nobody is connected.'))), e => { box.textContent = e.message; });
  return [head('PPPoE Server', t('Devices dial in with a user name and password, as to an Internet provider.')), form,
    h('section', { class: 'panel' }, h('h3', {}, t('Connected now')), box)];
}

// Buttons under the box for one's own sign-in page.
function portalTools(box) {
  const changed = () => box.dispatchEvent(new Event('input', { bubbles: true }));
  const choose = (accept, read) => { const i = h('input', { type: 'file', accept }); i.onchange = () => i.files[0] && read(i.files[0]); i.click(); };
  const sample = `<!doctype html>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{title}}</title>
<style>
  body { font: 16px/1.5 system-ui, sans-serif; max-width: 24em; margin: 6vh auto; padding: 0 20px; text-align: center }
  input:not([type=checkbox]), button { box-sizing: border-box; width: 100%; font: inherit; padding: 10px; border-radius: 8px; border: 1px solid #8888 }
  button { background: #0b6b5c; color: #fff; border: 0; margin-top: 6px }
  label { display: block; margin: 10px 0 }
  form { margin-bottom: 26px }
  .terms { white-space: pre-wrap; text-align: left; font-size: 14px }
  .error { color: #c0392b }
</style>
<h1>{{title}}</h1>
{{message}}
{{terms}}
{{forms}}
`;
  return [
    btn(t('Start from a sample'), () => { if (!box.value.trim() || confirm(t('Replace the page in the box with the sample?'))) { box.value = sample; changed(); } }, 'small'),
    btn(t('Load a file'), () => choose('.html,.htm,text/html', async f => { if (f.size > 200 * 1024) return toast(t('The file is larger than 200 KB.')); box.value = await f.text(); changed(); }), 'small'),
    btn(t('Add a picture'), () => { const at = box.selectionStart; choose('image/png,image/jpeg,image/gif,image/svg+xml,image/webp', f => {
      if (f.size > 100 * 1024) return toast(t('Choose a picture smaller than 100 KB.'));
      const r = new FileReader(); r.onload = () => { box.setRangeText(`<img src="${r.result}" alt="" style="max-width:100%">\n`, at, at, 'end'); changed(); }; r.readAsDataURL(f);
    }); }, 'small'),
  ];
}

// Devices of a guest network sign in on a page of the firewall before they
// reach anything else.
function portalPage() {
  const c = S.config, p = c.portal || {}, lans = c.interfaces.filter(i => i.type === 'lan' && i.mode === 'static' && !i.disabled);
  const lines = x => (x || []).join('\n');
  const form = settingsForm([['portal', 'Captive Portal', [
    ['enabled', t('Enable'), 'check', t('Ask before letting devices out')],
    ['interfaces', t('Networks held back'), 'checks', lans.map(i => [i.id, i.name]), t('Use a network of its own for guests, not the one you manage the firewall from.')],
    ['ways', t('Ways to sign in'), 'checks', [['accept', t('Accepting the terms is enough')], ['accounts', t('User name and password')], ['vouchers', t('Voucher code')]],
      t('Accounts: users given "Captive portal" on the [Users](#users:users) page, and [authentication servers](#users:servers) that allow it. Voucher codes are made [below](#portal:vouchers).')],
    ['hours', t('A sign-in lasts (hours)'), 'number', '8', t('A voucher has its own time.')],
    ['title', t('Page title'), 'text', t('Internet access')],
    ['terms', t('Terms of use'), 'area', { rows: 5 }, t('Shown on the sign-in page. Empty: none.')],
    ['page', t('Sign-in page'), 'select', [['', t('Built-in')], ['own', t('Your own HTML')]]],
    ['html', 'HTML', 'area', { rows: 14, tools: portalTools }, t('{{title}}, {{terms}} and {{message}} are replaced by those, {{forms}} by the boxes to sign in. Scripts do not run; pictures must be inside the page. Save, then Preview.')],
    ['allow_macs', t('Devices always let through'), 'lines', undefined, t('One hardware address a line, like 00:11:22:33:44:55: printers, access points.')],
    ['allow_to', t('Addresses open to everyone'), 'lines', undefined, t('One IPv4 address or network a line that needs no sign-in.')]]]],
    { ...p, ways: ['accept', 'accounts', 'vouchers'].filter(w => p[w]), hours: p.hours || 8, interfaces: p.interfaces || [], terms: p.terms || '', page: p.custom ? 'own' : '', html: p.html || '', allow_macs: p.allow_macs || [], allow_to: p.allow_to || [] },
    v => edit(x => { x.portal = { enabled: v.enabled, interfaces: v.interfaces, title: v.title.trim(), terms: v.terms.trim(), custom: v.page === 'own', html: v.html.trim() ? v.html : '', accept: v.ways.includes('accept'), accounts: v.ways.includes('accounts'), vouchers: v.ways.includes('vouchers'), hours: Number(v.hours) || 0,
      allow_macs: v.allow_macs.map(m => m.toLowerCase().replaceAll('-', ':')), allow_to: v.allow_to }; }),
    (k, v) => k !== 'html' || v.page === 'own', t('Saved to the draft. Press Apply to put it into effect.'));
  const guests = h('div', {}, t('Loading…')), codes = h('div', {});
  const make = () => dialog(t('Make vouchers'), [['count', t('How many'), 'number', '10'], ['hours', t('Each lasts (hours)'), 'number', '24', t('Counted from the first use. One code, one device.')], ['note', t('Note'), 'text', '', t('For example Room 3, or the day.')]],
    { count: 10, hours: 24, note: '' }, async v => { await api('POST', 'portal/vouchers', { Count: Number(v.count), Hours: Number(v.hours), Note: v.note }); await load(); });
  const load = async () => {
    let d; try { d = await api('GET', 'portal', undefined, true); } catch (e) { guests.textContent = e.message; return; }
    const how = { accept: t('Accepted the terms'), account: t('User name'), voucher: t('Voucher code') };
    guests.replaceChildren(table([t('Device'), 'IP', t('Signed in by'), t('Until'), ''], d.guests.map(g => h('tr', {}, td(g.mac, 'mono'), td(g.ip, 'mono'), td([how[g.how], g.name ? ` · ${g.name}` : '']), td(when(g.until)),
      td(S.user.admin ? btn(t('Sign out'), () => confirm(t('Sign out {0}?', g.ip)) && api('DELETE', 'portal/guests/' + encodeURIComponent(g.mac)).then(load), 'small') : null))), t('Nobody is signed in.')));
    codes.replaceChildren(table([t('Voucher code'), t('Lasts'), t('Note'), t('State'), ''], (d.vouchers || []).map(v => h('tr', {}, td(v.code, 'mono'), td(t('{0} h', v.hours)), td(v.note), td(v.mac ? t('used, until {0}', when(v.until)) : t('free')),
      td(tool('del', t('Delete'), () => confirm(t('Delete {0}?', v.code)) && api('DELETE', 'portal/vouchers/' + encodeURIComponent(v.code)).then(load))))), t('No vouchers yet.')));
  };
  load();
  return [head('Captive Portal', t('Guests sign in on a page of the firewall before they reach the Internet.'), S.user.admin ? h('a', { class: 'button', href: 'api/portal/preview', target: '_blank', rel: 'noopener' }, t('Preview')) : null), form,
    h('section', { class: 'panel' }, h('h3', {}, t('Signed in now')), guests),
    S.user.admin ? h('section', { class: 'panel', id: 'vouchers' }, h('div', { class: 'row between' }, h('h3', {}, t('Vouchers')), h('button', { type: 'button', class: 'small', onclick: make }, icon('add'), h('span', {}, t('Make vouchers')))), codes) : null];
}

function authServers() {
  const list = S.config.auth_servers || [];
  const change = f => edit(c => { c.auth_servers ||= []; f(c.auth_servers); });
  const open = a => dialog(a ? t('Edit the server') : t('Add a server'), [
    ['name', t('Name'), 'text', t('Office server'), t('Only shown here.')],
    ['kind', t('Type'), 'select', [['radius', 'RADIUS'], ['ldap', 'LDAP / Active Directory']], t('RADIUS needs one shared secret. LDAP needs to know where the users are.')],
    ['address', t('Server'), 'text', '192.168.1.10', t('Host name or address, with :port when it is not the usual one (RADIUS 1812, LDAP 389, LDAPS 636).')],
    ['secret', t('Shared secret'), 'password', saved('auth:' + a?.id + ':secret') ? kept : '', t('The secret entered for this firewall among the clients of the RADIUS server.')],
    ['security', t('Encryption'), 'select', [['starttls', 'STARTTLS'], ['ldaps', 'LDAPS'], ['none', t('None')]], t('Without encryption passwords cross the network readable.')],
    ['own_cert', t('Certificate'), 'check', t('Accept the certificate of the server itself'), t('For a server with a certificate it made itself. Encrypted, but who answers is not checked.')],
    ['base_dn', t('Where the users are'), 'text', 'ou=people,dc=example,dc=com', t('The base DN. Active Directory: for example cn=Users,dc=company,dc=local.')],
    ['attr', t('Name attribute'), 'text', 'uid', t('What holds the user name. Empty: uid. Active Directory: sAMAccountName.')],
    ['bind_dn', t('Account that looks users up'), 'text', 'cn=reader,dc=example,dc=com', t('Empty when the server answers without signing in.')],
    ['bind_password', t('Its password'), 'password', saved('auth:' + a?.id + ':bind') ? kept : ''],
    ['group', t('Only this group'), 'text', '', t('Empty: everyone the server knows. LDAP: the DN of the group (memberOf). RADIUS: the text the server sends in Class or Filter-Id.')],
    ['web', t('On the web page they may'), 'select', [['', t('No access')], ['view', t('View only')], ['admin', t('Full control')]], t('With a RADIUS or LDAP server for the whole company, name a group before giving full control.')],
    ['portal', t('Captive Portal'), 'check', t('Its users may sign in there')],
    ['on', t('Enable'), 'check']],
    { kind: 'radius', security: 'starttls', web: '', on: true, ...a, ...(a && { on: !a.disabled, security: a.security || 'starttls' }), secret: '', bind_password: '' },
    v => change(l => {
      const ldap = v.kind === 'ldap';
      const n = { id: a?.id || 'a' + Date.now().toString(36), name: v.name.trim(), kind: v.kind, address: v.address.trim(), secret: ldap ? '' : v.secret, security: ldap ? v.security : '', own_cert: ldap && v.own_cert,
        base_dn: ldap ? v.base_dn.trim() : '', attr: ldap ? v.attr.trim() : '', bind_dn: ldap ? v.bind_dn.trim() : '', bind_password: ldap ? v.bind_password : '', group: v.group.trim(), web: v.web, portal: v.portal, disabled: !v.on };
      const k = l.findIndex(x => x.id === n.id); if (k < 0) l.push(n); else l[k] = n;
    }).then(() => v.kind === 'ldap' && ensureInstalled('ldap', 'ldap-utils')),
    (k, v) => k === 'secret' ? v.kind === 'radius' : ['security', 'own_cert', 'base_dn', 'attr', 'bind_dn', 'bind_password'].includes(k) ? v.kind === 'ldap' && (k !== 'own_cert' || v.security !== 'none') : true,
    undefined, { two: true, hide: ['secret', 'security', 'own_cert', 'base_dn', 'attr', 'bind_dn', 'bind_password'] });
  const test = a => dialog(t('Test {0}', a.name), [['name', t('User name'), 'text', ''], ['password', t('Password'), 'password']], { name: '', password: '' },
    async v => { await api('POST', 'authsrv/test', { ID: a.id, Name: v.name, Password: v.password }); toast(t('The server accepts this user.')); }, undefined, t('Test'));
  return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Authentication servers')), h('button', { type: 'button', class: 'small', onclick: () => open() }, icon('add'), h('span', {}, t('Add')))),
    table([t('Name'), t('Type'), t('Server'), t('On the web page'), ''], list.map((a, k) => h('tr', { class: a.disabled ? 'off' : '' }, td(h('b', {}, a.name)), td(a.kind.toUpperCase()), td(a.address, 'mono'), td({ view: t('View only'), admin: t('Full control') }[a.web] || t('No access')),
      td(h('span', { class: 'row tools' }, btn(t('Test'), () => test(a), 'small'), tool('edit', t('Edit'), () => open(a)), tool('del', t('Delete'), () => confirm(t('Delete {0}?', a.name)) && act(() => change(l => { l.splice(k, 1); })))))))
      , t('Only the accounts above are used.')));
}

// SSH, the command line from another computer. Nothing is touched until it is
// saved here once; until then the page shows what Ubuntu does.
function sshTab() {
  const box = h('div', {}, h('p', {}, t('Loading…'))), lanIP = () => (S.config.interfaces.find(i => i.type === 'lan')?.address || location.hostname).split('/')[0];
  const draw = now => {
    const own = S.config.ssh, keys = own?.keys || [], admin = S.user.admin;
    // Keys in the home directories of Ubuntu. Until they are in the list they
    // work on their own; after that only the list is accepted.
    const only = !!own?.only;
    const listed = (a, f) => keys.some(k => k.account === a && k.key === f.key);
    const outside = now.accounts.flatMap(a => (a.found || []).filter(f => !listed(a.name, f)).map(f => ({ ...f, account: a.name })));
    const newID = () => Math.random().toString(36).slice(2, 10);
    // Saved here, only the keys in the list are accepted. A key of Ubuntu gets
    // into the list by hand, one at a time: taken in unasked, a stranger's key
    // would pass for one of the owner's.
    const base = () => ({ ...(own ? structuredClone(own) : { enabled: now.running, port: now.port || 22, password: now.password, keys: [] }), only: true });
    const usable = l => now.accounts.some(a => l.some(k => k.account === a.name));
    const accept = f => confirmDialog(t('Accept this key'), h('div', {}, h('p', {}, h('b', {}, f.name || '—'), ` · ${f.account}`), h('p', { class: 'mono gap' }, f.fingerprint),
      h('p', { class: 'gap' }, t('Accept it only if you know whose it is. Whoever holds it can sign in once you apply the changes.'))), t('Accept'),
      () => edit(c => { c.ssh = base(); c.ssh.keys ||= []; c.ssh.keys.push({ id: newID(), name: f.name.replace(/[\x00-\x1f\x7f]/g, ' ').trim().slice(0, 40) || t('Key from Ubuntu'), account: f.account, key: f.key }); }));
    const remove = f => confirmDialog(t('Remove this key from Ubuntu'), h('div', {}, h('p', {}, h('b', {}, f.name || '—'), ` · ${f.account}`), h('p', { class: 'mono gap' }, f.fingerprint),
      h('p', { class: 'gap' }, t('It is taken out of the account at once. Whoever holds it can no longer sign in with it.'))), t('Remove'), () => api('POST', 'ssh/remove', { Account: f.account, Key: f.key }), true);
    if (!now.installed) {
      const why = h('p', { class: 'error', role: 'alert' });
      const b = h('button', { type: 'button', class: 'primary', onclick: () => { b.disabled = true; b.textContent = t('Installing…'); why.textContent = ''; api('POST', 'ssh/install').then(() => { toast(t('Installed')); drawPage(); }, x => { why.textContent = x.message; b.disabled = false; b.textContent = t('Install the packages'); }); } }, t('Install the packages'));
      return [h('section', { class: 'panel' }, h('p', { class: 'gap' }, t('The SSH server is not installed on this machine, so nobody can sign in that way. It is the package openssh-server from the official Ubuntu archive.')), admin ? b : null, why)];
    }
    const accounts = now.accounts.map(a => [a.name, a.name]);
    const addKey = () => dialog(t('Add an SSH key'), [
      ['name', t('Name'), 'text', t('Office laptop'), t('Which computer or person this key belongs to, so you know later which one to remove.')],
      ['account', t('Account'), 'select', accounts, t('The account of Ubuntu this key signs in to.')],
      ['how', t('Key'), 'select', [['new', t('Make a new key for me')], ['paste', t('I already have a key')]], t('A new key is downloaded as a file. AiSense does not keep it: whoever has the file can sign in.')],
      ['key', t('Public key'), 'text', 'ssh-ed25519 AAAA…', t('One line, from the file that ends in .pub.')]],
      { how: 'new', account: accounts[0]?.[0] }, async v => {
        if (!v.name) throw new Error(t('Enter a name.'));
        const pair = v.how === 'new' ? await api('POST', 'ssh/newkey', { Name: v.name }) : null;
        const key = pair ? pair.public : await api('POST', 'ssh/checkkey', { Key: v.key });
        await edit(c => { c.ssh = base(); c.ssh.keys ||= []; c.ssh.keys.push({ id: newID(), name: v.name, account: v.account, key }); });
        if (pair) {
          const url = URL.createObjectURL(new Blob([pair.private], { type: 'application/octet-stream' }));
          h('a', { href: url, download: 'aisense-' + (v.name.normalize('NFD').replace(/[^A-Za-z0-9]+/g, '-').replace(/^-+|-+$/g, '').toLowerCase() || 'ssh') + '.key' }).click();
          setTimeout(() => URL.revokeObjectURL(url), 60000);
          toast(t('Key downloaded. It works after you apply the changes.'));
        }
      }, (k, v) => k !== 'key' || v.how === 'paste', undefined, { hide: ['key'] });
    const port = own ? own.port || 22 : now.port || 22;
    const form = settingsForm([['ssh', t('SSH server'), [
      ['enabled', t('SSH'), 'check', t('Allow signing in by SSH'), t('Leave it off when you do not use the command line: what is off cannot be attacked. This web page does not need it. With SSH off and the web page out of reach, only a screen and keyboard on the machine are left.')],
      ['auth', t('Sign in with'), 'select', [['key', t('Key only (recommended)')], ['password', t('Key or password')]], t('A key is a file on your computer that cannot be guessed. Passwords are tried by programs all day long. Before you choose Key only, add a key below and try it.')],
      ['port', t('Port'), 'text', '22', t('22 is what every program expects. Another port only keeps the log quieter, it does not protect.')]]]],
      { enabled: own ? own.enabled : now.running, auth: (own ? own.password : now.password) ? 'password' : 'key', port: String(port) }, async v => {
        if (!/^\d+$/.test(v.port) || +v.port < 1 || +v.port > 65535) throw new Error(t('Port: a number from 1 to 65535.'));
        if (v.enabled && v.auth === 'key' && !usable(keys)) throw new Error(t('Nobody could sign in: there is no key yet. Add one below first.'));
        await edit(c => { c.ssh = { ...base(), enabled: v.enabled, port: +v.port, password: v.auth === 'password' }; });
      }, (k, v) => k === 'ssh' || k === 'enabled' || v.enabled, t('Saved to draft'));
    const state = now.running ? now.password ? ['warn', t('On, accepts passwords')] : ['pass', t('On, keys only')] : ['', t('Off')];
    return [
      h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Now')), badge(...state)),
        h('p', {}, own ? t('AiSense manages SSH on this machine.') : t('AiSense has not touched SSH: it works the way Ubuntu set it up. Saving this page hands it over to AiSense.')),
        now.running ? h('p', {}, t('To connect, type this on your computer:'), ' ', h('code', { class: 'mono' }, `ssh ${now.port && now.port !== 22 ? `-p ${now.port} ` : ''}${keys.length ? `-i ${t('key-file')} ` : ''}${now.accounts[0]?.name || t('account')}@${lanIP()}`)) : null,
        S.config.web.wan_admin && now.running ? notice(t('Administration on WAN is open, so SSH can be reached from the Internet. Use keys only.')) : null,
        own && admin ? h('div', { class: 'row' }, btn(t('Back to the settings of Ubuntu'), () => confirmDialog(t('Back to the settings of Ubuntu'), h('p', { class: 'gap' }, t('AiSense removes its settings and the keys in this list. Keys in the home directories work again, and Ubuntu usually accepts passwords then.')), t('Go back'), () => edit(c => { delete c.ssh; })))) : null),
      form,
      h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Keys')), admin && accounts.length ? btn(t('Add an SSH key'), addKey) : null),
        table([t('Name'), t('Account'), t('Type'), ''], keys.map(k => h('tr', {}, td(h('b', {}, k.name)), td(k.account, 'mono'), td(k.key.split(' ')[0].replace(/^ssh-/, ''), 'mono'), td(admin ? btn(t('Delete'), () => {
          const left = keys.filter(x => x.id !== k.id);
          if (own.enabled && !own.password && !usable(left)) { toast(t('This is the last key. Nobody could sign in any more: turn SSH off, or allow passwords first.')); return; }
          confirmDialog(t('Delete the key {0}', k.name), h('p', { class: 'gap' }, t('This computer can no longer sign in once you apply the changes.')), t('Delete'), () => edit(c => { c.ssh.keys = c.ssh.keys.filter(x => x.id !== k.id); }), true);
        }, 'small danger') : null))), t('No keys here yet.')),
        outside.length ? [h('h4', {}, t('Keys in Ubuntu that are not in this list')),
          notice(only ? t('These are refused. If you did not add them yourself, somebody else did.') : t('These still work. Accept the ones you know: once SSH is saved here and applied, the others are refused.')),
          table([t('Name'), t('Account'), t('Fingerprint'), ''], outside.map(f => h('tr', {}, td(f.name || '—'), td(f.account, 'mono'), td(f.fingerprint, 'mono'),
            td(admin ? h('span', { class: 'row tools' }, f.options ? h('span', { class: 'dim' }, t('Has options, cannot be taken over')) : btn(t('Accept'), () => accept(f), 'small'), btn(t('Remove from Ubuntu'), () => remove(f), 'small danger')) : null))))] : null)];
  };
  api('GET', 'ssh', undefined, true).then(now => box.replaceChildren(...draw(now).filter(Boolean)), e => { box.textContent = e.message; });
  return [h('p', { class: 'lead above' }, t('The command line of this machine from another computer. For experts; everything else is done on this web page.')), box];
}

let restoreNotes = null;
// Why the attack protection stopped packets, by the counter of the rules.
const stoppedKind = { banned: t('from addresses already blocked'), login: t('SSH login attempts'), nat: t('too many connections to a forwarded port'), flood: t('flood of connections') };
const guardState = { off: ['warn', t('Off'), t('Nothing is watching for attacks. Turn it on under [Firewall, Attack protection](#protect).')],
  calm: ['pass', t('Safe'), t('No attack from the Internet in the last hour.')],
  probed: ['pass', t('Safe, attempts blocked'), t('Someone looked for open ports and was blocked. This is normal for any address on the Internet.')],
  attack: ['block', t('Under attack'), t('Something unusual happened in the last 10 minutes. It is being limited; see the events below.')] };
// Blocked packets per minute over the last hour. The colour tells how serious
// the minute was: everyday blocking, the attack protection at work (more or
// less of it), or a minute an alarm was raised in. Pointing at a bar, or
// tapping it, tells what happened then.
function blockedChart(minutes, alarms = [], chosen = {}) {
  const raised = m => alarms.filter(a => Math.abs(Date.parse(a.time) - Date.parse(m.time)) < 60000);
  const level = m => raised(m).length ? 4 : m.stopped >= 100 ? 3 : m.stopped > 0 ? 2 : 1;
  const W = 720, H = 120, most = Math.max(0, ...minutes.map(m => m.blocked + m.stopped)), top = Math.max(10, most), w = W / 60;
  const g = svg('svg', { viewBox: `0 0 ${W} ${H + 18}`, class: 'bars', role: 'img', 'aria-label': t('Blocked packets per minute') });
  const tip = h('div', { class: 'tip', hidden: true }), box = h('div', { class: 'chart-tip' }, g, tip);
  const show = (i, m) => {
    const v = m.blocked + m.stopped, at = (60 - minutes.length + i + .5) / 60 * 100;
    tip.replaceChildren(h('div', { class: 'dim' }, new Date(m.time).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', hour12: false })), h('b', {}, t('{0} blocked', v.toLocaleString(locale))),
      ...(m.stopped ? [h('div', {}, t('{0} stopped by attack protection', m.stopped.toLocaleString(locale)))] : []),
      ...Object.entries(m.kinds || {}).map(([k, n]) => h('div', { class: 'dim' }, `${n.toLocaleString(locale)} · ${stoppedKind[k] || k}`)),
      // Who was blocked in that minute, and for what.
      ...(m.who || []).map(w => h('div', { class: 'alarm' }, h('span', { class: 'mono' }, w.ip), ` · ${ts(w.reason)}`)),
      // Every kind of attack of that minute, each once.
      ...[...new Map(raised(m).map(a => [a.what, a])).values()].map(a => h('div', { class: 'alarm' }, `${ts(a.what)}. ${ts(a.detail || '')}`)));
    tip.style.left = at > 50 ? '' : at + '%';
    tip.style.right = at > 50 ? 100 - at + '%' : '';
    tip.hidden = false;
  };
  const rest = () => {
    const i = minutes.findIndex(m => m.time === chosen.time);
    if (i < 0) tip.hidden = true; else show(i, minutes[i]);
  };
  g.append(svg('line', { x1: 0, x2: W, y1: H, y2: H }), ...minutes.map((m, i) => {
    const v = m.blocked + m.stopped, y = v ? Math.max(2, v / top * (H - 14)) : 0, b = svg('g', {});
    b.append(svg('rect', { class: 'mark level' + level(m), x: W - (minutes.length - i) * w + 1, y: H - y, width: w - 2, height: y, rx: 2 }),
      svg('rect', { class: 'hit', x: W - (minutes.length - i) * w, y: 0, width: w, height: H }));
    b.addEventListener('pointerenter', e => { if (e.pointerType === 'mouse') show(i, m); });
    b.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') rest(); });
    b.addEventListener('click', () => { chosen.time = chosen.time === m.time ? '' : m.time; if (chosen.time) show(i, m); else tip.hidden = true; });
    return b;
  }));
  const label = (x, y, anchor, text) => { const e = svg('text', { x, y, 'text-anchor': anchor }); e.textContent = text; g.append(e); };
  label(0, 10, 'start', t('highest {0}', most.toLocaleString(locale))); label(0, H + 14, 'start', t('1 hour ago')); label(W, H + 14, 'end', t('now'));
  rest();
  return box;
}
function protection() {
  const chosen = {}; // the minute tapped in the graph, kept while the page is redrawn
  const p = S.config.protect || {}, live = h('div', {}, t('Loading…'));
  const durations = [[10, t('{0} minutes', 10)], [60, t('1 hour')], [360, t('6 hours')], [1440, t('1 day')], [10080, t('7 days')]];
  const left = u => span(Math.max(60, (Date.parse(u) - Date.parse(S.status.time)) / 1000));
  const block = ip => dialog(t('Block an address'), [['ip', t('IP address'), 'text', '203.0.113.7', t('The address may then open no connection from the Internet to this network. Your machines can still reach it. An IPv6 address is blocked together with its whole /64, because its user can take any other address in it.')],
    ['minutes', t('Block for'), 'select', durations.map(([v, n]) => [String(v), n]), t('It is let in again by itself afterwards. To block for good, make a rule.')]],
    { ip, minutes: '1440' }, async v => { await api('POST', 'bans', { IP: v.ip, Minutes: +v.minutes }); await load(); }, undefined, t('Block'));
  const cutOff = () => dialog(t('Cut a device off the Internet'), [['ip', t('IP address'), 'text', '192.168.1.20', t('The device loses the Internet for a while and keeps the local network. It must be connected to this firewall, not behind another router.')],
    ['minutes', t('Cut off for'), 'select', [[15, t('{0} minutes', 15)], [30, t('{0} minutes', 30)], [60, t('1 hour')]].map(([v, n]) => [String(v), n])]],
    { ip: '', minutes: '60' }, async v => { await api('POST', 'quarantine', { IP: v.ip, Minutes: +v.minutes }); await load(); }, undefined, t('Cut off'));
  const load = async () => {
    let r;
    try { r = await api('GET', 'protection', undefined, true); } catch (e) { live.textContent = e.message; return; }
    const [kind, name, text] = guardState[r.state], hour = k => (r.hour[k] || 0).toLocaleString(locale);
    const stat = (label, value, small) => h('div', { class: 'panel stat' }, h('div', { class: 'label' }, label), h('b', {}, value), h('small', {}, small));
    const known = new Set(r.known);
    // What is going on, said when pointing at the label.
    const mood = badge(kind, name);
    if (r.state === 'attack' && r.alarms[0]) mood.title = `${when(r.alarms[0].time)}: ${ts(r.alarms[0].what)}. ${ts(r.alarms[0].detail || '')}`;
    live.replaceChildren(...[h('section', { class: 'panel' }, h('div', { class: 'row' }, h('h3', {}, t('Is my network safe?')), mood), h('p', { class: 'dim gap' }, text),  h('h4', {}, t('Blocked packets per minute')), blockedChart(r.minutes, r.alarms, chosen)),
      h('div', { class: 'grid' }, stat(t('Blocked addresses'), String(r.bans.length), t('now')), stat(t('Blocked packets'), hour('g_c_blocked'), t('no rule allows them, last hour')),
        stat(t('Port scans'), hour('g_c_scan'), t('addresses caught, last hour')), stat(t('Too many connections'), ((r.hour.g_c_nat || 0) + (r.hour.g_c_flood || 0) + (r.hour.g_c_login || 0)).toLocaleString(locale), t('stopped, last hour'))),
      r.alarms.length ? h('section', { class: 'panel' }, h('h3', {}, t('Events')), table([t('Time'), t('What happened'), t('Details')], r.alarms.map(a => h('tr', {}, td(when(a.time), 'nowrap'), td(ts(a.what)), td(ts(a.detail)))))) : null,
      h('section', { class: 'panel' }, h('h3', {}, t('Blocked addresses')), table(['IP', t('Reason'), t('Time left'), ''], r.bans.map(b => h('tr', {}, td(b.ip + (b.net ? '/64' : ''), 'mono'), td(ts(b.reason)), td(left(b.until)), td(btn(t('Unblock'), () => act(async () => { await api('DELETE', 'bans/' + b.ip); await load(); }, t('{0} is no longer blocked', b.ip)), 'small')))), t('Nobody is blocked right now.'))),
      h('section', { class: 'panel' }, h('div', { class: 'row' }, h('h3', {}, t('Devices cut off the Internet')), btn(t('Cut a device off'), cutOff, 'small')), table(['IP', 'MAC', t('Reason'), t('Time left'), ''], r.cut.map(c => h('tr', {}, td(c.ip, 'mono'), td(c.mac, 'mono'), td(ts(c.reason)), td(left(c.until)), td(btn(t('Let out'), () => act(async () => { await api('DELETE', 'quarantine/' + c.mac); await load(); }, t('{0} has Internet again', c.ip)), 'small')))), t('No device is cut off.'))),
      (r.logs.top_blocked_sources || []).length ? h('section', { class: 'panel' }, h('h3', {}, t('Most blocked in the last hour')), h('div', { class: 'cols' },
        table([t('Source'), t('Times'), ''], r.logs.top_blocked_sources.map(x => h('tr', {}, td(x.key, 'mono'), td(x.count.toLocaleString(locale), 'num'), td(known.has(x.key) || x.key.startsWith('fe80') ? '' : btn(t('Block'), () => block(x.key), 'small'))))),
        table([t('Port'), t('Times')], (r.logs.top_blocked_ports || []).map(x => h('tr', {}, td(x.key, 'mono'), td(x.count.toLocaleString(locale), 'num')))))) : null].filter(Boolean));
  };
  load();
  const timer = setInterval(() => { if (!live.isConnected) clearInterval(timer); else if (!document.hidden && !document.querySelector('dialog')) load(); }, 5000);
  const num = (k, d) => String(p[k] || d), pick = (l, unit) => ({ groups: [['', l.map(n => [String(n), unit(n)])]], other: t('Enter another value…'), hint: String(l[1]) });
  const keys = ['scan_ports', 'ban_minutes', 'ban2_minutes', 'ban3_minutes', 'ban4_minutes', 'logins', 'admin_tries', 'admin_minutes', 'conn_rate', 'conn_max', 'flood'];
  return [head(t('Attack protection'), t('Notices attacks from the Internet, blocks the attacker for a while and tells you.'), btn(t('Block an address'), () => block(''), 'primary')), live,
    settingsForm([['main', t('Settings'), [
      ['enabled', t('Enable'), 'check', t('Protect against attacks from the Internet'), t('Watches WAN for scans and floods, and every network for password guessing, over IPv4 and IPv6. A machine in your LAN never loses its Internet.')],
      ['inside', t('Shut out machines inside that probe the firewall'), 'check', undefined, t('A machine of your network that tries many ports of this firewall loses its way to it for a while. DHCP, names and the Internet keep working. Trusted addresses and management ports are left alone.')], ['alerts', t('Alerts'), 'check', t('Show unusual events on the Overview page'), t('For floods, many logins, and a sudden rise of connections or blocked packets. Ordinary port scans are only counted here, because every Internet address sees them all day.')],
      ['ban_minutes', t('Block attackers for'), 'pick', { groups: [['', durations.map(([v, n]) => [String(v), n])]], other: t('Enter another value…'), hint: '120' }, t('In minutes when you enter your own value. One hour is enough to make scanning useless, and short enough if an address is blocked by mistake.')],
      ['escalate', t('Repeat offenders'), 'check', t('Block them longer each time'), t('An address of the Internet that comes back within a week is blocked longer, as set below. 7 days at most: addresses change hands.')],
      ...[['ban2_minutes', t('Second time')], ['ban3_minutes', t('Third time')], ['ban4_minutes', t('Fourth time and later')]].map(([k, n]) => [k, n, 'pick', { groups: [['', durations.map(([v, l]) => [String(v), l])]], other: t('Enter another value…'), hint: '120' }]),
      ['trusted', t('Never block'), 'lines', undefined, t('One IPv4 or IPv6 address or network per line, for example your office. They are neither blocked nor limited.')]]],
    ['scan', t('Scans and logins'), [
      ['scan_ports', t('Closed ports tried'), 'pick', pick([5, 10, 20, 50], n => t('{0} per minute', n)), t('An address that tries more different closed ports than this within a minute is blocked. Normal visitors try one or two.')],
      ['logins', t('SSH connections'), 'pick', pick([3, 6, 10, 20], n => t('{0} per minute', n)), t('An address on WAN that opens more is blocked. From inside, more than 20 per minute are only slowed down, so you cannot lock yourself out.')],
      ['admin_tries', t('Wrong passwords'), 'pick', pick([3, 5, 10, 20], String), t('Counts SSH and the AiSense page together, from the LAN and from outside. An address with this many within 10 minutes may not sign in for a while. A correct password sets the count back to zero.')],
      ['admin_minutes', t('Block a LAN machine for'), 'pick', { groups: [['', [[5, t('{0} minutes', 5)], [15, t('{0} minutes', 15)], [60, t('1 hour')]].map(([v, n]) => [String(v), n])]], other: t('Enter another value…'), hint: '30' }, t('It only loses SSH and signing in to AiSense; its Internet goes on. The time doubles each time it happens again within a day, up to 1 hour. To be sure you can always get in, add your own machine under Never block.')]]],
    ['nat', t('Forwarded ports, and IPv6 machines opened by a rule on WAN'), [
      ['conn_rate', t('New connections per address'), 'pick', pick([60, 300, 1000, 3000], n => t('{0} per minute', n)), t('More than this is dropped, the rest goes on. Opening a web page takes 5 to 30. Raise it if many people reach you from one address, such as an office.')],
      ['conn_max', t('Open connections per address'), 'pick', pick([50, 200, 500, 2000], String), t('Stops one address from using up your server by holding connections open.')],
      ['flood', t('New connections altogether'), 'pick', pick([100, 300, 1000, 5000], n => t('{0} per second', n)), t('Protects the machine behind the port when many addresses attack at once. Visitors may be refused during such an attack. A flood that fills your whole line can only be stopped by your provider.')]]]],
    { enabled: !p.disabled, inside: !p.no_inside, alerts: !p.no_alerts, trusted: p.trusted || [], scan_ports: num('scan_ports', 10), ban_minutes: num('ban_minutes', 60), logins: num('logins', 6), admin_tries: num('admin_tries', 5), admin_minutes: num('admin_minutes', 15), conn_rate: num('conn_rate', 300), conn_max: num('conn_max', 200), flood: num('flood', 300), escalate: !p.no_escalate, ban2_minutes: num('ban2_minutes', 360), ban3_minutes: num('ban3_minutes', 1440), ban4_minutes: num('ban4_minutes', 10080) },
    v => edit(c => { c.protect = { disabled: !v.enabled, no_inside: !v.inside, no_alerts: !v.alerts, trusted: v.trusted, no_escalate: !v.escalate }; for (const k of keys) { if (!/^\d+$/.test(v[k])) throw new Error(t('Enter whole numbers only.')); c.protect[k] = +v[k]; } }),
    (k, v) => k === 'main' || k === 'enabled' || v.enabled, t('Saved to the draft. Press Apply to put it into effect.'))];
}

// Block lists, laid out like pfBlockerNG: what happened, the lists of
// addresses and of names, ready-made sources, and the admin's own entries.
const listGroups = { ads: t('Ads'), tracking: t('Tracking'), malware: t('Malware'), attack: t('Attacks'), spam: t('Spam'), family: t('Adult and gambling'), country: t('Country'), other: t('Other') };
const kindNames = { ip4: 'IPv4', ip6: 'IPv6', dns: 'DNS' };
const gh = 'https://raw.githubusercontent.com/';
const hagezi = 'https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/';
// Ready-made lists to pick from. Their makers set the terms of use.
const feeds = [
  { id: 'stevenblack', kind: 'dns', group: 'ads', name: 'StevenBlack', url: gh + 'StevenBlack/hosts/master/hosts', site: 'https://github.com/StevenBlack/hosts', recommended: true, about: t('Ads and some malware. A good first choice that rarely breaks a page.') },
  { id: 'oisdsmall', kind: 'dns', group: 'ads', name: 'OISD small', url: 'https://small.oisd.nl', site: 'https://oisd.nl/', about: t('Ads and trackers, made to break as little as possible.') },
  { id: 'oisdbig', kind: 'dns', group: 'ads', name: 'OISD big', url: 'https://big.oisd.nl', site: 'https://oisd.nl/', about: t('Much larger: blocks more, and now and then something you wanted.') },
  { id: 'adguard', kind: 'dns', group: 'ads', name: 'AdGuard DNS filter', url: 'https://adguardteam.github.io/HostlistsRegistry/assets/filter_1.txt', site: 'https://github.com/AdguardTeam/AdGuardSDNSFilter', about: t('The list of AdGuard DNS: ads and trackers.') },
  { id: 'hagezipro', kind: 'dns', group: 'ads', name: 'HaGeZi Pro', url: hagezi + 'wildcard/pro-onlydomains.txt', site: 'https://github.com/hagezi/dns-blocklists', about: t('Ads, trackers and more, large and actively kept.') },
  { id: 'adaway', kind: 'dns', group: 'ads', name: 'AdAway', url: 'https://adaway.org/hosts.txt', site: 'https://adaway.org/', about: t('Small list of ads in phone apps.') },
  { id: 'yoyo', kind: 'dns', group: 'ads', name: 'Peter Lowe', url: 'https://pgl.yoyo.org/adservers/serverlist.php?hostformat=hosts&showintro=0&mimetype=plaintext', site: 'https://pgl.yoyo.org/adservers/', about: t('Small, careful list of ad servers.') },
  { id: 'easyprivacy', kind: 'dns', group: 'tracking', name: 'EasyPrivacy', url: 'https://v.firebog.net/hosts/Easyprivacy.txt', site: 'https://easylist.to/', recommended: true, about: t('Servers that follow what you do across web pages.') },
  { id: 'frogeye', kind: 'dns', group: 'tracking', name: 'Frogeye first-party trackers', url: 'https://hostfiles.frogeye.fr/firstparty-trackers-hosts.txt', site: 'https://hostfiles.frogeye.fr/', about: t('Trackers disguised as part of the page you visit.') },
  { id: 'phishing', kind: 'dns', group: 'malware', name: 'Phishing filter', url: 'https://malware-filter.gitlab.io/malware-filter/phishing-filter-hosts.txt', site: 'https://gitlab.com/malware-filter/phishing-filter', recommended: true, about: t('Fake sites that steal passwords and card numbers.') },
  { id: 'tifmedium', kind: 'dns', group: 'malware', name: 'HaGeZi Threat Intelligence', url: hagezi + 'wildcard/tif.medium-onlydomains.txt', site: 'https://github.com/hagezi/dns-blocklists', about: t('Malware, phishing and scams. Large.') },
  { id: 'porn', kind: 'dns', group: 'family', name: 'StevenBlack adult', url: gh + 'StevenBlack/hosts/master/alternates/porn-only/hosts', site: 'https://github.com/StevenBlack/hosts', about: t('Adult sites, for a network with children.') },
  { id: 'gambling', kind: 'dns', group: 'family', name: 'StevenBlack gambling', url: gh + 'StevenBlack/hosts/master/alternates/gambling-only/hosts', site: 'https://github.com/StevenBlack/hosts', about: t('Betting and casino sites.') },
  { id: 'firehol1', kind: 'ip4', group: 'malware', name: 'FireHOL level 1', url: 'https://iplists.firehol.org/files/firehol_level1.netset', site: 'https://iplists.firehol.org/?ipset=firehol_level1', recommended: true, about: t('A careful mix of the most dangerous networks, made to block very little by mistake. A good first choice; it already holds Spamhaus DROP.') },
  { id: 'drop4', kind: 'ip4', group: 'malware', name: 'Spamhaus DROP', url: 'https://www.spamhaus.org/drop/drop.txt', site: 'https://www.spamhaus.org/blocklists/do-not-route-or-peer/', recommended: true, about: t('Networks run by criminals: spam, malware and botnet control. Very few mistakes.') },
  { id: 'drop6', kind: 'ip6', group: 'malware', name: 'Spamhaus DROP IPv6', url: 'https://www.spamhaus.org/drop/dropv6.txt', site: 'https://www.spamhaus.org/blocklists/do-not-route-or-peer/', recommended: true, about: t('The same for IPv6.') },
  { id: 'etcomp', kind: 'ip4', group: 'attack', name: 'Emerging Threats compromised', url: 'https://rules.emergingthreats.net/blockrules/compromised-ips.txt', site: 'https://rules.emergingthreats.net/', recommended: true, about: t('Machines known to be taken over and used to attack others.') },
  { id: 'cins', kind: 'ip4', group: 'attack', name: 'CINS Army', url: 'https://cinsscore.com/list/ci-badguys.txt', site: 'https://cinsscore.com/', about: t('Addresses that probe and attack many networks. Useful when you forward ports to a server.') },
  { id: 'blde', kind: 'ip4', group: 'attack', name: 'blocklist.de', url: 'https://lists.blocklist.de/lists/all.txt', site: 'https://www.blocklist.de/', direction: 'in', about: t('Addresses that recently guessed passwords or attacked servers. Changes fast; only blocks what comes in.') },
  { id: 'ipsum3', kind: 'ip4', group: 'attack', name: 'IPsum level 3', url: gh + 'stamparm/ipsum/master/levels/3.txt', site: 'https://github.com/stamparm/ipsum', about: t('Addresses named by at least three other lists.') },
  { id: 'blmail', kind: 'ip4', group: 'spam', name: 'blocklist.de mail', url: 'https://lists.blocklist.de/lists/mail.txt', site: 'https://www.blocklist.de/', direction: 'in', about: t('Addresses that attacked mail servers or sent spam. Only useful when you run a mail server.') },
  { id: 'sfs', kind: 'ip4', group: 'spam', name: 'StopForumSpam toxic', url: 'https://www.stopforumspam.com/downloads/toxic_ip_cidr.txt', site: 'https://www.stopforumspam.com/downloads', direction: 'in', about: t('Networks that send spam to forums and contact forms. For people who run a web site.') },
  { id: 'tor', kind: 'ip4', group: 'other', name: 'Tor exit nodes', url: 'https://check.torproject.org/torbulkexitlist', site: 'https://blog.torproject.org/', direction: 'in', about: t('The addresses where the anonymous Tor network comes out. Blocking them keeps anonymous visitors off your server; they are not all bad.') },
];
const wayNames = { '': t('Both ways'), in: t('Incoming'), out: t('Outgoing') };
const actionNames = { '': t('Block'), watch: t('Watch only'), allow: t('Allow') };
let blockTab = 'overview', blockIP = 'ip4', blockAlerts = 'ip', blockFeed = '', blockSpan = '1440';
const blockEdit = change => edit(c => { const b = c.blocklists = c.blocklists || {}; b.lists = b.lists || []; b.allow = b.allow || []; b.deny = b.deny || []; change(b); });
const addLists = add => blockEdit(b => { if (!b.lists.length) b.enabled = true; b.lists.push(...add); });
const amount = n => (n || 0).toLocaleString(locale);
let regions;
const countryName = cc => { try { return cc ? (regions ||= new Intl.DisplayNames([locale], { type: 'region' })).of(cc) : ''; } catch { return cc; } };
const withCountry = (address, cc) => h('div', {}, address, cc ? h('div', { class: 'dim' }, countryName(cc)) : null);
const blockGo = k => { if (document.querySelector('.page-form.dirty') && !confirm(t('Leave without saving?'))) return; blockTab = k; drawPage(); };
// Refreshes a box every few seconds for as long as it is on the page.
function refreshing(box, path, draw, every = 5000) {
  const load = () => api('GET', path(), undefined, true).then(draw, e => { box.textContent = e.message; });
  load();
  const timer = setInterval(() => { if (!box.isConnected) clearInterval(timer); else if (!document.hidden && !document.querySelector('dialog') && !box.contains(document.activeElement)) load(); }, every);
  return load;
}
const spanPick = change => { const s = h('select', { onchange: () => { blockSpan = s.value; change(); } }, [['60', t('1 hour')], ['1440', t('1 day')], ['10080', t('7 days')]].map(([v, n]) => h('option', { value: v }, n))); s.value = blockSpan; return h('label', {}, h('span', {}, t('Time span')), s); };
const blockName = id => id === 'deny' ? t('Your own entries') : (S.config.blocklists?.lists || []).find(l => l.id === id)?.name || id;

// What this page does, for someone who has never met block lists: shown while
// the pointer is on the "i" next to the title, or after a tap on it.
function blockHelp() {
  const open = h('button', { type: 'button', class: 'info', 'aria-label': t('How does this work?'), onclick: () => open.focus() }, 'i');
  return h('span', { class: 'help' }, open, h('div', { class: 'help-box', role: 'tooltip' },
    h('p', {}, t('Security groups and volunteers keep lists of places on the Internet that do harm: servers that steer infected machines, attackers, spam senders, advertising and tracking servers, fake sites. AiSense downloads the lists you choose, keeps them up to date, and stops your network from talking to what they name. It protects every machine behind it, with nothing to install on them.')),
    h('ul', {},
      h('li', {}, h('b', {}, t('IP lists')), ' — ', t('name addresses (numbers such as 203.0.113.5). A connection to or from one is refused by the firewall, whatever program makes it. Best against malware and attackers.')),
      h('li', {}, h('b', {}, t('DNS lists')), ' — ', t('name sites (such as ads.example.com). A machine that asks for one is told it does not exist. Best against ads, tracking and fake sites.')),
      h('li', {}, h('b', {}, t('Allow & block')), ' — ', t('your own entries. When a page or program stops working, look it up under Alerts and press Allow.'))),
    h('p', {}, t('To start: open Sources, press "Add the recommended ones", then Apply. Block lists are no virus scanner: they cannot stop what comes from a place nobody has listed yet.'))));
}
function blockPage() {
  const b = S.config.blocklists || {}, lists = b.lists || [], count = k => lists.filter(l => (l.kind === 'dns') === (k === 'dns')).length;
  const tabs = [['overview', t('Overview')], ['alerts', t('Alerts')], ['ip', 'IP', count('ip')], ['dns', 'DNS', count('dns')], ['feeds', t('Sources')], ['mine', t('Allow & block'), (b.allow || []).length + (b.deny || []).length], ['settings', t('Settings')]];
  const body = { overview: blockOverview, alerts: blockAlertTab, ip: blockIPTab, dns: blockDNSTab, feeds: blockFeeds, mine: blockMine, settings: blockSettings }[blockTab](b, lists);
  return [head([t('Block lists'), blockHelp()], t('Keeps every machine on your network away from known harmful, advertising and tracking places on the Internet, using lists that others keep up to date.')),
    (lists.length || (b.deny || []).length) && !b.enabled ? notice(t('Block lists are turned off, so nothing here is blocked. Turn them on under Settings.')) : null,
    tabBar(tabs, blockTab, blockGo), body];
}

// Ranked lines with a bar each: how they compare is seen before it is read.
// The bars go from calm to red with their length, so the worst stand out.
function ranking(title, rows, about) {
  const top = Math.max(1, ...rows.map(r => r.count));
  return h('section', { class: 'panel' }, h('h3', {}, title), about ? h('p', { class: 'dim' }, about) : null,
    rows.length ? h('ol', { class: 'rank' }, rows.map(r => h('li', {}, h('div', { class: 'what' }, r.code ? h('span', { class: 'cc' }, r.code) : null, h('span', { class: r.mono ? 'mono' : '' }, r.label), r.note ? h('span', { class: 'dim' }, r.note) : null),
      h('b', {}, amount(r.count)), svg('svg', { class: 'level' + Math.min(4, Math.ceil(r.count / top * 4) || 1), 'aria-hidden': 'true' }, svg('rect', { width: (r.count / top * 100).toFixed(1) + '%', height: 6, rx: 3 })))))
      : h('p', { class: 'dim empty' }, t('None')));
}
// Blocked attempts over time, both kinds stacked in one bar.
function timelineChart() {
  const el = h('div', { class: 'chart timeline' });
  let data = [], hover = null;
  const at = x => new Date(x.time).toLocaleString(locale, { hour12: false, hour: '2-digit', minute: '2-digit', ...(blockSpan === '10080' ? { day: '2-digit', month: '2-digit' } : {}) });
  const draw = () => {
    const W = Math.max(el.clientWidth, 280), H = 200, L = 46, R = 6, T = 10, B = 22;
    const most = Math.max(4, ...data.map(x => x.addresses + x.names)), mag = 10 ** Math.floor(Math.log10(most)), max = [1, 2, 4, 6, 8, 10].map(m => m * mag).find(m => m >= most);
    const step = (W - L - R) / (data.length || 1), wide = Math.max(2, step - 2), y = v => H - B - v / max * (H - T - B);
    const g = svg('svg', { class: 'plot', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': t('Blocked over time') });
    for (const f of [0, .5, 1]) g.append(svg('line', { class: 'gridline', x1: L, x2: W - R, y1: y(max * f), y2: y(max * f) }), svg('text', { x: L - 8, y: y(max * f) + 4, 'text-anchor': 'end' }, amount(max * f)));
    // A bar from "from" up to "to", round at the top when nothing sits on it.
    const bar = (x, from, to, kind, round) => { if (to <= from) return; const a = y(to), c = y(from) - (from ? 2 : 0), r = round ? Math.min(4, wide / 2, Math.max(0, c - a)) : 0;
      if (c > a) g.append(svg('path', { class: kind, d: `M${x} ${c}V${a + r}Q${x} ${a} ${x + r} ${a}H${x + wide - r}Q${x + wide} ${a} ${x + wide} ${a + r}V${c}Z` })); };
    data.forEach((d, i) => { const x = L + i * step + 1; bar(x, 0, d.addresses, 'down', !d.names); bar(x, d.addresses, d.addresses + d.names, 'up', true); });
    for (const i of data.length ? (W < 480 ? [0, data.length - 1] : [0, 12, 24, 36, data.length - 1]) : []) g.append(svg('text', { x: L + i * step + (i ? wide : 0), y: H - 5, 'text-anchor': !i ? 'start' : i === data.length - 1 ? 'end' : 'middle' }, i === data.length - 1 ? t('now') : at(data[i])));
    const out = [g];
    const d = data[hover];
    if (d) {
      const x = L + hover * step + step / 2;
      g.append(svg('line', { class: 'cross', x1: x, x2: x, y1: T, y2: H - B }));
      const tip = h('div', { class: 'tip' }, h('div', { class: 'dim' }, at(d)), [['down', t('Blocked by IP address'), d.addresses], ['up', t('Blocked by domain name'), d.names]].map(([c, n, v]) => h('div', {}, h('span', { class: 'key' }, h('i', { class: c }), h('b', {}, amount(v)), h('span', { class: 'dim' }, n)))));
      tip.style.left = x > W / 2 ? '' : x + 10 + 'px';
      tip.style.right = x > W / 2 ? W - x + 10 + 'px' : '';
      out.push(tip);
    }
    el.replaceChildren(...out);
  };
  el.addEventListener('pointermove', e => { const x = e.clientX - el.getBoundingClientRect().left, W = el.clientWidth; const i = Math.floor((x - 46) / ((W - 52) / (data.length || 1))); hover = i >= 0 && i < data.length ? i : null; draw(); });
  el.addEventListener('pointerleave', () => { hover = null; draw(); });
  return { el, set: d => { data = d; draw(); } };
}
function blockOverview(b, lists) {
  const box = h('div', { class: 'blockview' }, t('Loading…')), graph = timelineChart();
  const stat = (label, value, small, kind) => h('div', { class: 'panel stat hero' + (kind ? ' ' + kind : '') }, h('div', { class: 'label' }, label), h('b', {}, amount(value)), h('small', {}, small));
  const load = async () => {
    let r, s;
    try { [r, s] = await Promise.all([api('GET', 'blocklists/report?minutes=' + blockSpan, undefined, true), api('GET', 'blocklists', undefined, true)]); } catch (e) { box.textContent = e.message; return; }
    const state = id => id === 'deny' ? s.deny : s.lists.find(x => x.id === id) || {};
    const all = [...lists, ...((b.deny || []).length ? [{ id: 'deny', name: t('Your own entries') }] : [])].filter(l => l.action !== 'allow');
    const rows = all.map(l => h('tr', { class: l.disabled ? 'off' : '' },
      td(l.name), td(kindNames[l.kind] || ''), td(listGroups[l.group] || ''), td(l.id === 'deny' ? amount((b.deny || []).length) : amount(state(l.id).count), 'num'),
      td(l.kind === 'dns' ? '—' : t('{0} in, {1} out', amount(state(l.id).blocked_in), amount(state(l.id).blocked_out))), td(amount(r.by_list[l.id]), 'num')));
    const groups = {};
    for (const l of all) if (r.by_list[l.id]) groups[l.group || 'other'] = (groups[l.group || 'other'] || 0) + r.by_list[l.id];
    const ordered = l => l.filter(x => x.count).sort((a, b) => b.count - a.count).slice(0, 8);
    const addressLists = lists.filter(l => l.kind !== 'dns' && !l.disabled && l.action !== 'allow');
    const nameLists = lists.filter(l => l.kind === 'dns' && !l.disabled && l.action !== 'allow');
    const span = { 60: t('1 hour'), 1440: t('1 day'), 10080: t('7 days') }[blockSpan];
    box.replaceChildren(h('div', { class: 'grid tiles' },
      stat(t('Blocked by IP address'), r.count.addresses, t('in the last {0}', span), 'down'),
      stat(t('Blocked by domain name'), r.count.names, b.no_name_log ? t('recording is off') : t('in the last {0}', span), 'up'),
      stat(t('Bad IP addresses on the lists'), addressLists.reduce((n, l) => n + (state(l.id).count || 0), 0), t('IP lists: {0}', addressLists.length), 'down'),
      stat(t('Domains on the lists'), s.names, t('DNS lists: {0}', nameLists.length), 'up')),
      h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('Blocked over time')), h('div', { class: 'legend' }, [['down', t('Blocked by IP address')], ['up', t('Blocked by domain name')]].map(([c, n]) => h('span', { class: 'key' }, h('i', { class: c }), n)))), graph.el),
      h('div', { class: 'duo' },
        ranking(t('Countries blocked most'), ordered(r.top.countries || []).map(x => ({ code: x.key, label: countryName(x.key), count: x.count })), s.geo.count ? t('Of the connections; names have no country.') : s.geo.error ? t('GeoIP: {0}', ts(s.geo.error)) : t('Countries are shown after you add a MaxMind key under Settings.')),
        ranking(t('Kinds of threat'), ordered(Object.entries(groups).map(([k, n]) => ({ label: listGroups[k] || k, count: n })))),
        ranking(t('Addresses blocked most'), ordered(r.top.outside || []).map(x => ({ label: x.key, mono: true, code: x.country, note: countryName(x.country), count: x.count }))),
        ranking(t('Names blocked most'), ordered(r.top.names || []).map(x => ({ label: x.key, mono: true, count: x.count }))),
        ranking(t('Machines stopped most'), ordered(r.top.machines || []).map(x => ({ label: x.key, mono: true, count: x.count }))),
        ranking(t('Lists that blocked most'), ordered(all.map(l => ({ label: l.name, count: r.by_list[l.id] || 0 }))))),
      h('section', { class: 'panel' }, h('h3', {}, t('By list')), table([t('List'), t('Type'), t('Group'), t('Entries'), t('Blocked packets'), t('Times in the logs')], rows, t('No lists yet. Open Sources and pick some.'))));
    graph.set(r.timeline);
  };
  load();
  const timer = setInterval(() => { if (!box.isConnected) clearInterval(timer); else if (!document.hidden && !box.contains(document.activeElement)) load(); }, 5000);
  return [tabBarSmall([['60', t('1 hour')], ['1440', t('1 day')], ['10080', t('7 days')]], blockSpan, k => { blockSpan = k; drawPage(); }), box];
}

// Lets something through from a line of the log.
function allowFromLog(value) {
  act(() => blockEdit(b => { if (!b.allow.some(x => x.value === value)) b.allow.push({ value, note: t('allowed from the alerts') }); }), t('Saved to the draft. Press Apply to put it into effect.'));
}
function blockAlertTab(b) {
  const box = h('div', {}, t('Loading…')), allowed = new Set((b.allow || []).map(x => x.value));
  let search = '', report;
  const show = () => {
    if (!report) return;
    const has = (...v) => !search || v.join(' ').toLowerCase().includes(search);
    const allow = v => !S.user.admin ? '' : allowed.has(v) ? h('span', { class: 'dim' }, t('Allowed')) : btn(t('Allow'), () => allowFromLog(v), 'small');
    const wans = new Set(wansOf(S.config).map(i => i.device));
    box.replaceChildren(h('section', { class: 'panel' }, blockAlerts === 'ip'
      ? table([t('Time'), t('Action'), t('Direction'), t('Source'), t('Destination'), t('Protocol'), t('List'), ''], report.addresses.map(e => { const list = e.rule.slice(5), coming = wans.has(e.in) || e.in.startsWith('pppoe'), far = coming ? e.src : e.dst;
          return [e, list, coming, far]; }).filter(([e, list]) => has(e.src, e.dst, blockName(list))).map(([e, list, coming, far]) => h('tr', {}, td(when(e.time), 'nowrap'), td(e.action === 'match' ? badge('warn', t('Watched')) : badge('block', t('Block'))), td(coming ? t('Incoming') : t('Outgoing')),
            td(withCountry(e.src + (e.src_port ? ':' + e.src_port : ''), coming ? e.country : ''), 'mono'), td(withCountry(e.dst + (e.dst_port ? ':' + e.dst_port : ''), coming ? '' : e.country), 'mono'), td(e.proto), td(blockName(list)), td(allow(far)))), t('Nothing was blocked in this time.'))
      : table([t('Time'), t('Name'), t('Machine'), t('List'), ''], report.names.filter(x => has(x.name, x.client, blockName(x.list))).map(x => h('tr', {}, td(when(x.time), 'nowrap'), td(x.name, 'mono'), td(x.client, 'mono'), td(blockName(x.list)), td(allow(x.name)))),
          b.no_name_log ? t('Recording of blocked names is turned off under Settings.') : t('No blocked name was asked for in this time.'))));
  };
  const load = () => api('GET', 'blocklists/report?minutes=' + blockSpan, undefined, true).then(r => { report = r; show(); }, e => { box.textContent = e.message; });
  load();
  const timer = setInterval(() => { if (!box.isConnected) clearInterval(timer); else if (!document.hidden && !box.contains(document.activeElement)) load(); }, 5000);
  const find = h('input', { placeholder: t('A word, IP or MAC'), oninput: () => { search = find.value.trim().toLowerCase(); show(); } });
  return [tabBarSmall([['ip', 'IP'], ['dns', 'DNS']], blockAlerts, k => { blockAlerts = k; drawPage(); }),
    h('div', { class: 'form' }, spanPick(load), h('label', {}, h('span', {}, t('Search the log')), find)),
    h('p', { class: 'dim gap' }, blockAlerts === 'ip' ? t('At most a few lines a second are kept for each list; the counters under Overview are exact.') : t('One line for each blocked question. The same program may ask again and again.')), box];
}
// Choices inside a tab, which do not rename the browser tab.
const tabBarSmall = (tabs, at, pick) => h('div', { class: 'row gap' }, tabs.map(([k, n, c]) => btn(c ? `${n} (${c})` : n, () => pick(k), 'small' + (k === at ? ' primary' : ''))));

function listDialog(l, kind) {
  const dns = (l?.kind || kind) === 'dns';
  dialog(l ? t('Edit list') : t('Add list'), [
    ['name', t('Name'), 'text', '', t('A name you will recognise, shown in the logs.')],
    ['url', t('Address of the list'), 'text', 'https://example.com/list.txt', dns ? t('A text file of names: one per line, a hosts file, or the lines ad blockers use.') : t('A text file with one IP address or network per line. Private addresses in it are ignored.')],
    ...(dns ? [] : [['kind', t('Version of IP'), 'select', [['ip4', 'IPv4'], ['ip6', 'IPv6']], t('Only addresses of this version are taken from the file.')]]),
    ['group', t('Group'), 'select', Object.entries(listGroups), t('Only for sorting the lists.')],
    ['action', t('Action'), 'select', Object.entries(actionNames).filter(([k]) => !dns || k !== 'watch'), dns ? t('Block: the names do not exist for your network. Allow: these names are never blocked, whatever other lists say.') : t('Block: connections are stopped. Watch only: they are logged and counted, but pass; good for trying a new list. Allow: these addresses are never blocked.')],
    ...(dns ? [] : [['direction', t('Direction'), 'select', Object.entries(wayNames), t('Incoming: connections opened from the Internet. Outgoing: connections your machines open, which stops malware from reaching its masters.')]]),
    ['enabled', t('On'), 'check', undefined, t('Turn off to keep the list without using it.')],
  ], l ? { ...l, group: l.group || 'other', action: l.action || '', direction: l.direction || '', enabled: !l.disabled } : { name: '', url: '', kind, group: 'other', action: '', direction: '', enabled: true },
  v => { const n = { id: l ? l.id : newID(), name: v.name.trim(), url: v.url.trim(), kind: dns ? 'dns' : v.kind, group: v.group, action: v.action, direction: dns ? '' : v.direction, disabled: !v.enabled };
    return l ? blockEdit(b => { b.lists[b.lists.findIndex(x => x.id === l.id)] = n; }) : addLists([n]); });
}
// A country is two lists of the addresses its registry gave out, from ipdeny.com.
const countryCodes = ('AD AE AF AG AI AL AM AO AR AS AT AU AW AZ BA BB BD BE BF BG BH BI BJ BM BN BO BR BS BT BW BY BZ CA CD CF CG CH CI CK CL CM CN CO CR CU CV CW CY CZ DE DJ DK DM DO DZ EC EE EG ER ES ET FI FJ FM FO FR GA GB GD GE GH GI GL GM GN GQ GR GT GU GW GY HK HN HR HT HU ID IE IL IM IN IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MG MH MK ML MM MN MO MP MR MS MT MU MV MW MX MY MZ NA NC NE NG NI NL NO NP NR NZ OM PA PE PF PG PH PK PL PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SI SK SL SM SN SO SR SS ST SV SY SZ TC TD TG TH TJ TL TM TN TO TR TT TV TW TZ UA UG US UY UZ VA VC VE VG VI VN VU WS YE ZA ZM ZW').split(' ');
function countryDialog(b) {
  const have = new Set((b.lists || []).map(l => l.url));
  const url = (cc, six) => `https://www.ipdeny.com/${six ? 'ipv6/ipaddresses' : 'ipblocks/data'}/aggregated/${cc.toLowerCase()}-aggregated.zone`;
  const all = countryCodes.map(cc => [cc, countryName(cc), have.has(url(cc))]).sort((a, b) => a[1].localeCompare(b[1], locale));
  dialog(t('Add countries'), [
    ['countries', t('Countries'), 'checks', all, t('The addresses the registry of each country gave out, renewed daily, from ipdeny.com. Where an address really is can differ, and a VPN gets around this.')],
    ['direction', t('Blocking'), 'select', countryWays().slice(0, 3).map(([v, n]) => [v === 'both' ? '' : v, n]), t('Blocking incoming stops a country from opening connections to you; you can still reach it. Only new connections are checked.')],
    ['watch', t('Log only'), 'check', undefined, t('Log only: nothing is blocked; what would be blocked is written to the log. Try a country this way first, then untick it to really block.')],
  ], { countries: [], direction: 'in', watch: false }, v => {
    if (!v.countries.length) throw new Error(t('Choose at least one country.'));
    return addLists(v.countries.flatMap(cc => [['ip4', false], ['ip6', true]].map(([kind, six]) => ({ id: newID(), name: `${countryName(cc)} (${six ? 'IPv6' : 'IPv4'})`, url: url(cc, six), kind, group: 'country', action: v.watch ? 'watch' : '', direction: v.direction, disabled: false }))));
  }, undefined, undefined, { wire: boxes => {
    // Typing narrows the long list; accents do not matter.
    const plain = s => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/\u0111/g, 'd');
    const list = boxes.get('countries').querySelector('.checks');
    const both = h('div', { class: 'filtered' }), find = h('input', { type: 'search', placeholder: t('Search'), 'aria-label': t('Search'), oninput: e => {
      e.stopPropagation();
      const q = plain(e.target.value.trim());
      for (const row of list.children) row.style.display = plain(row.textContent).includes(q) ? '' : 'none';
    }, onkeydown: e => { if (e.key === 'Enter') e.preventDefault(); } });
    list.replaceWith(both); both.append(find, list);
  } });
}
// One line for each country, which stands for its IPv4 and its IPv6 list.
const countryOf = l => l.group === 'country' && (/\/([a-z]{2})-aggregated\.zone$/.exec(l.url) || [])[1]?.toUpperCase() || '';
const countriesOf = lists => [...new Set(lists.map(countryOf).filter(Boolean))].sort((a, b) => countryName(a).localeCompare(countryName(b), locale));
const countryWays = () => [['in', t('Block incoming')], ['out', t('Block outgoing')], ['both', t('Block both ways')], ['none', t('Do not block')]];
// The "i" beside "Log only".
function logOnlyInfo() {
  const show = () => {
    const d = h('dialog', {}, h('form', { method: 'dialog' }, h('h3', {}, t('Log only')), h('div', { class: 'help-text' },
      h('p', {}, t('Nothing is blocked. The connections that would be blocked are only written to the log, under Alerts.')),
      h('p', {}, t('Use it to try first: for example block outgoing to a country with this ticked, wait a few days and look at the log. If sites you need show up there, do not block; if not, untick it to block for real.'))),
      h('div', { class: 'row' }, h('button', { class: 'primary' }, t('Close')))));
    d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal();
  };
  return h('button', { type: 'button', class: 'info', 'aria-label': t('Log only'), onclick: show }, 'i');
}
function countryTable(b, lists) {
  const box = h('div', {}, t('Loading…'));
  const draw = status => {
    const rows = countriesOf(lists).map(cc => {
      const mine = lists.filter(l => countryOf(l) === cc), first = mine[0], name = countryName(cc);
      const states = mine.map(l => status.lists.find(x => x.id === l.id) || {});
      const sum = k => states.reduce((n, s) => n + (s[k] || 0), 0), error = states.map(s => s.error).find(Boolean);
      const change = f => act(() => blockEdit(x => { for (const l of x.lists) if (countryOf(l) === cc) f(l); }), t('Saved to the draft. Press Apply to put it into effect.'));
      const way = h('select', { 'aria-label': name, disabled: !S.user.admin, onchange: () => change(l => {
        l.disabled = way.value === 'none'; if (way.value !== 'none') l.direction = way.value === 'both' ? '' : way.value;
      }) }, countryWays().map(([v, n]) => h('option', { value: v }, n)));
      way.value = first.disabled ? 'none' : first.direction || 'both';
      const watch = h('input', { type: 'checkbox', 'aria-label': t('Log only'), checked: first.action === 'watch', disabled: !S.user.admin, onchange: () => change(l => { l.action = watch.checked ? 'watch' : ''; }) });
      return h('tr', {}, td(h('div', {}, name, error ? h('div', { class: 'error' }, ts(error)) : null)), td(way), td(h('span', {}, watch, h('span', { class: 'narrow-only' }, logOnlyInfo()))),
        td(sum('count') ? amount(sum('count')) : '—', 'num'), td(t('{0} in, {1} out', amount(sum('blocked_in')), amount(sum('blocked_out')))),
        td(!S.user.admin ? '' : h('span', { class: 'row tools' }, tool('del', t('Delete'), () => confirm(t('Delete {0}?', name)) && act(() => blockEdit(x => { x.lists = x.lists.filter(l => countryOf(l) !== cc); })), { class: 'danger' }))));
    });
    const list = table([t('Country'), t('Blocking'), t('Log only'), t('Entries'), t('Blocked packets'), ''], rows, t('No country added.'));
    list.querySelector('th:nth-child(3)')?.append(logOnlyInfo());
    box.replaceChildren(h('section', { class: 'panel' }, list,
      h('div', { class: 'row end' }, S.user.admin ? btn(t('Add countries'), () => countryDialog(b), 'primary') : null)));
  };
  refreshing(box, () => 'blocklists', draw);
  return box;
}
function listTable(b, lists, kind) {
  const box = h('div', {}, t('Loading…')), dns = kind === 'dns';
  let status = { lists: [] };
  const draw = s => {
    status = s;
    const rows = lists.filter(l => l.kind === kind && !countryOf(l)).map(l => {
      const s = status.lists.find(x => x.id === l.id) || {};
      const state = l.disabled || !b.enabled ? badge('', t('Off')) : s.error ? badge('warn', t('Problem')) : s.updated ? badge('pass', t('OK')) : badge('', t('Waiting'));
      return h('tr', { class: l.disabled ? 'off' : '' }, td(state), td(h('div', {}, h('div', {}, l.name), h('div', { class: 'dim' }, listGroups[l.group || 'other']), s.error ? h('div', { class: 'error' }, ts(s.error)) : null)),
        td(badge({ '': 'block', watch: 'warn', allow: 'pass' }[l.action || ''], actionNames[l.action || ''])), dns ? null : td(wayNames[l.direction || '']),
        td(s.count ? amount(s.count) : '—', 'num'), td(s.updated ? when(s.updated) : '—'),
        td(!S.user.admin ? '' : h('span', { class: 'row tools' }, btn(t('Download now'), async () => { toast(t('Downloading…')); try { await api('POST', `blocklists/${l.id}/update`); toast(t('List updated')); } catch (e) { toast(e.message); } load(); }, 'small'),
          tool('edit', t('Edit'), () => listDialog(l)), tool('del', t('Delete'), () => act(() => blockEdit(x => { x.lists = x.lists.filter(y => y.id !== l.id); })), { class: 'danger' }))));
    });
    box.replaceChildren(h('section', { class: 'panel' }, table([t('State'), t('List'), t('Action'), ...(dns ? [] : [t('Direction')]), t('Entries'), t('Downloaded'), ''], rows, t('No lists yet. Open Sources and pick some.')),
      h('div', { class: 'row end' }, btn(t('Choose from sources'), () => { blockFeed = ''; blockGo('feeds'); }), btn(t('Add your own list'), () => listDialog(null, kind)))));
  };
  const load = refreshing(box, () => 'blocklists', draw);
  return box;
}
function blockIPTab(b, lists) {
  const n = k => lists.filter(l => l.kind === k && !countryOf(l)).length;
  const tabs = [['ip4', 'IPv4', n('ip4')], ['ip6', 'IPv6', n('ip6')], ['country', t('Countries'), countriesOf(lists).length]];
  if (blockIP === 'country') return [tabBarSmall(tabs, blockIP, k => { blockIP = k; drawPage(); }),
    h('p', { class: 'dim gap' }, t('Blocking incoming stops a country from opening connections to you; you can still reach it. Only new connections are checked.')), countryTable(b, lists)];
  return [tabBarSmall(tabs, blockIP, k => { blockIP = k; drawPage(); }),
    h('p', { class: 'dim gap' }, t('Each list names addresses on the Internet. The firewall refuses connections with them: from outside, from your machines, or both, as set for the list. Connections already open are not cut. A list is downloaded after you press Apply; when a download fails or looks damaged, the last good copy stays in use.')), listTable(b, lists, blockIP)];
}
function blockDNSTab(b, lists) {
  return [h('p', { class: 'dim gap' }, t('Listed names, and everything below them, do not exist for machines that use AiSense as their DNS server. This blocks ads and trackers that addresses cannot.')),
    b.force_dns ? null : notice(t('A machine that is set to another DNS server is not affected. To cover it too, turn on "Answer DNS here" under Settings.')), listTable(b, lists, 'dns')];
}

function blockFeeds(b, lists) {
  const have = new Set(lists.map(l => l.kind + ' ' + l.url)), used = f => have.has(f.kind + ' ' + f.url);
  const add = list => act(() => addLists(list.map(f => ({ id: f.id, name: f.name, url: f.url, kind: f.kind, group: f.group, direction: f.direction || '' }))), t('Saved to the draft. Press Apply to put it into effect.'));
  const shown = feeds.filter(f => !blockFeed || f.group === blockFeed), wanted = shown.filter(f => f.recommended && !used(f));
  return [h('p', { class: 'dim gap' }, t('Press + to add a list. Every list is made by others, under their own terms. Too many lists block more by mistake and use more memory.')),
    h('div', { class: 'row between gap' }, tabBarSmall([['', t('All')], ...Object.entries(listGroups)], blockFeed, k => { blockFeed = k; drawPage(); }),
      S.user.admin && wanted.length ? btn(t('Add the recommended ones'), () => add(wanted)) : null),
    h('section', { class: 'panel' }, table([t('List'), t('Type'), t('Group'), t('Source'), ''], shown.map(f => h('tr', {},
      td(h('div', {}, h('div', {}, h('b', {}, f.name), ' ', f.recommended ? badge('pass', t('Recommended')) : null), h('div', { class: 'dim' }, f.about))), td(kindNames[f.kind], 'nowrap'), td(listGroups[f.group]),
      td(h('a', { href: f.site, target: '_blank', rel: 'noreferrer' }, t('Terms'))),
      td(used(f) ? h('span', { class: 'dim' }, t('Added')) : S.user.admin ? tool('add', t('Add {0}', f.name), () => add([f]), { class: 'add' }) : '', 'nowrap')))))];
}

// What the admin typed in: always let through, or always blocked.
function entryDialog(kind, k, e) {
  dialog(kind === 'allow' ? t('Always allow') : t('Always block'), [
    e ? ['value', t('Address or name'), 'text', '', ''] : ['values', t('Addresses or names'), 'lines', undefined, t('One per line: an IP address, a network such as 203.0.113.0/24, or a name such as example.com. A name covers everything below it.')],
    ['note', t('Note'), 'text', '', t('Why it is here, for later.')],
  ], e ? { ...e, note: e.note || '' } : { values: [], note: '' }, v => blockEdit(b => {
    const values = e ? [v.value.trim()] : v.values;
    if (!values.length || !values[0]) throw new Error(t('Enter at least one address or name.'));
    if (e) b[kind][k] = { value: values[0], note: v.note.trim() };
    else b[kind].push(...values.filter(x => !b[kind].some(y => y.value === x)).map(x => ({ value: x, note: v.note.trim() })));
    if (kind === 'deny' && !b.lists.length) b.enabled = true;
  }));
}
function blockMine(b) {
  const part = (kind, title, about) => {
    const l = b[kind] || [];
    return h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, title), S.user.admin ? h('button', { type: 'button', class: 'small', onclick: () => entryDialog(kind) }, icon('add'), h('span', {}, t('Add'))) : null),
      h('p', { class: 'dim' }, about), table([t('Address or name'), t('Type'), t('Note'), ''], l.map((e, k) => h('tr', {}, td(e.value, 'mono'), td(/^[0-9a-f.:/]+$/i.test(e.value) && /[.:]/.test(e.value) && !/[g-z]/i.test(e.value) ? 'IP' : t('Name')), td(e.note || ''),
        S.user.admin ? tools(() => entryDialog(kind, k, e), () => act(() => blockEdit(x => { x[kind].splice(k, 1); }))) : td(''))), t('Nothing here yet.')));
  };
  return [part('allow', t('Always allow'), t('Never blocked, whatever the lists say. Your DNS servers and the network of your provider are always allowed.')),
    part('deny', t('Always block'), t('Your own entries: blocked in both directions, names by DNS.'))];
}
function blockSettings(b) {
  return settingsForm([['main', t('Settings'), [
    ['enabled', t('Enable'), 'check', t('Block what the lists name'), t('Off: nothing is downloaded or blocked, the lists stay here.')],
    ['hours', t('Download again every'), 'select', [['1', t('1 hour')], ['6', t('6 hours')], ['12', t('12 hours')], ['24', t('1 day')], ['168', t('7 days')]], t('Once a day is enough for most lists. Some makers block those who ask more often than they allow.')]]],
    ['log', t('Logs'), [
      ['log', t('Blocked connections'), 'check', t('Write blocked connections to the firewall log'), t('Needed for the Alerts tab.')],
      ['names', t('Blocked names'), 'check', t('Record which names were blocked'), t('Needed to see them under Alerts. Only the blocked names are written to the system log; other questions are not.')]]],
    ['dns', 'DNS', [
      ['page', t('What a blocked name shows'), 'check', t('Show a page or picture that says why'), t('Off: the name does not exist. On: plain http pages show which list blocked them, and pictures a note saying so. Sites using https cannot show anything without a certificate on every machine: they are refused at once.')],
      ['force_dns', t('Answer DNS here'), 'check', t('Answer DNS questions meant for other servers'), t('Machines that are set to a DNS server such as 8.8.8.8 get their answer from AiSense instead, so blocking works for them too. Only on networks where AiSense serves DHCP or IPv6 addresses.')],
      ['block_dot', t('Block DNS over TLS'), 'check', t('Refuse encrypted DNS from inside (port 853)'), t('Stops phones and programs that go round the block with encrypted DNS. They then use the normal one. DNS inside ordinary web traffic (DNS over HTTPS) is not stopped by this.')]]],
    ['geo', t('GeoIP: countries in reports'), [
      ['geo_account', t('MaxMind account ID'), 'text', '123456', t('Make a free GeoLite account at maxmind.com, then create a license key there. The number of the account is shown with the key. Leave empty to show no countries. The database is downloaded once a week; your addresses are looked up on this machine and sent nowhere.')],
      ['geo_key', t('License key'), 'password', saved('geo') ? kept : '', t('It is stored encrypted and never shown again.')]]]],
  { enabled: !!b.enabled, hours: String(b.hours || 24), log: !b.no_log, names: !b.no_name_log, force_dns: !!b.force_dns, block_dot: !!b.block_dot, page: !!b.page, geo_account: b.geo_account || '', geo_key: '' },
  v => blockEdit(x => { Object.assign(x, { enabled: v.enabled, hours: +v.hours, no_log: !v.log, no_name_log: !v.names, force_dns: v.force_dns, block_dot: v.block_dot, page: v.page, geo_account: v.geo_account.trim(), geo_key: v.geo_key.trim() }); }),
  () => true, t('Saved to the draft. Press Apply to put it into effect.'));
}

function watchdog() {
  const w = S.config.watchdog || {}, now = w.seconds || 30, name = n => n < 60 ? t('{0} seconds', n) : n === 60 ? t('1 minute') : t('{0} minutes', n / 60);
  const pppoe = S.config.interfaces.find(i => i.mode === 'pppoe');
  return [head(t('Service watchdog'), t('Starts essential services again when they stop.'), btn(t('Service status'), () => go('services')), pppoe ? btn(t('PPPoE settings'), () => go('iface:' + pppoe.id)) : null),
    settingsForm([['watch', t('Settings'), [
      ['enabled', t('Enable'), 'check', t('Start stopped services again'), t('Watches DHCP and DNS, PPPoE and the network cards. If DHCP and DNS stop, LAN machines lose their connection, so leave this on. Each restart is shown on the Overview page.')],
      ['seconds', t('Check every'), 'select', [...new Set([15, 30, 60, 300, now])].sort((a, b) => a - b).map(n => [String(n), name(n)]), t('A service that has stopped is started again at the next check, so this is the longest interruption. 30 seconds is right for most networks.')]]]],
    { enabled: !w.disabled, seconds: String(now) }, v => edit(c => { c.watchdog = { disabled: !v.enabled, seconds: +v.seconds }; }), (k, v) => k !== 'seconds' || v.enabled, t('Saved to the draft. Press Apply to put it into effect.')),
    h('section', { class: 'panel' }, h('h3', {}, t('Lost connections')), h('p', { class: 'dim' }, t('A dropped PPPoE connection is noticed within 30 seconds and dialed again by itself. How long to wait between attempts is set on the page of the WAN interface. A WAN with DHCP renews its address by itself.')))];
}

// Encrypted copies on a machine of the admin's own, as pfSense's AutoConfigBackup
// keeps them on Netgate's.
function elsewhere() {
  const o = S.config.offbox || {}, state = h('div', {}, t('Loading…')), list = h('div', {});
  const restore = name => dialog(t('Load into draft'), [['password', t('Password of the backup'), 'password']], { password: '' }, async v => {
    const r = await api('POST', 'offbox/restore', { Name: name, Password: v.password });
    await reload(); toast([t('Loaded. Review it, then press Apply.'), ...r.notes].join(' '));
  }, undefined, t('Load'));
  // Not through act(): that reloads the page, and the list would be gone.
  const files = async () => {
    list.textContent = t('Loading…');
    try {
      const l = await api('GET', 'offbox/files', undefined, true);
      list.replaceChildren(table([t('File'), ''], l.map(n => h('tr', {}, td(n, 'mono'), td(btn(t('Load into draft'), () => restore(n), 'small')))), t('No saved copies yet.')));
    } catch (e) { list.textContent = ''; toast(e.message); }
  };
  const load = () => api('GET', 'offbox', undefined, true).then(r => {
    state.replaceChildren(...[h('p', {}, r.error ? [badge('warn', t('Failed')), ' ', r.error] : r.name ? [badge('pass', t('Sent')), ' ', when(r.at), ' ', h('span', { class: 'mono dim' }, r.name)] : h('span', { class: 'dim' }, t('Nothing sent yet.'))),
      o.enabled && o.kind === 'sftp' ? h('div', {}, h('p', { class: 'dim' }, t('Add this key to the authorized keys of the user on the other machine:')), h('p', { class: 'mono' }, r.key), btn(t('Copy'), () => navigator.clipboard.writeText(r.key).then(() => toast(t('Copied'))), 'small')) : null].filter(Boolean));
  }, e => { state.textContent = e.message; });
  load();
  // A part of the page's one form: its own names must not meet those above.
  const fields = [
    ['on', t('Enable'), 'check', t('Send encrypted backups to another machine'), t('So a dead disk does not take the settings with it. Everything a backup file holds is sent, encrypted with your password.')],
    ['kind', t('Type'), 'select', [['sftp', t('SFTP (NAS, server)')], ['webdav', t('WebDAV (NAS, Nextcloud)')], ['smb', t('Shared folder of a NAS or Windows (SMB)')], ['ftp', 'FTP / FTPS'], ['cloud', t('Google Drive, OneDrive, Dropbox, S3…')], ['email', t('E-mail, as an attachment')]], t('SFTP signs in with a key shown below, the others with a password or a token.')],
    ['address', t('Server'), 'text', '192.168.1.10', t('Host name or address, with :port when it is not the usual one. WebDAV: the https address of the folder.')],
    ['mailto', t('Send to'), 'text', t('name@example.com'), t('Uses the mail server set up under System, Notifications. Empty: the addresses set there.')],
    ['cloud', t('rclone configuration'), 'lines', saved('offbox:cloud') ? [kept] : '[drive]\ntype = drive\ntoken = {...}', t('On your computer install rclone, run "rclone config" to add the service and sign in, then "rclone config show" and paste that section here. It is stored encrypted.')],
    ['user', t('User name'), 'text'],
    ['password', t('Password'), 'password', saved('offbox:password') ? kept : ''],
    ['path', t('Folder'), 'text', 'backup/aisense', t('SFTP: an existing folder, empty for the home folder. SMB: share or share/folder. Cloud: aisense-backup when empty.')],
    ['plain', t('Encryption'), 'check', t('Plain FTP, without encryption'), t('Only for a device that cannot do FTPS: the password crosses the network readable.')],
    ['own_cert', t('Certificate'), 'check', t('Accept the certificate of the server itself'), t('For a NAS with a certificate it made itself. The one seen first must stay the same.')],
    ['encrypt', t('Password of the backup'), 'password', saved('offbox:encrypt') ? kept : '', t('At least 8 characters. Keep it somewhere else too: without it no copy can be opened, on any machine.')],
    ['when', t('Send'), 'select', [['change', t('After every change')], ['daily', t('Once a day')]]],
    ['count', t('Copies to keep'), 'select', [...new Set([10, 30, 100, o.keep || 30])].sort((a, b) => a - b).map(n => [String(n), String(n)])]];
  const values = { on: !!o.enabled, kind: o.kind || 'sftp', address: o.kind === 'email' ? '' : o.address || '', mailto: o.kind === 'email' ? o.address || '' : '', cloud: [], plain: !!o.plain, user: o.user || '', password: '', path: o.path || '', own_cert: !!o.own_cert, encrypt: '', when: o.daily ? 'daily' : 'change', count: String(o.keep || 30) };
  const save = (c, v) => {
    if (!v.on && !o.kind) return; // never used: nothing to write
    const cloud = v.kind === 'cloud';
    c.offbox = { enabled: v.on, kind: v.kind, address: v.kind === 'email' ? v.mailto.trim() : cloud ? '' : v.address.trim(), user: cloud || v.kind === 'email' ? '' : v.user.trim(), password: cloud || v.kind === 'sftp' || v.kind === 'email' ? '' : v.password, cloud: cloud ? v.cloud.join('\n') : '', path: v.kind === 'webdav' || v.kind === 'email' ? '' : v.path.trim(), plain: v.kind === 'ftp' && v.plain, own_cert: (v.kind === 'webdav' || v.kind === 'ftp') && v.own_cert, encrypt: v.encrypt, daily: v.when === 'daily', keep: +v.count };
  };
  const usable = (k, v) => k === 'offbox' || k === 'on' || v.on && ({ password: ['webdav', 'ftp', 'smb'], own_cert: ['webdav', 'ftp'], path: ['sftp', 'ftp', 'smb', 'cloud'], plain: ['ftp'], cloud: ['cloud'], mailto: ['email'], count: ['sftp', 'webdav', 'ftp', 'smb', 'cloud'], address: ['sftp', 'webdav', 'ftp', 'smb'], user: ['sftp', 'webdav', 'ftp', 'smb'] }[k]?.includes(v.kind) ?? true);
  // Fetched only when a type that needs it is chosen.
  const needs = async v => { if (v.on && ['ftp', 'smb', 'cloud'].includes(v.kind)) await ensureInstalled('rclone', 'rclone'); };
  return { fields, values, save, usable, needs, below: [o.enabled ? h('section', { class: 'panel' }, h('div', { class: 'row between' }, h('h3', {}, t('On the other machine')), h('span', { class: 'row' },
    btn(t('Send now'), () => act(async () => { try { await api('POST', 'offbox/send'); toast(t('Sent')); } finally { await load(); } }), 'small primary'), o.kind === 'email' ? null : btn(t('Show the files'), files, 'small'))), state, list) : null].filter(Boolean) };
}

function autoBackup() {
  const a = S.config.auto_backup || {}, list = h('div', {}, t('Loading…')), next = h('p', { class: 'dim gap' });
  const span = m => ({ 5: t('5 minutes'), 15: t('15 minutes'), 30: t('30 minutes'), 60: t('1 hour'), 360: t('6 hours'), 1440: t('1 day') })[m] || t('{0} minutes', m);
  const options = (l, v, name) => [...new Set([...l, v])].sort((x, y) => x - y).map(x => [String(x), name(x)]);
  const minutes = a.minutes || 30, keep = a.keep || 50;
  const load = () => api('GET', 'history').then(r => {
    next.textContent = r.next.startsWith('0001') ? t('Automatic backup is off. Existing copies are still used to repair damaged files.') : t('Next check: {0}.', when(r.next));
    list.replaceChildren(table([t('Time'), t('What changed'), ''], r.copies.map(x => h('tr', {}, td(when(x.time), 'nowrap'),
      td(x.damaged ? badge('warn', t('Damaged, not used')) : [x.changes.map(c => ts(c)).join(', ') || t('First copy'), x.current ? [' ', badge('pass', t('In use'))] : null].flat()),
      td(x.damaged || x.current ? '' : btn(t('Load into draft'), () => act(() => api('POST', 'history/' + x.name), t('Loaded. Review it, then press Apply.')), 'small')))), t('No saved copies yet.')));
  }, e => { list.textContent = e.message; });
  load();
  const far = elsewhere();
  return [head(t('Auto backup'), t('Copies the core settings of AiSense at regular times, only when something changed.'), btn(t('Backup file'), () => go('backup')),
    btn(t('Back up now'), async () => { try { toast(await api('POST', 'history') ? t('A copy was saved.') : t('Nothing changed since the last copy, so none was made.')); await load(); } catch (e) { toast(e.message); } }, 'primary')),
    settingsForm([['auto', t('Settings'), [
      ['enabled', t('Enable'), 'check', t('Back up automatically'), t('When a power cut damages a settings file, AiSense puts the newest good copy back at start and tells you on the Overview page.')],
      ['minutes', t('Check every'), 'select', options([5, 15, 30, 60, 360, 1440], minutes, span), t('At each check a copy is made only if the settings changed, so many changes in a row give one copy. After a power cut you can lose at most the changes made since the last copy: press Back up now after important ones.')],
      ['keep', t('Copies to keep'), 'select', options([10, 20, 50, 100, 200], keep, String), t('When there are more, the oldest is deleted. One copy takes only a few kilobytes.')]]], ['offbox', t('Copies on another machine'), far.fields]],
    { enabled: !a.disabled, minutes: String(minutes), keep: String(keep), ...far.values }, async v => { await far.needs(v); await edit(c => { c.auto_backup = { disabled: !v.enabled, minutes: +v.minutes, keep: +v.keep }; far.save(c, v); }); },
    (k, v) => k === 'auto' || (['minutes', 'keep'].includes(k) ? v.enabled : far.usable(k, v)), t('Saved to the draft. Press Apply to put it into effect.')),
    ...far.below,
    h('section', { class: 'panel' }, h('h3', {}, t('Saved copies')), next, h('p', { class: 'dim gap' }, t('Included: interfaces, rules, port NAT, aliases, DHCP, DNS, general settings, users and saved passwords. Not included: plugins and their settings. For a full backup as a file, use Diagnostics, Backup & restore.')), h('p', { class: 'dim gap' }, t('These copies are on the same disk. Download a backup file as well, in case the disk fails.')), list)];
}

function backup() {
  const pw = (label, complete) => { const i = h('input', { type: 'password', autocomplete: complete, required: true }); return [i, h('label', {}, h('span', {}, label), i)]; };
  const [admin, adminL] = pw(t('Your admin password'), 'current-password'), [p1, p1L] = pw(t('Backup password'), 'new-password'), [p2, p2L] = pw(t('Repeat the backup password'), 'new-password'), [rp, rpL] = pw(t('Backup password'), 'off');
  const err1 = h('p', { class: 'error', role: 'alert' }), err2 = h('p', { class: 'error', role: 'alert' });
  const file = h('input', { type: 'file', accept: '.aisense-backup', required: true });
  const get = h('button', { class: 'primary' }, t('Download backup')), put = h('button', { class: 'primary' }, t('Load backup into draft'));
  const form = (err, button, run, ...rest) => h('form', { onsubmit: async e => { e.preventDefault(); err.textContent = ''; button.disabled = true; try { await run(); } catch (x) { err.textContent = x.message; } button.disabled = false; } }, ...rest, err, button);
  const save = async () => {
    if (p1.value !== p2.value) throw new Error(t('The two entries do not match.'));
    const b = await api('POST', 'backup', { Admin: admin.value, Password: p1.value });
    const url = URL.createObjectURL(new Blob([JSON.stringify(b)], { type: 'application/octet-stream' }));
    h('a', { href: url, download: `aisense-${S.config.hostname}-${b.time.slice(0, 16).replace(/[:T]/g, '-')}.aisense-backup` }).click();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
    admin.value = p1.value = p2.value = '';
    toast(t('Backup downloaded. Keep the file and its password outside this machine.'));
  };
  const load = async () => {
    const r = await api('POST', 'restore', { File: await file.files[0].text(), Password: rp.value });
    restoreNotes = r.notes;
    toast(t('Backup loaded. Review it, then press Apply.'));
    await reload(); render();
  };
  return [head(t('Backup & restore'), t('One file that brings back everything on this machine or on a new one.'), btn(t('Auto backup'), () => go('autobackup'))),
    restoreNotes ? h('section', { class: 'panel' }, h('h3', {}, t('Backup loaded into the draft')), h('p', { class: 'gap' }, t('Nothing has changed on the network yet. Check the pages, then press Apply and confirm.')), restoreNotes.map(n => notice(ts(n)))) : null,
    h('section', { class: 'panel' }, h('h3', {}, t('Back up')), h('p', { class: 'dim gap' }, t('Contains all settings, users, PPPoE password, AI API keys, and plugins with their settings. Not included: logs, data stored by plugins, and changes you have not applied.')),
      form(err1, get, save, h('div', { class: 'form' }, adminL, p1L, p2L), notice(t('The file can only be opened with the backup password. If you lose it, nobody can recover the file.')))),
    h('section', { class: 'panel' }, h('h3', {}, t('Restore')), h('p', { class: 'dim gap' }, t('On a new machine, install AiSense and assign the cards first. WAN and LAN settings then move to its own cards. The admin password of this machine stays the same. The current draft is replaced.')),
      form(err2, put, load, h('div', { class: 'form' }, h('label', {}, h('span', {}, t('Backup file')), file), rpL))),
    pfsenseImport(),
    S.user.admin ? h('section', { class: 'panel' }, h('h3', {}, t('Reset rules and services')), h('p', { class: 'dim gap' }, t('Rules, NAT, block lists and services go back to those of a new installation. Network cards, users, SSH, VPN and Wi-Fi stay.')),
      btn(t('Reset rules and services'), () => confirm(t('Put rules and services back to the defaults? Nothing changes until you press Apply.')) && act(() => api('POST', 'defaults'), t('Done in the draft. Press Apply to put it into effect.')), 'danger')) : null];
}

// Takes over what a pfSense backup holds and AiSense has too: choose the file,
// say where each interface goes, look at the result, then load it into the draft.
// What was chosen stays here: the page draws itself again while one reads it.
let pf = {};
function pfsenseImport() {
  const file = h('input', { type: 'file', accept: '.xml', 'aria-label': t('pfSense backup file (config.xml)') });
  const err = h('p', { class: 'error', role: 'alert' }), body = h('div', { class: 'imported' });
  const KINDS = { Interfaces: t('Interfaces'), Aliases: t('Aliases'), 'Gateway groups': t('Gateway groups'), 'Static routes': t('Static routes'), Schedules: t('Schedules'), 'Virtual IPs': t('Virtual IPs'), Rules: t('Rules'), 'Port forwards': t('Port forwards'), 'Outbound NAT': t('Outbound NAT'), '1:1 NAT': t('1:1 NAT'), 'DNS names': t('DNS names'), 'DNS domains': t('DNS domains'), 'Dynamic DNS': t('Dynamic DNS') };
  const said = r => [r.counts.length ? table([t('Kind'), t('Imported')], r.counts.map(c => h('tr', {}, td(KINDS[c.what] || c.what), td(t('{0} of {1}', c.done, c.of)))), '') : null,
    ...[...r.notes].sort((a, b) => !!b.warn - !!a.warn).map(n => { const x = t(n.text, ...(n.args || []).map(ts)); return n.warn ? notice(x) : h('p', { class: 'dim' }, x); })].filter(Boolean);
  const run = async f => { err.textContent = ''; pf.err = ''; try { await f(); } catch (e) { err.textContent = pf.err = e.message; } };
  const send = more => api('POST', 'import/pfsense', { File: pf.text, ...more });
  const draw = () => {
    err.textContent = pf.err || '';
    if (pf.done) return body.replaceChildren(h('h3', {}, t('Imported into the draft')), ...said(pf.done));
    if (!pf.ports) return body.replaceChildren();
    const selects = pf.ports.map(p => h('select', { onchange: e => { pf.pick[p.key] = e.target.value; pf.report = null; draw(); } }, p.choices.map(c => h('option', { value: c.value, selected: c.value === pf.pick[p.key] }, t(c.text, ...(c.args || []))))));
    const look = btn(t('Preview'), () => run(async () => { pf.report = (await send({ Choose: pf.pick })).report; draw(); }), 'primary');
    const load = btn(t('Load into draft'), () => run(async () => {
      if (!confirm(t('Put this into the draft? Rules and NAT of the chosen interfaces are replaced. The network does not change until you press Apply.'))) return;
      const done = (await send({ Choose: pf.pick, Load: true, Rev: S.rev })).report;
      pf = { done };
      chosen.textContent = '';
      toast(t('Imported into the draft. Review it, then press Apply.'));
      await reload(); render();
    }), 'primary');
    body.replaceChildren(h('p', { class: 'gap' }, t('Say where each interface of pfSense goes.')),
      h('div', { class: 'form' }, pf.ports.map((p, i) => h('label', {}, h('span', {}, `${p.name} (${devName(p.device)}${p.address ? ', ' + p.address : ''})`), selects[i]))), h('div', { class: 'step' }, look),
      ...(pf.report ? [h('h3', {}, t('What would be imported')), ...said(pf.report), h('div', { class: 'step' }, load)] : []));
  };
  // Choosing a file does nothing by itself; each step has a button of its own.
  // The choice is kept here, as the box empties when the page draws itself again.
  const chosen = h('p', { class: 'dim' }, pf.file ? t('Chosen file: {0}', pf.file.name) : '');
  const open = h('button', { class: 'primary', type: 'button', disabled: !pf.file }, t('Read the file'));
  file.onchange = () => { pf = file.files[0] ? { file: file.files[0] } : {}; chosen.textContent = ''; open.disabled = !pf.file; draw(); };
  open.onclick = () => run(async () => {
    const f = pf.file;
    pf = { file: f, name: f.name, text: await f.text() };
    pf.ports = (await send({})).ports;
    pf.pick = Object.fromEntries(pf.ports.map(p => [p.key, p.suggest]));
    draw();
  });
  draw();
  return h('section', { class: 'panel' }, h('h3', {}, t('Import from pfSense')), h('p', { class: 'dim gap' }, t('Takes over from a pfSense backup what AiSense has too. It goes into the draft: nothing changes on the network until you press Apply.')),
    h('div', { class: 'form' }, h('label', {}, h('span', {}, t('pfSense backup file (config.xml)')), file)), chosen, h('div', { class: 'step' }, open), err, body);
}

// Asks before something that cannot be undone, or runs someone else's code.
function confirmDialog(title, body, action, run, danger) {
  const err = h('p', { class: 'error', role: 'alert' });
  const ok = h('button', { class: danger ? 'danger' : 'primary' }, action);
  const d = h('dialog', {}, h('form', { onsubmit: async e => {
    e.preventDefault();
    ok.disabled = true;
    try { await run(); d.close(); await reload(); } catch (x) { err.textContent = x.message; ok.disabled = false; }
  } }, h('h3', {}, title), body, err, h('div', { class: 'row' }, ok, btn(t('Cancel'), () => d.close()))));
  d.addEventListener('close', () => d.remove());
  document.body.append(d);
  d.showModal();
}

let pluginURL = '';
// Which of the two tabs of the plugin page shows, and what was typed to search.
let pluginTab = '', pluginFind = '', pluginOnly = '';
// What is said about a plugin, in one order, installed or not.
const pluginFacts = (info, m, description, ram, disk) => disk === undefined && !m.memory_mb ? [
  h('p', {}, description),
  h('p', { class: 'dim' }, t('This list does not say what the plugin needs or may do. You see it before installing. Works with AiSense {0}.', range(m)))] : [
  h('p', {}, description),
  h('p', {}, t('RAM: {0} (at most {1}) · Disk: {2}', ram ? bytes(ram) : '-', bytes((m.memory_mb || 256) * 1048576), disk === undefined ? '-' : bytes(disk))),
  h('p', { class: 'dim' }, disk === undefined ? t('RAM in use and disk are measured after installing.') : t('Measured on this machine now. Heavier settings and a busy network use more.')),
  m.packages?.length ? h('p', { class: 'dim' }, t('Packages: {0}', m.packages.join(', '))) : null,
  h('p', { class: 'dim' }, t('Permissions: {0}. Works with AiSense {1}.', (m.permissions || []).map(x => t(info.permissions[x] || x).split(':')[0]).join('; ') || t('none'), range(m)))];
const newer = (a, b) => { const x = a.split(/[.-]/).map(Number), y = b.split(/[.-]/).map(Number); for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] > y[i]; return false; };
function plugins() {
  const list = h('div', {}, t('Loading…')), asks = h('div', {}), err = h('p', { class: 'error', role: 'alert' });
  let info = null;
  const states = { running: ['pass', t('Running')], silent: ['warn', t('Not responding')], crashed: ['block', t('Failed')], blocked: ['block', t('Blocked: version not supported')], off: ['', t('Disabled')] };
  const preview = p => {
    const m = p.manifest, pt = pluginText(m), name = pt(m.name), risky = m.permissions.some(x => ['network', 'capture', 'inline', 'root', 'block', 'tunnel'].includes(x)), full = m.permissions.includes('root');
    confirmDialog(p.current ? t('Update {0}', name) : t('Install {0}', name), [
      h('p', { class: 'gap' }, pt(m.description)),
      h('dl', { class: 'facts' }, [[t('Version'), p.current ? `${p.current} → ${m.version}` : m.version], [t('Author, as stated by the plugin'), m.author], [t('Downloaded from'), p.file || t('The file you chose')], ['SHA-256', h('span', { class: 'mono' }, p.sha256)],
        [t('Checksum'), p.verified ? t('Matches the one published by the author') : t('The author published no checksum, so it could not be verified')], [t('Works with AiSense'), range(m)]].flatMap(([k, v]) => [h('dt', {}, k), h('dd', {}, v)])),
      p.official ? null : notice(t('This package is not from the official AiSense plugin list. Nobody but you checks where it comes from.')),
      p.moved && p.current ? notice(t('This package comes from a different address than the installed one.')) : null,
      h('p', {}, t('It may use up to {0} of RAM. Free on this machine now: {1} of RAM, {2} of disk.', bytes((m.memory_mb || 256) * 1048576), bytes(info.spare.ram), bytes(info.spare.disk))),
      (m.memory_mb || 256) * 1048576 > info.spare.ram ? notice(t('This machine may not have enough RAM for this plugin. Running short of RAM can stall the firewall.')) : null,
      h('h3', {}, t('This plugin may')), h('ul', { class: 'perms' }, m.permissions.length ? m.permissions.map(x => h('li', { class: ['network', 'capture', 'inline', 'root', 'block', 'tunnel'].includes(x) || p.added.includes(x) ? 'warn' : '' }, icon(['network', 'capture', 'inline', 'root', 'block', 'tunnel'].includes(x) ? 'alert' : 'ok'), h('span', {}, p.added.includes(x) ? t('{0} (new permission)', t(info.permissions[x])) : t(info.permissions[x])))) : h('li', {}, icon('ok'), t('Read none of AiSense\'s data'))),
      m.packages?.length ? h('p', {}, t('It installs these packages, which stay on the machine when the plugin is removed: {0}', m.packages.join(', '))) : null,
      m.repository ? notice(t('It adds its own source of packages: {0}. What comes from there is installed and updated with the highest rights on this firewall, so accept only if you trust its owner. It cannot replace the packages of Ubuntu, and it is removed with the plugin.', new URL(m.repository.url.replaceAll('{release}', 'x')).host)) : null,
      full ? notice(t('This plugin gets full rights over the firewall. Whoever wrote it can read your passwords and change anything. Install it only if you trust the author as much as AiSense itself.')) : null,
      h('p', { class: 'dim' }, t('AiSense does not review plugin code. Install only from authors you trust. Plugins run isolated and cannot change rules by themselves.') + (risky ? '' : ' ' + t('This plugin cannot use the network.'))), h('br'),
    ], p.current ? t('Update') : t('Install plugin'), async () => { if (m.repository && !confirm(t('Add this source of packages and install {0}? The download can take several minutes.', name))) throw new Error(t('Nothing was installed.')); if (full && !confirm(t('Give {0} full rights over this firewall?', name))) throw new Error(t('Nothing was installed.')); await api('POST', 'plugins/install', { Token: p.token }); pluginTab = 'installed'; toast(t('Installed {0}', name)); });
  };
  const fetchFrom = async (f, b) => {
    err.textContent = '';
    const label = b.textContent;
    b.disabled = true; b.textContent = t('Loading…');
    try { info ||= await api('GET', 'plugins'); preview(await f()); } catch (e) { err.textContent = e.message; err.scrollIntoView({ block: 'nearest' }); }
    b.disabled = false; b.textContent = label;
  };
  const card = p => {
    const m = p.manifest, id = m.id, pt = pluginText(m), name = pt(m.name), [kind, label] = states[p.state];
    const entry = (listed || []).find(x => x.id === id), fresh = entry && newer(entry.version, m.version);
    const upgrade = fresh && btn(t('Update to {0}', entry.version), () => fetchFrom(() => api('POST', 'plugins/choose', { ID: id }), upgrade), 'small primary');
    const update = btn(t('Check for update'), () => fetchFrom(async () => { const n = await api('POST', 'plugins/fetch', { URL: p.source }); if (n.sha256 === p.sha256) throw new Error(t('{0} is up to date ({1}).', name, m.version)); return n; }, update), 'small');
    const box = h('details', { class: 'panel plugin' }, h('summary', {}, h('h3', {}, name), h('span', { class: 'dim' }, m.version), badge(kind, label), fresh ? badge('warn', t('New version {0}', entry.version)) : null),
      h('div', { class: 'row between' }, h('span', { class: 'dim' }, m.author), h('div', { class: 'row' }, upgrade || null, p.has_page && p.enabled ? btn(t('Open page'), () => go('plugin:' + id), 'small') : null, m.settings.length ? btn(t('Settings'), () => settings(p), 'small') : null, btn(t('Logs'), () => openLog('plugin:' + id), 'small'), p.source && !p.source.startsWith('catalog:') ? update : null,
        p.state === 'blocked' ? null : btn(p.enabled ? t('Off') : t('On'), () => act(() => api('POST', `plugins/${id}/${p.enabled ? 'disable' : 'enable'}`)), 'small'),
        p.state === 'crashed' ? btn(t('Run again'), () => act(() => api('POST', `plugins/${id}/enable`)), 'small') : null,
        btn(t('Remove'), () => confirmDialog(t('Remove {0}', name), [h('p', {}, t('Deletes {0}, its settings and the data it stored. Other plugins are not touched.', name)),
          m.permissions.includes('propose') ? h('p', {}, t('Rules you approved from {0} stay.', name)) : null,
          m.packages?.length ? h('p', {}, t('The packages it installed stay on the machine: {0}', m.packages.join(', '))) : null,
          m.repository ? h('p', {}, t('The source of packages it added is removed.')) : null], t('Remove plugin'), () => api('POST', `plugins/${id}/remove`), true), 'small danger'))),
      p.reason ? notice(ts(p.reason)) : null,
      pluginFacts(info, m, pt(m.description), info.use[id]?.ram, info.use[id]?.disk || 0),
      p.errors.length ? h('details', {}, h('summary', {}, t('{0} failed calls to AiSense', p.errors.length)), table([t('Time'), t('Call'), t('Error')], p.errors.toReversed().map(e => h('tr', {}, td(when(e.time), 'nowrap'), td(e.call, 'mono'), td(ts(e.text)))))) : null);
    box.dataset.find = [id, name, m.name, pt(m.description)].join(' ').toLowerCase();
    box.dataset.state = [fresh ? 'update' : '', p.state === 'running' ? '' : 'stopped'].join(' ');
    return box;
  };
  const settings = p => dialog(t('Settings of {0}', pluginText(p.manifest)(p.manifest.name)), p.manifest.settings.map(s => [s.key, pluginText(p.manifest)(s.label), s.type === 'cards' ? 'checks' : s.type, s.type === 'cards' ? shown().map(i => [i.device, `${i.name} (${i.device})`]) : s.type === 'select' ? s.options.map(o => [o, pluginText(p.manifest)(o)]) : s.type === 'password' && p.saved?.includes(s.key) ? kept : '']),
    Object.fromEntries(p.manifest.settings.map(s => [s.key, s.type === 'check' ? p.values[s.key] === 'true' : s.type === 'cards' ? (p.values[s.key] ? p.values[s.key].split(',') : shown().filter(i => i.type === 'lan').map(i => i.device)) // none chosen means the LAN cards
      // A list never stands empty: what the plugin would use shows.
      : s.type === 'select' ? p.values[s.key] || s.default || s.options[0] : p.values[s.key]])),
    async v => { await api('PUT', `plugins/${p.manifest.id}/settings`, Object.fromEntries(Object.entries(v).map(([k, x]) => [k, String(x)]))); toast(t('Saved, the plugin is restarting')); }, undefined, t('Save'), { one: true });
  // The published list: asked for on its own, as it needs the Internet.
  let listed = null, unread = '';
  const offer = x => {
    const pt = pluginText(x);
    const get = btn(t('Install plugin'), () => fetchFrom(() => api('POST', 'plugins/choose', { ID: x.id }), get), 'small');
    const box = h('details', { class: 'panel plugin' }, h('summary', {}, h('h3', {}, pt(x.name)), h('span', { class: 'dim' }, x.version)),
      h('div', { class: 'row between' }, h('span', { class: 'dim' }, x.author || ''), h('div', { class: 'row' }, get)),
      pluginFacts(info, x, pt(x.description)));
    box.dataset.find = [x.id, x.name, pt(x.name), pt(x.description)].join(' ').toLowerCase();
    return box;
  };
  const none = h('p', { class: 'dim' }, t('Nothing matches.'));
  const sift = () => {
    let shown = 0;
    for (const box of list.querySelectorAll('[data-find]')) {
      box.hidden = !box.dataset.find.includes(pluginFind.trim().toLowerCase()) || (pluginTab === 'installed' && !!pluginOnly && !box.dataset.state.split(' ').includes(pluginOnly));
      shown += !box.hidden;
    }
    none.hidden = !!shown || !list.querySelector('[data-find]');
  };
  const find = h('input', { type: 'search', value: pluginFind, placeholder: t('Search by name or description'), 'aria-label': t('Search plugins'), oninput: () => { pluginFind = find.value; sift(); } });
  const only = h('select', { 'aria-label': t('Show'), onchange: () => { pluginOnly = only.value; sift(); } }, [['', t('All')], ['update', t('With a new version')], ['stopped', t('Not running')]].map(([v, n]) => h('option', { value: v, selected: v === pluginOnly }, n)));
  const tabs = h('div', {}), install = h('div', {});
  const show = () => {
    const have = new Set(info.plugins.map(p => p.manifest.id)), more = (listed || []).filter(x => !have.has(x.id));
    pluginTab ||= have.size ? 'installed' : 'available';
    const late = info.plugins.filter(p => (listed || []).some(x => x.id === p.manifest.id && newer(x.version, p.manifest.version)));
    tabs.replaceChildren(tabBar([['installed', late.length ? t('Installed, {0} to update', late.length) : t('Installed'), have.size], ['available', t('Available'), more.length]], pluginTab, k => { pluginTab = k; show(); }));
    const mine = pluginTab === 'installed';
    only.hidden = !mine;
    install.hidden = mine;
    // Those with a new version come first.
    const sorted = [...info.plugins].sort((a, b) => late.includes(b) - late.includes(a) || pluginText(a.manifest)(a.manifest.name).localeCompare(pluginText(b.manifest)(b.manifest.name)));
    list.replaceChildren(...(mine ? (sorted.length ? sorted.map(card) : [h('div', { class: 'panel' }, h('p', { class: 'empty' }, t('No plugins installed. Choose one under Available.')))])
      : [unread ? notice(t('The plugin list could not be read: {0}', unread.message)) : '', unread && unread.detail !== unread.message ? h('details', {}, h('summary', { class: 'dim' }, t('Details')), h('p', { class: 'mono dim' }, unread.detail)) : '', ...more.sort((a, b) => pluginText(a)(a.name).localeCompare(pluginText(b)(b.name))).map(offer)]), none);
    const all = list.querySelectorAll('details.plugin');
    if (all.length <= 3) for (const d of all) d.open = true;
    sift();
  };
  const offers = async () => {
    if (!info.catalog) listed = [];
    try { listed ||= await api('GET', 'plugins/catalog', undefined, true); unread = ''; } catch (e) { unread = e; }
    show();
  };
  const load = async () => {
    try { info = await api('GET', 'plugins', undefined, true); } catch (e) { list.textContent = e.message; return; }
    show();
    const open = info.proposals.filter(p => p.status === 'open');
    const decide = (p, verb) => act(() => api('POST', `plugin-proposals/${p.id}/${verb}`), verb === 'approve' ? t('Added to the draft. Press Apply to put it into effect.') : t('Rejected'));
    offers();
    const owner = p => info.plugins.find(x => x.manifest.id === p.plugin)?.manifest;
    asks.replaceChildren(...open.map(p => h('section', { class: 'panel' }, h('div', { class: 'row' }, badge('warn', t('Waiting for approval')), h('h3', {}, pluginText(owner(p))(p.title)), h('span', { class: 'dim' }, t('from plugin {0}', pluginText(owner(p))(owner(p)?.name) || p.plugin))),
      h('p', { class: 'msg' }, pluginText(owner(p))(p.explanation)), h('ul', { class: 'ops' }, p.operations.map(o => h('li', {}, describe(o)))), h('div', { class: 'row' }, btn(t('Approve into draft'), () => decide(p, 'approve'), 'primary'), btn(t('Reject'), () => decide(p, 'reject'))))));
  };
  load();
  const url = h('input', { value: pluginURL, placeholder: 'https://github.com/ten-tac-gia/ten-plugin', oninput: () => { pluginURL = url.value; } });
  const get = h('button', { class: 'primary' }, t('Download and preview'));
  const file = h('input', { type: 'file', accept: '.gz', hidden: true, onchange: () => { const f = file.files[0]; file.value = ''; if (f) fetchFrom(async () => { const r = await fetch('/api/plugins/upload', { method: 'POST', headers: { 'Content-Type': 'application/gzip' }, body: f }); const v = await r.json(); if (!r.ok) throw new Error(ts(v.error)); return v; }, pick); } });
  const pick = btn(t('Choose a file'), () => file.click());
  install.append(h('section', { class: 'panel' }, h('form', { class: 'install', onsubmit: e => { e.preventDefault(); if (url.value.trim()) fetchFrom(() => api('POST', 'plugins/fetch', { URL: url.value }), get); } },
      h('label', {}, h('span', {}, t('Address of a GitHub project or release page, or a direct link to an .aisense.tar.gz file')), url), get, pick, file)));
  return [head('Plugins', t('Adds features written by other people. A plugin gets only the permissions you accept, and can propose rule changes but never apply them.')),
    err, asks, tabs, h('div', { class: 'row filters' }, find, only), install, list,
    S.user.admin ? logBox('plugins/install-log', 'aisense-plugins.log', t('Installation log'), t('No plugin has been installed or updated yet.')) : null,
    S.user.admin ? h('p', {}, h('span', { class: 'dim' }, t('Plugin list: {0}', S.config.plugin_catalog || 'vanthoi/AiSense-Plugins')), ' ', btn(t('Change'), () => dialog(t('Plugin list'),
      [['source', t('GitHub project or https address'), 'text', 'vanthoi/AiSense-Plugins']], { source: S.config.plugin_catalog || '' }, f => edit(c => { c.plugin_catalog = f.source.trim(); }), () => true), 'small')) : null];
}

// A plugin sends data, never HTML; AiSense draws it.
const pluginTabs = {};
async function pluginPage(id) {
  const link = S.plugin_pages.find(p => p.id === id), name = link?.names[lang] || link?.name || id, box = main;
  let out;
  try {
    const v = await api('GET', `plugins/${encodeURIComponent(id)}/page`, undefined, true);
    const pt = pluginText(v), tabs = v.page.tabs || [];
    const press = (a, key) => (!a.confirm || confirm(pt(a.confirm))) && act(() => api('POST', `plugins/${encodeURIComponent(id)}/action`, { id: a.id, key }).then(() => later()), t('Sent to the plugin'));
    // A form of the plugin opens as a dialog, so that the page may redraw itself.
    const fill = b => dialog(pt(b.text), b.fields.map(f => [f.key, pt(f.label), f.type === 'many' ? 'checks' : f.type, f.type === 'many' ? (f.options || []).map(o => [o.value, pt(o.label), false, v.page.icons?.[o.icon]]) : '', f.help ? pt(f.help) : '']),
      Object.fromEntries(b.fields.map(f => [f.key, f.type === 'check' ? f.value === 'true' : f.type === 'many' ? (f.value || '').split(',') : f.type === 'lines' ? (f.value || '').split('\n').filter(Boolean) : f.value || ''])),
      async v => { await api('POST', `plugins/${encodeURIComponent(id)}/action`, { id: b.id, key: b.key || '', values: Object.fromEntries(Object.entries(v).map(([k, x]) => [k, Array.isArray(x) ? x.join(b.fields.find(f => f.key === k).type === 'lines' ? '\n' : ',') : String(x)])) }); toast(t('Sent to the plugin')); later(); }, undefined, pt(b.submit));
    const later = () => setTimeout(() => { if (page === 'plugin:' + id && !document.querySelector('dialog')) drawPage(); }, 2500);
    const draw = blocks => blocks.map(b => ({
      form: () => S.user.admin ? h('p', {}, btn(pt(b.text), () => fill(b))) : h('span', {}),
      heading: () => h('h3', {}, pt(b.text)), text: () => h('p', { class: 'msg' }, pt(b.text)), notice: () => notice(pt(b.text)),
      stats: () => h('div', { class: 'grid' }, b.items.map(i => h('div', { class: 'panel stat' }, h('div', { class: 'label' }, pt(i.label)), h('b', {}, pt(i.value))))),
      // Only ever a page of this machine: the plugin names a port, not an address.
      // An address elsewhere is named next to the button, so it can be judged.
      link: () => h('p', {}, h('a', { class: 'button primary', href: b.url || `${b.tls ? 'https' : 'http'}://${location.hostname}:${b.port}${b.path || '/'}`, target: '_blank', rel: 'noopener noreferrer' }, pt(b.text)), b.url ? h('span', { class: 'dim' }, ' ' + new URL(b.url).host) : null),
      table: () => h('div', { class: 'panel' }, table([...b.columns.map(pt), ...(b.actions && S.user.admin ? [''] : [])], (b.rows || []).map((r, n) => h('tr', {}, r.map(c => td(pt(c))),
        b.actions && S.user.admin ? td(h('span', { class: 'row tools' }, b.actions.map(a => btn(pt(a.label), () => press(a, b.keys[n]), 'small')))) : null)), t('No data yet.'))),
    })[b.type]()).flatMap(e => [e, h('br')]);
    const at = Math.min(pluginTabs[id] || 0, Math.max(tabs.length - 1, 0));
    out = tabs.length ? [h('div', { class: 'tabs', role: 'tablist' }, tabButtons(tabs.map((x, n) => [n, pt(x.title)]), at, n => { pluginTabs[id] = n; drawPage(); })), ...draw(tabs[at].blocks)] : draw(v.page.blocks);
  } catch (e) { out = [h('div', { class: 'panel' }, h('p', { class: 'empty' }, e.message))]; }
  if (box.isConnected && page === 'plugin:' + id) box.replaceChildren(head(name, t('Plugin page'), btn(t('Manage plugins'), () => go('plugins'))), ...out);
}

const range = m => (m.max_core ? t('{0} to {1}', m.min_core, m.max_core + '.x'.repeat(m.max_core.split('.').length < 3)) : t('{0} or newer', m.min_core));
const refresh = () => { if (S && !document.hidden && !document.querySelector('dialog')) reload(true); };
setInterval(refresh, 3000);
document.addEventListener('visibilitychange', refresh);
(async () => { try { S = await api('GET', 'state'); sample(); render(); askNames(); } catch { login(); } })();
