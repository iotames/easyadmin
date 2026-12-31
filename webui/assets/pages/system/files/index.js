/** 文件管理：已登记文件列表、上传与软删。 */
import { esc } from '../../../core/dom.js';
import { fmtDateTime, fmtBytes } from '../../../core/format.js';
import { createDataTable } from '../../../components/data-table.js';
import { confirmDialog } from '../../../components/modal.js';
import { bindActions } from '../../../core/dom.js';
import { errText } from '../../_shared.js';

let cleanup = null;

export async function mount(ctx) {
  ctx.setTitle('文件管理');
  ctx.setDescription('sys_file 记录即引用账本；删除为软删，物理内容按内容寻址共享');
  ctx.el.innerHTML =
    '<div class="card"><div class="form-inline" id="file-toolbar">' +
    '<input type="file" class="input input-sm" data-file="upload">' +
    '<button class="btn btn-sm" data-act="file-reload">刷新</button></div><div id="file-table"></div></div>';

  let alive = true;
  const table = createDataTable({
    ns: 'file',
    rowKey: (row) => row.id,
    empty: '暂无文件',
    columns: [
      { key: 'id', title: 'ID', nowrap: true },
      { key: 'original_name', title: '文件名' },
      { key: 'mime_type', title: '类型' },
      { key: 'size', title: '大小', render: (row) => esc(fmtBytes(row.size)), nowrap: true },
      { key: 'created_at', title: '上传时间', render: (row) => esc(fmtDateTime(row.created_at)), nowrap: true },
      {
        key: 'actions', title: '操作', render: (row) =>
          '<a class="btn btn-sm" href="/api/system/files/' + row.id + '/download" target="_blank">下载</a>' +
          '<button class="btn btn-sm btn-danger" data-act="file-delete" data-id="' + row.id + '">删除</button>',
      },
    ],
  });
  table.bind(ctx.el.querySelector('#file-table'));

  async function load() {
    try {
      const data = await ctx.api.get('/api/system/files', { query: { limit: 100 } });
      if (!alive) return;
      table.render(data.items || []);
    } catch (err) {
      if (!alive) return;
      ctx.notify.error(errText(err));
    }
  }

  const fileInput = ctx.el.querySelector('[data-file="upload"]');
  async function upload() {
    if (!fileInput.files || !fileInput.files[0]) return;
    const form = new FormData();
    form.append('file', fileInput.files[0]);
    try {
      await ctx.api.post('/api/system/files', form);
      ctx.notify.success('上传成功');
      fileInput.value = '';
      await load();
    } catch (err) {
      ctx.notify.error(errText(err));
    }
  }
  fileInput.addEventListener('change', upload);

  const off = bindActions(ctx.el, {
    'file-reload': () => load(),
    'file-delete': async (el) => {
      const ok = await confirmDialog({ title: '删除文件', message: '确认软删该文件记录？', danger: true, confirmText: '删除' });
      if (!ok || !alive) return;
      try {
        await ctx.api.del('/api/system/files/' + el.dataset.id);
        ctx.notify.success('已软删');
        await load();
      } catch (err) {
        ctx.notify.error(errText(err));
      }
    },
  });
  cleanup = () => { alive = false; off(); fileInput.removeEventListener('change', upload); table.destroy(); };
  ctx.onCleanup(cleanup);
  await load();
}

export function unmount() { if (cleanup) { cleanup(); cleanup = null; } }
export default { mount, unmount };
