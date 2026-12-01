import { serverText } from '../utils/serverText';
import { tr } from '../i18n';
import { AnimatePresence, motion } from 'motion/react';
import { ArrowDown, ArrowUp, Pin } from 'lucide-react';
import type { Device } from '../types';
import { formatBps, getConnectionMeta, getDeviceDisplayName } from '../utils/format';
import { SiteLogo } from './BrandLogo';
import { HardwareIcon } from './HardwareIcon';
import { WirelessLinkStats } from './WirelessLinkStats';
import { Switch } from './Switch';

interface ClientTableProps {
  devices: Device[];
  selectedMac: string | null;
  busyMac: string | null;
  blockAvailable: boolean;
  blockNote: string;
  onSelect: (device: Device) => void;
  onToggleBlock: (device: Device) => void;
}

export function ClientTable({
  devices,
  selectedMac,
  busyMac,
  blockAvailable,
  blockNote,
  onSelect,
  onToggleBlock,
}: ClientTableProps) {
  const disabledReason = serverText(blockNote) || tr("当前无法禁止联网");

  return (
    <div className="panel rounded-lg overflow-hidden">
      {/* Precision Table Header */}
      <div className="hidden md:grid md:grid-cols-12 items-center px-4 h-9 bg-zinc-50/80 dark:bg-zinc-900/50 border-b border-zinc-200/80 dark:border-zinc-800 text-[11px] font-medium text-zinc-500 dark:text-zinc-400 select-none">
        <div className="col-span-3">{tr("终端设备")}</div>
        <div className="col-span-2">IP / MAC</div>
        <div className="col-span-2">{tr("接入链路")}</div>
        <div className="col-span-2">{tr("活跃应用 (DNS)")}</div>
        <div className="col-span-2 text-right">{tr("实时吞吐")}</div>
        <div className="col-span-1 text-right">{tr("联网")}</div>
      </div>

      <div className="divide-y divide-zinc-200/70 dark:divide-zinc-800/80">
        <AnimatePresence initial={false}>
          {devices.map((device) => {
            const name = getDeviceDisplayName(device);
            const conn = getConnectionMeta(device.connectionType);
            const down = formatBps(device.liveDownBps);
            const up = formatBps(device.liveUpBps);
            const isSelected = selectedMac === device.mac;
            const isBusy = busyMac === device.mac;
            const hasLimit = device.rateLimitDownKbps > 0 || device.rateLimitUpKbps > 0;
            const isBlocked = device.blocked;

            return (
              <motion.div
                key={device.mac}
                layout="position"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.15 }}
                onClick={() => onSelect(device)}
                className={`group grid grid-cols-1 md:grid-cols-12 items-center gap-2 md:gap-0 px-4 py-3 cursor-pointer transition-colors duration-100 ${
                  isSelected
                    ? 'bg-zinc-100/90 dark:bg-zinc-800/60'
                    : 'hover:bg-zinc-50/90 dark:hover:bg-zinc-900/45'
                } ${isBlocked ? 'opacity-75' : ''}`}
              >
                {/* Col 1: Device Identity */}
                <div className="md:col-span-3 flex items-center gap-3 min-w-0 pr-3">
                  <div className="relative flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-zinc-100 dark:bg-zinc-800/90 border border-zinc-200/80 dark:border-zinc-700/70 text-zinc-600 dark:text-zinc-300">
                    <HardwareIcon icon={device.displayIcon} size={18} />
                    <span
                      className={`absolute -top-0.5 -right-0.5 h-2 w-2 rounded-full ring-2 ring-white dark:ring-[#111113] ${
                        isBlocked
                          ? 'bg-red-500'
                          : device.online
                            ? 'bg-emerald-500'
                            : 'bg-amber-500 animate-pulse'
                      }`}
                    />
                  </div>

                  <div className="min-w-0 flex items-center gap-1.5">
                    <span className="truncate font-medium text-[13px] text-zinc-900 dark:text-zinc-100">
                      {name}
                    </span>
                    {device.staticIp && (
                      <Pin className="w-3 h-3 text-zinc-400 shrink-0" aria-label={tr("已绑定静态 IP")} />
                    )}
                    {hasLimit && (
                      <span className="shrink-0 rounded border border-amber-500/30 bg-amber-500/10 px-1 py-[1px] font-mono text-[10px] text-amber-600 dark:text-amber-400 tabular-nums">
                        ≤{Math.round(device.rateLimitDownKbps / 1000)}M
                      </span>
                    )}
                  </div>
                </div>

                {/* Col 2: IP & MAC */}
                <div className="md:col-span-2 font-mono text-[12px] tabular-nums pr-2">
                  <div className="text-zinc-800 dark:text-zinc-200">{device.ip || '—'}</div>
                  <div className="text-[10.5px] text-zinc-400 dark:text-zinc-500">
                    {device.mac}
                  </div>
                </div>

                {/* Col 3: Physical Link & Signal */}
                <div className="md:col-span-2 flex items-center gap-2.5 pr-2">
                  <span
                    className={`h-1.5 w-1.5 rounded-full shrink-0 ${
                      !device.online
                        ? 'bg-zinc-300 dark:bg-zinc-700'
                        : conn.isWifi
                          ? 'bg-sky-500'
                          : 'bg-zinc-500 dark:bg-zinc-400'
                    }`}
                  />
                  <div className="min-w-0">
                    <div className="text-[12px] font-medium text-zinc-800 dark:text-zinc-200">
                      {device.online ? conn.short : tr("离线")}
                    </div>
                    {conn.isWifi && device.online ? <WirelessLinkStats device={device}/> :
                      <div className="text-[10.5px] text-zinc-500">{conn.band}</div>}
                  </div>
                </div>

                {/* Col 4: Active Apps (Zero-Overhead AdGuard DPI with Built-in Logos) */}
                <div className="md:col-span-2 flex flex-wrap items-center gap-1 pr-2">
                  {device.topApps && device.topApps.length > 0 ? (
                    device.topApps.slice(0, 2).map((app) => (
                      <span
                        key={app.appId}
                        className="inline-flex items-center gap-1.5 rounded border border-zinc-200/80 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-900 px-1.5 py-0.5 text-[11px] text-zinc-700 dark:text-zinc-300 max-w-[114px]"
                      >
                        <SiteLogo appId={app.appId} size={12} />
                        <span className="truncate">{tr(app.appName).split(' ')[0]}</span>
                      </span>
                    ))
                  ) : (
                    <span className="text-[11px] text-zinc-400">—</span>
                  )}
                </div>

                {/* Col 5: Live Throughput */}
                <div className="md:col-span-2 text-right font-mono tabular-nums pr-2">
                  {isBlocked ? (
                    <span className="inline-block rounded bg-red-500/10 border border-red-500/20 px-1.5 py-0.5 font-sans text-[11px] font-medium text-red-600 dark:text-red-400">{tr("已禁止联网")}</span>
                  ) : (
                    <>
                      <div className="inline-flex items-center justify-end gap-1 text-[12px] text-zinc-900 dark:text-zinc-100">
                        <ArrowDown className="w-3 h-3 text-blue-600 dark:text-blue-400" />
                        <span>{down.value}</span>
                        <span className="text-[10.5px] text-zinc-400">{down.unit}</span>
                      </div>
                      <div className="flex items-center justify-end gap-1 text-[11px] text-zinc-500 dark:text-zinc-400">
                        <ArrowUp className="w-2.5 h-2.5 text-emerald-600 dark:text-emerald-400" />
                        <span>{up.value}</span>
                        <span className="text-[10px] text-zinc-400">{up.unit}</span>
                      </div>
                    </>
                  )}
                </div>

                {/* Col 6: Tactile Controls */}
                <div
                  className="md:col-span-1 flex items-center justify-end gap-2"
                  onClick={(e) => e.stopPropagation()}
                >
                  <div
                    title={
                      !blockAvailable
                        ? disabledReason
                        : isBlocked
                          ? tr("已禁止联网，点击恢复")
                          : tr("允许联网，点击禁止")
                    }
                  >
                    <Switch
                      checked={!device.blocked}
                      disabled={isBusy || !blockAvailable}
                      onChange={() => onToggleBlock(device)}
                    />
                  </div>
                </div>
              </motion.div>
            );
          })}
        </AnimatePresence>

        {devices.length === 0 && (
          <div className="py-12 text-center text-xs text-zinc-400">{tr("没有符合筛选条件的设备")}</div>
        )}
      </div>
    </div>
  );
}
