import { eventSummary } from '../utils/serverText';
import { getLocale, tr } from '../i18n';
import { useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import type { Device, DeviceEvent } from '../types';
import { formatClock, formatTimeAgo, getDeviceDisplayName, getRecordedDeviceName } from '../utils/format';
import { allTime, TimeRangeFilter } from './TimeRangeFilter';
import { HistoryPages, useRecordHistory } from './RecordHistory';
import { HardwareIcon } from './HardwareIcon';

interface TimelineRulesViewProps {
  events: DeviceEvent[];
  devices: Device[];
  onSelectDeviceByMac: (mac: string) => void;
}

type ControlTab = 'blocked' | 'limited' | 'reserved';

const TABS: { id: ControlTab; label: string; empty: string }[] = [
  { id: 'blocked', label: '禁止联网', empty: '没有被禁止联网的设备' },
  { id: 'limited', label: '限速', empty: '没有设置限速的设备' },
  { id: 'reserved', label: '保留 IP', empty: '没有保留 IP 的设备' },
];

function controlValue(tab: ControlTab, d: Device): string {
  switch (tab) {
    case 'blocked':
      return tr("黑名单");
    case 'limited': {
      const down = d.rateLimitDownKbps > 0 ? `↓ ${Math.round(d.rateLimitDownKbps / 1000)} Mbps` : '';
      const up = d.rateLimitUpKbps > 0 ? `↑ ${Math.round(d.rateLimitUpKbps / 1000)} Mbps` : '';
      return [down, up].filter(Boolean).join(' · ');
    }
    case 'reserved':
      return d.staticIp;
  }
}

export function TimelineRulesView({ events, devices, onSelectDeviceByMac }: TimelineRulesViewProps) {
  const [tab, setTab] = useState<ControlTab>('blocked');

  const [range,setRange] = useState(allTime);
  const history = useRecordHistory<DeviceEvent>('events',range);
  const displayed = history.active ? history.entries : events;

  const lists: Record<ControlTab, Device[]> = {
    blocked: devices.filter((d) => d.blocked),
    limited: devices.filter((d) => d.rateLimitDownKbps > 0 || d.rateLimitUpKbps > 0),
    reserved: devices.filter((d) => d.staticIp),
  };
  const current = lists[tab];

  return (
    <div className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
      {/* Left: control audit log */}
      <div className="panel rounded-lg overflow-hidden lg:col-span-7">
        <div className="px-4 py-3 border-b border-zinc-200 dark:border-zinc-800 flex items-center justify-between">
          <h2 className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">{tr("控制审计")}</h2>
          <span className="text-[11px] text-zinc-400 font-mono">GL.iNet API</span>
        </div>

        <div className="px-4 py-2"><TimeRangeFilter value={range} onChange={setRange}/></div>
        <div className="divide-y divide-zinc-100 dark:divide-zinc-800/80">
          {displayed.length === 0 && !history.loading && !history.error && (
            <div className="py-10 text-center text-xs text-zinc-400">{history.active ? tr("此时间范围内没有记录") : tr("还没有操作记录")}</div>
          )}
          {displayed.map((ev) => {
            const device = devices.find(d => d.mac === ev.mac);
            return (
              <div key={ev.id} className="px-4 py-3 space-y-1">
                <div className="flex items-center justify-between gap-2 text-xs">
                  <div className="flex items-center gap-2">
                    <span
                      className={`h-1.5 w-1.5 rounded-full ${
                        ev.severity === 'danger'
                          ? 'bg-red-500'
                          : ev.severity === 'warning'
                            ? 'bg-amber-500'
                            : ev.severity === 'success'
                              ? 'bg-emerald-500'
                              : 'bg-zinc-400'
                      }`}
                    />
                    <button
                      type="button"
                      onClick={() => onSelectDeviceByMac(ev.mac)}
                      className="font-medium text-zinc-900 dark:text-zinc-100 hover:underline cursor-pointer"
                    >
                      {getRecordedDeviceName(ev.deviceName, ev.mac, device)}
                    </button>
                    <span className="rounded bg-zinc-100 dark:bg-zinc-800 px-1.5 py-[1px] font-mono text-[10.5px] text-zinc-500">
                      {ev.eventType}
                    </span>
                  </div>
                  <span className="font-mono text-[11px] text-zinc-400 tabular-nums">
                    {history.active ? new Date(ev.timestamp).toLocaleString(getLocale(), { hour12:false }) : formatClock(ev.timestamp)} · {formatTimeAgo(ev.timestamp)}
                  </span>
                </div>

                <p className="text-xs text-zinc-600 dark:text-zinc-300 pl-3.5">{eventSummary(ev, device)}</p>

                {ev.commandHint && (
                  <div className="pl-3.5 pt-0.5">
                    <code className="block truncate rounded bg-zinc-50 dark:bg-zinc-900 border border-zinc-200/70 dark:border-zinc-800 px-2.5 py-1 font-mono text-[11px] text-zinc-500 dark:text-zinc-400">
                      {ev.commandHint}
                    </code>
                  </div>
                )}
              </div>
            );
          })}
        </div>
        <HistoryPages history={history}/>
      </div>

      {/* Right: what is currently enforced on the router (read back from GL) */}
      <div className="panel rounded-lg overflow-hidden lg:col-span-5">
        <div className="px-4 py-3 border-b border-zinc-200 dark:border-zinc-800">
          <h2 className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">{tr("路由器上的生效项")}</h2>
          <p className="mt-0.5 text-[11px] text-zinc-400">{tr("直接读取自 GL，和 GL 后台看到的一致")}</p>
        </div>

        <div className="grid grid-cols-3 border-b border-zinc-200 dark:border-zinc-800 text-center">
          {TABS.map((t) => {
            const active = tab === t.id;
            return (
              <button
                key={t.id}
                type="button"
                onClick={() => setTab(t.id)}
                className={`relative py-2.5 px-1 text-xs transition-colors cursor-pointer ${
                  active
                    ? 'font-semibold text-zinc-900 dark:text-zinc-100'
                    : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-300'
                }`}
              >
                <div>{tr(t.label)}</div>
                <div className="font-mono text-[11px] text-zinc-400 mt-0.5 tabular-nums">{tr("{0} 台", lists[t.id].length)}</div>
                {active && (
                  <motion.span
                    layoutId="controls-tab"
                    transition={{ type: 'spring', stiffness: 550, damping: 40 }}
                    className="absolute left-3 right-3 -bottom-[1px] h-[1.5px] bg-zinc-900 dark:bg-zinc-100"
                  />
                )}
              </button>
            );
          })}
        </div>

        <AnimatePresence mode="wait" initial={false}>
          <motion.div
            key={tab}
            initial={{ opacity: 0, y: 4 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.14 }}
            className="divide-y divide-zinc-100 dark:divide-zinc-800/80"
          >
            {current.length === 0 ? (
              <div className="py-10 text-center text-xs text-zinc-400">
                {tr(TABS.find((t) => t.id === tab)?.empty ?? '')}
              </div>
            ) : (
              current.map((d) => (
                <button
                  key={d.mac}
                  type="button"
                  onClick={() => onSelectDeviceByMac(d.mac)}
                  className="w-full flex items-center justify-between gap-3 px-4 py-2.5 text-left hover:bg-zinc-50 dark:hover:bg-zinc-900/50 cursor-pointer"
                >
                  <span className="flex items-center gap-2.5 min-w-0">
                    <HardwareIcon icon={d.displayIcon} size={16} />
                    <span className="min-w-0">
                      <span className="block truncate text-xs font-medium text-zinc-900 dark:text-zinc-100">
                        {getDeviceDisplayName(d)}
                      </span>
                      <span className="block font-mono text-[10.5px] text-zinc-400">{d.mac}</span>
                    </span>
                  </span>
                  <span className="shrink-0 font-mono text-[11px] text-zinc-600 dark:text-zinc-300 tabular-nums">
                    {controlValue(tab, d)}
                  </span>
                </button>
              ))
            )}
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
}
