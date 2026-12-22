import { ensureAuth, clearToken } from './auth.js';
import { authFetch, logout } from './api.js';

const msgEl = document.getElementById('msg');
const bodyEl = document.getElementById('links-body');
const form = document.getElementById('create-form');
const createBtn = document.getElementById('create-btn');
const logoutBtn = document.getElementById('logout');

function showMsg(text, type = 'error') {
  msgEl.textContent = text;
  msgEl.className = `msg ${type}`;
  if (type === 'success') {
    setTimeout(() => { msgEl.textContent = ''; }, 3000);
  }
}

// Проверяем авторизацию: если токена нет — пробуем /refresh, иначе на login
const ok = await ensureAuth();
if (!ok) {
  window.location.href = '/app/login.html';
}

logoutBtn.addEventListener('click', async () => {
  await logout();
});

async function loadLinks() {
  try {
    const res = await authFetch('/api/links');
    if (!res.ok) throw new Error('Не удалось загрузить ссылки');
    const links = await res.json();
    renderLinks(links);
  } catch (err) {
    showMsg(err.message);
    bodyEl.innerHTML = '<tr><td colspan="4" class="empty">Ошибка загрузки</td></tr>';
  }
}
// удалить и заменить при деплое на сервер vps
async function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // падаем в фолбэк
    }
  }
  
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.style.position = 'fixed';
  ta.style.left = '-9999px';
  ta.style.top = '0';
  document.body.appendChild(ta);
  ta.focus();
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand('copy');
  } catch {
    ok = false;
  }
  document.body.removeChild(ta);
  return ok;
}

function renderLinks(links) {
  if (!links || links.length === 0) {
    bodyEl.innerHTML = '<tr><td colspan="4" class="empty">Ссылок пока нет. Создайте первую!</td></tr>';
    return;
  }
  bodyEl.innerHTML = '';
  for (const link of links) {
    const shortUrl = `${window.location.origin}/redirect/${link.short_code}`;
    const tr = document.createElement('tr');

    const tdShort = document.createElement('td');
    tdShort.dataset.label = 'Ссылка';
    const a = document.createElement('a');
    a.href = shortUrl;
    a.textContent = link.short_code;
    a.target = '_blank';
    a.className = 'short-link';
    tdShort.appendChild(a);

    const tdOrig = document.createElement('td');
    tdOrig.dataset.label = 'Оригинал';
    tdOrig.textContent = link.original_url;
    tdOrig.title = link.original_url;

    const tdClicks = document.createElement('td');
    tdClicks.dataset.label = 'Клики';
    tdClicks.textContent = link.clicks;

    const tdActions = document.createElement('td');
    tdActions.dataset.label = 'Действия';
    tdActions.className = 'actions';

    const copyBtn = document.createElement('button');
    copyBtn.textContent = 'Копировать';
    copyBtn.addEventListener('click', async () => {
        // удалить и заменить при деплое на сервер vps
      //  try {
      //  await navigator.clipboard.writeText(shortUrl);
      //  showMsg('Ссылка скопирована', 'success');
      //} catch {
      //  showMsg('Не удалось скопировать');
      //}
      const ok = await copyText(shortUrl);
        if (ok) {
          showMsg('Ссылка скопирована', 'success');
        } else {
          showMsg('Не удалось скопировать');
        }
    });

    const statsBtn = document.createElement('button');
    statsBtn.textContent = 'Аналитика';
    statsBtn.className = 'btn-secondary';
    statsBtn.addEventListener('click', () => {
      window.location.href = `/app/analytics.html?code=${encodeURIComponent(link.short_code)}`;
    });

    tdActions.appendChild(copyBtn);
    tdActions.appendChild(statsBtn);

    tr.appendChild(tdShort);
    tr.appendChild(tdOrig);
    tr.appendChild(tdClicks);
    tr.appendChild(tdActions);
    bodyEl.appendChild(tr);
  }
}
form.addEventListener('submit', async (e) => {
  e.preventDefault();
  showMsg('');
  createBtn.disabled = true;
  try {
    const url = document.getElementById('url').value.trim();
    const res = await authFetch('/api/shorten', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || 'Ошибка создания ссылки');
    }
    document.getElementById('url').value = '';
    showMsg('Ссылка создана', 'success');
    await loadLinks();
  } catch (err) {
    showMsg(err.message);
  } finally {
    createBtn.disabled = false;
  }
});

loadLinks();