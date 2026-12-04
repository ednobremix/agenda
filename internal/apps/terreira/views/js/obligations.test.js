const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const test = require('node:test');

const source = fs.readFileSync(__dirname + '/app.js', 'utf8');
const fieldsSource = source.slice(source.indexOf('  function addObligationFields('), source.indexOf('  function showObligation('));
const loadSource = source.slice(source.indexOf('  async function loadObligations('), source.indexOf('  async function loadMember()'));
const submitSource = source.slice(source.indexOf("  document.getElementById('obligation-form').addEventListener('submit'"), source.indexOf('  function renderAdmin('));

class Element {
  constructor(tagName) {
    this.tagName = tagName;
    this.children = [];
    this.listeners = {};
    this.value = '';
  }
  append(...children) { this.children.push(...children); }
  replaceChildren(...children) { this.children = children; }
  addEventListener(event, callback) { this.listeners[event] = callback; }
  get elements() {
    const result = {};
    function collect(element) {
      if (element.name) result[element.name] = element;
      element.children.forEach(collect);
    }
    this.children.forEach(collect);
    return result;
  }
}

test('cadastra obrigação com os campos criados dinamicamente', async () => {
  const form = new Element('form');
  const list = new Element('ul');
  const message = new Element('p');
  const calls = [];
  let reloads = 0;
  const context = {
    document: {
      createElement: tag => new Element(tag),
      getElementById: id => ({ 'obligation-form': form, obligations: list })[id]
    },
    option: (value, text) => Object.assign(new Element('option'), { value, textContent: text }),
    message,
    request: async (path, method, data) => {
      calls.push({ path, method, data });
      return [];
    },
    loadMember: async () => { reloads++; },
    memberError: error => { throw error; }
  };
  vm.createContext(context);
  vm.runInContext(fieldsSource + loadSource + submitSource, context);

  await context.loadObligations([{ line_id: 7, line_name: 'Umbanda' }]);
  form.elements.line_id.value = '7';
  form.elements.type.value = 'Obrigação';
  form.elements.date.value = '2027-01-02';
  form.elements.observations.value = 'Observação';
  await form.listeners.submit({ target: form, preventDefault() {} });

  assert.equal(calls.length, 2);
  assert.equal(calls[1].path, 'member/obligations');
  assert.equal(calls[1].method, 'POST');
  assert.deepEqual(JSON.parse(JSON.stringify(calls[1].data)), {
    line_id: 7, type: 'Obrigação', date: '2027-01-02', observations: 'Observação'
  });
  assert.equal(reloads, 1);
});
