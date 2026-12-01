import { tr } from '../i18n';
import type { Device, WiFiLink } from '../types';

function rssi(link: WiFiLink) {
  return link.signal != null && link.signal >= -127 && link.signal < 0 ? link.signal : undefined;
}

function rate(kbps?: number) {
  if (!kbps || kbps <= 0) return '—';
  return (kbps / 1000).toLocaleString('en-US', { maximumFractionDigits: 3, useGrouping: false });
}

// Both directions and the signal are from the same observed link. AP TX is client download.
export function WirelessLinkStats({ device }: { device: Device }) {
  if (!device.online || !device.connectionType.startsWith('wifi_')) return null;
  const links = device.wifiLinks ?? [];
  const best = links.reduce<WiFiLink | undefined>(
    (current, link) =>
      !current || (rssi(link) ?? -Infinity) > (rssi(current) ?? -Infinity) ? link : current,
    undefined,
  );
  const detail = (best ? ' · ' + best.device : '') + (links.length > 1 ? tr(" · 显示信号最强的链路") : '');
  return (
    <span className="block min-w-0 text-[10px] leading-snug tabular-nums">
      <SignalReading signal={best && rssi(best)} detail={detail} />
      {best && (
        <span
          className="flex flex-wrap gap-x-1 text-zinc-600 dark:text-zinc-400"
          title={tr("终端协商速率，↓ 下行，↑ 上行")}
        >
          <span>{tr("协商")}</span>
          <span>↓{rate(best.txKbps)}</span>
          <span>↑{rate(best.rxKbps)}</span>
          <span>Mbps</span>
        </span>
      )}
    </span>
  );
}

export function SignalReading({ signal, detail = '' }: { signal?: number; detail?: string }) {
  const level = signal == null ? 0 : signal >= -67 ? 3 : signal >= -75 ? 2 : 1;
  const tone = [
    'text-zinc-500',
    'text-red-700 dark:text-red-400',
    'text-amber-700 dark:text-amber-400',
    'text-emerald-700 dark:text-emerald-400',
  ][level];
  const label = [tr("信号暂缺"), tr("信号弱"), tr("信号一般"), tr("信号良好")][level];
  return (
    <span
      className={'inline-flex items-center gap-1 font-medium ' + tone}
      title={label + detail + tr("（绿 ≥ −67 dBm，黄 ≥ −75 dBm，红 < −75 dBm）")}
    >
      <span aria-hidden="true" className="inline-flex h-2.5 items-end gap-px">
        {[1, 2, 3].map((i) => (
          <span
            key={i}
            className={'w-[3px] rounded-[1px] bg-current ' + (i > level ? 'opacity-25' : '')}
            style={{ height: i * 3 }}
          />
        ))}
      </span>
      {signal == null ? (
        label
      ) : (
        <>
          <span className="sr-only">{label} </span>
          {signal} dBm
        </>
      )}
    </span>
  );
}
