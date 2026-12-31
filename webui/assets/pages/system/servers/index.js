/** 服务器管理：SSH 服务器记录列表与连接测试（凭据只写不读）。 */
import { esc, bindActions } from '../../../core/dom.js';
import { createDataTable } from '../../../components/data-table.js';
import { badgeHTML } from '../../../components/badge.js';
import { confirmDialog } from '../../../components/modal.js';
import { errText } from '../../_shared.js';

let cleanup = null;

export async function mount(ctx) {
  ctx.setTitle('服务器管理');
  ctx.setDescription('SSH 服务器凭据记录；密码密文存储，页面不回显');
  ctx.el.innerHTML =
    '<div class="card"><div class="form-inline" id="server-toolbar">' +
    '<input class="input input-sm" data-server="name" placeholder="名称" style="width:160px">' +
    '<input class="input input-sm" data-server="host" placeholder="主机" style="width:160px">' +
    '<input class="input input-sm" data-server="username" placeholder="用户" style="width:120px">' +
    '<input class="input input-sm" data-server="password" type="password" placeholder="密码（可选）" style="width:140px">' +
    '<button class="btn btn-sm" data-act="server-add">添加</button>' +
    '<button class="btn btn-sm" data-act="server-reload">刷新</button></div><div id="server-table"></div></div>';

  let alive = true;
  const table = createDataTable({
    ns: 'server',
    rowKey: (row) => row.id,
    empty: '暂无服务器记录',
    columns: [
      { key: 'name', title: '名称' },
      { key: 'connect_type', title: '连接', render: (row) => esc(row.connect_type) },
      { key: 'host', title: '主机', render: (row) => esc(row.connect_type === 'config' ? (row.config_alias || '—') : (row.host + ':' + row.port)) },
      { key: 'username', title: '用户' },
      { key: 'auth_type', title: '认证', render: (row) => esc(row.auth_type) },
      { key: 'has_password', title: '密码', render: (row) => badgeHTML(row.has_password ? { text: '已配置', tone: 'green' } : { text: '未配置', tone: 'gray' }) },
      { key: 'last_test_ok', title: '测试', render: (row) => badgeHTML(row.last_test_ok ? { text: '通过', tone: 'green' } : { text: '未通过', tone: 'red' }) },
      {
        key: 'actions', title: '操作', render: (row) =>
          '<button class="btn btn-sm" data-act="server-test" data-id="' + row.id + '">测试</button>' +
          '<button class="btn btn-sm btn-danger" data-act="server-del" data-id="' + row.id + '">删除</button>',
      },
    ],
  });
  table.bind(ctx.el.querySelector('#server-table'));

  async function load() {
    try {
      const data = await ctx.api.get('/api/system/servers');
      if (!alive) return;
      table.render(data.items || []);
    } catch (err) {
      if (!alive) return;
      ctx.notify.error(errText(err));
    }
  }

  const off = bindActions(ctx.el, {
    'server-reload': () => load(),
    'server-add': async () => {
      const val = (k) => { const el = ctx.el.querySelector('[data-server="' + k + '"]'); return el ? el.value.trim() : ''; };
      const password = val('password');
      const body = {
        name: val('name'), connect_type: 'direct', host: val('host'), port: 22,
        username: val('username'), auth_type: password ? 'password' : 'key',
        key_path: password ? '' : '~/.ssh/id_ed25519', password: password || '',
      };
      try {
        await ctx.api.post('/api/system/servers', body);
        ctx.notify.success('已添加');
        await load();
      } catch (err) {
        ctx.notify.error(errText(err));
      }
    },
    'server-test': async (el) => {
      try {
        const data = await ctx.api.post('/api/system/servers/' + el.dataset.id + '/test', {});
        const ok = data.result && data.result.ok;
        ok ? ctx.notify.success('连接测试通过') : ctx.notify.error('连接测试未通过：' + ((data.result && data.result.error) || ''));
        await load();
      } catch (err) {
        ctx.notify.error(errText(err));
      }
    },
    'server-del': async (el) => {
      const ok = await confirmDialog({ title: '删除服务器', message: '确认删除该服务器记录？', danger: true, confirmText: '删除' });
      if (!ok || !alive) return;
      try {
        await ctx.api.del('/api/system/servers/' + el.dataset.id);
        ctx.notify.success('已删除');
        await load();
      } catch (err) {
        ctx.notify.error(errText(err));
      }
    },
  });
  cleanup = () => { alive = false; off(); table.destroy(); };
  ctx.onCleanup(cleanup);
  await load();
}

export function unmount() { if (cleanup) { cleanup(); cleanup = null; } }
export default { mount, unmount };
