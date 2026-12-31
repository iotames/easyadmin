/** 启动流程：主题 → /api/meta → 初始化 / 登录 / 主布局 → 路由。 */
import { esc } from './dom.js';
import { api, get, post, configure, setCsrfToken, exists, errorText } from './api.js';
import { notify, clearToasts } from './notify.js';
import { store } from './store.js';
import { createPerm } from './perm.js';
import { applyTheme, getTheme, bindTheme } from './theme.js';
import { mountLayout } from './layout.js';
import { mountMenu } from './menu.js';
import { createRouter, registerEntries } from './router.js';
import './pages.js';
import { initTooltip } from '../components/tooltip.js';
import { form } from '../components/form.js';
import { takeDesktopTicket } from './desktop-login.js';

let pendingDesktopTicket = '';
let authViewActive = false;
let unreachable = false;
let layoutHandle = null;
let routerHandle = null;
let menuDispose = null;
let appEntriesLoaded = false;
let lastMeta = null;

async function loadAppEntries() {
  if (appEntriesLoaded) return;
  if (!(await exists('/assets/app/pages.js'))) {
    appEntriesLoaded = true;
    return;
  }
  let mod;
  try {
    mod = await import('/assets/app/pages.js');
  } catch (err) {
    throw new Error('业务页面入口加载失败：' + (err && err.message ? err.message : String(err)));
  }
  const map = mod && mod.default ? mod.default : null;
  if (!map || typeof map !== 'object' || Array.isArray(map)) {
    throw new Error('业务 pages.js 必须默认导出 Page ID → loader 对象');
  }
  registerEntries(map);
  appEntriesLoaded = true;
}

async function ensureAppStyle() {
  if (document.querySelector('link[data-app-style]')) return;
  if (!(await exists('/assets/app/styles/app.css'))) return;
  const link = document.createElement('link');
  link.rel = 'stylesheet';
  link.href = '/assets/app/styles/app.css';
  link.setAttribute('data-app-style', '1');
  document.head.appendChild(link);
}

function appEl() {
  return document.getElementById('app');
}

function appName(meta) {
  return (meta && meta.app && meta.app.name) || 'EasyAdmin';
}

function renderBrand(name) {
  return '<div class="login-brand"><span class="brand-name">' + esc(name || 'EasyAdmin') + '</span></div>';
}

function showAuthAlert(formEl, message) {
  if (!formEl) return;
  const alertEl = formEl.querySelector('.login-error');
  if (!alertEl) return;
  alertEl.textContent = message || '';
  alertEl.hidden = !message;
}

function clearAuthForm(formEl) {
  if (!formEl) return;
  formEl.querySelectorAll('[data-field]').forEach((row) => {
    const box = row.querySelector('.form-error');
    if (box) {
      box.hidden = true;
      box.textContent = '';
    }
    row.querySelectorAll('[aria-invalid="true"]').forEach((el) => el.removeAttribute('aria-invalid'));
  });
  showAuthAlert(formEl, '');
}

function focusFirstInvalid(formEl) {
  form.focusFirstError(formEl);
}

function showAuthErrors(formEl, err, fields) {
  const mapped = fields && typeof fields === 'object' ? fields : null;
  if (mapped) form.applyFieldErrors(formEl, mapped);
  showAuthAlert(formEl, errorText(err));
  focusFirstInvalid(formEl);
}

function renderLogin(message) {
  authViewActive = true;
  clearToasts();
  const app = appEl();
  app.innerHTML =
    '<div class="login-body"><div class="login-card">' +
    renderBrand(appName(lastMeta)) +
    '<div class="login-title">登录</div>' +
    '<div class="login-hint">请输入管理员账号与密码</div>' +
    (message ? '<div class="login-error" role="status" style="margin:0 0 14px">' + esc(message) + '</div>' : '') +
    '<form id="login-form" autocomplete="off" novalidate>' +
    form.field({
      label: '用户名', field: 'username', required: true,
      control: form.input({ id: 'login-username', attrs: { name: 'username', autocomplete: 'username' }, placeholder: '用户名' }),
    }) +
    form.field({
      label: '密码', field: 'password', required: true,
      control: form.input({ id: 'login-password', type: 'password', attrs: { name: 'password', autocomplete: 'current-password' }, placeholder: '密码' }),
    }) +
    '<div class="login-error" role="alert" hidden style="margin:0 0 12px"></div>' +
    '<button class="btn btn-primary btn-block" type="submit">登录</button>' +
    '</form>' +
    '<div class="form-hint" style="margin-top:16px">账号或密码错误时不会提示具体是哪一项，以避免枚举账号。</div>' +
    '</div></div>';
  bindTheme();
  const formEl = document.getElementById('login-form');
  if (formEl) formEl.addEventListener('submit', submitLogin);
  const user = document.getElementById('login-username');
  if (user) user.focus();
}

