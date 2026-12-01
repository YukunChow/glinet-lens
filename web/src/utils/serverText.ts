import type { Device, DeviceEvent } from '../types';
import { getRecordedDeviceName } from './format';
import { getLocale, tr } from '../i18n';

// The controller also stores these messages in existing audit records. Translate the
// known formats at display time, keeping device names and firmware details verbatim.
const eventFormats: [RegExp, string][] = [
  [/^已更新设备信息：(.+)$/su, '已更新设备信息：{0}'],
  [/^已恢复自动设备识别：(.+)$/su, '已恢复自动设备识别：{0}'],
  [/^已在 GL 中为 (.+) 保留 IP (\S+)（下次重新连接时生效）$/su, '已在 GL 中为 {0} 保留 IP {1}（下次重新连接时生效）'],
  [/^已取消 (.+) 的 IP 保留$/su, '已取消 {0} 的 IP 保留'],
];

const errorFormats: [RegExp, string][] = [
  [/^保存失败 \(HTTP (\d+)\)$/u, '保存失败 (HTTP {0})'],
  [/^读取归档失败（HTTP (\d+)）$/u, '读取归档失败（HTTP {0}）'],
  [/^未找到设备 (.+)$/u, '未找到设备 {0}'],
  [/^未知的设备图标: (.+)$/u, '未知的设备图标: {0}'],
  [/^路由器拒绝了 (\S+)（(-?\d+)）(.*)$/su, '路由器拒绝了 {0}（{1}）{2}'],
  [/^GL\.iNet (\S+) 返回错误 (-?\d+): (.*)$/su, 'GL.iNet {0} 返回错误 {1}: {2}'],
];

export function eventSummary(event: DeviceEvent, current?: Device): string {
  for (const [pattern, key] of eventFormats) {
    const match = pattern.exec(event.summary);
    if (match) return tr(key, getRecordedDeviceName(match[1], event.mac, current), ...match.slice(2));
  }
  return serverText(event.summary);
}

export function serverText(text?: string | null): string {
  if (!text || getLocale() === 'zh-CN') return text ?? '';
  const exact = tr(text);
  if (exact !== text || !/[\u3400-\u9fff]/u.test(text)) return exact;
  for (const [pattern, key] of errorFormats) {
    const match = pattern.exec(text);
    if (match) return tr(key, ...match.slice(1));
  }
  const rates = /^已设置 GL 客户端限速：下行 (.+) \/ 上行 (.+)$/u.exec(text);
  if (rates) return tr('已设置 GL 客户端限速：下行 {0} / 上行 {1}', tr(rates[1]), tr(rates[2]));
  if (text.startsWith('请先关闭 ')) {
    return tr('请先关闭 {0}', text.slice('请先关闭 '.length).split('、').map(label => tr(label)).join(', '));
  }
  // LastError can contain both pollers. Other wrappers enclose a controller or OS error.
  if (text.startsWith('路由器: ') && text.includes('；AdGuard Home: ')) {
    return text.split('；AdGuard Home: ').map((part, i) => (i ? 'AdGuard Home: ' : '') + serverText(part)).join(' · ');
  }
  const wrapped = /^(路由器|AdGuard Home|配置无效|上游配置无效|连接路由器失败|无法读取路由器日志响应|连接 AdGuard Home 失败)(?:：|: )(.*)$/su.exec(text);
  return wrapped ? tr(wrapped[1]) + ': ' + serverText(wrapped[2]) : text;
}
