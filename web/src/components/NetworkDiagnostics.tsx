import { tr } from '../i18n';
import { Cable, Gauge, Wifi } from 'lucide-react';
import type { ReactNode } from 'react';
import type { NetworkDiagnostics as Diagnostics } from '../types';
import { formatBytes, formatUptime } from '../utils/format';

const bytes = (value?: number) => (value === undefined ? '—' : formatBytes(value));
const counts = (rx?: number, tx?: number) => `↓ ${rx ?? '—'} · ↑ ${tx ?? '—'}`;
function Item({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-[11px] text-zinc-500">{label}</dt>
      <dd className="mt-0.5 break-words font-mono text-xs">{children}</dd>
    </div>
  );
}

export default function DiagnosticReadings({ data }: { data: Diagnostics }) {
  const ports = data.ports ?? [];
  const radios = data.radios ?? [];
  const w = data.wanCounters;
  return (
    <div className="divide-y divide-zinc-200 border-t border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
      {data.uplinks?.map((u, index) => (
        <section key={u.name} className="px-4 py-3">
          <h3 className="mb-2 text-xs font-medium">
            {index ? tr("其他默认出口") : tr("WAN 出口")} · <span className="font-mono">{u.device}</span>
          </h3>
          <dl className="grid grid-cols-2 gap-x-4 gap-y-2 sm:grid-cols-4">
            <Item label={tr("协议 / 接口")}>
              {u.proto.toUpperCase()} · {u.name}
            </Item>
            {u.ip && <Item label="IPv4">{u.ip}</Item>}
            {u.ipv6 && <Item label="IPv6">{u.ipv6}</Item>}
            {u.gateway && <Item label={tr("网关")}>{u.gateway}</Item>}
            {u.dns?.length ? <Item label={tr("DNS 服务器")}>{u.dns.join(' · ')}</Item> : null}
            <Item label={tr("接口在线时长")}>{formatUptime(u.uptime)}</Item>
            {!index && w && (
              <>
                <Item label={tr("累计收发 · {0}", data.counterDevice)}>
                  ↓ {bytes(w.rx_bytes)} · ↑ {bytes(w.tx_bytes)}
                </Item>
                <Item label={tr("丢包")}>{counts(w.rx_dropped, w.tx_dropped)}</Item>
                <Item label={tr("错误包")}>{counts(w.rx_errors, w.tx_errors)}</Item>
              </>
            )}
          </dl>
        </section>
      ))}
      {ports.length > 0 && (
        <section className="px-4 py-3">
          <h3 className="mb-2 flex items-center gap-1.5 text-xs font-medium">
            <Cable size={13} />{tr("以太网接口")}</h3>
          <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
            {ports.map((p) => (
              <div key={p.name} className="panel-subtle rounded-md px-2.5 py-2 text-[11px]">
                <div className="flex items-center gap-2">
                  <span
                    className={`h-1.5 w-1.5 rounded-full ${p.carrier ? 'bg-emerald-500' : 'bg-zinc-400'}`}
                  />
                  <strong className="font-mono">{p.name}</strong>
                  <span className="ml-auto">
                    {p.carrier
                      ? [
                          p.speed && p.speed > 0 ? p.speed + ' Mbps' : tr("已连接"),
                          p.duplex === 'full' ? tr("全双工") : p.duplex === 'half' ? tr("半双工") : '',
                        ]
                          .filter(Boolean)
                          .join(' · ')
                      : tr("无链路")}
                  </span>
                </div>
                {p.carrier && (
                  <div className="mt-1 font-mono text-zinc-500">
                    ↓ {bytes(p.counters.rx_bytes)} · ↑ {bytes(p.counters.tx_bytes)}
                  </div>
                )}
              </div>
            ))}
          </div>
        </section>
      )}
      {radios.length > 0 && (
        <section className="px-4 py-3">
          <h3 className="mb-2 flex items-center gap-1.5 text-xs font-medium">
            <Wifi size={13} />{tr("无线接口")}</h3>
          <div className="grid gap-x-4 gap-y-2 sm:grid-cols-2">
            {radios.map((r) => (
              <div key={r.device} className="min-w-0 text-xs">
                <div className="flex items-baseline gap-2">
                  <span className="truncate">{r.ssid || r.device}</span>
                  <span className="font-mono text-[10px] text-zinc-500">{r.device}</span>
                </div>
                <div className="mt-0.5 font-mono text-[10.5px] text-zinc-500">
                  {[
                    r.frequency ? r.frequency + ' MHz' : '',
                    r.channel ? tr("信道 ") + r.channel : '',
                    r.htmode !== 'unknown' && r.htmode,
                    r.txpower != null && r.txpower + ' dBm',
                    r.stationCount != null && tr("{0} 条链路", r.stationCount),
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
      <section className="px-4 py-3">
        <h3 className="mb-2 flex items-center gap-1.5 text-xs font-medium">
          <Gauge size={13} />{tr("系统资源")}</h3>
        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {data.load?.length ? (
            <Item label={tr("平均负载 · 1 / 5 / 15 分钟")}>
              {data.load.map((n) => n.toFixed(2)).join(' / ')}
            </Item>
          ) : null}
          {!!data.memoryTotal && (
            <Item label={tr("可用 / 总内存")}>
              {bytes(data.memoryAvailable)} / {bytes(data.memoryTotal)}
            </Item>
          )}
          {!!data.swapTotal && (
            <Item label={tr("剩余 / 总交换空间")}>
              {bytes(data.swapFree ?? 0)} / {bytes(data.swapTotal)}
            </Item>
          )}
          {data.connections != null && (
            <Item label={data.connectionLimit ? tr("跟踪的网络连接 / 上限") : tr("跟踪的网络连接")}>
              {data.connections}
              {data.connectionLimit ? ` / ${data.connectionLimit}` : ''}
            </Item>
          )}
          {data.leaseCount != null && (
            <Item label={tr("DHCP 租约 · IPv4 / IPv6")}>
              {data.leaseCount} / {data.lease6Count ?? '—'}
            </Item>
          )}
          {data.mounts?.map((m) => (
            <Item key={m.mount} label={m.mount + tr(" 可用 / 总空间")}>
              {bytes(m.avail)} / {bytes(m.size)}
            </Item>
          ))}
        </dl>
      </section>
    </div>
  );
}
