import { tr } from '../i18n';
import { useCallback, useEffect, useRef, useState } from 'react';
import { AnimatePresence, animate, motion } from 'motion/react';
import { RotateCw } from 'lucide-react';
import { SiteLogo } from './BrandLogo';
import { RouterLogo } from './RouterLogo';

type ProbeStatus = 'pending' | 'ok' | 'timeout' | 'error';

interface ProbeRow {
  id: string;
  label: string;
  host: string;
  kind: 'lan' | 'web' | string;
  status: ProbeStatus;
  ms: number;
  error?: string;
}

type StreamMsg =
  | { type: 'targets'; targets: Omit<ProbeRow, 'status' | 'ms'>[] }
  | { type: 'result'; result: { id: string; ms: number; status: ProbeStatus; error?: string } }
  | { type: 'done' };

const PLACEHOLDER_ROWS = 7;

/** Good / fair / poor thresholds: LAN is judged in single-digit ms, the internet in hundreds. */
function tone(row: ProbeRow): 'good' | 'fair' | 'poor' {
  const [good, fair] = row.kind === 'lan' ? [10, 40] : [150, 300];
  if (row.ms <= good) return 'good';
  if (row.ms <= fair) return 'fair';
  return 'poor';
}

const TONE_CLASS = {
  good: { dot: 'bg-emerald-500', text: 'text-zinc-800 dark:text-zinc-200' },
  fair: { dot: 'bg-amber-500', text: 'text-amber-700 dark:text-amber-400' },
  poor: { dot: 'bg-red-500', text: 'text-red-600 dark:text-red-400' },
};

function CountUp({ value }: { value: number }) {
  const [display, setDisplay] = useState(0);
  useEffect(() => {
    const controls = animate(0, value, {
      duration: 0.6,
      ease: [0.22, 1, 0.36, 1],
      onUpdate: setDisplay,
    });
    return () => controls.stop();
  }, [value]);
  return <>{display.toFixed(value < 10 ? 1 : 0)}</>;
}

/**
 * One-shot latency panel. Probes run on the controller and stream back one line per target,
 * so a site that times out (e.g. Google without a proxy) only affects its own row.
 * Starts shortly after mount so it never competes with the first dashboard load. Nothing is stored.
 */
