/** 任务中心：持久化任务列表与状态检索。 */
import { esc } from '../../../core/dom.js';
import { fmtDateTime } from '../../../core/format.js';
import { createDataTable } from '../../../components/data-table.js';
import { badgeHTML } from '../../../components/badge.js';
import { errText } from '../../_shared.js';

let cleanup = null;

const STATUS = {
  pending: { text: '待执行', tone: 'gray' },
  running: { text: '执行中', tone: 'blue' },
  success: { text: '成功', tone: 'green' },
  failed: { text: '失败', tone: 'red' },
  cancelled: { text: '已取消', tone: 'orange' },
  skipped: { text: '跳过', tone: 'orange' },
  interrupted: { text: '已中断', tone: 'red' },
};

export async function mount(ctx) {
  ctx.setTitle('任务中心');
  ctx.setDescription('后台任务持久化记录，可按类型与状态过滤');
  ctx.el.innerHTML =
    '<div class="card"><div class="form-inline" id="task-toolbar">' +
    '<select class="select select-sm" data-task="status"><option value="">全部状态</option>' +
    Object.keys(STATUS).map((k) => '<option value="' + k + '">' + STATUS[k].text + '</option>').join('') +
    '</select><select class="select select-sm" data-task="kind"><option value="">全部类型</option></select>' +
    '<button class="btn btn-sm" data-act="task-reload">刷新</button></div><div id="task-table"></div></div>';

  let alive = true;
  const table = createDataTable({
    ns: 'task',
    rowKey: (row) => row.task_no,
    empty: '暂无任务记录',
    columns: [
      { key: 'created_at', title: '创建时间', render: (row) => esc(fmtDateTime(row.created_at)), nowrap: true },
      { key: 'kind', title: '类型', render: (row) => '<span class="mono">' + esc(row.kind) + '</span>' },
      { key: 'title', title: '标题' },
      { key: 'status', title: '状态', render: (row) => { const s = STATUS[row.status] || { text: row.status, tone: 'gray' }; return badgeHTML(s); } },
      { key: 'created_by', title: '触发者' },
      { key: 'attempt_no', title: '尝试' },
      { key: 'error_text', title: '错误摘要', render: (row) => esc(row.error_text || '—') },
    ],
  });
  table.bind(ctx.el.querySelector('#task-table'));

  const kindEl = ctx.el.querySelector('[data-task="kind"]');
  async function load() {
    try {
      const statusEl = ctx.el.querySelector('[data-task="status"]');
      const data = await ctx.api.get('/api/system/tasks', { query: { limit: 100, status: statusEl.value } });
      if (!alive) return;
      if (kindEl.options.length <= 1) {
        for (const k of data.kinds || []) {
          const opt = document.createElement('option');
          opt.value = k; opt.textContent = k;
          kindEl.appendChild(opt);
        }
      }
      table.render(data.items || []);
    } catch (err) {
      if (!alive) return;
      ctx.notify.error(errText(err));
    }
  }
  const kindSelect = kindEl;
  const statusEl = ctx.el.querySelector('[data-task="status"]');
  const onChange = () => load();
  kindSelect.addEventListener('change', onChange);
  statusEl.addEventListener('change', onChange);
  const onReload = () => load();
  ctx.el.querySelector('[data-act="task-reload"]').addEventListener('click', onReload);
  cleanup = () => { alive = false; kindSelect.removeEventListener('change', onChange); statusEl.removeEventListener('change', onChange); table.destroy(); };
  ctx.onCleanup(cleanup);
  await load();
}

export function unmount() { if (cleanup) { cleanup(); cleanup = null; } }
export default { mount, unmount };
