/** 订单示例页面：演示业务 Page ID、ctx 契约与模块连通性探测。 */
import { esc } from '../../../core/dom.js';

export function mount(ctx) {
  ctx.setTitle('订单');
  ctx.setDescription('业务示例模块');
  ctx.el.innerHTML =
    '<div class="card"><div class="card-title">订单模块</div>' +
    '<div class="muted">接口探测：<span id="orders-ping">待验证</span></div>' +
    '<div class="form-inline" style="margin-top:12px"><button class="btn btn-sm" data-act="orders-ping">探测</button></div></div>';

  const host = ctx.el.querySelector('#orders-ping');
  async function ping() {
    host.textContent = '正在检测…';
    try {
      const data = await ctx.api.get('/api/orders/ping');
      host.textContent = '连通（' + esc(data.module) + '）';
    } catch (err) {
      host.textContent = '失败：' + esc(err && err.message ? err.message : String(err));
    }
  }
  ctx.el.querySelector('[data-act="orders-ping"]').addEventListener('click', () => { void ping(); });
  void ping();
}
