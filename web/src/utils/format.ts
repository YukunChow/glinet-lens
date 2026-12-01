import { getLocale, tr } from '../i18n';
import type { Device, DnsQueryRecord } from '../types';

export function formatBps(bps: number): { value: string; unit: string; full: string } {
  if (!bps || bps <= 0) {
    return { value: '0.0', unit: 'Kbps', full: '0.0 Kbps' };
  }
  const kbps = bps / 1000;
  if (kbps < 1000) {
    const v = kbps < 10 ? kbps.toFixed(1) : Math.round(kbps).toString();
    return { value: v, unit: 'Kbps', full: `${v} Kbps` };
  }
  const mbps = kbps / 1000;
  if (mbps < 1000) {
    const v = mbps < 100 ? mbps.toFixed(1) : Math.round(mbps).toString();
    return { value: v, unit: 'Mbps', full: `${v} Mbps` };
  }
  const gbps = mbps / 1000;
  const v = gbps.toFixed(2);
  return { value: v, unit: 'Gbps', full: `${v} Gbps` };
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  return `${val >= 100 ? val.toFixed(0) : val.toFixed(1)} ${units[idx]}`;
}

export function formatUptime(seconds: number): string {
  if (!seconds || seconds <= 0) return '0m';
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const mins = Math.floor((seconds % 3600) / 60);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${mins}m`;
  return `${mins}m`;
}

export function formatTimeAgo(tsMs: number): string {
  if (!tsMs) return '';
  const diffSec = Math.max(0, Math.floor((Date.now() - tsMs) / 1000));
  if (diffSec < 5) return tr("刚刚");
  if (diffSec < 60) return tr("{0}s 前", diffSec);
  const mins = Math.floor(diffSec / 60);
  if (mins < 60) return tr("{0}m 前", mins);
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return tr("{0}h 前", hrs);
  return tr("{0}d 前", Math.floor(hrs / 24));
}

export function formatClock(tsMs: number): string {
  if (!tsMs) return '';
  const d = new Date(tsMs);
  return d.toLocaleTimeString(getLocale(), { hour12: false });
}

function genericDeviceName(name: string, mac: string): string | undefined {
  const generic = /^(有线设备|无线设备|智能家居设备) ([0-9A-F]{2}:[0-9A-F]{2})$/i.exec(name);
  if (generic && generic[2].toUpperCase() === mac?.slice(-5).toUpperCase()) {
    return tr(generic[1] + ' {0}', generic[2]);
  }
}

export function getDeviceAutoName(d: Device): string {
  const name = d.autoName || d.displayName || '';
  if (d.hostname && d.hostname !== '*') return name;
  return genericDeviceName(name, d.mac) ?? tr(name);
}

export function getRecordedDeviceName(name: string, mac: string, current?: Device): string {
  if (current?.nickname === name || current?.hostname === name) return name;
  if (current && current.autoName === name) return getDeviceAutoName(current);
  return genericDeviceName(name, mac) ?? name;
}

export function getDeviceDisplayName(d: Device): string {
  return d.nickname?.trim() || getDeviceAutoName(d).trim() || d.hostname?.trim() || d.mac;
}

export function getConnectionMeta(conn: string): { short: string; band: string; isWifi: boolean } {
  switch (conn) {
    case 'wifi_mlo':
      return { short: 'MLO', band: tr("Wi-Fi 7 多链路"), isWifi: true };
    case 'wifi_6g':
      return { short: '6 GHz', band: 'Wi-Fi', isWifi: true };
    case 'wifi_5g':
      return { short: '5 GHz', band: 'Wi-Fi', isWifi: true };
    case 'wifi_2g':
      return { short: '2.4 GHz', band: 'Wi-Fi', isWifi: true };
    default:
      return { short: tr("有线"), band: tr("以太网"), isWifi: false };
  }
}

export type DnsVerdictTone = 'block' | 'rewrite' | 'pass';

/** Badge label + hover explanation for a DNS log row, including rewrite-based blocks AdGuard itself doesn't count. */
export function getDnsVerdict(q: DnsQueryRecord): { label: string; tone: DnsVerdictTone; title: string } {
  const isRewrite = q.reason?.startsWith('Rewrite');
  const rule = q.rule ? tr("\n规则：{0}", q.rule) : '';
  if (q.blocked) {
    return {
      label: 'BLOCK',
      tone: 'block',
      title: (isRewrite ? tr("重写拦截：返回空应答 / NXDOMAIN / 0.0.0.0") : tr("过滤规则拦截")) + rule,
    };
  }
  if (isRewrite) {
    return { label: 'REWRITE', tone: 'rewrite', title: tr("已重写到其他地址，不计入拦截") + rule };
  }
  return { label: 'PASS', tone: 'pass', title: (q.reason || tr("已放行")) + rule };
}
