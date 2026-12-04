(function () {
  const app = document.getElementById('app');
  const login = document.getElementById('login');
  const message = document.getElementById('message');
  const houseSelect = document.getElementById('house-select');
  const content = document.getElementById('house-content');
  const lineSelect = document.querySelector('#event-form select');
  const memberApp = document.getElementById('member-app');
  const memberLogin = document.getElementById('member-login');
  const houseCodeForm = document.getElementById('house-code-form');
  const memberLoginForm = document.getElementById('member-login-form');
  const memberAccess = new URLSearchParams(location.search).get('membro') === '1';
  const houseForm = document.getElementById('house-form');
  let lines = [];
  let houses = [];
  let memberProfile = null;

  document.querySelectorAll('[role="tablist"]').forEach(tablist => {
    const tabs = Array.from(tablist.querySelectorAll('[role="tab"]'));
    function selectTab(selected) {
      tabs.forEach(tab => {
        const active = tab === selected;
        tab.setAttribute('aria-selected', String(active));
        tab.tabIndex = active ? 0 : -1;
        document.getElementById(tab.getAttribute('aria-controls')).hidden = !active;
      });
    }
    tabs.forEach(tab => {
      tab.addEventListener('click', () => selectTab(tab));
      tab.addEventListener('keydown', event => {
        const available = tabs.filter(item => !item.disabled);
        const current = available.indexOf(tab);
        let next;
        if (event.key === 'ArrowRight') next = (current + 1) % available.length;
        else if (event.key === 'ArrowLeft') next = (current + available.length - 1) % available.length;
        else if (event.key === 'Home') next = 0;
        else if (event.key === 'End') next = available.length - 1;
        else return;
        event.preventDefault();
        selectTab(available[next]);
        available[next].focus();
      });
    });
  });

  async function request(path, method = 'GET', data) {
    const options = { method };
    if (data !== undefined) {
      options.headers = { 'Content-Type': 'application/json' };
      options.body = JSON.stringify(data);
    }
    const response = await fetch('/terreira/api/' + path, options);
    if (!response.ok) {
      const error = new Error(response.status === 401 ? 'Credenciais inválidas ou sessão expirada.' :
        response.status === 403 ? 'Acesso não autorizado.' : 'Não foi possível concluir a operação. Verifique os dados e tente novamente.');
      error.status = response.status;
      throw error;
    }
    return response.status === 204 ? null : response.json();
  }
  function option(value, text) { const el = document.createElement('option'); el.value = value; el.textContent = text; return el; }
  function field(form, labelText, value, type = 'text') {
    const label = document.createElement('label'); label.textContent = labelText;
    const input = document.createElement('input'); input.type = type; input.value = value;
    label.append(input); form.append(label); return input;
  }
  function saveButton(form) { const button = document.createElement('button'); button.textContent = 'Salvar'; form.append(button); }
  function readEdit(container, form, render, reset) {
    const display = document.createElement('div');
    const values = document.createElement('div');
    const edit = document.createElement('button'); edit.type = 'button'; edit.textContent = 'Editar';
    const cancel = document.createElement('button'); cancel.type = 'button'; cancel.textContent = 'Cancelar';
    function showValues() { values.replaceChildren(); render(values); }
    function close() { form.hidden = true; display.hidden = false; edit.focus(); }
    showValues(); display.append(values, edit); form.append(cancel); form.hidden = true;
    edit.addEventListener('click', () => { reset(); display.hidden = true; form.hidden = false; const input = form.querySelector('input, select, textarea'); if (input) input.focus(); });
    cancel.addEventListener('click', () => { reset(); close(); });
    container.append(display, form);
    return () => { showValues(); close(); };
  }
  function readValue(container, label, value) {
    const item = document.createElement('p'); item.textContent = `${label}: ${value || 'Não informado'}`; container.append(item);
  }
  function formatDate(value) {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value || '');
    return match ? `${match[3]}/${match[2]}/${match[1]}` : value;
  }
  function lineDataForm(container, lineName, data, path, onError) {
    const card = document.createElement('div'); card.className = 'line-card';
    const title = document.createElement('h3'); title.textContent = lineName; card.append(title);
    const form = document.createElement('form');
    const guides = [['guia1', '1º guia'], ['guia2', '2º guia']];
    const nation = [['cabeca', '1º cabeça'], ['corpo', '2º corpo'], ['passagem', '3º passagem'], ['bara', '4º Bará']];
    const normalized = lineName.normalize('NFD').replace(/[\u0300-\u036f]/g, '').trim().toLowerCase();
    const fields = [...(normalized === 'nacao' ? nation : normalized === 'exu' || normalized === 'quimbanda' || normalized === 'umbanda' ? guides : [...guides, ...nation]),
      ['data_inicio', 'Data de início', 'date'], ['mae_pai_santo', 'Mãe/pai de santo'], ['madrinha_padrinho', 'Madrinha/padrinho']];
    const inputs = {};
    fields.forEach(([key, label, type]) => { const input = field(form, label, data[key] || '', type || 'text'); if (!type) input.maxLength = 200; inputs[key] = input; });
    saveButton(form);
    const finish = readEdit(card, form, display => fields.forEach(([key, label]) => readValue(display, label, key === 'data_inicio' ? formatDate(data[key]) : data[key])), () => fields.forEach(([key]) => { inputs[key].value = data[key] || ''; }));
    form.addEventListener('submit', async e => {
      e.preventDefault(); message.textContent = '';
      const values = {}; [...guides, ...nation].forEach(([key]) => { values[key] = data[key] || ''; });
      fields.forEach(([key]) => { values[key] = inputs[key].value; });
      const button = form.querySelector('button'); button.disabled = true;
      try { await request(path, 'PUT', values); Object.assign(data, values); finish(); message.textContent = 'Dados da linha salvos.'; } catch (err) { onError(err); }
      finally { button.disabled = false; }
    });
    container.append(card);
  }
  function localDateTime(value) {
    const date = new Date(value);
    const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
    return local.toISOString().slice(0, 19);
  }
  function showError(err) { message.textContent = err.message; }
  function memberError(err) {
    if (err.status === 401 || err.status === 403) { memberApp.hidden = true; if (memberAccess) memberLogin.hidden = false; }
    showError(err);
  }
  async function loadHouses() {
    houses = await request('houses') || [];
    houseSelect.replaceChildren();
    houses.forEach(h => houseSelect.append(option(h.id, h.name)));
    document.getElementById('house-selector').hidden = houses.length < 2;
    document.getElementById('no-houses').hidden = !!houseSelect.value;
    document.getElementById('create-house-form').hidden = !!houseSelect.value;
    ['lines-tab', 'members-tab', 'events-tab'].forEach(id => { document.getElementById(id).disabled = !houseSelect.value; });
    if (!houseSelect.value) document.getElementById('house-tab').click();
    content.hidden = !houseSelect.value;
    document.getElementById('house-details').hidden = !houseSelect.value;
    houseForm.hidden = true;
    if (houseSelect.value) await loadHouse();
  }
  async function loadHouse() {
    const id = houseSelect.value;
    content.hidden = true;
    houseForm.hidden = true;
    if (!id) return;
    const house = houses.find(h => String(h.id) === id);
    document.getElementById('house-code').textContent = house.code || 'Não disponível';
    document.getElementById('house-name').textContent = house.name;
    document.getElementById('house-address').textContent = house.address || 'Não informado';
    document.getElementById('house-member-count').textContent = '—';
    houseForm.elements.name.value = house.name;
    houseForm.elements.address.value = house.address || '';
    const [loadedLines, events, members] = await Promise.all([request(`houses/${id}/lines`), request(`houses/${id}/events`), request(`houses/${id}/members`)]);
    if (houseSelect.value !== id) return;
    document.getElementById('house-member-count').textContent = (members || []).length;
    lines = loadedLines || [];
    const lineMembers = await Promise.all(lines.map(line => request(`houses/${id}/lines/${line.id}/members`)));
    if (houseSelect.value !== id) return;
    content.hidden = false;
    const list = document.getElementById('lines');
    list.replaceChildren(); lineSelect.replaceChildren();
    document.getElementById('no-lines').hidden = lines.length > 0;
    lines.forEach((line, index) => {
      const li = document.createElement('li'); li.className = 'line-card';
      const header = document.createElement('div'); header.className = 'line-header';
      const title = document.createElement('h3'); title.textContent = line.sub_name ? `${line.name} — ${line.sub_name}` : line.name;
      const edit = document.createElement('button'); edit.type = 'button'; edit.className = 'line-action'; edit.textContent = '✎ Editar'; edit.setAttribute('aria-label', `Editar linha ${line.name}`);
      const remove = document.createElement('button'); remove.type = 'button'; remove.className = 'line-action line-delete'; remove.textContent = 'Excluir'; remove.setAttribute('aria-label', `Excluir linha ${line.name}`);
      header.append(title, edit, remove);
      const form = document.createElement('form'); form.hidden = true;
      const name = field(form, 'Nome da linha', line.name); name.required = true; name.maxLength = 120;
      const subName = field(form, 'Subnome (opcional)', line.sub_name || ''); subName.maxLength = 120; saveButton(form);
      const cancel = document.createElement('button'); cancel.type = 'button'; cancel.textContent = 'Cancelar'; form.append(cancel);
      edit.addEventListener('click', () => { form.hidden = false; header.hidden = true; name.value = line.name; subName.value = line.sub_name || ''; name.focus(); });
      cancel.addEventListener('click', () => { form.hidden = true; header.hidden = false; edit.focus(); });
      form.addEventListener('submit', async e => { e.preventDefault(); message.textContent = ''; try { await request(`houses/${id}/lines/${line.id}`, 'PUT', { name: name.value, sub_name: subName.value }); if (houseSelect.value === id) await loadHouse(); } catch (err) { showError(err); } });
      remove.addEventListener('click', async () => {
        if (!confirm(`Excluir a linha "${line.name}"? Os vínculos e os dados dos membros nesta linha serão removidos.`)) return;
        remove.disabled = true; message.textContent = '';
        try { await request(`houses/${id}/lines/${line.id}`, 'DELETE'); if (houseSelect.value === id) await loadHouse(); }
        catch (err) { showError(err.status === 409 ? new Error('Não é possível excluir uma linha com eventos vinculados.') : err); }
        finally { remove.disabled = false; }
      });
      const count = document.createElement('p'); count.setAttribute('aria-live', 'polite');
      const badges = document.createElement('div'); badges.className = 'line-badges';
      const details = document.createElement('details');
      const summary = document.createElement('summary'); summary.textContent = 'Selecionar membros'; details.append(summary);
      const linked = new Set((lineMembers[index] || []).map(member => member.id));
      function updateMembers() {
        count.textContent = linked.size === 0 ? 'Nenhum membro vinculado' : `${linked.size} ${linked.size === 1 ? 'membro' : 'membros'} nesta linha`;
        badges.replaceChildren();
        (members || []).filter(member => linked.has(member.id)).forEach(member => { const badge = document.createElement('span'); badge.textContent = member.name; badges.append(badge); });
      }
      updateMembers();
      if (!(members || []).length) { const empty = document.createElement('p'); empty.textContent = 'Nenhum membro cadastrado na casa.'; details.append(empty); }
      const search = document.createElement('input'); search.type = 'search'; search.placeholder = 'Buscar membro...'; search.setAttribute('aria-label', `Buscar membro na linha ${line.name}`); search.className = 'line-search';
      if ((members || []).length) details.append(search);
      const memberOptions = [];
      (members || []).forEach(member => {
        const label = document.createElement('label'); label.className = 'line-member'; const checkbox = document.createElement('input');
        checkbox.type = 'checkbox'; checkbox.checked = linked.has(member.id);
        label.append(checkbox, document.createTextNode(member.name)); details.append(label); memberOptions.push({ label, name: member.name.toLocaleLowerCase() });
        checkbox.addEventListener('change', async () => {
          const checked = checkbox.checked; checkbox.disabled = true; message.textContent = '';
          if (!checked && !confirm(`Desvincular ${member.name} de ${line.name}? Os dados do membro nesta linha serão removidos.`)) { checkbox.checked = true; checkbox.disabled = false; return; }
          if (checked) linked.add(member.id); else linked.delete(member.id);
          updateMembers();
          try {
            await request(`houses/${id}/lines/${line.id}/members/${member.id}`, checked ? 'PUT' : 'DELETE');
            if (checked) lineMembers[index].push(member); else lineMembers[index] = lineMembers[index].filter(item => item.id !== member.id);
          } catch (err) { checkbox.checked = !checked; if (checked) linked.delete(member.id); else linked.add(member.id); updateMembers(); showError(err); }
          finally { checkbox.disabled = false; }
        });
      });
      search.addEventListener('input', () => { const term = search.value.trim().toLocaleLowerCase(); memberOptions.forEach(item => { item.label.hidden = !item.name.includes(term); }); });
      li.append(header, form, count, badges, details); list.append(li); lineSelect.append(option(line.id, line.name));
    });
    document.querySelector('#event-form button').disabled = !lines.length;
    const eventList = document.getElementById('events'); eventList.replaceChildren();
    (events || []).forEach(event => {
      const li = document.createElement('li'); const form = document.createElement('form');
      const title = field(form, 'Título', event.title); title.required = true; title.maxLength = 200;
      const label = document.createElement('label'); label.textContent = 'Linha';
      const select = document.createElement('select'); select.required = true;
      lines.forEach(line => select.append(option(line.id, line.name))); select.value = event.line_id; label.append(select); form.append(label);
      const starts = field(form, 'Data e horário', localDateTime(event.starts_at), 'datetime-local'); starts.required = true; starts.step = '1'; saveButton(form);
      readEdit(li, form, display => {
        readValue(display, 'Título', event.title);
        const line = lines.find(item => String(item.id) === String(event.line_id));
        readValue(display, 'Linha', line ? line.name : 'Não disponível');
        readValue(display, 'Data e horário', new Date(event.starts_at).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' }));
      }, () => { title.value = event.title; select.value = event.line_id; starts.value = localDateTime(event.starts_at); });
      form.addEventListener('submit', async e => { e.preventDefault(); message.textContent = ''; try { await request(`houses/${id}/events/${event.id}`, 'PUT', { title: title.value, line_id: Number(select.value), starts_at: new Date(starts.value).toISOString() }); if (houseSelect.value === id) await loadHouse(); } catch (err) { showError(err); } });
      eventList.append(li);
    });
    const memberList = document.getElementById('members'); memberList.replaceChildren();
    (members || []).forEach(member => {
      const li = document.createElement('li'); const form = document.createElement('form');
      const login = document.createElement('p'); login.textContent = `Login: ${member.code}`;
      const name = field(form, 'Nome do membro', member.name); name.required = true; name.maxLength = 200;
      const password = field(form, 'Nova senha opcional (8 a 72 bytes)', '', 'password'); password.minLength = 8; password.maxLength = 72; password.autocomplete = 'new-password'; saveButton(form);
      li.append(login);
      readEdit(li, form, display => readValue(display, 'Nome do membro', member.name), () => { name.value = member.name; password.value = ''; });
      form.addEventListener('submit', async e => { e.preventDefault(); message.textContent = ''; try { const data = { name: name.value }; if (password.value) data.password = password.value; await request(`houses/${id}/members/${member.id}`, 'PUT', data); password.value = ''; if (houseSelect.value === id) await loadHouse(); } catch (err) { showError(err); } });
      const button = document.createElement('button'); button.type = 'button'; button.textContent = 'Ver obrigações';
      const obligations = document.createElement('ul');
      const linkedLines = lines.filter((line, index) => lineMembers[index].some(item => item.id === member.id));
      button.addEventListener('click', async () => { message.textContent = ''; try { await loadOwnerObligations(id, member.id, obligations, linkedLines); } catch (err) { showError(err); } });
      const details = document.createElement('details'); const summary = document.createElement('summary'); summary.textContent = 'Linhas do membro';
      const memberLines = document.createElement('div'); details.append(summary, memberLines);
      details.addEventListener('toggle', async () => {
        if (!details.open) return;
        memberLines.replaceChildren();
        const linkedLines = lines.filter((line, index) => lineMembers[index].some(item => item.id === member.id));
        if (!linkedLines.length) { const empty = document.createElement('p'); empty.textContent = 'Nenhuma linha vinculada.'; memberLines.append(empty); return; }
        try {
          const records = await Promise.all(linkedLines.map(line => request(`houses/${id}/members/${member.id}/lines/${line.id}`)));
          if (!details.open || !memberLines.isConnected || houseSelect.value !== id) return;
          linkedLines.forEach((line, index) => lineDataForm(memberLines, line.name, records[index], `houses/${id}/members/${member.id}/lines/${line.id}`, showError));
        } catch (err) { showError(err); }
      });
      li.append(button, obligations, details); memberList.append(li);
    });
  }
  function addObligationFields(form, item, availableLines, required) {
    const lineLabel = document.createElement('label');
    lineLabel.textContent = 'Linha';
    const line = document.createElement('select');
    line.name = 'line_id';
    line.required = required;
    if (!required) line.append(option('0', 'Sem linha associada'));
    else line.append(option('', 'Selecione uma linha'));
    availableLines.forEach(itemLine => line.append(option(itemLine.id, itemLine.name)));
    line.value = item ? String(item.line_id || 0) : '';
    lineLabel.append(line);
    const typeLabel = document.createElement('label');
    typeLabel.textContent = 'Tipo';
    const type = document.createElement('input');
    type.name = 'type';
    type.value = item ? item.type || '' : '';
    type.maxLength = 120; type.required = required;
    typeLabel.append(type);
    const dateLabel = document.createElement('label');
    dateLabel.textContent = 'Data';
    const date = document.createElement('input');
    date.name = 'date'; date.type = 'date'; date.value = item ? item.date || '' : ''; date.required = required;
    dateLabel.append(date);
    const observationsLabel = document.createElement('label');
    observationsLabel.textContent = 'Observações';
    const observations = document.createElement('textarea');
    observations.name = 'observations';
    observations.maxLength = 2000;
    observations.value = item ? item.observations || '' : '';
    observationsLabel.append(observations);
    form.append(lineLabel, typeLabel, dateLabel, observationsLabel);
    return { line, type, date, observations };
  }
  function showObligation(display, item, availableLines) {
    const line = availableLines.find(value => String(value.id) === String(item.line_id));
    readValue(display, 'Linha', line ? line.name : 'Não informada');
    readValue(display, 'Tipo', item.type);
    readValue(display, 'Data', item.date ? formatDate(item.date) : '');
    readValue(display, 'Observações', item.observations);
  }
  async function loadOwnerObligations(houseID, memberID, list, availableLines) {
    const items = await request(`houses/${houseID}/members/${memberID}/obligations`);
    if (houseSelect.value !== houseID || !list.isConnected) return;
    list.replaceChildren();
    (items || []).forEach(item => {
      const li = document.createElement('li'); const form = document.createElement('form');
      const inputs = addObligationFields(form, item, availableLines, false); saveButton(form);
      readEdit(li, form, display => showObligation(display, item, availableLines), () => {
        inputs.line.value = String(item.line_id || 0); inputs.type.value = item.type || '';
        inputs.date.value = item.date || ''; inputs.observations.value = item.observations || '';
      });
      form.addEventListener('submit', async e => {
        e.preventDefault(); message.textContent = '';
        try {
          await request(`houses/${houseID}/members/${memberID}/obligations/${item.id}`, 'PUT', {
            line_id: Number(inputs.line.value), type: inputs.type.value, date: inputs.date.value, observations: inputs.observations.value
          });
          await loadOwnerObligations(houseID, memberID, list, availableLines);
        } catch (err) { showError(err); }
      });
      list.append(li);
    });
  }
  document.getElementById('create-house-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const form = e.target;
    try { await request('houses', 'POST', { name: form.elements.name.value }); form.reset(); await loadHouses(); message.textContent = 'Casa cadastrada. Informe o endereço e salve os dados.'; } catch (err) { showError(err); }
  });
  houseForm.addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = ''; const id = houseSelect.value;
    try { const house = await request(`houses/${id}`, 'PUT', { name: houseForm.elements.name.value, address: houseForm.elements.address.value }); const index = houses.findIndex(h => String(h.id) === id); if (index !== -1) houses[index] = house; const item = Array.from(houseSelect.options).find(o => o.value === id); if (item) item.textContent = house.name; if (houseSelect.value === id) { document.getElementById('house-name').textContent = house.name; document.getElementById('house-address').textContent = house.address || 'Não informado'; houseForm.hidden = true; } } catch (err) { showError(err); }
  });
  function editHouse(fieldName) {
    const house = houses.find(h => String(h.id) === houseSelect.value);
    if (!house) return;
    houseForm.elements.name.value = house.name; houseForm.elements.address.value = house.address || '';
    houseForm.hidden = false;
    houseForm.elements[fieldName].focus();
  }
  document.getElementById('edit-house').addEventListener('click', () => editHouse('name'));
  document.getElementById('edit-house-address').addEventListener('click', () => editHouse('address'));
  document.getElementById('cancel-house-edit').addEventListener('click', () => { houseForm.hidden = true; });
  houseSelect.addEventListener('change', () => {
    document.getElementById('member-code').textContent = '';
    loadHouse().catch(showError);
  });
  document.getElementById('member-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const id = houseSelect.value;
    const form = e.target;
    try {
      const member = await request(`houses/${id}/members`, 'POST', { name: form.elements.name.value });
      form.reset();
      if (houseSelect.value === id) document.getElementById('member-code').textContent = `Pré-cadastro de ${member.name} criado. Login: ${member.code}. Senha inicial: código da casa seguido de 123.`;
      else message.textContent = `Pré-cadastro de ${member.name} criado; login: ${member.code}. Senha inicial: código da casa seguido de 123.`;
      if (houseSelect.value === id) await loadHouse();
    } catch (err) { showError(err); }
  });
  document.getElementById('line-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    try { await request(`houses/${houseSelect.value}/lines`, 'POST', { name: e.target.elements.name.value, sub_name: e.target.elements.sub_name.value }); e.target.reset(); await loadHouse(); } catch (err) { showError(err); }
  });
  document.getElementById('event-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    try { await request(`houses/${houseSelect.value}/events`, 'POST', { title: e.target.elements.title.value, line_id: Number(e.target.elements.line_id.value), starts_at: new Date(e.target.elements.starts_at.value).toISOString() }); e.target.reset(); await loadHouse(); } catch (err) { showError(err); }
  });

  async function loadObligations(memberLines) {
    const items = await request('member/obligations');
    const list = document.getElementById('obligations');
    const availableLines = memberLines.map(item => ({ id: item.line_id, name: item.line_name }));
    const createForm = document.getElementById('obligation-form');
    createForm.replaceChildren();
    const newFields = addObligationFields(createForm, null, availableLines, true);
    const createButton = document.createElement('button'); createButton.textContent = 'Adicionar obrigação'; createForm.append(createButton);
    list.replaceChildren();
    (items || []).forEach(item => {
      const li = document.createElement('li');
      const form = document.createElement('form');
      const inputs = addObligationFields(form, item, availableLines, false);
      saveButton(form);
      readEdit(li, form, display => showObligation(display, item, availableLines), () => {
        inputs.line.value = String(item.line_id || 0); inputs.type.value = item.type || '';
        inputs.date.value = item.date || ''; inputs.observations.value = item.observations || '';
      });
      list.append(li);
      form.addEventListener('submit', async e => {
        e.preventDefault(); message.textContent = '';
        try {
          await request(`member/obligations/${item.id}`, 'PUT', {
            line_id: Number(inputs.line.value), type: inputs.type.value, date: inputs.date.value, observations: inputs.observations.value
          });
          await loadObligations(memberLines);
        } catch (err) { memberError(err); }
      });
    });
    newFields.line.disabled = availableLines.length === 0;
    createButton.disabled = availableLines.length === 0;
    if (!availableLines.length) {
      const hint = document.createElement('p'); hint.textContent = 'Peça à liderança para vincular você a uma linha antes de cadastrar uma obrigação.';
      createForm.append(hint);
    }
  }
  async function loadMember() {
    const [profile, house, events] = await Promise.all([request('member/profile'), request('member/house'), request('member/events')]);
    memberProfile = profile;
    const memberLines = await request('member/lines') || [];
    await loadObligations(memberLines);
    const list = document.getElementById('member-lines'); list.replaceChildren();
    if (!memberLines.length) { const empty = document.createElement('p'); empty.textContent = 'Nenhuma linha vinculada.'; list.append(empty); }
    memberLines.forEach(line => lineDataForm(list, line.line_name, line, `member/lines/${line.line_id}`, memberError));
    document.getElementById('profile-name').textContent = profile.name;
    document.getElementById('profile-address').textContent = profile.address || 'Não informado';
    document.getElementById('profile-phone').textContent = profile.phone || 'Não informado';
    document.getElementById('profile-birth-date').textContent = profile.birth_date ? formatDate(profile.birth_date) : 'Não informado';
    document.getElementById('profile-cpf').textContent = profile.cpf ? `${profile.cpf.slice(0, 3)}.***.***-${profile.cpf.slice(-2)}` : 'Não informado';
    const profileForm = document.getElementById('profile-form');
    profileForm.elements.name.value = profile.name;
    profileForm.elements.address.value = profile.address || '';
    profileForm.elements.phone.value = profile.phone || '';
    profileForm.elements.birth_date.value = profile.birth_date || '';
    profileForm.elements.cpf.value = profile.cpf || '';
    document.getElementById('profile-form').hidden = true;
    document.getElementById('profile-display').hidden = false;
    document.getElementById('member-house').textContent = house.name;
    const eventList = document.getElementById('member-events'); eventList.replaceChildren();
    if (!events || !events.length) { const item = document.createElement('li'); item.textContent = 'Nenhum evento cadastrado.'; eventList.append(item); }
    (events || []).forEach(event => { const item = document.createElement('li'); item.textContent = `${event.title} — ${new Date(event.starts_at).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })}`; eventList.append(item); });
    memberLogin.hidden = true;
    memberApp.hidden = false;
  }
  houseCodeForm.addEventListener('submit', e => {
    e.preventDefault(); message.textContent = '';
    if (!houseCodeForm.elements.house_code.value.trim()) return;
    houseCodeForm.hidden = true; memberLoginForm.hidden = false; memberLoginForm.elements.member_code.focus();
  });
  document.getElementById('change-house-code').addEventListener('click', () => {
    message.textContent = ''; memberLoginForm.elements.password.value = ''; memberLoginForm.hidden = true; houseCodeForm.hidden = false; houseCodeForm.elements.house_code.focus();
  });
  memberLoginForm.addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const button = memberLoginForm.querySelector('button'); button.disabled = true;
    try {
      await request('member/login', 'POST', { house_code: houseCodeForm.elements.house_code.value.trim(), member_code: memberLoginForm.elements.member_code.value.trim(), password: memberLoginForm.elements.password.value });
      memberLoginForm.elements.password.value = ''; await loadMember();
    } catch (err) { showError(err); } finally { button.disabled = false; }
  });
  document.getElementById('member-logout').addEventListener('click', async () => {
    message.textContent = '';
    try { await request('member/logout', 'POST'); memberApp.hidden = true; if (memberAccess) { memberLoginForm.reset(); houseCodeForm.reset(); memberLoginForm.hidden = true; houseCodeForm.hidden = false; memberLogin.hidden = false; } else location.href = '/terreira/html/index.html?membro=1'; } catch (err) { memberError(err); }
  });
  document.getElementById('edit-profile').addEventListener('click', () => {
    const form = document.getElementById('profile-form');
    form.elements.name.value = memberProfile.name;
    form.elements.address.value = memberProfile.address || '';
    form.elements.phone.value = memberProfile.phone || '';
    form.elements.birth_date.value = memberProfile.birth_date || '';
    form.elements.cpf.value = memberProfile.cpf || '';
    document.getElementById('profile-display').hidden = true;
    form.hidden = false;
    form.elements.name.focus();
  });
  document.getElementById('cancel-profile-edit').addEventListener('click', () => {
    const form = document.getElementById('profile-form');
    form.elements.name.value = memberProfile.name;
    form.elements.address.value = memberProfile.address || '';
    form.elements.phone.value = memberProfile.phone || '';
    form.elements.birth_date.value = memberProfile.birth_date || '';
    form.elements.cpf.value = memberProfile.cpf || '';
    form.hidden = true;
    document.getElementById('profile-display').hidden = false;
    document.getElementById('edit-profile').focus();
  });
  document.getElementById('profile-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const form = e.target;
    try {
      const profile = await request('member/profile', 'PUT', {
        name: form.elements.name.value, address: form.elements.address.value, phone: form.elements.phone.value,
        birth_date: form.elements.birth_date.value, cpf: form.elements.cpf.value
      });
      memberProfile = profile;
      form.elements.name.value = profile.name;
      document.getElementById('profile-name').textContent = profile.name;
      document.getElementById('profile-address').textContent = profile.address || 'Não informado';
      document.getElementById('profile-phone').textContent = profile.phone || 'Não informado';
      document.getElementById('profile-birth-date').textContent = profile.birth_date ? formatDate(profile.birth_date) : 'Não informado';
      document.getElementById('profile-cpf').textContent = profile.cpf ? `${profile.cpf.slice(0, 3)}.***.***-${profile.cpf.slice(-2)}` : 'Não informado';
      form.hidden = true; document.getElementById('profile-display').hidden = false; document.getElementById('edit-profile').focus();
      message.textContent = 'Dados atualizados.';
    } catch (err) { memberError(err); }
  });
  document.getElementById('password-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const form = e.target;
    try {
      await request('member/password', 'POST', {
        current_password: form.elements.current_password.value,
        new_password: form.elements.new_password.value
      });
      form.reset();
      message.textContent = 'Senha atualizada. As outras sessões foram encerradas.';
    } catch (err) { memberError(err); }
  });
  document.getElementById('obligation-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    const form = e.target;
    try {
      await request('member/obligations', 'POST', {
        line_id: Number(form.elements.line_id.value), type: form.elements.type.value,
        date: form.elements.date.value, observations: form.elements.observations.value
      });
      await loadMember();
    } catch (err) { memberError(err); }
  });
  function renderAdmin(houses) {
    const list = document.getElementById('admin-houses');
    list.replaceChildren();
    houses.forEach(house => {
      const item = document.createElement('li');
      const title = document.createElement('strong');
      title.textContent = `${house.name} — Proprietário: ${house.owner_email}`;
      const members = document.createElement('ul');
      house.members.forEach(member => { const li = document.createElement('li'); li.textContent = member.name; members.append(li); });
      item.append(title, members); list.append(item);
    });
  }
  document.getElementById('admin-house-form').addEventListener('submit', async e => {
    e.preventDefault(); message.textContent = '';
    try {
      const response = await fetch('/agenda/api/admin/terreira/houses', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email: e.target.elements.email.value, name: e.target.elements.name.value }) });
      if (!response.ok) throw new Error('Não foi possível cadastrar a casa. Verifique os dados e tente novamente.');
      e.target.reset(); renderAdmin(await request('admin/houses')); message.textContent = 'Casa cadastrada.';
    } catch (err) { showError(err); }
  });
  if (memberAccess) {
    loadMember().catch(err => { memberLogin.hidden = false; if (err.status !== 401) showError(err); });
  } else request('admin/houses').then(houses => {
    renderAdmin(houses); document.getElementById('admin-app').hidden = false;
  }).catch(err => {
    if (err.status !== 401 && err.status !== 403) { showError(err); return; }
    loadHouses().then(() => { app.hidden = false; }).catch(error => {
      if (error.status === 401) login.hidden = false;
      else showError(error);
    });
  });
})();