export function NetworkLatency() {
  const [rows, setRows] = useState<ProbeRow[] | null>(null);
  const [running, setRunning] = useState(false);
  const abortRef = useRef<AbortController | null>(null);

  const run = useCallback(async () => {
    abortRef.current?.abort();
    const ac = new AbortController();
    abortRef.current = ac;
    setRunning(true);
    setRows((prev) => prev?.map((r) => ({ ...r, status: 'pending', ms: 0, error: undefined })) ?? null);

    const handle = (msg: StreamMsg) => {
      if (msg.type === 'targets') {
        setRows(msg.targets.map((t) => ({ ...t, status: 'pending', ms: 0 })));
      } else if (msg.type === 'result') {
        const res = msg.result;
        setRows((prev) =>
          prev?.map((r) => (r.id === res.id ? { ...r, status: res.status, ms: res.ms, error: res.error } : r)) ??
          null
        );
      }
    };

    try {
      const resp = await fetch('/api/netprobe', { signal: ac.signal, cache: 'no-store' });
      if (!resp.ok || !resp.body) throw new Error(`HTTP ${resp.status}`);
      const reader = resp.body.getReader();
      const decoder = new TextDecoder();
      let buf = '';
      for (;;) {
        const { value, done } = await reader.read();
        if (done) break;
        buf += decoder.decode(value, { stream: true });
        let nl: number;
        while ((nl = buf.indexOf('\n')) >= 0) {
          const line = buf.slice(0, nl).trim();
          buf = buf.slice(nl + 1);
          if (line) handle(JSON.parse(line) as StreamMsg);
        }
      }
    } catch {
      if (ac.signal.aborted) return;
    } finally {
      if (abortRef.current === ac) {
        // Anything still pending when the stream ends (controller restarted, network dropped) is a failure.
        setRows((prev) =>
          prev?.map((r) => (r.status === 'pending' ? { ...r, status: 'error', error: "中断" } : r)) ?? null
        );
        setRunning(false);
      }
    }
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(run, 600);
    return () => {
      window.clearTimeout(timer);
      abortRef.current?.abort();
    };
  }, [run]);

  const list: (ProbeRow | null)[] = rows ?? Array.from({ length: PLACEHOLDER_ROWS }, () => null);

  return (
    <div className="px-2 space-y-1.5">
      <div className="flex items-center justify-between">
        <span className="text-[11px] font-medium text-zinc-400">{tr("网络延迟")}</span>
        <button
          type="button"
          onClick={run}
          disabled={running}
          title={tr("重新测速")}
          className="rounded p-0.5 text-zinc-400 hover:text-zinc-800 dark:hover:text-zinc-200 disabled:cursor-default cursor-pointer transition-colors"
        >
          <RotateCw className={`w-3 h-3 ${running ? 'animate-spin' : ''}`} />
        </button>
      </div>

      <div className="space-y-0.5">
        {list.map((row, i) => (
          <motion.div
            key={row?.id ?? `ph-${i}`}
            initial={{ opacity: 0, x: -4 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: i * 0.03, duration: 0.2 }}
            title={row ? `${row.host}${row.error ? ` · ${tr(row.error)}` : ''}` : undefined}
            className={`flex items-center gap-2 text-[11.5px] ${
              row?.kind === 'lan'
                ? 'h-[27px] mb-1 pb-1 border-b border-dashed border-zinc-200/80 dark:border-zinc-800'
                : 'h-[22px]'
            }`}
          >
            {row ? (
              row.kind === 'lan' ? (
                <span className="flex w-[14px] justify-center">
                  <RouterLogo size={15} animated={false} />
                </span>
              ) : (
                <SiteLogo appId={row.id} domain={row.host} size={14} />
              )
            ) : (
              <span className="h-[14px] w-[14px] rounded-[4px] bg-zinc-200/80 dark:bg-zinc-800" />
            )}

            <span className="flex-1 truncate text-zinc-600 dark:text-zinc-400">
              {row ? tr(row.label) : <span className="inline-block h-2 w-14 rounded bg-zinc-200/80 dark:bg-zinc-800" />}
            </span>

            <span className="relative flex h-full min-w-[58px] items-center justify-end font-mono tabular-nums">
              <AnimatePresence mode="wait" initial={false}>
                {!row || row.status === 'pending' ? (
                  <motion.span
                    key="pending"
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.12 }}
                    className="relative h-[6px] w-10 overflow-hidden rounded-full bg-zinc-200/80 dark:bg-zinc-800"
                  >
                    <motion.span
                      className="absolute inset-y-0 w-4 rounded-full bg-zinc-400/50 dark:bg-zinc-500/50"
                      animate={{ x: [-16, 40] }}
                      transition={{ duration: 0.9, repeat: Infinity, ease: 'easeInOut', delay: i * 0.07 }}
                    />
                  </motion.span>
                ) : row.status === 'ok' ? (
                  <motion.span
                    key="ok"
                    initial={{ opacity: 0, y: 4 }}
                    animate={{ opacity: 1, y: 0 }}
                    exit={{ opacity: 0 }}
                    transition={{ type: 'spring', stiffness: 500, damping: 32 }}
                    className={`flex items-center gap-1.5 ${TONE_CLASS[tone(row)].text}`}
                  >
                    <motion.span
                      initial={{ scale: 0 }}
                      animate={{ scale: 1 }}
                      transition={{ type: 'spring', stiffness: 600, damping: 20, delay: 0.05 }}
                      className={`h-1.5 w-1.5 rounded-full ${TONE_CLASS[tone(row)].dot}`}
                    />
                    <span>
                      <CountUp value={row.ms} />
                      <span className="ml-0.5 text-[10px] text-zinc-400">ms</span>
                    </span>
                  </motion.span>
                ) : (
                  <motion.span
                    key="fail"
                    initial={{ opacity: 0, x: 4 }}
                    animate={{ opacity: 1, x: [4, -2, 1, 0] }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.35 }}
                    className="flex items-center gap-1.5 font-sans text-[11px] text-red-600 dark:text-red-400"
                  >
                    <span className="h-1.5 w-1.5 rounded-full bg-red-500/70" />
                    {row.status === 'timeout' ? tr("超时") : tr(row.error || "失败")}
                  </motion.span>
                )}
              </AnimatePresence>
            </span>
          </motion.div>
        ))}
      </div>
    </div>
  );
}
