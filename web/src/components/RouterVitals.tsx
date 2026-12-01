import { Cable, Fan, HardDrive, Thermometer, type LucideIcon } from 'lucide-react';
import { getLocale, tr } from '../i18n';
import type { RouterBoardInfo } from '../types';

function systemStorage(board: RouterBoardInfo) {
  if (board.storage) return board.storage;
  // On OpenWrt the writable overlay can be distinct from the root filesystem.
  for (const path of ['/overlay', '/']) {
    const mount = board.network?.mounts?.find(m => m.mount === path);
    if (mount && mount.size > 0 && mount.avail != null && mount.avail >= 0 && mount.avail <= mount.size) {
      return { totalBytes: mount.size, freeBytes: mount.avail };
    }
  }
}

function Reading({ icon: Icon, label, value, detail }: {
  icon: LucideIcon;
  label: string;
  value: string;
  detail: string;
}) {
  return (
    <div className="inline-flex items-center gap-1 whitespace-nowrap" title={detail}>
      <dt className="inline-flex items-center gap-1 text-zinc-500">
        <Icon size={13} strokeWidth={1.5} aria-hidden="true" />{label}
      </dt>
      <dd className="font-medium tabular-nums text-zinc-700 dark:text-zinc-300">{value}</dd>
    </div>
  );
}

export function RouterVitals({ board, temperature }: { board: RouterBoardInfo; temperature: number }) {
  const storage = systemStorage(board);
  const connections = board.network?.connections;
  const limit = board.network?.connectionLimit;
  if (!(temperature > 0 || board.fanRpm != null || storage || connections != null)) return null;

  const locale = getLocale();
  let disk;
  if (storage) {
    const used = storage.totalBytes - storage.freeBytes;
    const gib = storage.totalBytes >= 1024 ** 3;
    const divisor = 1024 ** (gib ? 3 : 2);
    const capacity = (n: number) => (n / divisor).toLocaleString(locale, { maximumFractionDigits: 1 });
    disk = (
      <Reading icon={HardDrive} label={tr('存储')}
        value={(used / storage.totalBytes).toLocaleString(locale, { style: 'percent', maximumFractionDigits: 1 })}
        detail={tr('系统存储已用 {0} / {1} {2}', capacity(used), capacity(storage.totalBytes), gib ? 'GiB' : 'MiB')} />
    );
  }

  return (
    <dl aria-label={tr('路由器状态')} className="order-3 flex w-full flex-wrap items-center gap-x-3 gap-y-1 text-[11px] md:order-2 md:w-auto">
      {temperature > 0 && <Reading icon={Thermometer} label="CPU" value={Math.round(temperature) + '°C'} detail={tr('CPU 温度')} />}
      {board.fanRpm != null && <Reading icon={Fan} label={tr('风扇')} value={board.fanRpm.toLocaleString(locale) + ' RPM'}
        detail={board.fanRpm === 0 ? tr('风扇当前停转') : tr('风扇每分钟转数')} />}
      {disk}
      {connections != null && <Reading icon={Cable} label={tr('连接数')} value={connections.toLocaleString(locale)}
        detail={limit != null ? tr('已跟踪 {0} 个网络连接，上限 {1}', connections.toLocaleString(locale), limit.toLocaleString(locale)) : tr('跟踪的网络连接')} />}
    </dl>
  );
}
