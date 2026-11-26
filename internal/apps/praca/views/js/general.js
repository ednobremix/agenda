(function () {
  'use strict';

  // Automatic theme sync with prefers-color-scheme
  const darkMq = window.matchMedia('(prefers-color-scheme: dark)');
  function syncTheme(e) {
    document.documentElement.classList.toggle('dark', e.matches);
  }
  syncTheme(darkMq);
  if (darkMq.addEventListener) darkMq.addEventListener('change', syncTheme);

  // Storage keys
  const KEY_CONFIG = 'general_scoreboard_config';
  const KEY_GAME = 'general_scoreboard_game';
  const KEY_LAST_PLAYERS = 'general_scoreboard_last_players';

  const DEFAULT_CATEGORIES = {
    upper: [
      { id: 'u1', name: '1', values: [1, 2, 3, 4, 5] },
      { id: 'u2', name: '2', values: [2, 4, 6, 8, 10] },
      { id: 'u3', name: '3', values: [3, 6, 9, 12, 15] },
      { id: 'u4', name: '4', values: [4, 8, 12, 16, 20] },
      { id: 'u5', name: '5', values: [5, 10, 15, 20, 25] },
      { id: 'u6', name: '6', values: [6, 12, 18, 24, 30] },
    ],
    lower: [
      { id: 'sequencia', name: 'Sequência', values: [20, 25] },
      { id: 'fula', name: 'Fula', values: [30, 35] },
      { id: 'poker', name: 'Poker', values: [40, 45] },
      { id: 'general', name: 'General', values: [50, 55] },
    ],
  };

  function clone(obj) {
    return JSON.parse(JSON.stringify(obj));
  }

  function loadConfig() {
    try {
      const raw = localStorage.getItem(KEY_CONFIG);
      if (!raw) return clone(DEFAULT_CATEGORIES);
      const parsed = JSON.parse(raw);
      if (!parsed || !Array.isArray(parsed.upper) || !Array.isArray(parsed.lower)) {
        return clone(DEFAULT_CATEGORIES);
      }
      return parsed;
    } catch (_) {
      return clone(DEFAULT_CATEGORIES);
    }
  }

  function saveConfig(cfg) {
    localStorage.setItem(KEY_CONFIG, JSON.stringify(cfg));
  }

  function resetConfig() {
    localStorage.removeItem(KEY_CONFIG);
  }

  function getActiveConfig(cfg) {
    return {
      upper: (cfg.upper || []).filter((c) => c.active !== false),
      lower: (cfg.lower || []).filter((c) => c.active !== false),
    };
  }

  function loadGame() {
    try {
      const raw = localStorage.getItem(KEY_GAME);
      return raw ? JSON.parse(raw) : null;
    } catch (_) {
      return null;
    }
  }

  function saveGame(game) {
    localStorage.setItem(KEY_GAME, JSON.stringify(game));
  }

  function clearGame() {
    localStorage.removeItem(KEY_GAME);
  }

  function loadLastPlayers() {
    try {
      const raw = localStorage.getItem(KEY_LAST_PLAYERS);
      const parsed = raw ? JSON.parse(raw) : null;
      return Array.isArray(parsed) ? parsed : [];
    } catch (_) {
      return [];
    }
  }

  function saveLastPlayers(names) {
    localStorage.setItem(KEY_LAST_PLAYERS, JSON.stringify(names));
  }

  function computeSubtotal(scores, upperCats) {
    return upperCats.reduce((sum, c) => sum + (typeof scores[c.id] === 'number' ? scores[c.id] : 0), 0);
  }

  function computeTotal(scores, allCats) {
    return allCats.reduce((sum, c) => sum + (typeof scores[c.id] === 'number' ? scores[c.id] : 0), 0);
  }

  function isGameComplete(players, allCats) {
    if (!players || players.length === 0 || allCats.length === 0) return false;
    return players.every((p) =>
      allCats.every((c) => p.scores[c.id] !== undefined && p.scores[c.id] !== null)
    );
  }

  function computeRanks(players, allCats) {
    const totals = players.map((p, idx) => ({
      idx,
      id: p.id,
      total: computeTotal(p.scores || {}, allCats),
    }));
    const sorted = [...totals].sort((a, b) => b.total - a.total);
    const ranksByIdx = {};
    let currentRank = 1;
    sorted.forEach((item, i) => {
      if (i > 0 && item.total < sorted[i - 1].total) {
        currentRank = i + 1;
      }
      ranksByIdx[item.idx] = currentRank;
    });
    const winnerId = sorted.length > 0 ? sorted[0].id : null;
    return { ranksByIdx, sorted, winnerId };
  }

  // Lucide-style inline SVGs
  const ICONS = {
    plus: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>',
    grip: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="9" cy="12" r="1"/><circle cx="9" cy="5" r="1"/><circle cx="9" cy="19" r="1"/><circle cx="15" cy="12" r="1"/><circle cx="15" cy="5" r="1"/><circle cx="15" cy="19" r="1"/></svg>',
    user: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>',
    trash: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/><line x1="10" x2="10" y1="11" y2="17"/><line x1="14" x2="14" y1="11" y2="17"/></svg>',
    dices: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="12" height="12" x="2" y="10" rx="2" ry="2"/><path d="m17.92 14 3.5-3.5a2.24 2.24 0 0 0 0-3l-5-4.92a2.24 2.24 0 0 0-3 0L10 6"/><path d="M6 18h.01"/><path d="M10 14h.01"/><path d="M15 6h.01"/><path d="M18 9h.01"/></svg>',
    dicesLg: '<svg width="56" height="56" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect width="12" height="12" x="2" y="10" rx="2" ry="2"/><path d="m17.92 14 3.5-3.5a2.24 2.24 0 0 0 0-3l-5-4.92a2.24 2.24 0 0 0-3 0L10 6"/><path d="M6 18h.01"/><path d="M10 14h.01"/><path d="M15 6h.01"/><path d="M18 9h.01"/></svg>',
    settings: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>',
    book: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>',
    chevronLeft: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>',
    eye: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg>',
    printer: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"/><path d="M6 9V3a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v6"/><rect width="12" height="8" x="6" y="14"/></svg>',
    flag: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z"/><line x1="4" x2="4" y1="22" y2="15"/></svg>',
    clock: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>',
    checkCircle: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>',
    pencil: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/><path d="m15 5 4 4"/></svg>',
    minus: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>',
    rotateCcw: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/></svg>',
    trophy: '<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6"/><path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18"/><path d="M4 22h16"/><path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22"/><path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22"/><path d="M18 2H6v7a6 6 0 0 0 12 0V2Z"/></svg>',
    trophySm: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#eab308" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6"/><path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18"/><path d="M4 22h16"/><path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22"/><path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22"/><path d="M18 2H6v7a6 6 0 0 0 12 0V2Z"/></svg>',
    medal: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#78716c" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7.21 15 2.66 7.14a2 2 0 0 1 .13-2.2L4.4 2.8A2 2 0 0 1 6 2h12a2 2 0 0 1 1.6.8l1.6 2.14a2 2 0 0 1 .14 2.2L16.79 15"/><path d="M11 12 5.12 2.2"/><path d="m13 12 5.88-9.8"/><path d="M8 7h8"/><circle cx="12" cy="17" r="5"/><path d="M12 18v-2h-.5"/></svg>',
    award: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#d97706" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="6"/><path d="M15.477 12.89 17 22l-5-3-5 3 1.523-9.11"/></svg>',
    home: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>',
    info: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>',
    x: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>',
  };

  function esc(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  // Application state
  const state = {
    route: 'home', // 'home' | 'jogo' | 'regras'
    playerNames: [],
    overviewMode: false,
    rankingOverviewOpen: false,
    editingCat: null,
    lastActivePlayer: null,
  };

  function initPlayerNames() {
    const last = loadLastPlayers();
    if (last.length >= 2) {
      state.playerNames = last.slice(0, 8);
    } else {
      state.playerNames = ['Jogador 1', 'Jogador 2'];
    }
  }

  function getRouteFromHash() {
    const h = window.location.hash.replace(/^#\/?/, '');
    if (h === 'jogo') return 'jogo';
    if (h === 'regras') return 'regras';
    return 'home';
  }

  function navigate(route) {
    window.location.hash = route === 'home' ? '' : `#/${route}`;
    state.route = route;
    render();
  }

  window.addEventListener('hashchange', () => {
    state.route = getRouteFromHash();
    render();
  });

  // Renderers
  const appEl = document.getElementById('app');
  const modalRoot = document.getElementById('modal-root');

  function render() {
    if (state.route === 'jogo') {
      renderGame();
    } else if (state.route === 'regras') {
      renderRules();
    } else {
      renderHome();
    }
  }

  // ---------------- HOME ----------------
  function renderHome() {
    if (state.playerNames.length < 2) initPlayerNames();
    const n = state.playerNames.length;

    appEl.innerHTML = `
      <div class="bg-home safe-area">
        <div class="home-wrap">
          <div class="top-actions-left">
            <a href="/praca/html/index.html" class="btn-icon shadow-sm" title="Voltar para a Praça">← Praça</a>
          </div>
          <div class="top-actions">
            <a href="/praca/html/ajuda.html?app=general" class="btn-icon shadow-sm" title="Ajuda">❓</a>
            <a href="/" class="btn-icon shadow-sm" title="Voltar ao Portal">🏠</a>
          </div>

          <div class="home-stack">
            <header class="general-header">
              <div class="logo-box praca-logo">🎲</div>
              <h1>Placar Nobre General</h1>
              <p>Placar eletrônico do jogo de dados</p>
            </header>

            <section class="card home-card">
              <div class="players-header">
                <span class="players-title">Jogadores (${n})</span>
                <button type="button" id="btn-add-player" class="btn-text-emerald" ${n >= 8 ? 'disabled' : ''}>
                  ${ICONS.plus} Adicionar
                </button>
              </div>
              <p class="players-hint">Arraste pelo ícone para reordenar a ordem dos turnos.</p>

              <div class="players-list" id="players-list">
                ${state.playerNames
                  .map(
                    (name, idx) => `
                  <div class="player-row" data-idx="${idx}" draggable="false">
                    <button type="button" class="drag-handle" data-handle-idx="${idx}" title="Arrastar para reordenar">
                      ${ICONS.grip}
                    </button>
                    <div class="player-avatar">${ICONS.user}</div>
                    <input type="text" class="player-input" data-input-idx="${idx}" maxlength="20" value="${esc(name)}" placeholder="Jogador ${idx + 1}">
                    <button type="button" class="btn-remove-player" data-remove-idx="${idx}" ${n <= 2 ? 'disabled' : ''} title="Remover jogador">
                      ${ICONS.trash}
                    </button>
                  </div>`
                  )
                  .join('')}
              </div>

              <button type="button" id="btn-start-game" class="btn-primary-lg">
                ${ICONS.dices} Começar Jogo
              </button>
            </section>

            <div class="home-links">
              <button type="button" id="btn-open-config" class="home-link-btn">
                ${ICONS.settings} Configurar categorias e valores
              </button>
              <button type="button" id="btn-open-rules" class="home-link-btn">
                ${ICONS.book} Regras do jogo
              </button>
            </div>
          </div>
        </div>
      </div>
    `;

    bindHomeEvents();
  }

  function bindHomeEvents() {
    document.getElementById('btn-add-player')?.addEventListener('click', () => {
      if (state.playerNames.length >= 8) return;
      state.playerNames.push(`Jogador ${state.playerNames.length + 1}`);
      renderHome();
    });

    document.querySelectorAll('[data-input-idx]').forEach((input) => {
      input.addEventListener('input', (e) => {
        const idx = Number(e.target.dataset.inputIdx);
        state.playerNames[idx] = e.target.value;
      });
    });

    document.querySelectorAll('[data-remove-idx]').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (state.playerNames.length <= 2) return;
        const idx = Number(btn.dataset.removeIdx);
        state.playerNames.splice(idx, 1);
        renderHome();
      });
    });

    // Pointer/touch/mouse drag-and-drop reorder via grip handle
    const listEl = document.getElementById('players-list');
    let dragFromIdx = null;
    let dragTargetIdx = null;

    document.querySelectorAll('[data-handle-idx]').forEach((handle) => {
      handle.addEventListener('pointerdown', (e) => {
        e.preventDefault();
        dragFromIdx = Number(handle.dataset.handleIdx);
        dragTargetIdx = dragFromIdx;
        const rows = Array.from(listEl.querySelectorAll('.player-row'));
        rows[dragFromIdx]?.classList.add('dragging');

        function onPointerMove(ev) {
          const el = document.elementFromPoint(ev.clientX, ev.clientY);
          const row = el?.closest('.player-row');
          rows.forEach((r) => r.classList.remove('drag-over'));
          if (row && listEl.contains(row)) {
            const toIdx = Number(row.dataset.idx);
            dragTargetIdx = toIdx;
            if (toIdx !== dragFromIdx) {
              row.classList.add('drag-over');
            }
          }
        }

        function onPointerUp() {
          window.removeEventListener('pointermove', onPointerMove);
          window.removeEventListener('pointerup', onPointerUp);
          rows.forEach((r) => r.classList.remove('dragging', 'drag-over'));
          if (dragFromIdx !== null && dragTargetIdx !== null && dragFromIdx !== dragTargetIdx) {
            const [moved] = state.playerNames.splice(dragFromIdx, 1);
            state.playerNames.splice(dragTargetIdx, 0, moved);
            renderHome();
          }
          dragFromIdx = null;
          dragTargetIdx = null;
        }

        window.addEventListener('pointermove', onPointerMove);
        window.addEventListener('pointerup', onPointerUp);
      });
    });

    document.getElementById('btn-start-game')?.addEventListener('click', () => {
      const cleaned = state.playerNames.map((name, i) => name.trim() || `Jogador ${i + 1}`);
      state.playerNames = cleaned;
      saveLastPlayers(cleaned);
      const players = cleaned.map((name, i) => ({
        id: `p${i}`,
        name,
        scores: {},
        edited: {},
      }));
      saveGame({ players, activePlayer: 0, finished: false });
      state.overviewMode = false;
      state.editingCat = null;
      state.lastActivePlayer = 0;
      navigate('jogo');
    });

    document.getElementById('btn-open-config')?.addEventListener('click', openConfigModal);
    document.getElementById('btn-open-rules')?.addEventListener('click', () => navigate('regras'));
  }

  // ---------------- CONFIG MODAL ----------------
  function openConfigModal() {
    const draft = clone(loadConfig());

    function renderModal() {
      function renderSection(key, title) {
        const list = draft[key] || [];
        return `
          <div>
            <div class="cfg-section-head">
              <span class="cfg-section-title">${title}</span>
              <button type="button" class="btn-add-cat" data-add-section="${key}">${ICONS.plus} Adicionar</button>
            </div>
            <div class="cfg-cat-list">
              ${list
                .map(
                  (cat, i) => `
                <div class="cfg-cat-card ${cat.active === false ? 'inactive' : ''}">
                  <div class="cfg-cat-grid">
                    <div class="cfg-field">
                      <label>Nome</label>
                      <input type="text" data-cat-name="${key}:${i}" value="${esc(cat.name)}">
                    </div>
                    <div class="cfg-field">
                      <label>Valores (separados por vírgula)</label>
                      <input type="text" data-cat-vals="${key}:${i}" value="${esc((cat.values || []).join(', '))}">
                    </div>
                  </div>
                  <div class="cfg-cat-actions">
                    <div class="switch-wrap">
                      <span>Ativa</span>
                      <button type="button" role="switch" aria-checked="${cat.active !== false}" class="switch-btn ${cat.active !== false ? 'on' : ''}" data-cat-toggle="${key}:${i}">
                        <span class="switch-thumb"></span>
                      </button>
                    </div>
                    <button type="button" class="btn-remove-player" data-cat-del="${key}:${i}" title="Excluir categoria">
                      ${ICONS.trash}
                    </button>
                  </div>
                </div>`
                )
                .join('')}
            </div>
          </div>
        `;
      }

      modalRoot.innerHTML = `
        <div class="modal-backdrop" id="config-backdrop">
          <div class="config-dialog" role="dialog" aria-modal="true" aria-label="Configuração de Categorias">
            <div class="config-dialog-header">
              <h2 class="config-dialog-title">Configuração de Categorias</h2>
              <button type="button" class="icon-btn-muted" id="cfg-close">${ICONS.x}</button>
            </div>
            <div class="config-dialog-body">
              ${renderSection('upper', 'Parte Superior')}
              ${renderSection('lower', 'Parte Inferior')}
            </div>
            <div class="config-dialog-footer">
              <button type="button" class="btn-ghost-stone" id="cfg-reset">${ICONS.rotateCcw} Restaurar padrão</button>
              <div style="display:flex; gap:0.5rem;">
                <button type="button" class="btn-outline-black" id="cfg-cancel">Cancelar</button>
                <button type="button" class="btn-save-emerald" id="cfg-save">Salvar</button>
              </div>
            </div>
          </div>
        </div>
      `;

      modalRoot.querySelectorAll('[data-add-section]').forEach((btn) => {
        btn.addEventListener('click', () => {
          const sec = btn.dataset.addSection;
          draft[sec].push({ id: `custom_${Date.now()}`, name: 'Nova', values: [0] });
          renderModal();
        });
      });

      modalRoot.querySelectorAll('[data-cat-name]').forEach((inp) => {
        inp.addEventListener('input', (e) => {
          const [sec, idx] = inp.dataset.catName.split(':');
          draft[sec][Number(idx)].name = e.target.value;
        });
      });

      modalRoot.querySelectorAll('[data-cat-vals]').forEach((inp) => {
        inp.addEventListener('input', (e) => {
          const [sec, idx] = inp.dataset.catVals.split(':');
          const nums = e.target.value
            .split(',')
            .map((s) => s.trim())
            .filter((s) => s !== '')
            .map((s) => Number(s))
            .filter((n) => !Number.isNaN(n));
          draft[sec][Number(idx)].values = nums.length > 0 ? nums : [0];
        });
      });

      modalRoot.querySelectorAll('[data-cat-toggle]').forEach((btn) => {
        btn.addEventListener('click', () => {
          const [sec, idx] = btn.dataset.catToggle.split(':');
          const cat = draft[sec][Number(idx)];
          cat.active = cat.active === false ? true : false;
          renderModal();
        });
      });

      modalRoot.querySelectorAll('[data-cat-del]').forEach((btn) => {
        btn.addEventListener('click', () => {
          const [sec, idx] = btn.dataset.catDel.split(':');
          draft[sec].splice(Number(idx), 1);
          renderModal();
        });
      });

      document.getElementById('cfg-reset')?.addEventListener('click', () => {
        resetConfig();
        const def = clone(DEFAULT_CATEGORIES);
        draft.upper = def.upper;
        draft.lower = def.lower;
        renderModal();
      });

      const close = () => {
        modalRoot.innerHTML = '';
      };

      document.getElementById('cfg-close')?.addEventListener('click', close);
      document.getElementById('cfg-cancel')?.addEventListener('click', close);
      document.getElementById('config-backdrop')?.addEventListener('click', (e) => {
        if (e.target.id === 'config-backdrop') close();
      });

      document.getElementById('cfg-save')?.addEventListener('click', () => {
        saveConfig(draft);
        close();
      });
    }

    renderModal();
  }

  // ---------------- GAME & SCOREBOARD ----------------
  function getFilledCount(player, allCats) {
    return allCats.reduce(
      (acc, c) => (player.scores && player.scores[c.id] !== undefined && player.scores[c.id] !== null ? acc + 1 : acc),
      0
    );
  }

  function renderOverviewBoardHTML(players, activeConfig, ranksByIdx, winnerId) {
    const { upper, lower } = activeConfig;
    const allCats = [...upper, ...lower];

    const renderCatRows = (cats, isLower) =>
      cats
        .map((cat) => {
          const label = isLower ? cat.name.slice(0, 3) : cat.name;
          const cells = players
            .map((p) => {
              const val = p.scores?.[cat.id];
              const isEdited = Boolean(p.edited?.[cat.id]);
              const winCls = winnerId && p.id === winnerId ? 'winner-col' : '';
              if (val === undefined || val === null) {
                return `<td class="${winCls}"><span class="cell-empty">·</span></td>`;
              }
              if (val === 0) {
                return `<td class="${winCls}"><span class="cell-scratched">—</span></td>`;
              }
              if (isEdited) {
                return `<td class="${winCls}"><span class="cell-edited">${val}</span></td>`;
              }
              return `<td class="${winCls}"><span class="cell-normal">${val}</span></td>`;
            })
            .join('');
          return `<tr class="data-row"><td class="sticky-col">${esc(label)}</td>${cells}</tr>`;
        })
        .join('');

    return `
      <div class="print-area">
        <div class="table-scroll">
          <table class="overview-table">
            <thead>
              <tr>
                <th class="sticky-col">Cat.</th>
                ${players
                  .map((p, idx) => {
                    const winCls = winnerId && p.id === winnerId ? 'winner-col' : '';
                    return `
                      <th class="player-col ${winCls}">
                        <div class="ov-rank">${ranksByIdx[idx]}º</div>
                        <span class="ov-pname">${esc(p.name)}</span>
                      </th>`;
                  })
                  .join('')}
              </tr>
            </thead>
            <tbody>
              <tr class="ov-section-row"><td colspan="${players.length + 1}">Parte Superior</td></tr>
              ${renderCatRows(upper, false)}
              <tr class="ov-subtotal-row">
                <td class="sticky-col">Subtotal</td>
                ${players
                  .map((p) => {
                    const winCls = winnerId && p.id === winnerId ? 'winner-col' : '';
                    return `<td class="${winCls}">${computeSubtotal(p.scores || {}, upper)}</td>`;
                  })
                  .join('')}
              </tr>
              <tr class="ov-section-row"><td colspan="${players.length + 1}">Parte Inferior</td></tr>
              ${renderCatRows(lower, true)}
              <tr class="ov-total-row">
                <td class="sticky-col">Total Geral</td>
                ${players
                  .map((p) => {
                    const winCls = winnerId && p.id === winnerId ? 'winner-col' : '';
                    return `<td class="val-cell ${winCls}">${computeTotal(p.scores || {}, allCats)}</td>`;
                  })
                  .join('')}
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    `;
  }

  function renderGame() {
    const game = loadGame();
    if (!game || !Array.isArray(game.players) || game.players.length === 0) {
      navigate('home');
      return;
    }

    const activeConfig = getActiveConfig(loadConfig());
    const allCats = [...activeConfig.upper, ...activeConfig.lower];

    if (game.finished || isGameComplete(game.players, allCats)) {
      renderFinalRanking(game, activeConfig);
      return;
    }

    if (state.lastActivePlayer !== game.activePlayer) {
      state.editingCat = null;
      state.lastActivePlayer = game.activePlayer;
    }

    const players = game.players;
    const activeIdx = Math.min(Math.max(game.activePlayer || 0, 0), players.length - 1);
    const activePlayer = players[activeIdx];
    const { ranksByIdx } = computeRanks(players, allCats);

    const filledCounts = players.map((p) => getFilledCount(p, allCats));
    const minFilled = Math.min(...filledCounts);
    const activeFilled = filledCounts[activeIdx];
    const canPlayNew = activeFilled === minFilled;
    const progressPct = allCats.length > 0 ? Math.round((activeFilled / allCats.length) * 100) : 0;

    function renderScoreSheetSection(title, cats, isUpper) {
      const rows = cats
        .map((cat) => {
          const val = activePlayer.scores?.[cat.id];
          const hasValue = val !== undefined && val !== null;
          const isEdited = Boolean(activePlayer.edited?.[cat.id]);
          const isEditing = state.editingCat === cat.id;

          const nameHtml = hasValue
            ? `<span class="cat-name-filled">${esc(cat.name)}</span>`
            : `<span class="cat-pill-empty">${esc(cat.name)}</span>`;

          let centerHtml = '';
          if (hasValue && !isEditing) {
            const pillCls = val === 0 ? 'scratched' : isEdited ? 'edited' : 'normal';
            const pillTxt = val === 0 ? 'Riscado' : String(val);
            centerHtml = `
              <span class="locked-pill ${pillCls}">${pillTxt}</span>
              <button type="button" class="btn-edit-cat" data-edit-cat="${esc(cat.id)}">${ICONS.pencil} Corrigir</button>
            `;
          } else if (!hasValue && !canPlayNew) {
            centerHtml = `<span class="wait-text">aguarde</span>`;
          } else {
            const btns = (cat.values || [])
              .map((v) => {
                const sel = hasValue && val === v ? 'selected' : '';
                return `<button type="button" class="val-btn ${sel}" data-score-cat="${esc(cat.id)}" data-score-val="${v}">${v}</button>`;
              })
              .join('');
            const scratchSel = hasValue && val === 0 ? 'selected' : '';
            centerHtml = `
              ${btns}
              <button type="button" class="btn-scratch ${scratchSel}" data-score-cat="${esc(cat.id)}" data-score-val="0">
                ${ICONS.minus} Riscar
              </button>
            `;
          }

          let rightCls = 'empty';
          let rightTxt = '—';
          if (hasValue) {
            if (val === 0) {
              rightCls = 'scratched';
              rightTxt = '—';
            } else {
              rightCls = isEdited ? 'edited' : 'normal';
              rightTxt = String(val);
            }
          }

          return `
            <div class="sheet-row">
              <div class="cat-col">${nameHtml}</div>
              <div class="values-col">${centerHtml}</div>
              <div class="score-right ${rightCls}">${rightTxt}</div>
            </div>
          `;
        })
        .join('');

      const footerHtml = isUpper
        ? `<div class="sheet-footer-subtotal"><span>Subtotal</span><span class="val">${computeSubtotal(activePlayer.scores || {}, activeConfig.upper)}</span></div>`
        : `<div class="sheet-footer-total"><span>Total Geral</span><span class="val">${computeTotal(activePlayer.scores || {}, allCats)}</span></div>`;

      return `
        <h3 class="section-label">${title}</h3>
        <div class="sheet-card">
          <div class="sheet-rows">${rows}</div>
          ${footerHtml}
        </div>
      `;
    }

    const contentHtml = state.overviewMode
      ? `
        <div class="overview-header">
          <div>
            <h2 class="overview-title">Visão Geral</h2>
            <p class="overview-sub">Quadro completo com a pontuação de todos os jogadores.</p>
          </div>
          <button type="button" id="btn-print-overview" class="btn-print no-print">${ICONS.printer} Imprimir</button>
        </div>
        ${renderOverviewBoardHTML(players, activeConfig, ranksByIdx, null)}
      `
      : `
        <div class="active-player-bar">
          <div>
            <h2 class="active-player-name">${esc(activePlayer.name)}</h2>
            <p class="active-player-sub">${activeFilled} de ${allCats.length} categorias preenchidas</p>
          </div>
          <div class="progress-track">
            <div class="progress-fill" style="width:${progressPct}%"></div>
          </div>
        </div>
        ${
          !canPlayNew
            ? `<div class="wait-banner">${ICONS.clock}<span>Você está à frente. Aguarde os outros jogadores completarem a rodada.</span></div>`
            : ''
        }
        ${renderScoreSheetSection('Parte Superior', activeConfig.upper, true)}
        ${renderScoreSheetSection('Parte Inferior', activeConfig.lower, false)}
      `;

    const footerHtml = state.overviewMode
      ? ''
      : `
        <footer class="game-footer safe-bottom">
          <div class="game-footer-inner">
            <button type="button" id="btn-finish-game" class="btn-finish">
              ${ICONS.flag} Finalizar e Ver Classificação
            </button>
          </div>
        </footer>
      `;

    appEl.innerHTML = `
      <div class="bg-game">
        <header class="game-header safe-top">
          <div class="game-header-inner">
            <div class="game-top-bar">
              <button type="button" id="btn-back-home" class="icon-btn-muted" title="Voltar">${ICONS.chevronLeft}</button>
              <h1 class="game-title">General</h1>
              <button type="button" id="btn-toggle-overview" class="icon-btn-muted icon-btn-eye ${state.overviewMode ? 'active' : ''}" title="Visão Geral">
                ${ICONS.eye}
              </button>
            </div>
            <div class="player-tabs no-scrollbar">
              ${players
                .map((p, idx) => {
                  const isAct = idx === activeIdx && !state.overviewMode;
                  const done = filledCounts[idx] === allCats.length && allCats.length > 0;
                  const total = computeTotal(p.scores || {}, allCats);
                  return `
                    <button type="button" class="player-tab ${isAct ? 'active' : ''}" data-tab-idx="${idx}">
                      <div class="tab-rank">${ranksByIdx[idx]}º</div>
                      <div class="tab-name-row">
                        <span class="tab-name">${esc(p.name)}</span>
                        ${done ? ICONS.checkCircle : ''}
                      </div>
                      <div class="tab-score">${total} pts</div>
                    </button>
                  `;
                })
                .join('')}
            </div>
          </div>
        </header>

        <main class="game-content">
          ${contentHtml}
        </main>

        ${footerHtml}
      </div>
    `;

    bindGameEvents(game, activeConfig, allCats);
  }

  function bindGameEvents(game, activeConfig, allCats) {
    document.getElementById('btn-back-home')?.addEventListener('click', () => {
      clearGame();
      navigate('home');
    });

    document.getElementById('btn-toggle-overview')?.addEventListener('click', () => {
      state.overviewMode = !state.overviewMode;
      renderGame();
    });

    document.getElementById('btn-print-overview')?.addEventListener('click', () => {
      window.print();
    });

    document.querySelectorAll('[data-tab-idx]').forEach((tab) => {
      tab.addEventListener('click', () => {
        game.activePlayer = Number(tab.dataset.tabIdx);
        state.overviewMode = false;
        saveGame(game);
        renderGame();
      });
    });

    document.querySelectorAll('[data-edit-cat]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.editingCat = btn.dataset.editCat;
        renderGame();
      });
    });

    document.querySelectorAll('[data-score-cat]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const catId = btn.dataset.scoreCat;
        const value = Number(btn.dataset.scoreVal);
        const player = game.players[game.activePlayer];
        if (!player.scores) player.scores = {};
        if (!player.edited) player.edited = {};

        const currentVal = player.scores[catId];
        const hadValue = currentVal !== undefined && currentVal !== null;

        if (hadValue && currentVal === value) {
          // Clicking same value clears category
          delete player.scores[catId];
          delete player.edited[catId];
          state.editingCat = null;
        } else if (!hadValue) {
          // New entry: set score and advance to next player at minFilled
          player.scores[catId] = value;
          state.editingCat = null;

          const counts = game.players.map((p) => getFilledCount(p, allCats));
          const newMin = Math.min(...counts);
          const totalPlayers = game.players.length;
          for (let offset = 1; offset <= totalPlayers; offset++) {
            const candidateIdx = (game.activePlayer + offset) % totalPlayers;
            if (counts[candidateIdx] === newMin) {
              game.activePlayer = candidateIdx;
              break;
            }
          }
        } else {
          // Correction: update value and mark edited, do not advance player
          player.scores[catId] = value;
          player.edited[catId] = true;
          state.editingCat = null;
        }

        saveGame(game);
        renderGame();
      });
    });

    document.getElementById('btn-finish-game')?.addEventListener('click', () => {
      modalRoot.innerHTML = `
        <div class="modal-backdrop" id="finish-backdrop">
          <div class="alert-dialog" role="alertdialog" aria-modal="true">
            <h3 class="alert-title">Finalizar o jogo?</h3>
            <p class="alert-desc">Ao finalizar, o placar será encerrado e a classificação final será exibida. Esta ação não pode ser desfeita.</p>
            <div class="alert-actions">
              <button type="button" class="btn-outline-black" id="finish-cancel">Cancelar</button>
              <button type="button" class="btn-amber" id="finish-confirm">Sim, finalizar</button>
            </div>
          </div>
        </div>
      `;

      const close = () => {
        modalRoot.innerHTML = '';
      };

      document.getElementById('finish-cancel')?.addEventListener('click', close);
      document.getElementById('finish-backdrop')?.addEventListener('click', (e) => {
        if (e.target.id === 'finish-backdrop') close();
      });
      document.getElementById('finish-confirm')?.addEventListener('click', () => {
        game.finished = true;
        saveGame(game);
        close();
        renderGame();
      });
    });
  }

  // ---------------- FINAL RANKING ----------------
  function renderFinalRanking(game, activeConfig) {
    const players = game.players;
    const allCats = [...activeConfig.upper, ...activeConfig.lower];
    const { ranksByIdx, sorted, winnerId } = computeRanks(players, allCats);
    const winner = players[sorted[0]?.idx || 0];

    const listHtml = sorted
      .map((item) => {
        const p = players[item.idx];
        const pos = ranksByIdx[item.idx];
        let posCls = '';
        let badge = `<span class="rank-pos-num">${pos}º</span>`;
        if (pos === 1) {
          posCls = 'pos-1';
          badge = ICONS.trophySm;
        } else if (pos === 2) {
          posCls = 'pos-2';
          badge = ICONS.medal;
        } else if (pos === 3) {
          posCls = 'pos-3';
          badge = ICONS.award;
        }
        return `
          <div class="rank-card ${posCls}">
            <div class="rank-left">
              ${badge}
              <span class="rank-player-name">${esc(p.name)}</span>
            </div>
            <div class="rank-right">
              <div class="rank-total">${item.total}</div>
              <div class="rank-pts-label">pontos</div>
            </div>
          </div>
        `;
      })
      .join('');

    const ovHtml = state.rankingOverviewOpen
      ? `
        <div class="card" style="padding: 0.75rem;">
          <div style="display:flex; justify-content:flex-end; margin-bottom:0.5rem;" class="no-print">
            <button type="button" id="btn-print-ranking-ov" class="btn-print">${ICONS.printer} Imprimir</button>
          </div>
          ${renderOverviewBoardHTML(players, activeConfig, ranksByIdx, winnerId)}
        </div>
      `
      : '';

    appEl.innerHTML = `
      <div class="bg-ranking safe-area">
        <div class="ranking-wrap">
          <div class="ranking-header">
            <div class="trophy-circle">${ICONS.trophy}</div>
            <h1 class="ranking-title">Classificação Final</h1>
            <p class="ranking-sub">O vencedor é</p>
            <h2 class="winner-name">${esc(winner?.name || '')}</h2>
          </div>

          <div class="ranking-list">${listHtml}</div>

          <button type="button" id="btn-ranking-overview" class="btn-outline-ov ${state.rankingOverviewOpen ? 'open' : ''}">
            ${ICONS.eye} Visão Geral
          </button>

          ${ovHtml}

          <button type="button" id="btn-new-game" class="btn-primary-lg">
            ${ICONS.home} Novo Jogo
          </button>
        </div>
      </div>
    `;

    document.getElementById('btn-ranking-overview')?.addEventListener('click', () => {
      state.rankingOverviewOpen = !state.rankingOverviewOpen;
      renderFinalRanking(game, activeConfig);
    });

    document.getElementById('btn-print-ranking-ov')?.addEventListener('click', () => {
      window.print();
    });

    document.getElementById('btn-new-game')?.addEventListener('click', () => {
      const names = players.map((p) => p.name);
      saveLastPlayers(names);
      state.playerNames = names;
      state.rankingOverviewOpen = false;
      clearGame();
      navigate('home');
    });
  }

  // ---------------- RULES ----------------
  function renderRules() {
    const activeConfig = getActiveConfig(loadConfig());

    const lowerDescs = {
      sequencia: 'Cinco dados em sequência (1-2-3-4-5 ou 2-3-4-5-6); 25 pontos na primeira jogada, depois 20.',
      fula: 'Trinca + par (ex.: três 4 e dois 2); 35 pontos de primeira, depois 30.',
      poker: 'Quatro dados iguais; 45 pontos de primeira, depois 40.',
      general: 'Cinco dados iguais; 55 pontos de primeira, depois 50.',
    };

    appEl.innerHTML = `
      <div class="bg-home safe-area">
        <div class="rules-wrap" style="position:relative;">
          <div class="top-actions-left">
            <button type="button" id="rules-back-top" class="btn-icon shadow-sm" title="Voltar">${ICONS.chevronLeft} Voltar</button>
          </div>
          <div class="top-actions">
            <a href="/praca/html/index.html" class="btn-icon shadow-sm" title="Voltar para a Praça">🌳</a>
            <a href="/" class="btn-icon shadow-sm" title="Voltar ao Portal">🏠</a>
          </div>

          <header class="general-header" style="margin-bottom:0.5rem;">
            <div class="logo-box praca-logo">📖</div>
            <h1>Regras do Jogo</h1>
            <p>Como pontuar no Placar Nobre General</p>
          </header>

          <section class="card rules-card">
            <div class="rules-intro-head">
              <div class="rules-dice-box">${ICONS.dices}</div>
              <div>
                <h2 style="margin:0; font-size:1rem;">Como jogar General</h2>
                <p style="margin:0.2rem 0 0; font-size:0.8125rem; color:var(--stone-500);">Cada jogador rola 5 dados e preenche uma categoria por rodada. Vence quem somar mais pontos; o jogo termina quando todos preenchem todas as categorias.</p>
              </div>
            </div>
            <div class="info-box">
              <span style="flex-shrink:0; color:var(--stone-500);">${ICONS.info}</span>
              <span>Cada categoria aceita valores específicos; é possível riscar (0) quando não houver combinação válida. Depois de preenchido, o valor só pode ser alterado usando o botão "Corrigir".</span>
            </div>
          </section>

          <section>
            <h3 class="section-label">Parte Superior</h3>
            <p style="margin:0 0 0.625rem 0.25rem; font-size:0.8125rem; color:var(--stone-500);">Some os dados que mostram o número correspondente.</p>
            <div style="display:flex; flex-direction:column; gap:0.625rem;">
              ${activeConfig.upper
                .map(
                  (c) => `
                <div class="rule-cat-card">
                  <div class="rule-cat-head">
                    <span class="rule-cat-name">${esc(c.name)}</span>
                    <div class="chips-row">${(c.values || []).map((v) => `<span class="chip-emerald">${v}</span>`).join('')}</div>
                  </div>
                  <p class="rule-cat-desc">Some todos os dados que mostram o valor "${esc(c.name)}".</p>
                </div>`
                )
                .join('')}
            </div>
          </section>

          <section>
            <h3 class="section-label">Parte Inferior</h3>
            <p style="margin:0 0 0.625rem 0.25rem; font-size:0.8125rem; color:var(--stone-500);">Combinações com os 5 dados; o valor maior corresponde à combinação de primeira jogada e o menor à jogada seguinte.</p>
            <div style="display:flex; flex-direction:column; gap:0.625rem;">
              ${activeConfig.lower
                .map(
                  (c) => `
                <div class="rule-cat-card">
                  <div class="rule-cat-head">
                    <span class="rule-cat-name">${esc(c.name)}</span>
                    <div class="chips-row">${(c.values || []).map((v) => `<span class="chip-amber">${v}</span>`).join('')}</div>
                  </div>
                  <p class="rule-cat-desc">${esc(lowerDescs[c.id] || `Combinação especial "${c.name}".`)}</p>
                </div>`
                )
                .join('')}
            </div>
          </section>

          <div class="strategy-box">
            <h3>Estratégia</h3>
            <ul>
              <li>Mantenha as rodadas na mesma ordem para todos os jogadores.</li>
              <li>Riscar categorias difíceis ajuda a preservar as mais valiosas.</li>
              <li>Guarde as categorias inferiores para boas combinações com os 5 dados.</li>
              <li>Use a Visão Geral para acompanhar todos os jogadores em um único quadro.</li>
            </ul>
          </div>

          <div style="text-align:center;">
            <button type="button" id="rules-back-bottom" class="home-link-btn">Voltar para a tela inicial</button>
          </div>
        </div>
      </div>
    `;

    document.getElementById('rules-back-top')?.addEventListener('click', () => navigate('home'));
    document.getElementById('rules-back-bottom')?.addEventListener('click', () => navigate('home'));
  }

  // Boot
  initPlayerNames();
  state.route = getRouteFromHash();
  render();
})();
