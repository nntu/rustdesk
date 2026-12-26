import Swal from 'sweetalert2';
import { T } from '@/utils/i18n';
import { timeAgo } from '@/utils/time';

function escapeHtml(text) {
  return String(text ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function formatUnix(ts) {
  if (!ts) return '—';
  const d = new Date(Number(ts) * 1000);
  return Number.isNaN(d.getTime()) ? '—' : d.toLocaleString();
}

/**
 * Generic 2-column detail modal powered by SweetAlert2 to keep tables compact.
 * @param {{ title: string, subtitle?: string, fields: Array<[string, any]> }} opts
 */
export async function showDetailModal({ title, subtitle = '', fields = [] }) {
  const rowsHtml = fields
    .map(
      ([label, val]) => `
        <div style="display:flex;flex-direction:column;gap:2px;padding:8px 10px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;min-width:0;">
          <span style="font-size:11px;font-weight:600;color:#64748b;text-transform:uppercase;letter-spacing:0.03em;">${escapeHtml(label)}</span>
          <span style="font-size:13px;font-weight:500;color:#0f172a;word-break:break-all;">${escapeHtml(val ?? '—')}</span>
        </div>
      `,
    )
    .join('');

  const html = `
    <div style="text-align:left;">
      ${subtitle ? `<div style="font-size:13px;color:#64748b;margin-bottom:10px;">${escapeHtml(subtitle)}</div>` : ''}
      <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;">
        ${rowsHtml}
      </div>
    </div>
  `;

  await Swal.fire({
    title: escapeHtml(title),
    html,
    width: 620,
    showCloseButton: true,
    confirmButtonText: T('Close') || 'Đóng',
  });
}

export async function showPeerDetailModal(row, opts = {}) {
  if (!row) return;
  const online = typeof opts.isOnline === 'boolean' ? opts.isOnline : Boolean(row.hbbs_online);
  const statusBadge = online
    ? '<span style="display:inline-flex;align-items:center;gap:6px;padding:2px 10px;border-radius:999px;background:#ecfdf5;color:#059669;font-size:12px;font-weight:600;"><span style="width:7px;height:7px;border-radius:50%;background:#10b981;"></span>Online</span>'
    : '<span style="display:inline-flex;align-items:center;gap:6px;padding:2px 10px;border-radius:999px;background:#f4f4f5;color:#71717a;font-size:12px;font-weight:600;"><span style="width:7px;height:7px;border-radius:50%;background:#a1a1aa;"></span>Offline</span>';

  const lastSeen = row.last_online_time ? timeAgo(row.last_online_time * 1000) : '—';

  const fields = [
    ['ID', row.id || '—'],
    [T('Alias') || 'Alias', row.alias || '—'],
    [T('Hostname') || 'Hostname', row.hostname || '—'],
    [T('Username') || 'Username', row.username || '—'],
    [T('Os') || 'OS', row.os || '—'],
    [T('Version') || 'Version', row.version || '—'],
    ['CPU', row.cpu || '—'],
    [T('Memory') || 'Memory', row.memory || '—'],
    [T('LastOnlineTime') || 'Last Online', `${lastSeen} (${row.last_online_ip || '—'})`],
    [T('Uuid') || 'UUID', row.uuid || '—'],
    [T('DeployedAt') || 'Deployed At', formatUnix(row.deployed_at)],
    [T('CreatedAt') || 'Created At', row.created_at || '—'],
  ];

  const rowsHtml = fields
    .map(
      ([label, val]) => `
        <div style="display:flex;flex-direction:column;gap:2px;padding:8px 10px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;min-width:0;">
          <span style="font-size:11px;font-weight:600;color:#64748b;text-transform:uppercase;letter-spacing:0.03em;">${escapeHtml(label)}</span>
          <span style="font-size:13px;font-weight:500;color:#0f172a;word-break:break-all;">${escapeHtml(val)}</span>
        </div>
      `,
    )
    .join('');

  const html = `
    <div style="text-align:left;">
      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:12px;">
        <span style="font-size:13px;color:#64748b;">${escapeHtml(row.hostname || row.id)}</span>
        ${statusBadge}
      </div>
      <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;">
        ${rowsHtml}
      </div>
    </div>
  `;

  const result = await Swal.fire({
    title: `${T('Information') || 'Thông tin thiết bị'} · ${escapeHtml(row.id)}`,
    html,
    width: 640,
    showCloseButton: true,
    showDenyButton: true,
    showConfirmButton: typeof opts.onConnect === 'function',
    confirmButtonText: T('Link') || 'Liên kết',
    confirmButtonColor: '#10b981',
    denyButtonText: 'Copy ID',
    denyButtonColor: '#3b82f6',
  });

  if (result.isConfirmed && typeof opts.onConnect === 'function') {
    opts.onConnect(row.id);
  } else if (result.isDenied && row.id) {
    try {
      await navigator.clipboard.writeText(String(row.id));
      void Swal.fire({
        toast: true,
        position: 'top-end',
        icon: 'success',
        title: `${T('CopySuccess') || 'Đã sao chép'}: ${row.id}`,
        showConfirmButton: false,
        timer: 1800,
      });
    } catch (_) {
      // ignore clipboard errors
    }
  }
}
