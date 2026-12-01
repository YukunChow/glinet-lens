import { tr } from '../i18n';
import { useMemo, useState } from 'react';
import type { SystemPoint } from '../types';
import { formatBps, formatClock } from '../utils/format';

interface TelemetryChartProps {
  history: Pick<SystemPoint, 'timestamp' | 'wanRxBps' | 'wanTxBps'>[];
  height?: number;
}

function buildLinearOrMonotonePath(points: { x: number; y: number }[]): string {
  if (points.length === 0) return '';
  if (points.length === 1) return `M ${points[0].x} ${points[0].y}`;

  let d = `M ${points[0].x.toFixed(1)} ${points[0].y.toFixed(1)}`;
  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[Math.max(0, i - 1)];
    const p1 = points[i];
    const p2 = points[i + 1];
    const p3 = points[Math.min(points.length - 1, i + 2)];

    const cp1x = p1.x + (p2.x - p0.x) / 6;
    const cp1y = p1.y + (p2.y - p0.y) / 6;
    const cp2x = p2.x - (p3.x - p1.x) / 6;
    const cp2y = p2.y - (p3.y - p1.y) / 6;

    d += ` C ${cp1x.toFixed(1)} ${cp1y.toFixed(1)}, ${cp2x.toFixed(1)} ${cp2y.toFixed(1)}, ${p2.x.toFixed(1)} ${p2.y.toFixed(1)}`;
  }
  return d;
}

export function TelemetryChart({ history, height = 148 }: TelemetryChartProps) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);
  const width = 880;
  const padTop = 10;
  const padBottom = 16;
  const usableH = height - padTop - padBottom;

  const { rxPath, rxArea, txPath, rxCoords, txCoords, maxVal } = useMemo(() => {
    if (!history || history.length < 2) {
      return {
        rxPath: '',
        rxArea: '',
        txPath: '',
        rxCoords: [],
        txCoords: [],
        maxVal: 100_000_000,
      };
    }

    let peak = 100_000;
    for (const p of history) {
      if (p.wanRxBps > peak) peak = p.wanRxBps;
      if (p.wanTxBps > peak) peak = p.wanTxBps;
    }
    peak *= 1.18;

    const first = history[0].timestamp;
    const span = Math.max(1,history[history.length-1].timestamp-first);
    const rPts = history.map(p => ({
      x: (p.timestamp-first) / span * width,
      y: padTop + usableH - Math.min(1, Math.max(0, p.wanRxBps / peak)) * usableH,
    }));
    const tPts = history.map(p => ({
      x: (p.timestamp-first) / span * width,
      y: padTop + usableH - Math.min(1, Math.max(0, p.wanTxBps / peak)) * usableH,
    }));

    const rLine = buildLinearOrMonotonePath(rPts);
    const tLine = buildLinearOrMonotonePath(tPts);
    const baseline = padTop + usableH;

    return {
      rxPath: rLine,
      rxArea: `${rLine} L ${width} ${baseline} L 0 ${baseline} Z`,
      txPath: tLine,
      rxCoords: rPts,
      txCoords: tPts,
      maxVal: peak,
    };
  }, [history, usableH]);

  const activePoint = hoverIdx !== null ? history[hoverIdx] : history[history.length - 1];
  const firstTs = history[0]?.timestamp;
  const lastTs = history[history.length - 1]?.timestamp;

  return (
    <div className="select-none">
      {/* Compact Legend & Readout Header */}
      <div className="mb-2 flex items-center justify-between text-[11px] text-zinc-500 dark:text-zinc-400 font-mono tabular-nums">
        <div className="flex items-center gap-4">
          <span className="inline-flex items-center gap-1.5 font-sans">
            <span className="h-[2px] w-3 bg-blue-600 dark:bg-blue-500 inline-block" />
            <span className="text-zinc-600 dark:text-zinc-300 font-medium">{tr("RX 下行")}</span>
            {activePoint && (
              <span className="font-mono text-zinc-900 dark:text-zinc-100">
                {formatBps(activePoint.wanRxBps).full}
              </span>
            )}
          </span>
          <span className="inline-flex items-center gap-1.5 font-sans">
            <span className="h-[2px] w-3 bg-emerald-600 dark:bg-emerald-500 inline-block" />
            <span className="text-zinc-600 dark:text-zinc-300 font-medium">{tr("TX 上行")}</span>
            {activePoint && (
              <span className="font-mono text-zinc-900 dark:text-zinc-100">
                {formatBps(activePoint.wanTxBps).full}
              </span>
            )}
          </span>
        </div>

        <span>
          {hoverIdx !== null && activePoint
            ? formatClock(activePoint.timestamp)
            : `MAX ${formatBps(maxVal).full}`}
        </span>
      </div>

      <svg
        viewBox={`0 0 ${width} ${height}`}
        preserveAspectRatio="none"
        className="w-full block cursor-crosshair"
        style={{ height }}
        onMouseLeave={() => setHoverIdx(null)}
        onMouseMove={(e) => {
          if (history.length < 2) return;
          const rect = e.currentTarget.getBoundingClientRect();
          const relX = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
          const target = relX * width;
          setHoverIdx(rxCoords.reduce((best,p,i) => Math.abs(p.x-target)<Math.abs(rxCoords[best].x-target) ? i : best,0));
        }}
      >
        <defs>
          <linearGradient id="precisionRxFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#2563EB" stopOpacity="0.12" />
            <stop offset="100%" stopColor="#2563EB" stopOpacity="0.0" />
          </linearGradient>
        </defs>

        {/* Precision 1px Hairline Grid */}
        {[0, 0.33, 0.66, 1].map((ratio) => {
          const y = padTop + usableH * ratio;
          return (
            <line
              key={ratio}
              x1={0}
              y1={y}
              x2={width}
              y2={y}
              stroke="currentColor"
              className="text-zinc-200/80 dark:text-zinc-800/90"
              strokeWidth="1"
              vectorEffect="non-scaling-stroke"
            />
          );
        })}

        {rxArea && <path d={rxArea} fill="url(#precisionRxFill)" />}

        {txPath && (
          <path
            d={txPath}
            fill="none"
            stroke="#10B981"
            strokeWidth="1.5"
            vectorEffect="non-scaling-stroke"
          />
        )}

        {rxPath && (
          <path
            d={rxPath}
            fill="none"
            stroke="#2563EB"
            strokeWidth="1.75"
            vectorEffect="non-scaling-stroke"
          />
        )}

        {/* Hairline Crosshair */}
        {hoverIdx !== null && rxCoords[hoverIdx] && txCoords[hoverIdx] && (
          <g>
            <line
              x1={rxCoords[hoverIdx].x}
              y1={padTop}
              x2={rxCoords[hoverIdx].x}
              y2={padTop + usableH}
              stroke="currentColor"
              className="text-zinc-400 dark:text-zinc-600"
              strokeWidth="1"
              strokeDasharray="2 2"
              vectorEffect="non-scaling-stroke"
            />
          </g>
        )}
      </svg>

      {/* Bottom Time Axis */}
      <div className="mt-1 flex items-center justify-between text-[10px] font-mono text-zinc-400 dark:text-zinc-500 tabular-nums">
        <span>{firstTs ? formatClock(firstTs) : '—'}</span>
        <span>{tr("实时采样")}</span>
        <span>{lastTs ? formatClock(lastTs) : '—'}</span>
      </div>
    </div>
  );
}
