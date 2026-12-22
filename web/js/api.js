import { getToken, setToken, clearToken } from './auth.js';

// Если 401 — пробуем /refresh и повторяем один раз.
export async function authFetch(url, options = {}) {
  const doFetch = () => {
    const headers = { ...(options.headers || {}) };
    const token = getToken();
    if (token) headers['Authorization'] = `Bearer ${token}`;
    return fetch(url, { ...options, headers });
  };

  let res = await doFetch();

  if (res.status === 401) {
    const refreshed = await refresh();
    if (!refreshed) {
      clearToken();
      window.location.href = '/app/login.html';
      throw new Error('unauthorized');
    }
    res = await doFetch();
  }

  return res;
}

export async function refresh() {
  try {
    const res = await fetch('/refresh', {
      method: 'POST',
      credentials: 'include',
    });
    if (!res.ok) return false;
    const data = await res.json();
    if (data.access_token) {
      setToken(data.access_token);
      return true;
    }
    return false;
  } catch {
    return false;
  }
}

export async function login(email, password) {
  const res = await fetch('/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ email, password }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || 'Ошибка входа');
  }
  const data = await res.json();
  setToken(data.access_token);
  return data;
}

export async function register(email, password) {
  const res = await fetch('/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || 'Ошибка регистрации');
  }
  return res.json();
}

export async function logout() {
  await fetch('/logout', { method: 'POST', credentials: 'include' }).catch(() => {});
  clearToken();
  window.location.href = '/app/login.html';
}