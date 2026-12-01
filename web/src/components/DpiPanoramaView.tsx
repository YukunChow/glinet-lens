import { getLocale, tr } from '../i18n';
import { useMemo, useState } from 'react';
import { Pause, Play } from 'lucide-react';
import type { Device, DnsQueryRecord, DpiSummary } from '../types';
import { formatClock, getDnsVerdict, getRecordedDeviceName } from '../utils/format';
import { SiteLogo } from './BrandLogo';
import { allTime, TimeRangeFilter } from './TimeRangeFilter';
import { HistoryPages, useRecordHistory } from './RecordHistory';
import { UpstreamDNS } from './management/UpstreamDNS';
import { Switch } from './Switch';

interface DpiPanoramaViewProps {
  dpiSummary: DpiSummary;
  recentDns: DnsQueryRecord[];
  devices: Device[];
  onSelectDeviceByMac: (mac: string) => void;
  onToggleProtection: (enabled: boolean) => Promise<void>;
}

export function DpiPanoramaView({
  dpiSummary,
  recentDns,
  devices,
  onSelectDeviceByMac,
  onToggleProtection,
}: DpiPanoramaViewProps) {
  const [selectedAppId, setSelectedAppId] = useState<string | null>(null);
  const [domainView, setDomainView] = useState<'active' | 'blocked'>('active');
  const [statusFilter, setStatusFilter] = useState<'all' | 'allowed' | 'blocked'>('all');
  const [paused, setPaused] = useState(false);
  const [frozenDns, setFrozenDns] = useState<DnsQueryRecord[]>([]);

  const [range,setRange] = useState(allTime);
  const history = useRecordHistory<DnsQueryRecord>('dns',range,{
    app:selectedAppId || undefined, verdict:statusFilter==='all' ? undefined : statusFilter,
  });
  const liveStream = useMemo(() => {
    const base = paused ? frozenDns : recentDns;
    return base.filter((q) => {
      if (selectedAppId && q.appId !== selectedAppId) return false;
      if (statusFilter === 'allowed' && q.blocked) return false;
      if (statusFilter === 'blocked' && !q.blocked) return false;
      return true;
    });
  }, [paused, frozenDns, recentDns, selectedAppId, statusFilter]);

  const displayedStream = history.active ? history.entries : liveStream.slice(0,45);
  const domainList = domainView === 'active' ? dpiSummary.topDomains : dpiSummary.topBlocked;

  return (
    <div className="space-y-5">
      {/* Top 4-Cell Precision Metric Strip */}
      <div className="panel rounded-lg grid grid-cols-2 lg:grid-cols-4 divide-x divide-y lg:divide-y-0 divide-zinc-200 dark:divide-zinc-800">
        <div className="p-4">
          <div className="text-[11px] text-zinc-500">{tr("样本查询总数")}</div>
          <div className="mt-1 text-xl font-semibold font-mono tabular-nums text-zinc-900 dark:text-zinc-100">
            {dpiSummary.totalQueries.toLocaleString(getLocale())}
          </div>
        </div>

        <div className="p-4">
          <div className="text-[11px] text-zinc-500">{tr("追踪器与广告拦截")}</div>
          <div className="mt-1 flex items-baseline gap-2 font-mono tabular-nums">
            <span className="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
              {dpiSummary.blockRatePct.toFixed(1)}%
            </span>
            <span className="text-xs text-zinc-400">{tr("({0} 次)", dpiSummary.blockedQueries)}</span>
          </div>
        </div>

        <div className="p-4">
          <div className="text-[11px] text-zinc-500">{tr("平均上游解析耗时")}</div>
          <div className="mt-1 text-xl font-semibold font-mono tabular-nums text-zinc-900 dark:text-zinc-100">
            {dpiSummary.avgLatencyMs.toFixed(1)} <span className="text-xs font-normal text-zinc-400">ms</span>
          </div>
        </div>

        <div className="p-4 flex items-center justify-between">
          <div>
            <div className="text-[11px] text-zinc-500">{tr("AdGuard 过滤引擎")}</div>
            <div className="mt-1 text-[13px] font-medium text-zinc-900 dark:text-zinc-100">
              {dpiSummary.protectionActive ? tr("运行中") : tr("已暂停")}
            </div>
          </div>
          <Switch
            size="md"
            checked={dpiSummary.protectionActive}
            onChange={onToggleProtection}
          />
        </div>
      </div>

      <UpstreamDNS/>

      {/* Split Analytical Panel: Application Share + Domain Leaderboard */}
      <div className="panel rounded-lg grid grid-cols-1 lg:grid-cols-12 divide-y lg:divide-y-0 lg:divide-x divide-zinc-200 dark:divide-zinc-800">
        {/* Left: Application Distribution */}
        <div className="lg:col-span-7 p-4">
          <div className="flex items-center justify-between mb-3">
            <div className="flex items-center gap-2">
              <h3 className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">{tr("全网应用识别分布")}</h3>
              <span className="text-[11px] text-zinc-400">{tr("点击任意行过滤下方实时日志")}</span>
            </div>
            {selectedAppId && (
              <button
                type="button"
                onClick={() => setSelectedAppId(null)}
                className="text-[11px] text-zinc-500 hover:text-zinc-900 dark:hover:text-zinc-100 underline cursor-pointer"
              >{tr("清除过滤")}</button>
            )}
          </div>

          {/* Crisp Stacked Linear Bar */}
          <div className="flex h-2 w-full overflow-hidden rounded-xs bg-zinc-100 dark:bg-zinc-800 gap-[1px] mb-4">
            {dpiSummary.topApps.slice(0, 8).map((app) => (
              <button
                key={app.appId}
                type="button"
                onClick={() =>
                  setSelectedAppId(selectedAppId === app.appId ? null : app.appId)
                }
                style={{
                  width: `${Math.max(app.sharePct, 2)}%`,
                  backgroundColor: app.color,
                  opacity: selectedAppId && selectedAppId !== app.appId ? 0.25 : 1,
                }}
                title={`${tr(app.appName)}: ${app.sharePct.toFixed(1)}%`}
                className="h-full transition-opacity cursor-pointer"
              />
            ))}
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-x-6 divide-y sm:divide-y-0 divide-zinc-100 dark:divide-zinc-800/80">
            {dpiSummary.topApps.slice(0, 8).map((app) => {
              const active = selectedAppId === app.appId;
              return (
                <button
                  key={app.appId}
                  type="button"
                  onClick={() => setSelectedAppId(active ? null : app.appId)}
                  className={`flex items-center justify-between py-2 px-2 -mx-2 rounded-md text-left transition-colors cursor-pointer ${
                    active
                      ? 'bg-zinc-100 dark:bg-zinc-800'
                      : 'hover:bg-zinc-50 dark:hover:bg-zinc-900/60'
                  }`}
                >
                  <div className="flex items-center gap-2 min-w-0">
                    <SiteLogo appId={app.appId} size={15} />
                    <span className="truncate text-xs font-medium text-zinc-800 dark:text-zinc-200">
                      {tr(app.appName)}
                    </span>
                  </div>
                  <div className="font-mono text-[11.5px] text-zinc-500 tabular-nums shrink-0 pl-2">
                    <span className="text-zinc-900 dark:text-zinc-100 font-medium">
                      {app.sharePct.toFixed(0)}%
                    </span>{' '}
                    ({app.queryCount})
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {/* Right: Top Domains / Blocked Domains */}
        <div className="lg:col-span-5 p-4">
          <div className="flex items-center justify-between mb-3">
            <h3 className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">{tr("域名排行")}</h3>
            <div className="inline-flex rounded-md bg-zinc-100 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800 text-[11px]">
              <button
                type="button"
                onClick={() => setDomainView('active')}
                className={`rounded-[4px] px-2 py-0.5 font-medium cursor-pointer ${
                  domainView === 'active'
                    ? 'bg-white dark:bg-zinc-800 text-zinc-900 dark:text-zinc-100 shadow-2xs'
                    : 'text-zinc-500'
                }`}
              >{tr("高频解析")}</button>
              <button
                type="button"
                onClick={() => setDomainView('blocked')}
                className={`rounded-[4px] px-2 py-0.5 font-medium cursor-pointer ${
                  domainView === 'blocked'
                    ? 'bg-white dark:bg-zinc-800 text-zinc-900 dark:text-zinc-100 shadow-2xs'
                    : 'text-zinc-500'
                }`}
              >{tr("已拦截")}</button>
            </div>
          </div>

          <div className="divide-y divide-zinc-100 dark:divide-zinc-800/70">
            {domainList.slice(0, 6).map((dom) => {
              const count = domainView === 'blocked' ? dom.blockedCount : dom.queryCount;
              return (
                <div
                  key={dom.domain}
                  className="flex items-center justify-between gap-3 py-2 text-xs"
                >
                  <div className="flex items-center gap-2 min-w-0">
                    <SiteLogo appId={dom.appId} domain={dom.domain} size={14} />
                    <div className="truncate font-mono text-zinc-800 dark:text-zinc-200">
                      {dom.domain}
                    </div>
                  </div>
                  <span className="shrink-0 font-mono text-[11.5px] text-zinc-500 tabular-nums">{tr("{0} 次", count)}</span>
                </div>
              );
            })}
            {domainList.length === 0 && (
              <div className="py-8 text-center text-xs text-zinc-400">{tr("暂无数据")}</div>
            )}
          </div>
        </div>
      </div>

      {/* Engineered Real-Time DNS Query Log Table */}
      <div className="panel rounded-lg overflow-hidden">
        <div className="px-4 py-2.5 border-b border-zinc-200 dark:border-zinc-800 flex flex-wrap items-center justify-between gap-3 bg-zinc-50/50 dark:bg-zinc-900/40">
          <div className="flex items-center gap-2">
            <span
              className={`h-2 w-2 rounded-full ${
                paused ? 'bg-amber-500' : 'bg-emerald-500'
              }`}
            />
            <span className="text-xs font-semibold text-zinc-900 dark:text-zinc-100">
              {history.active ? tr("DNS 查询历史") : tr("实时 DNS 查询日志")}
            </span>
          </div>

          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-md bg-zinc-100 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800 text-[11px]">
              {(
                [
                  { id: 'all', label: tr("全部") },
                  { id: 'allowed', label: tr("放行") },
                  { id: 'blocked', label: tr("拦截") },
                ] as const
              ).map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setStatusFilter(t.id)}
                  className={`rounded-[4px] px-2.5 py-0.5 font-medium cursor-pointer ${
                    statusFilter === t.id
                      ? 'bg-white dark:bg-zinc-800 text-zinc-900 dark:text-zinc-100 shadow-2xs'
                      : 'text-zinc-500'
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {!history.active && <button
              type="button"
              onClick={() => {
                if (!paused) {
                  setFrozenDns(recentDns);
                  setPaused(true);
                } else {
                  setPaused(false);
                }
              }}
              className="inline-flex items-center gap-1 rounded-md border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-2.5 py-1 text-[11px] font-medium text-zinc-700 dark:text-zinc-300 hover:bg-zinc-50 dark:hover:bg-zinc-800 cursor-pointer"
            >
              {paused ? <Play className="w-3 h-3" /> : <Pause className="w-3 h-3" />}
              {paused ? tr("继续") : tr("暂停")}
            </button>}
          </div>
        </div>

        <div className="px-4 py-2"><TimeRangeFilter value={range} onChange={setRange}/></div>
        {/* Column Header */}
        <div className="hidden md:grid md:grid-cols-12 px-4 h-8 items-center border-b border-zinc-200/80 dark:border-zinc-800 text-[11px] text-zinc-400 font-medium">
          <div className="col-span-2">{tr("时间 / 状态")}</div>
          <div className="col-span-2">{tr("来源终端")}</div>
          <div className="col-span-2">{tr("归属应用")}</div>
          <div className="col-span-4">{tr("请求域名 / 实际上游")}</div>
          <div className="col-span-2 text-right">{tr("记录 / 耗时")}</div>
        </div>

        <div className="divide-y divide-zinc-100 dark:divide-zinc-800/70 max-h-[420px] overflow-y-auto">
          {displayedStream.map((q) => {
            const matchedDev = devices.find(
              (d) => d.mac === q.clientMac || d.ip === q.clientIp
            );
            const verdict = getDnsVerdict(q);
            return (
              <div
                key={q.id}
                className="grid grid-cols-1 md:grid-cols-12 items-center gap-1 md:gap-0 px-4 py-2 text-xs hover:bg-zinc-50/80 dark:hover:bg-zinc-900/40"
              >
                <div className="md:col-span-2 flex items-center gap-2 font-mono text-[11px] tabular-nums">
                  <span className="text-zinc-400">{history.active ? new Date(q.timestamp).toLocaleString(getLocale(),{hour12:false}) : formatClock(q.timestamp)}</span>
                  <span
                    title={verdict.title}
                    className={`rounded px-1 py-[1px] text-[10px] font-medium cursor-help ${
                      verdict.tone === 'block'
                        ? 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20'
                        : verdict.tone === 'rewrite'
                          ? 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border border-sky-500/20'
                          : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-400'
                    }`}
                  >
                    {verdict.label}
                  </span>
                </div>

                <div className="md:col-span-2 pr-2 truncate">
                  <button
                    type="button"
                    onClick={() => matchedDev && onSelectDeviceByMac(matchedDev.mac)}
                    className="truncate font-medium text-zinc-800 dark:text-zinc-200 hover:underline cursor-pointer"
                  >
                    {getRecordedDeviceName(q.deviceName, q.clientMac, matchedDev) || q.clientIp}
                  </button>
                </div>

                <div className="md:col-span-2 flex items-center gap-1.5 pr-2 truncate text-zinc-700 dark:text-zinc-200">
                  <SiteLogo appId={q.appId} domain={q.domain} size={15} />
                  <span className="truncate">{tr(q.appName)}</span>
                </div>

                <div className="md:col-span-4 truncate font-mono text-[12px] text-zinc-900 dark:text-zinc-100 pr-2">
                  <div className="truncate">{q.domain}</div>
                  <div title={q.upstream} className="truncate text-[10.5px] text-zinc-500">{q.upstream || tr("未记录上游")}</div>
                </div>

                <div className="md:col-span-2 text-right font-mono text-[11px] text-zinc-500 tabular-nums">
                  <span className="text-zinc-400 mr-2">{q.queryType}</span>
                  <span>{q.elapsedMs.toFixed(1)} ms</span>
                </div>
              </div>
            );
          })}

          {displayedStream.length === 0 && !history.loading && !history.error && (
            <div className="py-12 text-center text-xs text-zinc-400">{tr("当前筛选条件下无记录")}</div>
          )}
        </div>
        <HistoryPages history={history}/>
      </div>
    </div>
  );
}
