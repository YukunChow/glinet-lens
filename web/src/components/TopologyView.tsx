import { getLocale, tr, useLanguage } from '../i18n';
import { useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { Cable, Globe, Wifi } from 'lucide-react';
import type { Device, RouterBoardInfo } from '../types';
import { formatBps, getDeviceDisplayName } from '../utils/format';
import { HardwareIcon } from './HardwareIcon';
import { WirelessLinkStats } from './WirelessLinkStats';
import { RouterLogo } from './RouterLogo';

/**
 * Top-down topology tree in the spirit of UniFi: Internet → router → one branch per connection type → clients.
 * Everything snaps to a grid with rounded orthogonal connectors. Link width follows live throughput; wired links
 * are solid, wireless links dashed, and links with traffic carry a flow animation (toward the client = download).
 */

interface TopologyViewProps {
  devices: Device[];
  board: RouterBoardInfo;
  totalDownBps: number;
  totalUpBps: number;
  selectedMac: string | null;
  onSelect: (mac: string) => void;
}

// ---------- Grid ----------
const PAD = 24;
const COL_W = 252; // one client column
const COL_GAP = 20;
const SPINE_DX = 16; // spine x inside a column
const CARD_DX = 34; // card left edge inside a column
const CARD_W = COL_W - CARD_DX;
const WIRELESS_H = 74;
const WIRED_H = 46;
const ROW_GAP = 10;
const INTERNET_Y = 16;
const INTERNET_H = 48;
const ROUTER_Y = 100;
const ROUTER_H = 66;
const TRUNK_Y = ROUTER_Y + ROUTER_H + 28;
const GROUP_Y = TRUNK_Y + 26;
const GROUP_H = 30;
const COMB_Y = GROUP_Y + GROUP_H + 14;
const FIRST_ROW_Y = COMB_Y + 18;
const CORNER = 9;
const MIN_ROWS_BEFORE_SPLIT = 6;
const ROUTER_W = 248;
const INTERNET_W = 216;

const GROUPS = [
  { id: 'wired', label: '有线', wireless: false },
  { id: 'wifi_2g', label: '2.4 GHz', wireless: true },
  { id: 'wifi_5g', label: '5 GHz', wireless: true },
  { id: 'wifi_6g', label: '6 GHz', wireless: true },
  { id: 'wifi_mlo', label: 'Wi-Fi 7 MLO', wireless: true },
] as const;

const groupOf = (d: Device): string =>
  GROUPS.some((g) => g.id === d.connectionType) ? d.connectionType : 'wired';

type Pt = [number, number];

/** Orthogonal polyline with rounded corners (collinear and duplicate points are dropped first). */
function elbowPath(points: Pt[]): string {
  const clean: Pt[] = [];
  for (const p of points) {
    const last = clean[clean.length - 1];
    if (last && last[0] === p[0] && last[1] === p[1]) continue;
    if (clean.length >= 2) {
      const a = clean[clean.length - 2];
      const b = clean[clean.length - 1];
      if ((a[0] === b[0] && b[0] === p[0]) || (a[1] === b[1] && b[1] === p[1])) clean.pop();
    }
    clean.push(p);
  }
  let d = `M ${clean[0][0]} ${clean[0][1]}`;
  for (let i = 1; i < clean.length; i++) {
    const [x, y] = clean[i];
    if (i === clean.length - 1) {
      d += ` L ${x} ${y}`;
      break;
    }
    const [px, py] = clean[i - 1];
    const [nx, ny] = clean[i + 1];
    const r = Math.min(CORNER, Math.hypot(x - px, y - py) / 2, Math.hypot(nx - x, ny - y) / 2);
    d += ` L ${x - Math.sign(x - px) * r} ${y - Math.sign(y - py) * r}`;
    d += ` Q ${x} ${y} ${x + Math.sign(nx - x) * r} ${y + Math.sign(ny - y) * r}`;
  }
  return d;
}

/** 1.25 px idle, thicker with log(rate): ≈2.5 px at 1 Mbps, ≈4 px at 100 Mbps. */
function linkWidth(bps: number): number {
  const l = Math.log10(Math.max(bps, 1));
  return Math.min(5.5, Math.max(1.25, 1 + 0.55 * Math.max(0, l - 3.3)));
}

/** Seconds per dash period; null = idle (no animation). */
function flowDuration(bps: number): number | null {
  if (bps < 8_000) return null;
  return Math.min(2.2, Math.max(0.35, 3.2 - 0.32 * Math.log10(bps)));
}

function compactBps(bps: number): string {
  if (bps <= 0) return '0';
  if (bps < 1_000) return '<1K';
  if (bps < 1_000_000) return `${Math.round(bps / 1_000)}K`;
  if (bps < 1_000_000_000) return `${(bps / 1_000_000).toFixed(bps < 10_000_000 ? 1 : 0)}M`;
  return `${(bps / 1_000_000_000).toFixed(1)}G`;
}

function useWidth<T extends HTMLElement>(): [React.RefObject<T | null>, number] {
  const ref = useRef<T>(null);
  const [w, setW] = useState(1100);
  useEffect(() => {
    if (!ref.current) return;
    const ro = new ResizeObserver(([e]) => setW(e.contentRect.width));
    ro.observe(ref.current);
    return () => ro.disconnect();
  }, []);
  return [ref, w];
}

// ---------- Layout ----------
interface ClientNode {
  device: Device;
  x: number; // card left
  height: number;
  y: number; // card top
  stub: string; // short branch from the column spine to the card
  bps: number;
  wireless: boolean;
}
interface GroupNode {
  id: string;
  label: string;
  wireless: boolean;
  count: number;
  bps: number;
  x: number; // column left
  path: string; // bus segment from the router trunk down to the group node
}
interface Spine {
  key: string;
  groupId: string;
  wireless: boolean;
  path: string;
}

function buildLayout(devices: Device[], width: number) {
  const byGroup = GROUPS.map((g) => ({
    ...g,
    clients: devices
      .filter((d) => groupOf(d) === g.id)
      .sort((a, b) => getDeviceDisplayName(a).localeCompare(getDeviceDisplayName(b), getLocale())),
  })).filter((g) => g.clients.length > 0);

  // Give extra columns to the tallest groups while horizontal space allows.
  const maxCols = Math.max(byGroup.length, Math.floor((width - 2 * PAD + COL_GAP) / (COL_W + COL_GAP)));
  const cols = byGroup.map(() => 1);
  for (let used = byGroup.length; used < maxCols; used++) {
    let best = -1;
    let bestRows = MIN_ROWS_BEFORE_SPLIT;
    byGroup.forEach((g, i) => {
      const rows = Math.ceil(g.clients.length / cols[i]);
      if (rows > bestRows) {
        best = i;
        bestRows = rows;
      }
    });
    if (best < 0) break;
    cols[best]++;
  }

  const totalCols = cols.reduce((a, b) => a + b, 0);
  const blockW = totalCols * COL_W + Math.max(0, totalCols - 1) * COL_GAP;
  const canvasW = Math.max(width, blockW + 2 * PAD, ROUTER_W + 2 * PAD);
  const cx = Math.round(canvasW / 2);
  const left0 = Math.round((canvasW - blockW) / 2);
  const routerBottom = ROUTER_Y + ROUTER_H;

  const groups: GroupNode[] = [];
  const clients: ClientNode[] = [];
  const spines: Spine[] = [];
  let colIndex = 0;
  let branchHeight = WIRED_H + ROW_GAP;

  byGroup.forEach((g, gi) => {
    const groupLeft = left0 + colIndex * (COL_W + COL_GAP);
    const gx = groupLeft + SPINE_DX;
    const rows = Math.ceil(g.clients.length / cols[gi]);
    const height = g.wireless ? WIRELESS_H : WIRED_H;
    branchHeight = Math.max(branchHeight, rows * (height + ROW_GAP));
    let groupBps = 0;

    // One spine per sub-column: the first drops straight from the group node, the others branch off a comb.
    for (let c = 0; c * rows < g.clients.length; c++) {
      const sx = groupLeft + c * (COL_W + COL_GAP) + SPINE_DX;
      const inCol = Math.min(rows, g.clients.length - c * rows);
      const lastCy = FIRST_ROW_Y + (inCol - 1) * (height + ROW_GAP) + height / 2;
      const prevSx = sx - (COL_W + COL_GAP);
      spines.push({
        key: `${g.id}-${c}`,
        groupId: g.id,
        wireless: g.wireless,
        path:
          c === 0
            ? `M ${gx} ${GROUP_Y + GROUP_H} L ${gx} ${lastCy}`
            : elbowPath([
                [prevSx, COMB_Y],
                [sx, COMB_Y],
                [sx, lastCy],
              ]),
      });
    }

    g.clients.forEach((d, i) => {
      // Fill column by column so each column reads top to bottom.
      const colLeft = groupLeft + Math.floor(i / rows) * (COL_W + COL_GAP);
      const sx = colLeft + SPINE_DX;
      const x = colLeft + CARD_DX;
      const y = FIRST_ROW_Y + (i % rows) * (height + ROW_GAP);
      const cy = y + height / 2;
      const bps = d.liveDownBps + d.liveUpBps;
      groupBps += bps;
      clients.push({ device: d, x, y, height, bps, wireless: g.wireless, stub: `M ${sx} ${cy} L ${x} ${cy}` });
    });

    groups.push({
      id: g.id,
      label: g.label,
      wireless: g.wireless,
      count: g.clients.length,
      bps: groupBps,
      x: groupLeft,
      path: elbowPath([
        [cx, TRUNK_Y],
        [gx, TRUNK_Y],
        [gx, GROUP_Y],
      ]),
    });
    colIndex += cols[gi];
  });

  const canvasH = FIRST_ROW_Y + branchHeight + PAD;
  return { canvasW, canvasH, cx, groups, clients, spines };
}

// ---------- Rendering ----------
function strokeClass(d: Device | null, wireless: boolean, active: boolean): string {
  if (d?.blocked) return 'stroke-red-400 dark:stroke-red-500/80';
  if (d && (d.rateLimitDownKbps > 0 || d.rateLimitUpKbps > 0)) return 'stroke-amber-500';
  if (wireless) return active ? 'stroke-sky-500 dark:stroke-sky-400' : 'stroke-sky-300 dark:stroke-sky-900';
  return active ? 'stroke-zinc-500 dark:stroke-zinc-400' : 'stroke-zinc-300 dark:stroke-zinc-700';
}

function Link({
  d,
  bps,
  wireless,
  device,
  dim,
  reverse,
  animated = true,
  tone,
}: {
  d: string;
  bps: number;
  wireless: boolean;
  device: Device | null;
  dim: boolean;
  reverse?: boolean;
  /** Backbone segments shared by several clients stay still; only per-link segments carry flow. */
  animated?: boolean;
  /** Override the colour (backbone segments are always neutral). */
  tone?: string;
}) {
  const width = linkWidth(bps);
  const dur = !animated || device?.blocked ? null : flowDuration(bps);
  const flow = dur
    ? {
        animation: `${wireless ? 'lens-flow-10' : 'lens-flow-20'} ${dur}s linear infinite`,
        animationDirection: reverse ? 'reverse' : 'normal',
      }
    : undefined;
  return (
    <motion.g initial={{ opacity: 0 }} animate={{ opacity: dim ? 0.18 : 1 }} transition={{ duration: 0.2 }}>
      <path
        d={d}
        fill="none"
        strokeWidth={width}
        strokeLinecap={wireless ? 'butt' : 'round'}
        strokeLinejoin="round"
        strokeDasharray={device?.blocked ? '2 4' : wireless ? '6 4' : undefined}
        className={`${tone ?? strokeClass(device, wireless, dur !== null)} lens-flow`}
        style={wireless ? flow : undefined}
      />
      {/* Wired links stay solid; small beads ride along them to show the flow */}
      {!wireless && dur !== null && (
        <path
          d={d}
          fill="none"
          strokeWidth={width + 1.8}
          strokeLinecap="round"
          strokeDasharray="0.1 19.9"
          className="stroke-zinc-800 dark:stroke-zinc-100 lens-flow"
          style={flow}
        />
      )}
    </motion.g>
  );
}

const cardSpring = { type: 'spring', stiffness: 260, damping: 28 } as const;
const BACKBONE = 'stroke-zinc-300 dark:stroke-zinc-700';

export function TopologyView({ devices, board, totalDownBps, totalUpBps, selectedMac, onSelect }: TopologyViewProps) {
  const [containerRef, width] = useWidth<HTMLDivElement>();
  const [hovered, setHovered] = useState<string | null>(null);
  const language = useLanguage();
  const online = useMemo(() => devices.filter((d) => d.online), [devices]);
  const offlineCount = devices.length - online.length;
  const { canvasW, canvasH, cx, groups, clients, spines } = useMemo(() => buildLayout(online, width), [online, width, language]);

  const hoveredDevice = hovered ? online.find((d) => d.mac === hovered) : undefined;
  const hoveredGroup = hoveredDevice ? groupOf(hoveredDevice) : null;

  return (
    <div className="panel rounded-lg overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5 border-b border-zinc-200/80 dark:border-zinc-800 text-[11px] text-zinc-500 select-none">
        <div className="flex items-center gap-4">
          <span className="flex items-center gap-1.5">
            <svg width="20" height="6">
              <line x1="1" y1="3" x2="19" y2="3" strokeWidth="2" strokeLinecap="round" className="stroke-zinc-500" />
            </svg>{tr("有线")}</span>
          <span className="flex items-center gap-1.5">
            <svg width="20" height="6">
              <line x1="1" y1="3" x2="19" y2="3" strokeWidth="2" strokeDasharray="5 3" className="stroke-sky-500" />
            </svg>{tr("无线")}</span>
          <span className="hidden sm:inline">{tr("线越粗速率越高，流动方向为下行")}</span>
        </div>
        {offlineCount > 0 && <span>{tr("另有 {0} 台离线设备未显示", offlineCount)}</span>}
      </div>

      <div ref={containerRef} className="overflow-x-auto">
        <div className="relative" style={{ width: canvasW, height: canvasH }}>
          <svg width={canvasW} height={canvasH} className="absolute inset-0">
            {/* WAN uplink */}
            <Link
              d={`M ${cx} ${INTERNET_Y + INTERNET_H} L ${cx} ${ROUTER_Y}`}
              bps={totalDownBps + totalUpBps}
              wireless={false}
              device={null}
              dim={false}
            />
            {/* Backbone: router trunk → connection types (neutral, shared, so it never mixes dash patterns) */}
            <Link
              d={`M ${cx} ${ROUTER_Y + ROUTER_H} L ${cx} ${TRUNK_Y}`}
              bps={totalDownBps + totalUpBps}
              wireless={false}
              device={null}
              dim={false}
              animated={false}
              tone={BACKBONE}
            />
            {[...groups]
              .sort((a, b) => a.bps - b.bps)
              .map((g) => (
                <Link
                  key={g.id}
                  d={g.path}
                  bps={g.bps}
                  wireless={false}
                  device={null}
                  dim={hoveredGroup !== null && hoveredGroup !== g.id}
                  animated={false}
                  tone={BACKBONE}
                />
              ))}
            {/* One spine per column: solid for wired, dashed for wireless */}
            {spines.map((sp) => (
              <motion.path
                key={sp.key}
                d={sp.path}
                fill="none"
                strokeWidth={1.5}
                strokeDasharray={sp.wireless ? '4 3' : undefined}
                initial={{ opacity: 0 }}
                animate={{ opacity: hoveredGroup !== null && hoveredGroup !== sp.groupId ? 0.25 : 1 }}
                transition={{ duration: 0.2 }}
                className={sp.wireless ? 'stroke-sky-300 dark:stroke-sky-800' : 'stroke-zinc-300 dark:stroke-zinc-700'}
              />
            ))}
            {/* Per-client branch: width = this client's rate, colour = its state, flow = its traffic */}
            {clients.map((c) => (
              <Link
                key={c.device.mac}
                d={c.stub}
                bps={c.bps}
                wireless={c.wireless}
                device={c.device}
                dim={hovered !== null && hovered !== c.device.mac}
                reverse={c.device.liveUpBps > c.device.liveDownBps}
              />
            ))}
          </svg>

          {/* Internet */}
          <motion.div
            initial={{ opacity: 0, y: -6 }}
            animate={{ opacity: 1, y: 0 }}
            transition={cardSpring}
            className="absolute flex items-center gap-2.5 rounded-lg border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-2"
            style={{ left: cx - INTERNET_W / 2, top: INTERNET_Y, width: INTERNET_W, height: INTERNET_H }}
          >
            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300">
              <Globe className="w-4 h-4" strokeWidth={1.75} />
            </span>
            <span className="min-w-0">
              <span className="block text-[12px] font-medium leading-tight text-zinc-900 dark:text-zinc-100">{tr("互联网")}</span>
              <span className="mt-0.5 block truncate font-mono text-[10.5px] leading-tight text-zinc-400">
                {board.wanIp || '—'}
                {board.wanProto && ` · ${board.wanProto.toUpperCase()}`}
              </span>
            </span>
          </motion.div>

          {/* Router */}
          <motion.div
            initial={{ opacity: 0, y: -6 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ ...cardSpring, delay: 0.04 }}
            className="absolute flex items-center gap-3 rounded-xl border border-zinc-300 dark:border-zinc-700 bg-white dark:bg-zinc-900 px-2.5 shadow-sm"
            style={{ left: cx - ROUTER_W / 2, top: ROUTER_Y, width: ROUTER_W, height: ROUTER_H }}
          >
            <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-zinc-100 dark:bg-zinc-800">
              <RouterLogo size={32} animated={false} />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block truncate text-[13px] font-semibold leading-tight text-zinc-900 dark:text-zinc-100">
                {board.hostname || 'GL.iNet'}
              </span>
              <span className="mt-1 flex items-center gap-2.5 font-mono text-[10.5px] leading-tight text-zinc-500 tabular-nums">
                <span>↓ {formatBps(totalDownBps).full}</span>
                <span>↑ {formatBps(totalUpBps).full}</span>
              </span>
            </span>
          </motion.div>

          {/* Connection-type nodes */}
          {groups.map((g, i) => (
            <motion.div
              key={g.id}
              initial={{ opacity: 0, x: g.x, y: GROUP_Y - 6 }}
              animate={{ opacity: hoveredGroup && hoveredGroup !== g.id ? 0.45 : 1, x: g.x, y: GROUP_Y }}
              transition={{ ...cardSpring, delay: 0.06 + i * 0.03, opacity: { duration: 0.18 } }}
              className="absolute left-0 top-0 flex items-center gap-1.5 whitespace-nowrap rounded-full border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 pl-[3px] pr-2.5 text-[11px] shadow-2xs"
              style={{ height: GROUP_H }}
            >
              <span
                className={`flex h-6 w-6 items-center justify-center rounded-full ${
                  g.wireless
                    ? 'bg-sky-500/10 text-sky-600 dark:text-sky-400'
                    : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300'
                }`}
              >
                {g.wireless ? <Wifi className="w-3 h-3" strokeWidth={2.2} /> : <Cable className="w-3 h-3" strokeWidth={2.2} />}
              </span>
              <span className="font-medium text-zinc-800 dark:text-zinc-200">{tr(g.label)}</span>
              <span className="font-mono text-zinc-400 tabular-nums">{g.count}</span>
              {g.bps >= 1000 && (
                <span className="font-mono text-[10.5px] text-zinc-400 tabular-nums">· ↓{compactBps(g.bps)}</span>
              )}
            </motion.div>
          ))}

          {/* Clients */}
          <AnimatePresence initial={false}>
            {clients.map((c, i) => {
              const d = c.device;
              const limited = d.rateLimitDownKbps > 0 || d.rateLimitUpKbps > 0;
              const selected = selectedMac === d.mac;
              const dim = hovered !== null && hovered !== d.mac;
              return (
                <motion.button
                  key={d.mac}
                  type="button"
                  initial={{ opacity: 0, x: c.x, y: c.y + 8 }}
                  animate={{ opacity: dim ? 0.5 : 1, x: c.x, y: c.y }}
                  exit={{ opacity: 0 }}
                  transition={{ ...cardSpring, delay: Math.min(i * 0.012, 0.25), opacity: { duration: 0.18 } }}
                  onMouseEnter={() => setHovered(d.mac)}
                  onMouseLeave={() => setHovered(null)}
                  onFocus={() => setHovered(d.mac)}
                  onBlur={() => setHovered(null)}
                  onClick={() => onSelect(d.mac)}
                  title={`${getDeviceDisplayName(d)} · ${d.ip || d.mac}`}
                  className={`absolute left-0 top-0 flex items-center gap-2 rounded-lg border bg-white dark:bg-zinc-900 pl-[7px] pr-2 text-left cursor-pointer transition-[border-color,box-shadow] duration-150 ${
                    selected
                      ? 'border-zinc-900 dark:border-zinc-100 shadow-md'
                      : d.blocked
                        ? 'border-red-300 dark:border-red-500/50'
                        : limited
                          ? 'border-amber-300 dark:border-amber-500/50'
                          : 'border-zinc-200 dark:border-zinc-800 hover:border-zinc-400 dark:hover:border-zinc-600 hover:shadow-sm'
                  }`}
                  style={{ width: CARD_W, height: c.height }}
                >
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-zinc-100 dark:bg-zinc-800">
                    <HardwareIcon icon={d.displayIcon} size={19} />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-[12px] font-medium leading-tight text-zinc-900 dark:text-zinc-100">
                      {getDeviceDisplayName(d)}
                    </span>
                    <span className="mt-[3px] block truncate font-mono text-[10px] leading-tight text-zinc-400 tabular-nums">
                      {d.blocked ? (
                        <span className="font-sans text-red-500">{tr("已禁止联网")}</span>
                      ) : c.bps >= 1000 ? (
                        <>
                          <span className="text-zinc-600 dark:text-zinc-300">↓{compactBps(d.liveDownBps)}</span>
                          <span className="ml-1.5">↑{compactBps(d.liveUpBps)}</span>
                        </>
                      ) : (
                        d.ip || '—'
                      )}
                    </span>
                    <WirelessLinkStats device={d}/>
                  </span>
                  {limited && !d.blocked && (
                    <span className="shrink-0 rounded border border-amber-500/30 bg-amber-500/10 px-1 font-mono text-[9.5px] text-amber-600 dark:text-amber-400">
                      ≤{Math.round(d.rateLimitDownKbps / 1000)}M
                    </span>
                  )}
                </motion.button>
              );
            })}
          </AnimatePresence>

          {clients.length === 0 && (
            <div className="absolute inset-x-0 text-center text-xs text-zinc-400" style={{ top: GROUP_Y + 6 }}>{tr("没有符合筛选条件的在线设备")}</div>
          )}
        </div>
      </div>
    </div>
  );
}