async function submitLogin(event) {
  event.preventDefault();
  const formEl = event.currentTarget;
  const button = formEl.querySelector('button[type="submit"]');
  clearAuthForm(formEl);
  const values = form.readForm(formEl);
  const username = String(values.username || '').trim();
  const password = String(values.password || '');
  const fields = {};
  if (!username) fields.username = ['请输入用户名'];
  if (!password) fields.password = ['请输入密码'];
  if (Object.keys(fields).length) {
    form.applyFieldErrors(formEl, fields);
    showAuthAlert(formEl, '请填写用户名和密码后重试');
    focusFirstInvalid(formEl);
    return;
  }
  button.disabled = true;
  button.textContent = '登录中…';
  try {
    await post('/api/auth/login', { username, password });
    authViewActive = false;
    await boot();
  } catch (err) {
    showAuthErrors(formEl, err, err && err.details ? err.details.fields : null);
    button.disabled = false;
    button.textContent = '登录';
  }
}

function renderAuthUnavailable(meta) {
  authViewActive = true;
  clearToasts();
  const app = appEl();
  app.innerHTML =
    '<div class="login-body"><div class="login-card">' +
    renderBrand(appName(meta)) +
    '<div class="login-title">认证未启用</div>' +
    '<div class="login-hint">当前服务未启用登录认证，管理后台无法进入。请联系部署人员检查认证配置后重启服务。</div>' +
    '</div></div>';
}
function renderSetup(meta) {
  authViewActive = true;
  clearToasts();
  const app = appEl();
  app.innerHTML =
    '<div class="login-body"><div class="login-card">' +
    renderBrand(appName(meta)) +
    '<div class="login-title">首次初始化</div>' +
    '<div class="login-hint">系统尚未初始化。创建第一个管理员账号后即可进入后台。</div>' +
    '<form id="setup-form" autocomplete="off" novalidate>' +
    form.field({
      label: '用户名', field: 'username', required: true,
      control: form.input({ id: 'setup-username', attrs: { name: 'username', autocomplete: 'username' }, placeholder: '例如 admin' }),
      hint: '登录账号，创建后不可修改',
    }) +
    form.field({
      label: '显示名称', field: 'display_name',
      control: form.input({ id: 'setup-display', attrs: { name: 'display_name', autocomplete: 'nickname' }, placeholder: '管理员' }),
      hint: '选填，留空将使用用户名',
    }) +
    form.field({
      label: '密码', field: 'password', required: true,
      control: form.input({ id: 'setup-password', type: 'password', attrs: { name: 'password', autocomplete: 'new-password' }, placeholder: '至少 8 位' }),
      hint: '至少 8 位字符',
    }) +
    form.field({
      label: '确认密码', field: 'confirm', required: true,
      control: form.input({ id: 'setup-confirm', type: 'password', attrs: { name: 'confirm', autocomplete: 'new-password' }, placeholder: '再次输入密码' }),
    }) +
    '<div class="login-error" role="alert" hidden style="margin:0 0 12px"></div>' +
    '<button class="btn btn-primary btn-block" type="submit">创建管理员</button>' +
    '</form>' +
    '<div class="form-hint" style="margin-top:16px">仅本机访问可直接创建；如从其他设备访问，需使用服务端配置的初始口令作为管理员密码。创建成功后会自动登录。</div>' +
    '</div></div>';
  const formEl = document.getElementById('setup-form');
  if (formEl) formEl.addEventListener('submit', submitSetup);
  const input = document.getElementById('setup-username');
  if (input) input.focus();
}

async function submitSetup(event) {
  event.preventDefault();
  const formEl = event.currentTarget;
  const button = formEl.querySelector('button[type="submit"]');
  clearAuthForm(formEl);
  const values = form.readForm(formEl);
  const username = String(values.username || '').trim();
  const displayName = String(values.display_name || '').trim();
  const password = String(values.password || '');
  const confirm = String(values.confirm || '');
  const fields = {};
  if (!username) fields.username = ['请输入用户名'];
  if (!password) fields.password = ['请输入密码'];
  else if (password.length < 8) fields.password = ['密码长度至少 8 位'];
  if (!confirm) fields.confirm = ['请再次输入密码'];
  else if (password && confirm !== password) fields.confirm = ['两次输入的密码不一致'];
  if (Object.keys(fields).length) {
    form.applyFieldErrors(formEl, fields);
    showAuthAlert(formEl, Object.keys(fields).map((key) => fields[key][0]).join('；'));
    focusFirstInvalid(formEl);
    return;
  }
  button.disabled = true;
  button.textContent = '创建中…';
  try {
    await post('/api/auth/setup', {
      username,
      display_name: displayName || username,
      password,
    });
    authViewActive = false;
    await boot();
  } catch (err) {
    if (err && err.code === 'SYSTEM_ALREADY_INITIALIZED') {
      await boot();
      return;
    }
    showAuthErrors(formEl, err, err && err.details ? err.details.fields : null);
    button.disabled = false;
    button.textContent = '创建管理员';
  }
}

