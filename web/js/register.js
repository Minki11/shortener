import { register } from './api.js';

const form = document.getElementById('register-form');
const errorEl = document.getElementById('error');
const btn = document.getElementById('submit');

form.addEventListener('submit', async (e) => {
  e.preventDefault();
  errorEl.textContent = '';
  btn.disabled = true;
  try {
    const email = document.getElementById('email').value.trim();
    const password = document.getElementById('password').value;
    await register(email, password);
    window.location.href = '/app/login.html';
  } catch (err) {
    errorEl.textContent = err.message;
  } finally {
    btn.disabled = false;
  }
});