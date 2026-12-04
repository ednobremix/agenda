const test = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');
const path = require('node:path');

const source = fs.readFileSync(path.join(__dirname, 'clear-cache.js'), 'utf8');

function setup({ confirmed = true, fail = false } = {}) {
  const calls = [];
  const context = {
    window: { location: { reload: () => calls.push('reload') } },
    navigator: { serviceWorker: { getRegistrations: async () => [{ unregister: async () => { calls.push('unregister'); return true; } }] } },
    caches: { keys: async () => ['cache'], delete: async () => { calls.push('delete'); return true; } },
    localStorage: { clear: () => calls.push('local') },
    sessionStorage: { clear: () => calls.push('session') },
    confirm: () => confirmed,
    alert: () => calls.push('alert'),
    console: { error: () => {} },
    fetch: async url => { calls.push(url); return url.includes('member') ? { ok: false, status: 401 } : { ok: !fail }; }
  };
  context.window.caches = context.caches;
  vm.runInNewContext(source, context);
  return { calls, clear: context.window.clearCache };
}

test('encerra sessões e aguarda limpeza antes de recarregar', async () => {
  const { calls, clear } = setup();
  await clear();
  assert.deepEqual(calls, ['/agenda/api/logout', '/terreira/api/member/logout', 'local', 'session', 'unregister', 'delete', 'reload']);
});

test('cancelamento não altera dados', async () => {
  const { calls, clear } = setup({ confirmed: false });
  await clear();
  assert.deepEqual(calls, []);
});

test('falha no logout não recarrega nem informa sucesso', async () => {
  const { calls, clear } = setup({ fail: true });
  await clear();
  assert.deepEqual(calls, ['/agenda/api/logout', '/terreira/api/member/logout', 'alert']);
});