/** 桌面启动器一次性登录票据：只从 URL fragment 读取，读取后立即清掉地址栏。 */
const TICKET_PREFIX = '#desktop-login=';
const TICKET_PATTERN = /^[A-Za-z0-9_-]+$/;

export function parseDesktopTicket(hash) {
  if (typeof hash !== 'string' || !hash.startsWith(TICKET_PREFIX)) return '';
  const ticket = hash.slice(TICKET_PREFIX.length);
  return TICKET_PATTERN.test(ticket) ? ticket : '';
}

export function takeDesktopTicket(win) {
  const w = win || window;
  const ticket = parseDesktopTicket(w.location && w.location.hash);
  if (!ticket) return '';
  if (w.history && typeof w.history.replaceState === 'function') {
    try {
      w.history.replaceState(null, '', (w.location.pathname || '/') + (w.location.search || ''));
    } catch (e) {
      // 地址栏清理失败不影响登录
    }
  }
  return ticket;
}

export default { parseDesktopTicket, takeDesktopTicket };