function renderFatal(err) {
  const app = appEl();
  const requestId = err && err.requestId ? '请求编号：' + err.requestId : '';
  app.innerHTML =
    '<div class="login-body"><div class="login-card">' +
    renderBrand(appName(lastMeta)) +
    '<div class="login-title">无法连接管理服务</div>' +
    '<div class="empty">' + esc(err && err.message ? err.message : String(err)) +
    (requestId ? '<br><span class="muted">' + esc(requestId) + '</span>' : '') + '</div>' +
    '<button class="btn btn-primary btn-block" id="boot-retry">重试</button>' +
    '</div></div>';
  const retry = document.getElementById('boot-retry');
  if (retry) retry.addEventListener('click', () => boot());
}

async function logout() {
  try {
    await post('/api/auth/logout', {});
  } catch (err) {
    if (err && err.status !== 401) notify.error('登出失败：' + (err.message || '未知错误'));
  }
  await boot();
}

function handleUnauthorized() {
  if (authViewActive) return;
  store.set('meta', null);
  renderLogin('会话已失效，请重新登录');
}

async function mountApp(meta) {
  const app = appEl();
  app.innerHTML = '';
  authViewActive = false;
  store.set('meta', meta);
  setCsrfToken(meta.csrf_token || '');
  const permissions = createPerm(meta.permissions || []);

  layoutHandle = mountLayout(app, {
    app: meta.app || {},
    user: meta.user || {},
    env: (meta.app && meta.app.env) || '',
    onLogout: logout,
  });
  layoutHandle.setConnection(unreachable ? 'bad' : 'ok');
  menuDispose = mountMenu(layoutHandle.menuHost, meta.menus || [], {
    onNavigate: (path) => { if (routerHandle) routerHandle.navigate(path); },
  });

  await ensureAppStyle();
  await loadAppEntries();

  routerHandle = createRouter({
    layout: layoutHandle,
    store,
    notify,
    api,
    perm: permissions,
  });
  initTooltip();
  routerHandle.start();
}

export async function boot() {
  if (!pendingDesktopTicket) pendingDesktopTicket = takeDesktopTicket();
  if (layoutHandle) {
    // 重新登录/重新加载 meta 时重建布局，避免残留上一个用户的状态。
    try { routerHandle && (await routerHandle.stop()); } catch (e) { /* 忽略 */ }
    if (typeof menuDispose === 'function') menuDispose();
    layoutHandle = null;
    routerHandle = null;
    menuDispose = null;
  }
  applyTheme(getTheme());
  configure({
    onUnauthorized: handleUnauthorized,
    onWarning: (message) => notify.warn(message),
    onUnreachable: (bad) => {
      unreachable = !!bad;
      if (layoutHandle) layoutHandle.setConnection(bad ? 'bad' : 'ok');
    },
  });

  let meta;
  try {
    meta = await get('/api/meta', { silent: true });
  } catch (err) {
    if (err && err.status === 401) {
      renderLogin('请先登录');
      return;
    }
    renderFatal(err);
    return;
  }

  if (!meta) {
    renderFatal(new Error('服务端 /api/meta 返回空数据'));
    return;
  }
  lastMeta = meta;
  if (meta.initialized === false) {
    pendingDesktopTicket = '';
    if ((meta.features || {}).auth === false) {
      renderAuthUnavailable(meta);
    } else {
      renderSetup(meta);
    }
    return;
  }
  if (!meta.user) {
    if (pendingDesktopTicket) {
      const ticket = pendingDesktopTicket;
      pendingDesktopTicket = '';
      try {
        await post('/api/auth/desktop-login', { ticket });
        authViewActive = false;
        await boot();
        return;
      } catch (err) {
        renderLogin('本机快捷登录已失效，请手动登录');
        return;
      }
    }
    renderLogin('');
    return;
  }
  pendingDesktopTicket = '';
  try {
    await mountApp(meta);
  } catch (err) {
    console.error('[easyadmin] 装配管理界面失败', err);
    renderFatal(err);
  }
}

function start() {
  boot().catch((err) => {
    console.error('[easyadmin] 启动失败', err);
    renderFatal(err);
  });
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', start);
} else {
  start();
}

export default { boot };
