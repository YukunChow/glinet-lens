import { serverText } from '../utils/serverText';
import { tr } from '../i18n';
import { lazy, Suspense, useState } from 'react';
import { ChevronDown, Network } from 'lucide-react';
import type { NetworkDiagnostics } from '../types';

const DiagnosticReadings = lazy(() => import('./NetworkDiagnostics'));

export function NetworkDetailPanel({ data, note }: { data?: NetworkDiagnostics; note?: string }) {
  const [expanded, setExpanded] = useState(false);
  if (!data && !note) return null;
  const ports = data?.ports ?? [];
  return (
    <details
      onToggle={(e) => setExpanded(e.currentTarget.open)}
      className="group panel rounded-lg overflow-hidden"
    >
      <summary className="flex cursor-pointer list-none items-center gap-2 px-4 py-3 text-xs font-medium [&::-webkit-details-marker]:hidden">
        <Network size={15} />{tr("接口与系统详情")}<span className="ml-auto truncate text-[11px] font-normal text-zinc-500">
          {data
            ? [
                data.uplinks?.[0]?.device,
                ports.length ? tr("{0} 个以太网接口已连接", ports.filter((p) => p.carrier).length) : '',
                data.connections != null ? tr("{0} 个连接", data.connections) : '',
              ]
                .filter(Boolean)
                .join(' · ')
            : tr("采集暂停")}
        </span>
        <ChevronDown
          size={14}
          className="shrink-0 text-zinc-500 transition-transform group-open:rotate-180"
        />
      </summary>
      {note && <p className="px-4 pb-3 text-xs text-zinc-500">{serverText(note)}</p>}
      {expanded && data && (
        <Suspense fallback={<p className="px-4 pb-3 text-xs text-zinc-500">{tr("读取详情…")}</p>}>
          <DiagnosticReadings data={data} />
        </Suspense>
      )}
    </details>
  );
}
