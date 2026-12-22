import { ensureAuth } from './auth.js';
import { authFetch } from './api.js';

const params = new URLSearchParams(window.location.search);
const code = params.get('code');

const msgEl = document.getElementById('msg');
const codeTitle = document.getElementById('code-title');
const sourcesBody = document.getElementById('sources-body');
const topBody = document.getElementById('top-body');
const backBtn = document.getElementById('back');
const fromInput = document.getElementById('from');
const toInput = document.getElementById('to');
const applyBtn = document.getElementById('apply');

if (!code) {
  msgEl.textContent = 'Не указан код ссылки';
} else {
  codeTitle.textContent = code;
}

backBtn.addEventListener('click', () => {
  window.location.href = '/app/dashboard.html';
});

function showError(text) {
  msgEl.textContent = text || '';
}

const ok = await ensureAuth();
if (!ok) {
  window.location.href = '/app/login.html';
}

let chart = null;
function renderChart(stats) {
  const ctx = document.getElementById('daily-chart').getContext('2d');
  const labels = stats.map(s => s.date);
  const data = stats.map(s => s.clicks);

  if (chart) chart.destroy();
  chart = new Chart(ctx, {
    type: 'line',
    data: {
      labels,
      datasets: [{
        label: 'Клики',
        data,
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.15)',
        fill: true,
        tension: 0.3,
        pointRadius: 3,
      }],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { display: false } },
      scales: {
        y: { beginAtZero: true, ticks: { precision: 0 } },
        x: { ticks: { maxRotation: 45, minRotation: 0 } },
      },
    },
  });
}

async function loadDaily() {
  if (!code) return;
  try {
    const q = new URLSearchParams();
    if (fromInput.value) q.set('from', fromInput.value);
    if (toInput.value) q.set('to', toInput.value);
    const qs = q.toString() ? `?${q.toString()}` : '';

    const res = await authFetch(`/api/links/${encodeURIComponent(code)}/stats/daily${qs}`);
    if (!res.ok) throw new Error('Не удалось загрузить статистику по дням');
    const stats = await res.json();
    renderChart(stats || []);
  } catch (err) {
    showError(err.message);
  }
}


async function loadSources() {
  if (!code) return;
  try {
    const res = await authFetch(`/api/links/${encodeURIComponent(code)}/stats/sources?limit=20`);
    if (!res.ok) throw new Error('Не удалось загрузить источники');
    const sources = await res.json();
    renderSources(sources || []);
  } catch (err) {
    showError(err.message);
    sourcesBody.innerHTML = '<tr><td colspan="2" class="empty">Ошибка загрузки</td></tr>';
  }
}

function renderSources(sources) {
  if (!sources.length) {
    sourcesBody.innerHTML = '<tr><td colspan="2" class="empty">Нет данных</td></tr>';
    return;
  }
  sourcesBody.innerHTML = '';
  for (const s of sources) {
    const tr = document.createElement('tr');
    const td1 = document.createElement('td');
    td1.textContent = s.source;
    const td2 = document.createElement('td');
    td2.textContent = s.clicks;
    tr.appendChild(td1);
    tr.appendChild(td2);
    sourcesBody.appendChild(tr);
  }
}

async function loadTop() {
  try {
    const res = await authFetch('/api/links/top?limit=10');
    if (!res.ok) throw new Error('Не удалось загрузить топ ссылок');
    const top = await res.json();
    renderTop(top || []);
  } catch (err) {
    showError(err.message);
    topBody.innerHTML = '<tr><td colspan="4" class="empty">Ошибка загрузки</td></tr>';
  }
}

function renderTop(top) {
  if (!top.length) {
    topBody.innerHTML = '<tr><td colspan="4" class="empty">Нет данных</td></tr>';
    return;
  }
  topBody.innerHTML = '';
  for (const t of top) {
    const tr = document.createElement('tr');
    const tdRank = document.createElement('td');
    tdRank.textContent = t.rank;
    const tdCode = document.createElement('td');
    tdCode.textContent = t.short_code;
    const tdUrl = document.createElement('td');
    tdUrl.textContent = t.original_url;
    tdUrl.title = t.original_url;
    const tdClicks = document.createElement('td');
    tdClicks.textContent = t.total_clicks;

    tr.appendChild(tdRank);
    tr.appendChild(tdCode);
    tr.appendChild(tdUrl);
    tr.appendChild(tdClicks);
    topBody.appendChild(tr);
  }
}

applyBtn.addEventListener('click', () => {
  showError('');
  loadDaily();
});

if (code) {
  loadDaily();
  loadSources();
}
loadTop();