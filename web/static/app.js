(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  $$('[data-toggle]').forEach(b => b.onclick = () => document.getElementById(b.dataset.toggle).classList.toggle('open'));
  $$('[data-submit]').forEach(s => s.onchange = () => s.form.submit());
  $$('[data-print]').forEach(b => b.onclick = () => print());
  const sent = new WeakMap();
  document.addEventListener('submit', e => {
    const b = e.submitter, f = e.target; if (b && b.dataset.confirm && !confirm(b.dataset.confirm)) return e.preventDefault();
    if (e.defaultPrevented || f.getAttribute('method') !== 'post') return;
    const what = [b?.getAttribute('formaction') || f.getAttribute('action'), ...[...new FormData(f)].map(([k, v]) => k + '=' + (v.name ?? v)), b?.name, b?.value].join('\n');
    if (sent.get(f) === what) return e.preventDefault(); // a double click sends the same form only once
    setTimeout(() => { if (!e.defaultPrevented) { sent.set(f, what); setTimeout(() => sent.delete(f), 10000); } });
  });
  const links = $$('aside nav a').filter(a => location.pathname === a.pathname || (!['/app', '/admin'].includes(a.pathname) && location.pathname.startsWith(a.pathname + '/')));
  if (links.length) links.at(-1).classList.add('on');
  if (document.body.classList.contains('app')) {
    const es = new EventSource('/app/events'); window.live = es;
    addEventListener('pagehide', () => es.close()); addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
    es.addEventListener('notification', e => {
      const d = JSON.parse(e.data), u = $('#unread'); u.hidden = false; u.textContent = +(u.textContent || 0) + 1;
      const t = document.createElement('a'); t.className = 'toast'; t.textContent = d.title; t.href = d.href || '/app/notifications'; document.body.append(t); setTimeout(() => t.remove(), 6000);
    });
  }
})();
(() => {
  const page = document.querySelector('.runpage'); if (!page || page.dataset.live !== 'true' || !window.live) return;
  const id = +page.dataset.run, list = document.getElementById('steps'), seen = new Set();
  const el = (t, c, x) => { const e = document.createElement(t); e.className = c; e.textContent = x; return e; };
  window.live.addEventListener('step', e => {
    const d = JSON.parse(e.data); if (d.run_id !== id || seen.has(d.id)) return; seen.add(d.id);
    const li = el('li', 'step k-' + d.kind, ''), h = el('div', 'sh', ''); h.append(el('b', '', d.title), el('small', '', d.kind + (d.millis ? ', ' + d.millis + ' ms' : ''))); li.append(h);
    if (d.input) li.append(el('code', 'in', d.input.slice(0, 400))); li.append(el('div', 'out pre', d.output.slice(0, 6000))); list.append(li);
  });
  window.live.addEventListener('run', e => { const d = JSON.parse(e.data); if (d.run_id === id && d.status !== 'running') location.reload(); });
  setTimeout(() => fetch(location.href).then(r => r.text()).then(t => { if (!t.includes('data-live="true"')) location.reload(); }), 2500);
})();
(() => { if (!document.querySelector('[data-busy]')) return; window.live?.addEventListener('run', e => { if (JSON.parse(e.data).status !== 'running') location.reload(); }); setTimeout(() => location.reload(), 5000); })();
