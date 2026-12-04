(function() {
  const SESSION_KEY = 'portalnobre-session';
  let currentUser = null;

  function escapeHtml(value) {
    return String(value ?? '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  const elements = {
    adminTabUsers: document.getElementById('admin-tab-users'),
    adminTabPayments: document.getElementById('admin-tab-payments'),
    adminTabTerreira: document.getElementById('admin-tab-terreira'),
    adminViewUsers: document.getElementById('admin-view-users'),
    adminViewPayments: document.getElementById('admin-view-payments'),
    adminViewTerreira: document.getElementById('admin-view-terreira'),
    terreiraForm: document.getElementById('terreira-form'),
    terreiraEmail: document.getElementById('terreira-email'),
    terreiraName: document.getElementById('terreira-name'),
    terreiraSubmit: document.getElementById('terreira-submit'),
    terreiraMessage: document.getElementById('terreira-message'),
    adminUserList: document.getElementById('admin-user-list'),
    userCount: document.getElementById('user-count'),
    filterApp: document.getElementById('filter-app'),
    adminPaymentList: document.getElementById('admin-payment-list'),
    btnNewPayment: document.getElementById('btn-new-payment'),
    btnPaymentHistory: document.getElementById('btn-payment-history'),
    paymentModalOverlay: document.getElementById('payment-modal-overlay'),
    closePaymentModal: document.getElementById('close-payment-modal'),
    paymentForm: document.getElementById('payment-form'),
    paymentUserId: document.getElementById('payment-user-id'),
  };

  async function init() {
    const session = localStorage.getItem(SESSION_KEY);
    if (!session) {
      window.location.href = '/agenda/html/login.html';
      return;
    }

    currentUser = JSON.parse(session);
    if (currentUser.role !== 'admin') {
      alert("Acesso negado.");
      window.location.href = '/agenda/html/index.html';
      return;
    }

    setupEventListeners();
    loadAdminUsers();

    // Lidar com ações passadas via URL
    const urlParams = new URLSearchParams(window.location.search);
    const action = urlParams.get('action');
    if (action === 'new-payment') {
      const userId = urlParams.get('userId');
      openPaymentModal(userId);
    }
  }

  function setupEventListeners() {
    elements.adminTabUsers.onclick = () => switchAdminTab('users');
    elements.adminTabPayments.onclick = () => switchAdminTab('payments');
    elements.adminTabTerreira.onclick = () => switchAdminTab('terreira');
    elements.terreiraForm.onsubmit = handleTerreiraSubmit;
    if (elements.filterApp) {
      elements.filterApp.onchange = () => {
        loadAdminUsers();
      };
    }
    elements.btnNewPayment.onclick = () => openPaymentModal();
    elements.btnPaymentHistory.onclick = () => {
        const history = !elements.btnPaymentHistory.getAttribute('data-history');
        elements.btnPaymentHistory.setAttribute('data-history', history ? '1' : '');
        elements.btnPaymentHistory.innerText = history ? 'Ver Pendentes' : 'Ver Histórico';
        loadAdminPayments();
    };
    elements.closePaymentModal.onclick = () => elements.paymentModalOverlay.classList.add('hidden');
    elements.paymentForm.onsubmit = handlePaymentSubmit;
  }

  function switchAdminTab(tab) {
    elements.adminTabUsers.classList.toggle('active', tab === 'users');
    elements.adminTabPayments.classList.toggle('active', tab === 'payments');
    elements.adminTabTerreira.classList.toggle('active', tab === 'terreira');
    elements.adminViewUsers.classList.toggle('hidden', tab !== 'users');
    elements.adminViewPayments.classList.toggle('hidden', tab !== 'payments');
    elements.adminViewTerreira.classList.toggle('hidden', tab !== 'terreira');

    if (tab === 'users') {
      loadAdminUsers();
    } else if (tab === 'payments') {
      loadAdminPayments();
    }
  }

  async function handleTerreiraSubmit(e) {
    e.preventDefault();
    const email = elements.terreiraEmail.value.trim();
    const name = elements.terreiraName.value.trim();
    if (!email || !name) {
      elements.terreiraMessage.textContent = 'Informe o e-mail do proprietário e o nome da casa.';
      return;
    }

    elements.terreiraSubmit.disabled = true;
    elements.terreiraMessage.textContent = 'Cadastrando casa...';
    try {
      const resp = await fetch('/agenda/api/admin/terreira/houses', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, name })
      });
      if (resp.ok) {
        elements.terreiraForm.reset();
        elements.terreiraMessage.textContent = 'Casa cadastrada com sucesso.';
      } else {
        elements.terreiraMessage.textContent = 'Não foi possível cadastrar a casa. Verifique os dados e tente novamente.';
      }
    } catch (err) {
      elements.terreiraMessage.textContent = 'Erro de conexão. Tente novamente.';
    } finally {
      elements.terreiraSubmit.disabled = false;
    }
  }

  async function loadAdminUsers() {
    const colspan = 9;
    elements.adminUserList.innerHTML = `<tr><td colspan="${colspan}" style="text-align:center;">Carregando...</td></tr>`;
    try {
      const resp = await fetch('/agenda/api/admin/users');
      if (resp.ok) {
        let allUsers = await resp.json();
        let filteredUsers = allUsers;
        
        // Aplicar filtro se existir
        if (elements.filterApp) {
          const filter = elements.filterApp.value;
          if (filter === 'agenda') {
            filteredUsers = allUsers.filter(u => u.has_agenda);
          } else if (filter === 'financeiro') {
            filteredUsers = allUsers.filter(u => u.has_financeiro);
          } else if (filter === 'estoque') {
            filteredUsers = allUsers.filter(u => u.has_estoque);
          } else if (filter === 'terreira') {
            filteredUsers = allUsers.filter(u => u.has_terreira);
          } else if (filter === 'all_apps') {
            filteredUsers = allUsers.filter(u => u.has_agenda && u.has_financeiro && u.has_estoque && u.has_terreira);
          }
        }

        if (elements.userCount) {
          elements.userCount.innerText = filteredUsers.length;
        }

        renderAdminUsers(filteredUsers);
      } else {
        elements.adminUserList.innerHTML = `<tr><td colspan="${colspan}" style="text-align:center; color:red;">Erro ao carregar usuários.</td></tr>`;
      }
    } catch (err) {
      elements.adminUserList.innerHTML = `<tr><td colspan="${colspan}" style="text-align:center; color:red;">Erro de conexão.</td></tr>`;
    }
  }

  function renderAdminUsers(users) {
    const colspan = 9;
    if (users.length === 0) {
      elements.adminUserList.innerHTML = `<tr><td colspan="${colspan}" style="text-align:center;">Nenhum usuário encontrado.</td></tr>`;
      return;
    }

    const now = new Date();
    elements.adminUserList.innerHTML = users.map(u => {
      const createdAt = new Date(u.created_at);
      const diffMs = now - createdAt;
      const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));
      const diffHours = Math.floor(diffMs / (1000 * 60 * 60)) % 24;
      const diffMins = Math.floor(diffMs / (1000 * 60)) % 60;

      let timeText = "";
      if (diffDays > 0) timeText = `${diffDays}d ${diffHours}h`;
      else if (diffHours > 0) timeText = `${diffHours}h ${diffMins}m`;
      else timeText = `${diffMins}m`;

      const safeName = escapeHtml(u.name);
      const safeEmail = escapeHtml(u.email);
      const safeBusiness = escapeHtml(u.business || '');
      const safeId = escapeHtml(u.ID || u.id);

      return `
        <tr>
          <td data-label="Nome"><strong>${safeName}</strong> ${u.role === 'admin' ? '🛡️' : ''}</td>
          <td data-label="E-mail">${safeEmail}</td>
          <td data-label="Acessos">
            <div style="display: flex; gap: 8px; align-items: center;">
              <label title="Acesso Agenda de Serviços" style="cursor: pointer; display: flex; align-items: center; gap: 2px;">
                <input type="checkbox" ${u.has_agenda ? 'checked' : ''} onchange="toggleUserAccess('${safeEmail}', this.checked, ${!!u.has_financeiro}, ${!!u.has_estoque}, ${!!u.has_terreira})">
                📅
              </label>
              <label title="Acesso Financeiro" style="cursor: pointer; display: flex; align-items: center; gap: 2px;">
                <input type="checkbox" ${u.has_financeiro ? 'checked' : ''} onchange="toggleUserAccess('${safeEmail}', ${!!u.has_agenda}, this.checked, ${!!u.has_estoque}, ${!!u.has_terreira})">
                💰
              </label>
              <label title="Acesso Estoque" style="cursor: pointer; display: flex; align-items: center; gap: 2px;">
                <input type="checkbox" ${u.has_estoque ? 'checked' : ''} onchange="toggleUserAccess('${safeEmail}', ${!!u.has_agenda}, ${!!u.has_financeiro}, this.checked, ${!!u.has_terreira})">
                📦
              </label>
              <label title="Acesso Terreira" style="cursor: pointer; display: flex; align-items: center; gap: 2px;">
                <input type="checkbox" ${u.has_terreira ? 'checked' : ''} onchange="toggleUserAccess('${safeEmail}', ${!!u.has_agenda}, ${!!u.has_financeiro}, ${!!u.has_estoque}, this.checked)">
                🌿
              </label>
            </div>
          </td>
          <td data-label="Empresa/Ramo">${safeBusiness}</td>
          <td data-label="Qtd. Prof.">
            <input type="number" value="${parseInt(u.max_professionals, 10) || 1}" min="1" max="50" style="width: 50px; padding: 4px; border: 1px solid #ccc; border-radius: 4px;" onchange="updateUserPermission('${safeEmail}', this.value, ${u.free_scheduling !== false})">
          </td>
          <td data-label="Agend. Livre">
            <input type="checkbox" ${u.free_scheduling !== false ? 'checked' : ''} onchange="updateUserPermission('${safeEmail}', ${parseInt(u.max_professionals, 10) || 1}, this.checked)">
          </td>
          <td data-label="Cadastro">${createdAt.toLocaleDateString('pt-BR')} ${createdAt.toLocaleTimeString('pt-BR', {hour:'2-digit', minute:'2-digit'})}</td>
          <td data-label="Tempo">${timeText}</td>
          <td data-label="Ações">
            <button class="bg-primary" style="border: none; padding: 4px 8px; border-radius: 4px; color: white; cursor: pointer; font-size: 0.75rem; margin-right: 4px;" onclick="openPaymentForUser('${safeId}')">Agendar Pagto</button>
            ${u.email !== currentUser.email && u.email !== 'edynobre@gmail.com' ? `
              <button class="bg-destructive" style="border: none; padding: 4px 8px; border-radius: 4px; color: white; cursor: pointer; font-size: 0.75rem;" onclick="deleteUser('${safeEmail}')">Excluir</button>
            ` : ''}
          </td>
        </tr>
      `;
    }).join('');
  }

  window.toggleUserAccess = async function(email, hasAgenda, hasFinanceiro, hasEstoque, hasTerreira) {
    try {
      const resp = await fetch('/agenda/api/admin/update-access', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
          email, 
          has_agenda: !!hasAgenda,
          has_financeiro: !!hasFinanceiro,
          has_estoque: !!hasEstoque,
          has_terreira: !!hasTerreira
        })
      });
      if (resp.ok) {
        loadAdminUsers();
      } else {
        alert('Erro ao atualizar acesso');
        loadAdminUsers();
      }
    } catch (err) {
      console.error(err);
      alert('Erro de conexão');
      loadAdminUsers();
    }
  };

  window.updateUserPermission = async function(email, maxProfs, freeScheduling) {
    try {
      const resp = await fetch('/agenda/api/admin/update-permission', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
          email, 
          max_professionals: parseInt(maxProfs),
          free_scheduling: !!freeScheduling
        })
      });
      if (!resp.ok) alert('Erro ao atualizar permissão');
    } catch (err) {
      console.error(err);
      alert('Erro de conexão');
    }
  };

  window.deleteUser = async function(email) {
    if (!confirm(`Tem certeza que deseja excluir o usuário ${email}?`)) return;
    try {
      const resp = await fetch(`/agenda/api/admin/users?email=${encodeURIComponent(email)}&admin_email=${encodeURIComponent(currentUser.email)}`, {
        method: 'DELETE'
      });
      if (resp.ok) {
        alert('Usuário excluído!');
        loadAdminUsers();
      } else {
        const text = await resp.text();
        alert('Erro: ' + text);
      }
    } catch (err) {
      console.error(err);
      alert('Erro de conexão');
    }
  };

  async function loadAdminPayments() {
    elements.adminPaymentList.innerHTML = '<tr><td colspan="6" style="text-align:center;">Carregando...</td></tr>';
    try {
      const history = !!elements.btnPaymentHistory.getAttribute('data-history');
      const resp = await fetch(`/agenda/api/admin/payments${history ? '?history=1' : ''}`);
      if (resp.ok) {
        const payments = await resp.json();
        renderAdminPayments(payments);
      } else {
        elements.adminPaymentList.innerHTML = '<tr><td colspan="6" style="text-align:center; color:red;">Erro ao carregar pagamentos.</td></tr>';
      }
    } catch (err) {
      elements.adminPaymentList.innerHTML = '<tr><td colspan="6" style="text-align:center; color:red;">Erro de conexão.</td></tr>';
    }
  }

  function renderAdminPayments(payments) {
    if (payments.length === 0) {
      elements.adminPaymentList.innerHTML = '<tr><td colspan="6" style="text-align:center;">Nenhum pagamento encontrado.</td></tr>';
      return;
    }

    elements.adminPaymentList.innerHTML = payments.map(p => {
      const dueDate = new Date(p.due_date);
      let statusClass = 'unpaid';
      if (p.status === 'paid') statusClass = 'paid';
      else if (new Date() > dueDate) statusClass = 'overdue';

      return `
        <tr>
          <td data-label="Usuário">${p.user ? escapeHtml(p.user.email) : 'N/A'}</td>
          <td data-label="Referência">${escapeHtml(p.reference)}</td>
          <td data-label="Valor">${formatBRL(p.amount)}</td>
          <td data-label="Vencimento">${dueDate.toLocaleDateString('pt-BR')}</td>
          <td data-label="Status"><span class="dot ${statusClass}"></span> ${p.status === 'paid' ? 'Pago' : (statusClass === 'overdue' ? 'Atrasado' : 'Pendente')}</td>
          <td data-label="Ações">
            ${p.status !== 'paid' ? `<button onclick="updatePaymentStatus(${Number(p.ID)}, 'paid')" style="padding: 4px 8px; border-radius: 4px; cursor: pointer; font-size: 0.75rem;">Marcar Pago</button>` : `<button onclick="updatePaymentStatus(${Number(p.ID)}, 'pending')" style="padding: 4px 8px; border-radius: 4px; cursor: pointer; font-size: 0.75rem;">Reverter</button>`}
          </td>
        </tr>
      `;
    }).join('');
  }

  window.updatePaymentStatus = async function(id, status) {
    try {
      const resp = await fetch('/agenda/api/admin/payments', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id, status })
      });
      if (resp.ok) loadAdminPayments();
      else alert('Erro ao atualizar status');
    } catch (err) {
      console.error(err);
    }
  };

  window.openPaymentForUser = async function(userId) {
    openPaymentModal(userId);
  };

  async function openPaymentModal(userId = null) {
    elements.paymentModalOverlay.classList.remove('hidden');
    elements.paymentUserId.innerHTML = '<option value="">Carregando usuários...</option>';
    try {
        const resp = await fetch('/agenda/api/admin/users');
        if (resp.ok) {
            const users = await resp.json();
            elements.paymentUserId.innerHTML = users.map(u => 
                `<option value="${escapeHtml(u.ID)}" ${userId == u.ID ? 'selected' : ''}>${escapeHtml(u.email)} (${escapeHtml(u.name)})</option>`
            ).join('');
        }
    } catch (e) {
        console.error(e);
    }
  }

  async function handlePaymentSubmit(e) {
    e.preventDefault();
    const dueDateVal = document.getElementById('payment-due-date').value;
    const data = {
        user_id: parseInt(document.getElementById('payment-user-id').value),
        reference: document.getElementById('payment-reference').value,
        amount: parseFloat(document.getElementById('payment-amount').value),
        due_date: dueDateVal ? new Date(dueDateVal + 'T12:00:00').toISOString() : null
    };

    try {
        const resp = await fetch('/agenda/api/admin/payments', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        if (resp.ok) {
            elements.paymentModalOverlay.classList.add('hidden');
            elements.paymentForm.reset();
            loadAdminPayments();
        } else {
            const text = await resp.text();
            alert('Erro ao criar pagamento: ' + text);
        }
    } catch (err) {
        console.error(err);
    }
  }

  function formatBRL(val) {
    return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(val);
  }

  init();
})();
