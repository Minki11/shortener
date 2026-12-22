// Access-токен храним в памяти (не в localStorage)
// Refresh-токен лежит в HttpOnly-куке
let accessToken = null;

export function getToken() {
  return accessToken;
}

export function setToken(token) {
  accessToken = token;
}

export function clearToken() {
  accessToken = null;
}

// Вызывается при загрузке защищённой страницы: если токена в памяти нет —
// пробуем получить новый через /refresh (кука уйдёт автоматически).
export async function ensureAuth() {
  if (accessToken) return true;
  try {
    const res = await fetch('/refresh', {
      method: 'POST',
      credentials: 'include',
    });
    if (!res.ok) return false;
    const data = await res.json();
    if (data.access_token) {
      accessToken = data.access_token;
      return true;
    }
    return false;
  } catch {
    return false;
  }
}