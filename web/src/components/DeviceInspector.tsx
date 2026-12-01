import { eventSummary, serverText } from '../utils/serverText';
import { getLocale, tr } from '../i18n';
import { lazy, Suspense, useEffect, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { Check, Pencil, RotateCcw, Sparkles, X } from 'lucide-react';
import type { Device, DeviceDetailResponse, IdentityPatch, RouterBoardInfo } from '../types';
import {
  formatUptime,
  formatBps,
  formatBytes,
  formatClock,
  formatTimeAgo,
  getConnectionMeta,
  getDeviceAutoName,
  getDeviceDisplayName,
  getDnsVerdict,
} from '../utils/format';
import { SiteLogo } from './BrandLogo';
import { HARDWARE_ICON_OPTIONS, HardwareIcon } from './HardwareIcon';
import { SignalReading } from './WirelessLinkStats';
import { Switch } from './Switch';

const DeviceMappings = lazy(() => import('./management/FirewallRules').then(m => ({ default: m.DeviceMappings })));

interface DeviceInspectorProps {
  device: Device | null;
  /** Router facts, including which GL-native controls currently work. */
  board: RouterBoardInfo;
  onClose: () => void;
  onOpenMappings: (ip: string) => void;
  onToggleBlock: (device: Device) => Promise<void>;
  onRateLimit: (device: Device, downKbps: number, upKbps: number) => Promise<void>;
  onSaveIdentity: (device: Device, patch: IdentityPatch) => Promise<boolean>;
}

const SPEED_PRESETS = [
  { label: '不限', downKbps: 0, upKbps: 0 },
  { label: '10M', downKbps: 10_000, upKbps: 5_000 },
  { label: '50M', downKbps: 50_000, upKbps: 20_000 },
  { label: '100M', downKbps: 100_000, upKbps: 40_000 },
  { label: '250M', downKbps: 250_000, upKbps: 80_000 },
];

export function DeviceInspector({
  device,
  board,
  onClose,
  onOpenMappings,
  onToggleBlock,
  onRateLimit,
  onSaveIdentity,
}: DeviceInspectorProps) {
  const [detail, setDetail] = useState<DeviceDetailResponse | null>(null);
  const [editingName, setEditingName] = useState(false);
  const [nameInput, setNameInput] = useState('');
  const [ipInput, setIpInput] = useState('');
  const [subTab, setSubTab] = useState<'apps' | 'dns' | 'events'>('apps');
  const [saving, setSaving] = useState(false);
  const [iconPickerOpen, setIconPickerOpen] = useState(false);

  useEffect(() => {
    if (!device) {
      setDetail(null);
      return;
    }
    setNameInput(getDeviceDisplayName(device));
    setIpInput(device.staticIp || device.ip || '');
    setEditingName(false);
    setIconPickerOpen(false);

    let cancelled = false;
    const load = async () => {
      try {
        const res = await fetch(`/api/devices/${encodeURIComponent(device.mac)}/detail`);
        if (res.ok && !cancelled) {
          const data: DeviceDetailResponse = await res.json();
          setDetail(data);
        }
      } catch {
        // Ignore transient fetch errors
      }
    };
    load();
    const timer = setInterval(load, 2500);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [device?.mac]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && device) onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [device, onClose]);

  return (
    <AnimatePresence>
      {device && (
        <>
          <motion.div
            key="drawer-backdrop"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.15 }}
            onClick={onClose}
            className="fixed inset-0 z-40 bg-black/20 dark:bg-black/50"
          />

          <motion.aside
            key="drawer-sheet"
            initial={{ x: '100%' }}
            animate={{ x: 0 }}
            exit={{ x: '100%' }}
            transition={{ type: 'spring', stiffness: 500, damping: 40 }}
            className="fixed right-0 top-0 bottom-0 z-50 w-full max-w-[460px] overflow-y-auto border-l border-zinc-200 dark:border-zinc-800 bg-white dark:bg-[#111113] shadow-2xl flex flex-col"
          >
            {/* Identity Header: click icon to pick, click name to rename */}
            <div className="border-b border-zinc-200 dark:border-zinc-800">
              <div className="px-5 py-4 flex items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <button
                    type="button"
                    onClick={() => setIconPickerOpen((v) => !v)}
                    title={tr("更换图标")}
                    className={`group relative flex h-11 w-11 shrink-0 items-center justify-center rounded-lg border transition-colors cursor-pointer ${
                      iconPickerOpen
                        ? 'border-zinc-900 dark:border-zinc-200 bg-white dark:bg-zinc-900'
                        : 'border-zinc-200 dark:border-zinc-700 bg-zinc-100 dark:bg-zinc-800 hover:border-zinc-400 dark:hover:border-zinc-500'
                    }`}
                  >
                    <AnimatePresence mode="popLayout" initial={false}>
                      <motion.span
                        key={device.displayIcon}
                        initial={{ opacity: 0, scale: 0.6, rotate: -12 }}
                        animate={{ opacity: 1, scale: 1, rotate: 0 }}
                        exit={{ opacity: 0, scale: 0.6, rotate: 12 }}
                        transition={{ type: 'spring', stiffness: 520, damping: 30 }}
                        className="flex"
                      >
                        <HardwareIcon icon={device.displayIcon} size={24} />
                      </motion.span>
                    </AnimatePresence>
                    <span className="absolute -bottom-1 -right-1 flex h-4 w-4 items-center justify-center rounded-full border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 text-zinc-500 opacity-0 group-hover:opacity-100 transition-opacity">
                      <Pencil className="w-2.5 h-2.5" />
                    </span>
                  </button>

                  <div className="min-w-0">
                    {editingName ? (
                      <form
                        onSubmit={async (e) => {
                          e.preventDefault();
                          const next = nameInput.trim();
                          const unchanged =
                            next === (device.nickname || '') ||
                            (!device.nickname && next === getDeviceAutoName(device));
                          if (unchanged) {
                            setEditingName(false);
                            return;
                          }
                          setSaving(true);
                          const ok = await onSaveIdentity(device, { nickname: next });
                          setSaving(false);
                          if (ok) setEditingName(false);
                        }}
                        className="flex items-center gap-1.5"
                      >
                        <input
                          autoFocus
                          value={nameInput}
                          placeholder={getDeviceAutoName(device) || tr("设备名称")}
                          onChange={(e) => setNameInput(e.target.value)}
                          onKeyDown={(e) => {
                            if (e.key === 'Escape') {
                              e.stopPropagation();
                              setEditingName(false);
                            }
                          }}
                          onFocus={(e) => e.currentTarget.select()}
                          className="w-52 rounded border border-zinc-400 dark:border-zinc-600 bg-transparent px-2 py-0.5 text-[13px] font-medium text-zinc-900 dark:text-zinc-100 outline-none placeholder:text-zinc-400"
                        />
                        <button
                          type="submit"
                          disabled={saving}
                          className="rounded bg-zinc-900 dark:bg-zinc-100 p-1 text-white dark:text-zinc-900 cursor-pointer"
                        >
                          <Check className="w-3.5 h-3.5" />
                        </button>
                      </form>
                    ) : (
                      <button
                        type="button"
                        onClick={() => {
                          setNameInput(device.nickname || getDeviceDisplayName(device));
                          setEditingName(true);
                        }}
                        title={tr("重命名")}
                        className="group flex items-center gap-1.5 text-left cursor-pointer"
                      >
                        <h2 className="truncate text-[15px] font-semibold text-zinc-900 dark:text-zinc-100">
                          {getDeviceDisplayName(device)}
                        </h2>
                        <Pencil className="w-3 h-3 text-zinc-400 opacity-0 group-hover:opacity-100 transition-opacity" />
                      </button>
                    )}
                    <div className="flex items-center gap-2 text-[11px] text-zinc-500">
                      <span className="font-mono">{device.mac}</span>
                      {(device.nickname || device.customIcon) && !editingName && (
                        <button
                          type="button"
                          disabled={saving}
                          onClick={async () => {
                            setSaving(true);
                            await onSaveIdentity(device, { nickname: '', customIcon: '' });
                            setSaving(false);
                            setIconPickerOpen(false);
                          }}
                          title={tr("恢复为「{0}」与自动图标", getDeviceAutoName(device))}
                          className="inline-flex items-center gap-1 text-zinc-400 hover:text-zinc-800 dark:hover:text-zinc-200 transition-colors cursor-pointer"
                        >
                          <RotateCcw className="w-2.5 h-2.5" />{tr("恢复自动识别")}</button>
                      )}
                    </div>
                  </div>
                </div>

                <button
                  type="button"
                  onClick={onClose}
                  className="rounded-md p-1.5 text-zinc-400 hover:text-zinc-800 dark:hover:text-zinc-200 hover:bg-zinc-100 dark:hover:bg-zinc-800 cursor-pointer"
                >
                  <X className="w-4 h-4" />
                </button>
              </div>

              {/* Icon Picker (expands in place) */}
              <AnimatePresence initial={false}>
                {iconPickerOpen && (
                  <motion.div
                    key="icon-picker"
                    initial={{ height: 0, opacity: 0 }}
                    animate={{ height: 'auto', opacity: 1 }}
                    exit={{ height: 0, opacity: 0 }}
                    transition={{ type: 'spring', stiffness: 420, damping: 38 }}
                    className="overflow-hidden"
                  >
                    <div className="grid grid-cols-4 gap-1.5 px-5 pb-4">
                      {[{ id: '', label: tr("自动识别") }, ...HARDWARE_ICON_OPTIONS].map((opt, i) => {
                        const isAuto = opt.id === '';
                        const active = isAuto ? !device.customIcon : device.customIcon === opt.id;
                        const iconKey = isAuto ? device.autoIcon : opt.id;
                        return (
                          <motion.button
                            key={opt.id || 'auto'}
                            type="button"
                            disabled={saving}
                            initial={{ opacity: 0, y: 6 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ delay: i * 0.015, duration: 0.18 }}
                            whileTap={{ scale: 0.94 }}
                            onClick={async () => {
                              if (active) {
                                setIconPickerOpen(false);
                                return;
                              }
                              setSaving(true);
                              const ok = await onSaveIdentity(device, { customIcon: opt.id });
                              setSaving(false);
                              if (ok) setIconPickerOpen(false);
                            }}
                            className={`relative flex flex-col items-center gap-1 rounded-md px-1 pt-2.5 pb-1.5 transition-colors cursor-pointer disabled:cursor-wait ${
                              active
                                ? 'text-zinc-900 dark:text-zinc-100'
                                : 'text-zinc-500 hover:bg-zinc-100 dark:hover:bg-zinc-800/70'
                            }`}
                          >
                            {active && (
                              <motion.span
                                layoutId="icon-picker-active"
                                transition={{ type: 'spring', stiffness: 520, damping: 36 }}
                                className="absolute inset-0 rounded-md border border-zinc-900/80 dark:border-zinc-200/80 bg-zinc-50 dark:bg-zinc-800"
                              />
                            )}
                            <span className="relative">
                              <HardwareIcon icon={iconKey} size={24} />
                              {isAuto && (
                                <Sparkles className="absolute -top-1.5 -right-2 w-3 h-3 text-amber-500" />
                              )}
                            </span>
                            <span className="relative w-full truncate text-center text-[10.5px]">
                              {tr(opt.label)}
                            </span>
                          </motion.button>
                        );
                      })}
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>
            </div>

            {/* 4-Cell Spec Strip */}
            <div className="grid grid-cols-2 divide-x divide-y divide-zinc-200 dark:divide-zinc-800 border-b border-zinc-200 dark:border-zinc-800 bg-zinc-50/50 dark:bg-zinc-900/30 text-[12px]">
              <div className="px-5 py-2.5">
                <div className="text-[11px] text-zinc-400">{tr("当前速率")}</div>
                <div className="mt-0.5 font-mono font-medium text-zinc-900 dark:text-zinc-100 tabular-nums">
                  ↓ {formatBps(device.liveDownBps).full} · ↑ {formatBps(device.liveUpBps).full}
                </div>
              </div>
              <div className="px-5 py-2.5">
                <div className="text-[11px] text-zinc-400">{tr("接入层")}</div>
                <div className="mt-0.5 font-mono text-zinc-800 dark:text-zinc-200 tabular-nums">
                  {getConnectionMeta(device.connectionType).short}
                  {getConnectionMeta(device.connectionType).isWifi &&
                    ` · ${getConnectionMeta(device.connectionType).band}`}
                </div>
              </div>
              <div className="px-5 py-2.5">
                <div className="text-[11px] text-zinc-400">{tr("分配地址")}</div>
                <div className="mt-0.5 font-mono text-zinc-800 dark:text-zinc-200">
                  {device.ip}{' '}
                  <span className="text-[10px] text-zinc-400">
                    {device.staticIp ? tr("[保留 IP]") : device.lease ? '[DHCP]' : ''}
                  </span>
                </div>
              </div>
              <div className="px-5 py-2.5">
                <div className="text-[11px] text-zinc-400">{tr("累计传输")}</div>
                <div className="mt-0.5 font-mono text-zinc-800 dark:text-zinc-200 tabular-nums">
                  {device.totalRxBytes + device.totalTxBytes > 0
                    ? formatBytes(device.totalRxBytes + device.totalTxBytes)
                    : '—'}
                </div>
              </div>
            </div>

            {device.online && device.connectionType === 'wifi_mlo' && board.network?.radios?.length && !device.wifiLinks?.length ? (
              <p className="border-b border-zinc-200 px-5 py-2 text-[11px] text-zinc-500 dark:border-zinc-800">{tr("固件报告了 MLO 接入，当前无线采样里没有与此终端 MAC 匹配的链路。")}</p>
            ) : null}
            {(device.wifiLinks?.length || device.lease || device.leases6?.length) ? <section className="space-y-2 border-b border-zinc-200 px-5 py-3 dark:border-zinc-800">
              {device.wifiLinks?.map(link => <div key={link.device}>
                <h3 className="text-xs font-medium">{tr("无线链路 · ")}{link.device}{link.channel ? tr(" · 信道 {0}", link.channel) : ''}</h3>
                <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-[11px] text-zinc-500">
                  <SignalReading signal={link.signal}/>
                  {link.noise != null && <span>{tr("噪声 {0} dBm", link.noise)}</span>}
                  {(link.txKbps || link.rxKbps) ? <span>{tr("协商速率 ↓ ")}{link.txKbps ? formatBps(link.txKbps*1000).full : '—'} · ↑ {link.rxKbps ? formatBps(link.rxKbps*1000).full : '—'}</span> : null}
                  {link.connected != null && <span>{tr("已连接 {0}", formatUptime(link.connected))}</span>}
                  {link.retries != null && <span>{tr("重传 {0}", link.retries)}</span>}
                  {link.failed != null && <span>{tr("发送失败 {0}", link.failed)}</span>}
                </div>
              </div>)}
              {device.lease && <div className="text-[11px] text-zinc-500">{tr("DHCP 租约")}{device.lease.hostname && ` · ${device.lease.hostname}`} · {device.lease.expiresAt ? tr("到期 {0}", new Date(device.lease.expiresAt).toLocaleString(getLocale())) : tr("无限期")}</div>}
              {device.leases6?.map(lease => <div key={lease.ip} className="break-all text-[11px] text-zinc-500">DHCPv6 · {lease.ip}{lease.expiresAt ? tr(" · 到期 {0}", new Date(lease.expiresAt).toLocaleString(getLocale())) : tr(" · 无限期")}</div>)}
            </section> : null}

            {/* GL-native controls: everything here is applied through the router's own API */}
            <div className="px-5 py-4 border-b border-zinc-200 dark:border-zinc-800 space-y-4">
              <div className="text-[11px] font-medium uppercase tracking-wider text-zinc-400">{tr("路由器控制")}</div>

              <Suspense fallback={<p className="mg-muted">{tr("正在读取端口转发…")}</p>}>
                <DeviceMappings key={device.mac} device={device} onOpen={onOpenMappings}/>
              </Suspense>

              {/* Internet access: GL access-control list */}
              <div
                className={`flex items-center justify-between gap-4 ${
                  !board.blockAvailable ? 'opacity-50 select-none' : ''
                }`}
              >
                <div>
                  <div className="text-[13px] font-medium text-zinc-900 dark:text-zinc-100">{tr("允许联网")}</div>
                  <div className="text-[11px] text-zinc-500">
                    {!board.blockAvailable
                      ? serverText(board.blockNote) || tr("当前无法禁止联网")
                      : tr("关闭后加入 GL 访问控制黑名单，与 GL 后台「客户端」同步")}
                  </div>
                </div>
                <Switch
                  size="md"
                  checked={!device.blocked}
                  disabled={saving || !board.blockAvailable}
                  onChange={async () => {
                    setSaving(true);
                    await onToggleBlock(device);
                    setSaving(false);
                  }}
                />
              </div>

              {/* Download cap: GL client speed limit (QoS) */}
              <div
                className={`pt-3 border-t border-zinc-100 dark:border-zinc-800/80 ${
                  !board.rateLimitAvailable ? 'opacity-50 select-none' : ''
                }`}
              >
                <div className="flex items-center justify-between mb-1">
                  <span className="text-[13px] font-medium text-zinc-900 dark:text-zinc-100">{tr("下行限速")}</span>
                  <span className="font-mono text-[11px] text-zinc-500 tabular-nums">
                    {device.rateLimitDownKbps > 0
                      ? `≤ ${Math.round(device.rateLimitDownKbps / 1000)} Mbps`
                      : tr("不限速")}
                  </span>
                </div>
                <div className="text-[11px] text-zinc-500 mb-2">
                  {!board.rateLimitAvailable
                    ? serverText(board.rateLimitNote) || tr("当前无法限速")
                    : tr("使用 GL 的客户端限速，GL 后台可同步看到")}
                </div>

                <div className="grid grid-cols-5 rounded-md bg-zinc-100 dark:bg-zinc-900 p-0.5 border border-zinc-200/80 dark:border-zinc-800">
                  {SPEED_PRESETS.map((preset) => {
                    const active = device.rateLimitDownKbps === preset.downKbps;
                    return (
                      <button
                        key={tr(preset.label)}
                        type="button"
                        disabled={saving || !board.rateLimitAvailable}
                        onClick={async () => {
                          setSaving(true);
                          await onRateLimit(device, preset.downKbps, preset.upKbps);
                          setSaving(false);
                        }}
                        className={`relative rounded-[5px] py-1 text-xs font-medium transition-colors disabled:cursor-not-allowed cursor-pointer ${
                          active
                            ? 'text-zinc-900 dark:text-zinc-100'
                            : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-300'
                        }`}
                      >
                        {active && (
                          <motion.span
                            layoutId="drawer-speed-seg"
                            transition={{ type: 'spring', stiffness: 550, damping: 38 }}
                            className="absolute inset-0 rounded-[5px] bg-white dark:bg-zinc-800 shadow-2xs border border-zinc-200/80 dark:border-zinc-700"
                          />
                        )}
                        <span className="relative z-10 font-mono">{tr(preset.label)}</span>
                      </button>
                    );
                  })}
                </div>
              </div>

              {/* IP reservation: GL static binding */}
              <div
                className={`pt-3 border-t border-zinc-100 dark:border-zinc-800/80 ${
                  !board.staticLeaseAvailable ? 'opacity-50 select-none' : ''
                }`}
              >
                <div className="flex items-center justify-between mb-1">
                  <span className="text-[13px] font-medium text-zinc-900 dark:text-zinc-100">{tr("保留 IP 地址")}</span>
                  {device.staticIp && board.staticLeaseAvailable && (
                    <button
                      type="button"
                      disabled={saving}
                      onClick={async () => {
                        setSaving(true);
                        await onSaveIdentity(device, { staticIp: '' });
                        setSaving(false);
                      }}
                      className="text-[11px] text-red-600 dark:text-red-400 hover:underline cursor-pointer"
                    >{tr("取消保留")}</button>
                  )}
                </div>
                <div className="mb-2 text-[11px] text-zinc-500">
                  {!board.staticLeaseAvailable
                    ? serverText(board.staticLeaseNote) || tr("当前无法修改 IP 保留")
                    : tr("让该设备始终拿到同一个 IP，下次重新连接后生效")}
                </div>
                <div className="flex items-center gap-2">
                  <input
                    value={ipInput}
                    disabled={!board.staticLeaseAvailable}
                    onChange={(e) => setIpInput(e.target.value)}
                    placeholder={board.lanIp ? board.lanIp.replace(/\.\d+$/, '.x') : '192.168.8.x'}
                    className="flex-1 rounded-md border border-zinc-300 dark:border-zinc-700 bg-transparent px-2.5 py-1 text-xs font-mono text-zinc-900 dark:text-zinc-100 outline-none focus:border-zinc-900 dark:focus:border-zinc-300"
                  />
                  <button
                    type="button"
                    disabled={saving || !ipInput.trim() || !board.staticLeaseAvailable}
                    onClick={async () => {
                      setSaving(true);
                      await onSaveIdentity(device, { staticIp: ipInput.trim() });
                      setSaving(false);
                    }}
                    className="rounded-md bg-zinc-900 dark:bg-zinc-100 px-3 py-1 text-xs font-medium text-white dark:text-zinc-900 hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-40"
                  >
                    {device.staticIp === ipInput.trim() ? tr("已保留") : tr("保留")}
                  </button>
                </div>
              </div>
            </div>

            {/* Bottom Section: Per-Device DPI & Logs */}
            <div className="flex-1 flex flex-col">
              <div className="flex items-center gap-5 px-5 border-b border-zinc-200 dark:border-zinc-800 text-xs">
                {(
                  [
                    { id: 'apps', label: tr("应用分布") },
                    { id: 'dns', label: tr("DNS 请求") },
                    { id: 'events', label: tr("状态轨迹") },
                  ] as const
                ).map((tab) => {
                  const active = subTab === tab.id;
                  return (
                    <button
                      key={tab.id}
                      type="button"
                      onClick={() => setSubTab(tab.id)}
                      className={`relative py-2.5 font-medium transition-colors cursor-pointer ${
                        active
                          ? 'text-zinc-900 dark:text-zinc-100'
                          : 'text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-300'
                      }`}
                    >
                      {tab.label}
                      {active && (
                        <motion.span
                          layoutId="drawer-underline"
                          transition={{ type: 'spring', stiffness: 550, damping: 40 }}
                          className="absolute left-0 right-0 -bottom-[1px] h-[1.5px] bg-zinc-900 dark:bg-zinc-100"
                        />
                      )}
                    </button>
                  );
                })}
              </div>

              <div className="p-5 flex-1">
                {subTab === 'apps' && (
                  <div className="space-y-3">
                    {detail?.dpiSummary.topApps && detail.dpiSummary.topApps.length > 0 ? (
                      <>
                        <div className="flex h-1.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800 gap-[1px]">
                          {detail.dpiSummary.topApps.map((app) => (
                            <div
                              key={app.appId}
                              style={{
                                width: `${Math.max(app.sharePct, 2)}%`,
                                backgroundColor: app.color,
                              }}
                            />
                          ))}
                        </div>

                        <div className="divide-y divide-zinc-100 dark:divide-zinc-800/80">
                          {detail.dpiSummary.topApps.map((app) => (
                            <div
                              key={app.appId}
                              className="flex items-center justify-between py-2 text-xs"
                            >
                              <div className="flex items-center gap-2 min-w-0">
                                <SiteLogo appId={app.appId} size={15} />
                                <span className="font-medium text-zinc-800 dark:text-zinc-200 truncate">
                                  {tr(app.appName)}
                                </span>
                                <span className="text-[11px] text-zinc-400">{tr(app.category)}</span>
                              </div>
                              <div className="font-mono text-[11.5px] text-zinc-600 dark:text-zinc-300 tabular-nums shrink-0">
                                {app.queryCount} <span className="text-zinc-400">({app.sharePct.toFixed(0)}%)</span>
                              </div>
                            </div>
                          ))}
                        </div>
                      </>
                    ) : (
                      <div className="py-8 text-center text-xs text-zinc-400">{tr("暂无应用解析记录")}</div>
                    )}
                  </div>
                )}

                {subTab === 'dns' && (
                  <div className="divide-y divide-zinc-100 dark:divide-zinc-800/80">
                    {detail?.recentDns && detail.recentDns.length > 0 ? (
                      detail.recentDns.slice(0, 30).map((q) => (
                        <div
                          key={q.id}
                          className="flex items-center justify-between gap-3 py-2 text-xs"
                        >
                          <div className="flex items-center gap-2.5 min-w-0">
                            <SiteLogo appId={q.appId} domain={q.domain} size={15} className="mt-0.5" />
                            <div className="min-w-0">
                              <div className="truncate font-mono text-zinc-800 dark:text-zinc-200">
                                {q.domain}
                              </div>
                              <div className="text-[11px] text-zinc-400">
                                {formatClock(q.timestamp)} · {tr(q.appName)} · {q.queryType}
                                {q.upstream && <div className="truncate" title={q.upstream}>{tr("上游 {0}", q.upstream)}</div>}
                              </div>
                            </div>
                          </div>
                          <span
                            title={getDnsVerdict(q).title}
                            className={`shrink-0 font-mono text-[11px] tabular-nums ${
                              q.blocked
                                ? 'text-amber-600 dark:text-amber-400'
                                : 'text-zinc-500 dark:text-zinc-400'
                            }`}
                          >
                            {q.blocked ? 'BLOCK' : `${q.elapsedMs.toFixed(1)}ms`}
                          </span>
                        </div>
                      ))
                    ) : (
                      <div className="py-8 text-center text-xs text-zinc-400">{tr("暂无 DNS 记录")}</div>
                    )}
                  </div>
                )}

                {subTab === 'events' && (
                  <div className="divide-y divide-zinc-100 dark:divide-zinc-800/80">
                    {detail?.events && detail.events.length > 0 ? (
                      detail.events.map((ev) => (
                        <div key={ev.id} className="py-2.5 text-xs space-y-1">
                          <div className="flex items-center justify-between text-[11px] text-zinc-400">
                            <span className="font-mono text-zinc-600 dark:text-zinc-300">
                              {ev.eventType}
                            </span>
                            <span>{formatTimeAgo(ev.timestamp)}</span>
                          </div>
                          <div className="text-zinc-800 dark:text-zinc-200">{eventSummary(ev, device)}</div>
                          {ev.commandHint && (
                            <code className="block truncate font-mono text-[10.5px] text-zinc-400">
                              $ {ev.commandHint}
                            </code>
                          )}
                        </div>
                      ))
                    ) : (
                      <div className="py-8 text-center text-xs text-zinc-400">{tr("暂无轨迹事件")}</div>
                    )}
                  </div>
                )}
              </div>
            </div>
          </motion.aside>
        </>
      )}
    </AnimatePresence>
  );
}
