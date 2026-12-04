const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const test = require('node:test');

const source = fs.readFileSync(__dirname + '/script.js', 'utf8');
const sessionFunction = source.slice(source.indexOf('  async function checkSession()'), source.indexOf('    async function showApp()'));

async function runSession(response, session = JSON.stringify({ email: 'old@example.com', role: 'admin' })) {
  const data = new Map(session === null ? [] : [['portalnobre-session', session]]);
  const calls = [];
  const context = {
    SESSION_KEY: 'portalnobre-session', currentUser: null,
    localStorage: { getItem: key => data.get(key), setItem: (key, value) => data.set(key, value), removeItem: key => data.delete(key) },
    window: { location: { href: '' } }, console: { error() {} }, alert() {},
    fetch: async url => { calls.push(url); if (response instanceof Error) throw response; return response; },
    showApp: async () => calls.push('showApp')
  };
  vm.createContext(context);
  await vm.runInContext(sessionFunction + '\ncheckSession()', context);
  return { context, calls, data };
}

test('sessão rejeitada não inicia a aplicação', async () => {
  const result = await runSession({ ok: false, status: 401 });
  assert.deepEqual(result.calls, ['/agenda/api/me']);
  assert.equal(result.context.window.location.href, '/agenda/html/login.html');
  assert.equal(result.data.has('portalnobre-session'), false);
});

test('sessão válida usa o perfil confirmado pelo servidor', async () => {
  const result = await runSession({ ok: true, json: async () => ({ email: 'new@example.com', role: 'user', has_agenda: true }) });
  assert.deepEqual(result.calls, ['/agenda/api/me', 'showApp']);
  assert.equal(result.context.currentUser.email, 'new@example.com');
});

test('erro de conexão não inicia a aplicação nem descarta a sessão', async () => {
  const result = await runSession(new Error('offline'));
  assert.equal(result.calls.includes('showApp'), false);
  assert.equal(result.data.has('portalnobre-session'), true);
});