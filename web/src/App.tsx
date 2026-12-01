import { RouterVitals } from './components/RouterVitals';
import { LanguageToggle } from './components/LanguageToggle';
import { eventSummary, serverText } from './utils/serverText';
import { readPreference, tr, useLanguage, writePreference } from './i18n';
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import {
  Activity,
  AlertCircle,
  ScrollText,
  ArrowLeftRight,
  CalendarClock,
  ShieldCheck,
  Globe,
  List,
  Moon,
  Network,
  Search,
  SlidersHorizontal,
  Sun,
  Terminal,
} from 'lucide-react';
import type { DashboardSnapshot, Device, DeviceEvent, IdentityPatch } from './types';
import { formatBps, formatUptime, getDeviceDisplayName, getRecordedDeviceName } from './utils/format';
import { AnimatedNumber } from './components/AnimatedNumber';
import { TelemetryChart } from './components/TelemetryChart';
import { ClientTable } from './components/DeviceCard';
import { DeviceInspector } from './components/DeviceInspector';
import { SettingsModal } from './components/SettingsModal';
import { Switch } from './components/Switch';
import { AccelerationSwitch } from './components/management/AccelerationSwitch';
import { RouterLogo } from './components/RouterLogo';
import { NetworkDetailPanel } from './components/NetworkDetailPanel';
import { NetworkLatency } from './components/NetworkLatency';
import { SetupEmptyState } from './components/SetupEmptyState';
import { TopologyView } from './components/TopologyView';

const DpiPanoramaView = lazy(() => import('./components/DpiPanoramaView').then(m => ({ default: m.DpiPanoramaView })));
const TimelineRulesView = lazy(() => import('./components/TimelineRulesView').then(m => ({ default: m.TimelineRulesView })));
const RouterLogsView = lazy(() => import('./components/RouterLogsView').then(m => ({ default: m.RouterLogsView })));

const FirewallRules = lazy(() => import('./components/management/FirewallRules').then(m => ({ default: m.FirewallRules })));
const NetworkSchedules = lazy(() => import('./components/management/NetworkControls').then(m => ({ default: m.NetworkSchedules })));

const navItems = [
  { id: 'overview', label: '终端与网络', title: '终端与实时状态', icon: Activity },
  { id: 'dpi', label: 'DNS 流量分析', title: 'AdGuard Home 流量与域名分析', icon: Globe },
  { id: 'port-forwards', label: '端口转发', title: '端口转发', icon: ArrowLeftRight },
  { id: 'acl', label: '访问控制', title: '访问控制', icon: ShieldCheck },
  { id: 'schedules', label: '定时任务', title: '定时任务', icon: CalendarClock },
  { id: 'timeline', label: '审计与规则', title: '漫游事件与隔离规则', icon: Terminal },
  { id: 'logs', label: '路由器日志', title: '路由器日志', icon: ScrollText },
] as const;
function routeFromLocation() {
  const [tab, query] = window.location.hash.slice(1).split('?');
  const params = new URLSearchParams(query);
  return { tab: navItems.find(t => t.id === tab) || navItems[0], deviceIP: params.get('device') || '' };
}
type BandFilter = 'all' | 'wifi_5g' | 'wifi_2g' | 'wired' | 'controlled';

interface ToastItem {
  id: number;
  title: string;
  hint?: string;
  tone: 'success' | 'warning' | 'danger' | 'info';
}

export function App() {
  const language = useLanguage();
  const [snapshot, setSnapshot] = useState<DashboardSnapshot | null>(null);
  const [wsConnected, setWsConnected] = useState(false);
  const [route, setRoute] = useState(routeFromLocation);
  const activeTab = route.tab.id;
  const [throughput, setThroughput] = useState<'wan' | 'clients'>('wan');
  const [bandFilter, setBandFilter] = useState<BandFilter>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [clientView, setClientView] = useState<'list' | 'topology'>(() =>
    readPreference('glinet-lens-client-view') === 'topology' ? 'topology' : 'list'
  );
  useEffect(() => {
    writePreference('glinet-lens-client-view', clientView);
  }, [clientView]);
  const [selectedMac, setSelectedMac] = useState<string | null>(null);
  const [busyMac, setBusyMac] = useState<string | null>(null);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [darkMode, setDarkMode] = useState<boolean>(() => {
    return readPreference('glinet-lens-theme') === 'dark';
  });
  const [toasts, setToasts] = useState<ToastItem[]>([]);

  const pushToast = useCallback(
    (title: string, tone: ToastItem['tone'] = 'info', hint?: string) => {
      const id = Date.now() + Math.random();
      setToasts((prev) => [...prev.slice(-2), { id, title, tone, hint }]);
      setTimeout(() => {
        setToasts((prev) => prev.filter((t) => t.id !== id));
      }, 3200);
    },
    []
  );

  useEffect(() => {
    document.documentElement.classList.toggle('dark', darkMode);
    writePreference('glinet-lens-theme', darkMode ? 'dark' : 'light');
  }, [darkMode]);

  // Keep direct links, browser history and keyboard shortcuts in sync.
  useEffect(() => {
    const onHash = () => {
      if (window.location.hash.split('?')[0] === '#acceleration') {
        window.history.replaceState(window.history.state, '', '#overview');
      }
      setRoute(routeFromLocation());
    };
    onHash();
    window.addEventListener('hashchange', onHash);
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || e.metaKey || e.ctrlKey) return;
      const tab = e.key === '8' ? 'schedules' : navItems[Number(e.key) - 1]?.id;
      if (tab) window.location.hash = tab;
    };
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('keydown', onKey);
      window.removeEventListener('hashchange', onHash);
    };
  }, []);

  const fetchSnapshot = useCallback(async () => {
    try {
      const res = await fetch('/api/snapshot');
      if (res.ok) {
        const data: DashboardSnapshot = await res.json();
        setSnapshot(data);
      }
    } catch {
      // Reconnect handled by WebSocket loop
    }
  }, []);

  useEffect(() => {
    fetchSnapshot();

    let ws: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    const disconnect = () => {
      if (retryTimer !== null) clearTimeout(retryTimer);
      retryTimer = null;
      if (ws) {
        ws.onopen = ws.onmessage = ws.onclose = null;
        ws.close();
        ws = null;
      }
    };

    const connect = () => {
      if (document.hidden || ws) return;
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      ws = new WebSocket(`${proto}//${window.location.host}/api/ws`);

      ws.onopen = () => setWsConnected(true);
      ws.onclose = () => {
        ws = null;
        setWsConnected(false);
        if (!document.hidden) retryTimer = setTimeout(connect, 2000);
      };
      ws.onmessage = (evt) => {
        try {
          const msg = JSON.parse(evt.data);
          if (msg.type === 'snapshot' && msg.payload) {
            setSnapshot(msg.payload as DashboardSnapshot);
          } else if (msg.type === 'event' && msg.payload) {
            const ev = msg.payload as DeviceEvent;
            if (ev.eventType === 'wifi_roam') {
              pushToast(`${getRecordedDeviceName(ev.deviceName, ev.mac)}: ${eventSummary(ev)}`, 'success');
            }
          }
        } catch {
          // Ignore malformed WS message
        }
      };
    };

    const onVisibility = () => {
      if (document.hidden) {
        disconnect();
        setWsConnected(false);
      } else {
        connect();
      }
    };
    document.addEventListener('visibilitychange', onVisibility);
    connect();
    return () => {
      document.removeEventListener('visibilitychange', onVisibility);
      disconnect();
    };
  }, [fetchSnapshot, pushToast]);

  const selectedDevice = useMemo(() => {
    if (!selectedMac || !snapshot) return null;
    return snapshot.devices.find((d) => d.mac === selectedMac) ?? null;
  }, [selectedMac, snapshot]);

  const board = snapshot?.board;
  const configured = !!snapshot?.configured;
  // Router facts are only meaningful once the router has actually been read.
  const boardKnown = configured && !!board?.model;

  const reportAcceleration = useCallback((enabled: boolean) => {
    setSnapshot(current => current && ({
      ...current, board: { ...current.board, networkAccel: enabled },
    }));
    pushToast(enabled ? tr("网络加速已开启") : tr("网络加速已关闭"), 'success');
  }, [pushToast]);

  // First run: open the setup dialog once; closing it leaves the empty-state page with its own button.
  const setupPrompted = useRef(false);
  useEffect(() => {
    if (snapshot && !configured && !setupPrompted.current) {
      setupPrompted.current = true;
      setSettingsOpen(true);
    }
  }, [snapshot, configured]);

  const filteredDevices = useMemo(() => {
    if (!snapshot) return [];
    const q = searchQuery.trim().toLowerCase();
    return snapshot.devices.filter((d) => {
      if (
        bandFilter === 'wifi_5g' &&
        d.connectionType !== 'wifi_5g' &&
        d.connectionType !== 'wifi_6g' &&
        d.connectionType !== 'wifi_mlo'
      ) {
        return false;
      }
      if (bandFilter === 'wifi_2g' && d.connectionType !== 'wifi_2g') return false;
      if (bandFilter === 'wired' && d.connectionType !== 'wired') return false;
      if (bandFilter === 'controlled' && !d.blocked && d.rateLimitDownKbps <= 0 && d.rateLimitUpKbps <= 0) {
        return false;
      }
      if (!q) return true;
      return (
        getDeviceDisplayName(d).toLowerCase().includes(q) ||
        d.ip.toLowerCase().includes(q) ||
        d.mac.toLowerCase().includes(q) ||
        d.vendor.toLowerCase().includes(q) ||
        d.topApps.some((a) => tr(a.appName).toLowerCase().includes(q))
      );
    });
  }, [snapshot, bandFilter, searchQuery, language]);

  const handleToggleBlock = async (device: Device) => {
    if (!board?.blockAvailable) {
      pushToast(serverText(board?.blockNote) || tr("当前无法禁止联网"), 'warning');
      return;
    }
    setBusyMac(device.mac);
    try {
      const nextBlocked = !device.blocked;
      const res = await fetch(`/api/devices/${encodeURIComponent(device.mac)}/block`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ blocked: nextBlocked }),
      });
      const data = await res.json();
      if (res.ok) {
        pushToast(
          nextBlocked
            ? tr("已禁止 {0} 联网", getDeviceDisplayName(device))
            : tr("已恢复 {0} 联网", getDeviceDisplayName(device)),
          nextBlocked ? 'danger' : 'success',
          data.event?.commandHint
        );
        await fetchSnapshot();
      } else {
        pushToast(serverText(data.error) || tr("操作失败"), 'danger');
      }
    } finally {
      setBusyMac(null);
    }
  };

  const handleRateLimit = async (device: Device, downKbps: number, upKbps: number) => {
    if (!board?.rateLimitAvailable) {
      pushToast(serverText(board?.rateLimitNote) || tr("当前无法限速"), 'warning');
      return;
    }
    const res = await fetch(`/api/devices/${encodeURIComponent(device.mac)}/ratelimit`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ downKbps, upKbps }),
    });
    const data = await res.json();
    if (res.ok) {
      pushToast(
        downKbps > 0
          ? tr("{0} 下行限速 {1} Mbps", getDeviceDisplayName(device), Math.round(downKbps / 1000))
          : tr("{0} 已解除限速", getDeviceDisplayName(device)),
        'info',
        data.event?.commandHint
      );
      await fetchSnapshot();
    } else {
      pushToast(serverText(data.error) || tr("限速设置失败"), 'danger');
    }
  };

  const handleSaveIdentity = async (device: Device, patch: IdentityPatch): Promise<boolean> => {
    try {
      const res = await fetch(`/api/devices/${encodeURIComponent(device.mac)}/identity`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(patch),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        pushToast(serverText(data.error) || tr("保存失败"), 'danger');
        return false;
      }
      pushToast(data.event?.summary ? eventSummary(data.event, device) : tr("已更新 {0}", getDeviceDisplayName(device)), 'success', data.event?.commandHint);
      await fetchSnapshot();
      return true;
    } catch {
      pushToast(tr("保存失败：无法连接控制器"), 'danger');
      return false;
    }
  };

  const handleToggleProtection = async (enabled: boolean) => {
    const res = await fetch('/api/adguard/protection', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled }),
    });
    if (res.ok) {
      pushToast(
        enabled ? tr("AdGuard Home 过滤已启用") : tr("AdGuard Home 过滤已暂停"),
        enabled ? 'success' : 'warning'
      );
      await fetchSnapshot();
    }
  };

  if (!snapshot) {
    return (
      <div className="min-h-screen flex items-center justify-center text-xs text-zinc-400 font-mono">
        {tr('正在连接 GL.iNet Lens…')}
      </div>
    );
  }

  const hasWAN = !!snapshot.board.network?.wanCounters && !!snapshot.board.network?.uplinks?.length;
  const showWAN = throughput === 'wan' && hasWAN;
  const measured = snapshot.latestPoint.wan;
  const samplingWAN = showWAN && !measured;
  const wanDown = formatBps(showWAN ? measured?.rxBps ?? 0 : snapshot.latestPoint.wanRxBps);
  const wanUp = formatBps(showWAN ? measured?.txBps ?? 0 : snapshot.latestPoint.wanTxBps);
  // Only consecutive readings from this interface form a WAN curve. Legacy rows are client totals.
  const wanHistory: { timestamp: number; wanRxBps: number; wanTxBps: number }[] = [];
  if (showWAN && measured) {
    for (const p of snapshot.history) {
      const w = p.wan;
      if (!w || w.router !== measured.router || w.device !== measured.device) {
        wanHistory.length = 0;
      } else if (wanHistory[wanHistory.length-1]?.timestamp !== w.timestamp) {
        wanHistory.push({ timestamp: w.timestamp, wanRxBps: w.rxBps, wanTxBps: w.txBps });
      }
    }
  }

  const countByBand = {
    all: snapshot.devices.length,
    wifi_5g: snapshot.devices.filter(
      (d) => d.connectionType === 'wifi_5g' || d.connectionType === 'wifi_6g' || d.connectionType === 'wifi_mlo'
    ).length,
    wifi_2g: snapshot.devices.filter((d) => d.connectionType === 'wifi_2g').length,
    wired: snapshot.devices.filter((d) => d.connectionType === 'wired').length,
    controlled: snapshot.devices.filter((d) => d.blocked || d.rateLimitDownKbps > 0 || d.rateLimitUpKbps > 0).length,
  };

  return (
    <div className="min-h-screen flex flex-col lg:flex-row">
      {/* Left Architectural Rail (Desktop Sidebar / Mobile Topbar) */}
      <aside className="lg:w-[220px] shrink-0 px-3 py-3 lg:py-4 flex flex-col justify-between gap-5 lg:sticky lg:top-0 lg:h-screen lg:overflow-y-auto border-b lg:border-b-0 border-zinc-200/80 dark:border-zinc-800/80 select-none">
        <div className="space-y-5">
          {/* Brand: router mark whose screen shows live-sync state */}
          <div
            className="px-2 flex items-center gap-2.5 min-w-0"
            title={wsConnected ? tr("实时同步正常") : tr("连接中断，重连中")}
          >
            <RouterLogo size={30} live={wsConnected} />
            <div className="min-w-0">
              <div className="whitespace-nowrap font-semibold text-[13px] tracking-tight text-zinc-900 dark:text-zinc-100 leading-none">
                GL.iNet <span className="font-normal text-zinc-500 dark:text-zinc-400">Lens</span>
              </div>
              <div className="mt-1 truncate text-[11px] text-zinc-500 dark:text-zinc-400">
                {snapshot.board.hostname || (configured ? tr("连接中…") : tr("未连接"))}
              </div>
            </div>
          </div>

          {/* Navigation Items */}
          <nav className="flex lg:flex-col gap-1 overflow-x-auto">
            {navItems.map((item) => {
              const Icon = item.icon;
              const active = activeTab === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => { window.location.hash = item.id; }}
                  aria-current={active ? 'page' : undefined}
                  className={`relative flex items-center rounded-md px-2.5 py-1.5 text-left text-[12.5px] font-medium transition-colors cursor-pointer shrink-0 ${
                    active
                      ? 'text-zinc-900 dark:text-zinc-100'
                      : 'text-zinc-500 hover:text-zinc-900 dark:hover:text-zinc-200'
                  }`}
                >
                  {active && (
                    <motion.span
                      layoutId="sidebar-active-bg"
                      transition={{ type: 'spring', stiffness: 560, damping: 40 }}
                      className="absolute inset-0 rounded-md bg-white dark:bg-zinc-800/90 shadow-2xs border border-zinc-200/80 dark:border-zinc-700/70"
                    />
                  )}
                  <span className="relative z-10 flex items-center gap-2">
                    <Icon className="w-3.5 h-3.5 opacity-75" strokeWidth={1.75} />
                    <span>{tr(item.label)}</span>
                  </span>
                </button>
              );
            })}
          </nav>

          {/* One-shot latency to the router and common sites (async, never blocks page load) */}
          <div className="hidden lg:block pt-4 border-t border-zinc-200/70 dark:border-zinc-800/80">
            <NetworkLatency />
          </div>
        </div>

        {/* Sidebar Bottom Controls */}
        <div className="flex flex-col gap-2 px-1 lg:pt-4 lg:border-t border-zinc-200/70 dark:border-zinc-800/80">
          <button
            type="button"
            onClick={() => setSettingsOpen(true)}
            className="hidden lg:flex items-center justify-between rounded-md border border-zinc-200/90 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-700 dark:text-zinc-300 hover:border-zinc-300 dark:hover:border-zinc-700 transition-colors cursor-pointer"
          >
            <span className="flex items-center gap-1.5 min-w-0" title={serverText(snapshot.lastError) || undefined}>
              <span
                className={`h-1.5 w-1.5 shrink-0 rounded-full ${
                  !configured ? 'bg-zinc-400' : snapshot.lastError ? 'bg-red-500' : 'bg-emerald-500'
                }`}
              />
              <span className="font-medium shrink-0">
                {!configured ? tr("未配置") : snapshot.lastError ? tr("连接异常") : tr("已连接")}
              </span>
              {configured && (
                <span className="truncate text-[10.5px] text-zinc-400">
                  {['GL.iNet', snapshot.adguardEnabled && 'AdGuard'].filter(Boolean).join(' · ')}
                </span>
              )}
            </span>
            <SlidersHorizontal className="w-3.5 h-3.5 text-zinc-400" />
          </button>

          <div className="hidden lg:grid grid-cols-2 rounded-md bg-zinc-200/60 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800 text-[11px]">
            <button
              type="button"
              onClick={() => setDarkMode(false)}
              className={`flex items-center justify-center gap-1 rounded-[4px] py-1 font-medium transition-colors cursor-pointer ${
                !darkMode
                  ? 'bg-white text-zinc-900 shadow-2xs'
                  : 'text-zinc-500 hover:text-zinc-300'
              }`}
            >
              <Sun className="w-3 h-3" />{tr("浅色")}</button>
            <button
              type="button"
              onClick={() => setDarkMode(true)}
              className={`flex items-center justify-center gap-1 rounded-[4px] py-1 font-medium transition-colors cursor-pointer ${
                darkMode
                  ? 'bg-zinc-800 text-zinc-100 shadow-2xs'
                  : 'text-zinc-500 hover:text-zinc-800'
              }`}
            >
              <Moon className="w-3 h-3" />{tr("深色")}</button>
          </div>

          {/* Router facts, kept at the very bottom */}
          <div className="px-1 lg:pt-3 lg:mt-1 lg:border-t border-zinc-200/70 dark:border-zinc-800/80 lg:space-y-1.5 text-[11px]">
            <div className="hidden lg:flex items-center justify-between text-zinc-500">
              <span>{tr("设备型号")}</span>
              <span
                className="text-zinc-800 dark:text-zinc-300 truncate max-w-[118px]"
                title={snapshot.board.model}
              >
                {snapshot.board.model.replace(/^GL\.iNet\s+/, '') || '—'}
              </span>
            </div>
            <div className="hidden lg:flex items-center justify-between text-zinc-500">
              <span>{tr("固件版本")}</span>
              <span className="font-mono text-zinc-700 dark:text-zinc-300" title={snapshot.board.openwrtVersion}>
                {snapshot.board.firmwareVersion || '—'}
              </span>
            </div>
            <AccelerationSwitch enabled={boardKnown ? snapshot.board.networkAccel : null} onReported={reportAcceleration}/>
            <div className="hidden lg:flex items-center justify-between text-zinc-500">
              <span>{tr("运行时间")}</span>
              <span className="font-mono text-zinc-700 dark:text-zinc-300 tabular-nums">
                {snapshot.board.uptimeSeconds ? formatUptime(snapshot.board.uptimeSeconds) : '—'}
              </span>
            </div>
            <div className="hidden lg:flex items-center justify-between text-zinc-500">
              <span>WAN IP</span>
              <span className="font-mono text-zinc-700 dark:text-zinc-300 tabular-nums">
                {snapshot.board.wanIp || '—'}
              </span>
            </div>
          </div>
        </div>
      </aside>

      {/* Main Framed Workspace Canvas */}
      <div className="flex-1 lg:p-2 min-w-0">
        <div className="panel lg:rounded-xl min-h-[calc(100vh-16px)] flex flex-col">
          {/* Workspace Top Bar */}
          <header className="min-h-12 py-1.5 px-3 sm:px-5 border-b border-zinc-200/80 dark:border-zinc-800 flex items-center justify-between gap-4">
            <div className="order-1 mr-auto flex min-w-0 items-center gap-2.5">
              <h1 className="text-[13.5px] font-semibold text-zinc-900 dark:text-zinc-100">
                {configured ? tr(route.tab.title) : tr("开始使用")}
              </h1>
              <span className="hidden sm:inline-block text-[11px] text-zinc-400 font-mono">
                {snapshot.board.lanIp}
              </span>
            </div>

            {boardKnown && <RouterVitals board={snapshot.board} temperature={snapshot.latestPoint.tempCelsius} />}
            <div className="order-2 flex shrink-0 items-center gap-2 md:order-3">
              <LanguageToggle />
              <button
                type="button"
                onClick={() => setSettingsOpen(true)}
                aria-label={tr("连接设置")}
                title={tr("连接设置")}
                className="lg:hidden rounded-md border border-zinc-200 dark:border-zinc-800 p-1.5 text-xs text-zinc-700 dark:text-zinc-300"
              >
                <SlidersHorizontal size={14} />
              </button>
              <button
                type="button"
                onClick={() => setDarkMode(!darkMode)}
                aria-label={darkMode ? tr("浅色") : tr("深色")}
                className="lg:hidden rounded-md border border-zinc-200 dark:border-zinc-800 p-1.5 text-zinc-600 dark:text-zinc-300"
              >
                {darkMode ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
              </button>

            </div>
          </header>

          {/* Poll errors (wrong address, password, router offline) */}
          {configured && snapshot.lastError && (
            <div className="px-5 py-2.5 border-b border-red-500/20 bg-red-500/[0.05] flex flex-wrap items-center justify-between gap-2 text-xs text-zinc-700 dark:text-zinc-300">
              <div className="flex items-center gap-2 min-w-0">
                <AlertCircle className="w-3.5 h-3.5 text-red-600 dark:text-red-400 shrink-0" />
                <span className="truncate" title={serverText(snapshot.lastError)}>{tr("连接异常：{0}", serverText(snapshot.lastError))}</span>
              </div>
              <button
                type="button"
                onClick={() => setSettingsOpen(true)}
                className="text-[11px] font-medium text-zinc-900 dark:text-zinc-100 underline cursor-pointer shrink-0"
              >{tr("检查设置")}</button>
            </div>
          )}

          {/* Workspace Body */}
          <main className="p-5 flex-1">
            {!configured ? (
              <SetupEmptyState onSetup={() => setSettingsOpen(true)} />
            ) : (
            <AnimatePresence mode="wait">
              {activeTab === 'overview' && (
                <motion.div
                  key="tab-overview"
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  transition={{ duration: 0.14 }}
                  className="space-y-5"
                >
                  {/* Unified Architectural Telemetry Instrument */}
                  <div className="panel rounded-lg overflow-hidden">
                    {/* 4-Column Hairline Header Metrics */}
                    <div className="grid grid-cols-2 lg:grid-cols-4 divide-x divide-y lg:divide-y-0 divide-zinc-200/80 dark:divide-zinc-800 border-b border-zinc-200/80 dark:border-zinc-800">
                      {/* Cell 1: WAN */}
                      <div className="p-4">
                        <div className="text-[11px] text-zinc-500">
                          {showWAN ? tr("WAN 出口 · {0}", snapshot.board.network?.counterDevice) : tr("终端合计速率")}
                        </div>
                        {samplingWAN ? <div className="mt-1 text-xs text-zinc-500">{tr("等待第二次接口采样…")}</div> : (
                        <div className="mt-1 flex items-baseline gap-3 font-mono tabular-nums">
                          <span className="text-lg font-semibold text-zinc-900 dark:text-zinc-100">
                            ↓{' '}
                            <AnimatedNumber
                              value={parseFloat(wanDown.value)}
                              decimals={wanDown.value.includes('.') ? 1 : 0}
                            />{' '}
                            <span className="text-[11px] font-normal text-zinc-400">
                              {wanDown.unit}
                            </span>
                          </span>
                          <span className="text-xs text-zinc-500 dark:text-zinc-400">
                            ↑ {wanUp.full}
                          </span>
                        </div>
                        )}
                      </div>

                      <div className="p-4">
                        <div className="grid grid-cols-2 gap-3">
                          {[
                            { label: tr("每核负载"), value: snapshot.latestPoint.cpuLoad, color: 'bg-zinc-800 dark:bg-zinc-200' },
                            { label: tr("内存占用"), value: snapshot.latestPoint.memoryUsedPct, color: 'bg-sky-600 dark:bg-sky-400' },
                          ].map(({ label, value, color }) => (
                            <div key={label}>
                              <div className="text-[11px] text-zinc-500">{label}</div>
                              <div className="mt-1 font-mono text-lg font-semibold tabular-nums">
                                {snapshot.latestPoint.timestamp ? <AnimatedNumber value={value} decimals={1} suffix="%" /> : '—'}
                              </div>
                              <div className="mt-2 h-[3px] overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                                <div style={{ width: Math.max(0, Math.min(100, value)) + '%' }} className={'h-full transition-all duration-300 ' + color}/>
                              </div>
                            </div>
                          ))}
                        </div>
                      </div>

                      {/* Cell 3: Client Topology */}
                      <div className="p-4">
                        <div className="text-[11px] text-zinc-500">{tr("活跃终端拓扑")}</div>
                        <div className="mt-1 flex items-baseline gap-2 font-mono tabular-nums">
                          <span className="text-lg font-semibold text-zinc-900 dark:text-zinc-100">
                            {snapshot.latestPoint.onlineDevices}
                          </span>
                          <span className="text-[11px] text-zinc-400 font-sans">{tr("5G+ ×{0} · 2.4G ×{1} · 有线 ×{2}", countByBand.wifi_5g, countByBand.wifi_2g, countByBand.wired)}</span>
                        </div>
                      </div>

                      {/* Cell 4: AdGuard DNS Status */}
                      <div className="p-4 flex items-center justify-between gap-2">
                        <div>
                          <div className="text-[11px] text-zinc-500">AdGuard DNS</div>
                          <div className="mt-1 flex items-baseline gap-2 font-mono tabular-nums">
                            <span className="text-lg font-semibold text-zinc-900 dark:text-zinc-100">
                              <AnimatedNumber value={snapshot.latestPoint.dnsQps} decimals={1} />
                              <span className="text-[11px] font-normal text-zinc-400 ml-1">
                                QPS
                              </span>
                            </span>
                            <span className="text-[11px] text-amber-600 dark:text-amber-400">{tr("拦截 {0}%", snapshot.dpiSummary.blockRatePct.toFixed(0))}</span>
                          </div>
                        </div>

                        <Switch
                          checked={snapshot.dpiSummary.protectionActive}
                          onChange={handleToggleProtection}
                        />
                      </div>
                    </div>

                    {/* Oscilloscope Throughput Graph */}
                    <div className="p-4 bg-white dark:bg-[#111113]">
                      {hasWAN && <div className="mb-3 inline-flex rounded-md bg-zinc-100 p-0.5 text-[11px] dark:bg-zinc-900">
                        {(['wan', 'clients'] as const).map(v => <button key={v} type="button" aria-pressed={throughput === v} onClick={() => setThroughput(v)}
                          className={`cursor-pointer rounded px-2.5 py-1 ${throughput === v ? 'bg-white shadow-sm dark:bg-zinc-700' : 'text-zinc-500'}`}>{v === 'wan' ? tr("WAN 出口") : tr("终端合计")}</button>)}
                      </div>}
                      <TelemetryChart history={showWAN ? wanHistory : snapshot.history} height={142} />
                    </div>
                  </div>

                  <NetworkDetailPanel data={snapshot.board.network} note={snapshot.board.networkNote} />

                  {/* GL network acceleration skews per-client stats and disables QoS limits */}
                  {boardKnown && snapshot.board.networkAccel && (
                    <div className="flex items-center gap-1.5 text-[11.5px] text-zinc-500 dark:text-zinc-400">
                      <AlertCircle className="w-3.5 h-3.5 text-amber-500 shrink-0" />{tr("网络加速已开启，终端速率统计可能偏低，客户端限速不可用。")}</div>
                  )}

                  {/* Client List Filter Toolbar */}
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                    <div className="inline-flex flex-wrap items-center rounded-md bg-zinc-100 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800 text-xs">
                      {(
                        [
                          { id: 'all', label: tr("全部"), count: countByBand.all },
                          { id: 'wifi_5g', label: '5G / 6G / MLO', count: countByBand.wifi_5g },
                          { id: 'wifi_2g', label: '2.4 GHz', count: countByBand.wifi_2g },
                          { id: 'wired', label: tr("有线"), count: countByBand.wired },
                          { id: 'controlled', label: tr("受控策略"), count: countByBand.controlled },
                        ] as const
                      ).map((item) => {
                        const active = bandFilter === item.id;
                        return (
                          <button
                            key={item.id}
                            type="button"
                            onClick={() => setBandFilter(item.id)}
                            className={`relative rounded-[5px] px-2.5 py-1 font-medium transition-colors cursor-pointer ${
                              active
                                ? 'text-zinc-900 dark:text-zinc-100'
                                : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-300'
                            }`}
                          >
                            {active && (
                              <motion.span
                                layoutId="band-seg-pill"
                                transition={{ type: 'spring', stiffness: 550, damping: 38 }}
                                className="absolute inset-0 rounded-[5px] bg-white dark:bg-zinc-800 shadow-2xs border border-zinc-200/70 dark:border-zinc-700"
                              />
                            )}
                            <span className="relative z-10 flex items-center gap-1.5">
                              <span>{tr(item.label)}</span>
                              <span className="font-mono text-[10.5px] text-zinc-400 tabular-nums">
                                {item.count}
                              </span>
                            </span>
                          </button>
                        );
                      })}
                    </div>

                    <div className="flex items-center gap-2 w-full sm:w-auto">
                    <div className="inline-flex shrink-0 items-center rounded-md bg-zinc-100 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800">
                      {(
                        [
                          { id: 'list', label: tr("列表"), icon: List },
                          { id: 'topology', label: tr("拓扑"), icon: Network },
                        ] as const
                      ).map((v) => {
                        const active = clientView === v.id;
                        const Icon = v.icon;
                        return (
                          <button
                            key={v.id}
                            type="button"
                            title={tr("{0}视图", v.label)}
                            onClick={() => setClientView(v.id)}
                            className={`relative rounded-[5px] px-2 py-1 transition-colors cursor-pointer ${
                              active ? 'text-zinc-900 dark:text-zinc-100' : 'text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-300'
                            }`}
                          >
                            {active && (
                              <motion.span
                                layoutId="client-view-pill"
                                transition={{ type: 'spring', stiffness: 550, damping: 38 }}
                                className="absolute inset-0 rounded-[5px] bg-white dark:bg-zinc-800 shadow-2xs border border-zinc-200/70 dark:border-zinc-700"
                              />
                            )}
                            <Icon className="relative z-10 w-3.5 h-3.5" strokeWidth={1.8} />
                          </button>
                        );
                      })}
                    </div>
                    <div className="relative w-full sm:w-60">
                      <Search className="w-3.5 h-3.5 text-zinc-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                      <input
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                        placeholder={tr("过滤名称、IP、MAC、应用...")}
                        className="w-full rounded-md border border-zinc-200 dark:border-zinc-800 bg-zinc-50/60 dark:bg-zinc-900/60 pl-8 pr-2.5 py-1 text-xs text-zinc-900 dark:text-zinc-100 placeholder:text-zinc-400 outline-none focus:border-zinc-400 dark:focus:border-zinc-600 focus:bg-white dark:focus:bg-zinc-900 transition-colors"
                      />
                    </div>
                    </div>
                  </div>

                  {/* Clients: table or UniFi-style topology */}
                  <AnimatePresence mode="wait" initial={false}>
                    <motion.div
                      key={clientView}
                      initial={{ opacity: 0, y: 6 }}
                      animate={{ opacity: 1, y: 0 }}
                      exit={{ opacity: 0, y: -4 }}
                      transition={{ duration: 0.16 }}
                    >
                      {clientView === 'list' ? (
                        <ClientTable
                          devices={filteredDevices}
                          selectedMac={selectedMac}
                          busyMac={busyMac}
                          blockAvailable={snapshot.board.blockAvailable}
                          blockNote={snapshot.board.blockNote}
                          onSelect={(d) => setSelectedMac(d.mac)}
                          onToggleBlock={handleToggleBlock}
                        />
                      ) : (
                        <TopologyView
                          devices={filteredDevices}
                          board={snapshot.board}
                          totalDownBps={snapshot.latestPoint.wanRxBps}
                          totalUpBps={snapshot.latestPoint.wanTxBps}
                          selectedMac={selectedMac}
                          onSelect={(mac) => setSelectedMac(mac)}
                        />
                      )}
                    </motion.div>
                  </AnimatePresence>
                </motion.div>
              )}

              {activeTab === 'dpi' && (
                <motion.div
                  key="tab-dpi"
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  transition={{ duration: 0.14 }}
                >
                  <Suspense fallback={<p className="mg-muted">{tr("正在读取记录…")}</p>}>
                  <DpiPanoramaView
                    dpiSummary={snapshot.dpiSummary}
                    recentDns={snapshot.recentDns}
                    devices={snapshot.devices}
                    onSelectDeviceByMac={(mac) => setSelectedMac(mac)}
                    onToggleProtection={handleToggleProtection}
                  />
                  </Suspense>
                </motion.div>
              )}

              {activeTab === 'timeline' && (
                <motion.div
                  key="tab-timeline"
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  transition={{ duration: 0.14 }}
                >
                  <Suspense fallback={<p className="mg-muted">{tr("正在读取记录…")}</p>}>
                  <TimelineRulesView
                    events={snapshot.events}
                    devices={snapshot.devices}
                    onSelectDeviceByMac={(mac) => setSelectedMac(mac)}
                  />
                  </Suspense>
                </motion.div>
              )}
              {(activeTab === 'port-forwards' || activeTab === 'acl' || activeTab === 'schedules') && (
                <motion.div key="management" initial={{ opacity: 0, y: 3 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0 }} transition={{ duration: 0.14 }}>
                  <Suspense fallback={<p className="mg-muted">{tr("正在打开管理页面…")}</p>}>
                    {(activeTab === 'port-forwards' || activeTab === 'acl') && <FirewallRules key={activeTab + route.deviceIP} kind={activeTab} deviceIP={route.deviceIP} devices={snapshot.devices}/>}
                    {activeTab === 'schedules' && <NetworkSchedules/>}
                  </Suspense>
                </motion.div>
              )}
              {activeTab === 'logs' && (
                <motion.div key="tab-logs" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: 0.14 }}>
                  <Suspense fallback={<p className="text-xs text-zinc-500">{tr("正在打开日志…")}</p>}><RouterLogsView /></Suspense>
                </motion.div>
              )}
            </AnimatePresence>
            )}
          </main>
        </div>
      </div>

      {/* Right Docked Device Inspector */}
      <DeviceInspector
        device={selectedDevice}
        board={snapshot.board}
        onClose={() => setSelectedMac(null)}
        onOpenMappings={ip => { setSelectedMac(null); window.location.hash = "port-forwards?device=" + encodeURIComponent(ip); }}
        onToggleBlock={handleToggleBlock}
        onRateLimit={handleRateLimit}
        onSaveIdentity={handleSaveIdentity}
      />

      {/* Connection Settings Modal */}
      <SettingsModal
        open={settingsOpen}
        firstRun={!configured}
        onClose={() => setSettingsOpen(false)}
        onSaved={fetchSnapshot}
      />

      {/* Compact Crisp Toasts */}
      <div className="fixed bottom-4 right-4 z-50 flex flex-col gap-1.5 max-w-sm pointer-events-none">
        <AnimatePresence>
          {toasts.map((t) => (
            <motion.div
              key={t.id}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: 6 }}
              transition={{ duration: 0.16 }}
              className="pointer-events-auto rounded-md border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-3.5 py-2.5 shadow-lg text-xs"
            >
              <div className="flex items-center gap-2 font-medium text-zinc-900 dark:text-zinc-100">
                <span
                  className={`h-1.5 w-1.5 rounded-full shrink-0 ${
                    t.tone === 'danger'
                      ? 'bg-red-500'
                      : t.tone === 'warning'
                        ? 'bg-amber-500'
                        : t.tone === 'success'
                          ? 'bg-emerald-500'
                          : 'bg-zinc-500'
                  }`}
                />
                <span>{t.title}</span>
              </div>
              {t.hint && (
                <div className="mt-1 font-mono text-[10.5px] text-zinc-400 truncate">
                  $ {t.hint}
                </div>
              )}
            </motion.div>
          ))}
        </AnimatePresence>
      </div>
    </div>
  );
}
