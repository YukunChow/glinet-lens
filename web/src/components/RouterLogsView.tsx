import { serverText } from '../utils/serverText';
import { tr } from '../i18n';
import { useEffect, useRef, useState } from 'react';
import { AlertCircle, Check, ChevronLeft, ChevronRight, Cpu, FileText, RefreshCw, Search } from 'lucide-react';
import { allTime, TimeRangeFilter, timeParams, type TimeRange } from './TimeRangeFilter';
import { motion } from 'motion/react';

type Source = 'system' | 'kernel';

interface LogEntry {
  id: number;
  time: string;
  uptime?: string;
  level: string;
  facility?: string;
  process: string;
  message: string;
}

interface LogPage {
  entries: LogEntry[];
  nextBefore: number;
  lastSync: number;
  error: string;
}

const levels: Record<string, string> = {
  emerg: '紧急', alert: '警报', crit: '严重', err: '错误', warn: '警告',
  notice: '通知', info: '信息', debug: '调试', unknown: '未标注',
};
const field = 'rounded-md border border-zinc-200 bg-white text-xs dark:border-zinc-700 dark:bg-zinc-900';
const control = field + ' inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 hover:bg-zinc-50 dark:hover:bg-zinc-800 cursor-pointer disabled:opacity-40 disabled:cursor-default';
const clock = new Intl.DateTimeFormat('sv-SE', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' });

function LogRow({ entry }: { entry: LogEntry }) {
  const severe = ['emerg', 'alert', 'crit', 'err'].includes(entry.level);
  const tone = severe ? 'text-red-700 bg-red-50 dark:text-red-300 dark:bg-red-950/50'
    : entry.level === 'warn' ? 'text-amber-800 bg-amber-50 dark:text-amber-300 dark:bg-amber-950/50'
    : 'text-zinc-600 bg-zinc-100 dark:text-zinc-300 dark:bg-zinc-800';
  const stamp = entry.uptime && entry.time ? clock.format(new Date(entry.time)) : entry.time;
  const [date, time] = stamp.split(' ');
  return (
    <li className="grid grid-cols-[5.6rem_minmax(0,1fr)] items-start gap-x-3 gap-y-1 border-b border-zinc-100 px-3 py-2.5 last:border-0 dark:border-zinc-800/80 sm:grid-cols-[6rem_9rem_minmax(0,1fr)] sm:px-4">
      <div className="flex flex-col font-mono tabular-nums leading-tight" title={entry.uptime ? tr("开机后 {0} 秒，日期按控制器采样估算", entry.uptime) : tr("路由器本地时间")}>
        <span className="text-xs">{time || (entry.uptime ? '+' + entry.uptime + 's' : date || '—')}</span>
        {time && <span className="mt-1 text-[10px] text-zinc-500">{date}</span>}
      </div>
      <div className="flex min-w-0 flex-wrap items-center gap-1.5 sm:flex-col sm:items-start">
        <span title={[entry.facility, entry.level].filter(Boolean).join('.')} className={`rounded px-1.5 py-0.5 text-[10px] leading-tight ${tone}`}>{tr(levels[entry.level] ?? entry.level)}</span>
        {entry.process && <span className="break-all font-mono text-[10.5px] text-zinc-500 dark:text-zinc-400">{entry.process}</span>}
      </div>
      <div className="col-span-2 whitespace-pre-wrap break-words font-mono text-[11.5px] leading-relaxed text-zinc-700 dark:text-zinc-300 sm:col-span-1 [overflow-wrap:anywhere]">{entry.message}</div>
    </li>
  );
}

function LogResults({ source, level, query, range }: { source: Source; level: string; query: string; range: TimeRange }) {
  const [cursors, setCursors] = useState([0]);
  const before = cursors[cursors.length - 1];
  const [page, setPage] = useState<LogPage | null>(null);
  const [failure, setFailure] = useState('');
  const [loading, setLoading] = useState(true);
  const [revision, setRevision] = useState(0);
  const list = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (before) return;
    const timer = window.setInterval(() => {
      if (!document.hidden && !list.current?.scrollTop && !window.getSelection()?.toString()) {
        setRevision((n) => n + 1);
      }
    }, 30000);
    return () => window.clearInterval(timer);
  }, [before]);

  useEffect(() => {
    const ctrl = new AbortController();
    const params = timeParams(range, source === 'system');
    params.set('source',source); params.set('level',level); params.set('q',query);
    if (before) params.set('before', String(before));
    setLoading(true);
    (async () => {
      try {
        const res = await fetch(`/api/router-logs?${params}`, { signal: ctrl.signal });
        if (!res.ok) throw new Error(`读取归档失败（HTTP ${res.status}）`);
        const data: LogPage = await res.json();
        if (!ctrl.signal.aborted) {
          setPage(data);
          setFailure('');
        }
      } catch (error) {
        if (!ctrl.signal.aborted) setFailure(error instanceof Error ? error.message : '读取归档失败');
      } finally {
        if (!ctrl.signal.aborted) setLoading(false);
      }
    })();
    return () => ctrl.abort();
  }, [source, level, query, range, before, revision]);

  const navigate = (next: number[]) => {
    setPage(null);
    setLoading(true);
    setFailure('');
    setCursors(next);
    list.current?.scrollTo(0, 0);
  };
  const archiveError = page?.error;
  const empty = query || level || range.start || range.end ? tr("没有匹配的日志") : page?.lastSync ? tr("缓冲区中没有日志") : tr("等待首次采集");
  return (
    <section className="panel rounded-lg overflow-hidden" aria-label={tr("日志归档")}>
      <div className="flex flex-wrap items-center justify-between gap-2 px-3 py-2.5 sm:px-4">
        <div className="text-[11.5px] text-zinc-500 flex flex-wrap items-center gap-x-2 gap-y-1">
          {page?.lastSync ? <>
            {archiveError ? <AlertCircle size={14} className="text-amber-600" /> : <Check size={14} className="text-emerald-600" />}
            <span>{tr("最近归档 ")}<span className="font-mono">{clock.format(page.lastSync)}</span></span>
          </> : <span>{tr("每分钟采集")}</span>}
          <span className="text-zinc-400">{tr("· 保留 30 天")}</span>
        </div>
        <button className={control} onClick={() => setRevision((n) => n + 1)} disabled={loading}>
          <RefreshCw size={12} className={loading ? 'motion-safe:animate-spin' : ''} />{tr("刷新")}</button>
      </div>
      {(failure || archiveError) && <div role="alert" className="border-t border-amber-500/20 bg-amber-500/5 px-4 py-2 text-xs text-amber-800 dark:text-amber-300 break-words">
        {serverText(failure) || tr("本次采集失败，稍后自动重试。{0}", serverText(archiveError))}
      </div>}
      <div className="hidden sm:grid grid-cols-[6rem_9rem_minmax(0,1fr)] gap-3 border-y border-zinc-200 bg-zinc-50 px-4 py-2 text-[11px] text-zinc-500 dark:border-zinc-800 dark:bg-zinc-900">
        <span>{source === 'system' ? tr("路由器时间") : tr("估算时间")}</span><span>{tr("级别 / 进程")}</span><span>{tr("消息")}</span>
      </div>
      <div ref={list} className="max-h-[60vh] min-h-44 overflow-auto" aria-busy={loading}>
        {page?.entries.length ? (
          <ol>{page.entries.map((entry) => <LogRow key={entry.id} entry={entry} />)}</ol>
        ) : <div className="flex min-h-44 items-center justify-center text-xs text-zinc-500">
          {loading ? tr("正在读取日志…") : failure || archiveError ? tr("暂无可显示的记录") : empty}
        </div>}
      </div>
      <div className="flex items-center justify-between gap-2 border-t border-zinc-200 px-3 py-2 text-[11px] text-zinc-500 dark:border-zinc-800 sm:px-4">
        <span>{tr("第 {0} 页 · {1} 条", cursors.length, page?.entries.length ?? 0)}</span>
        <div className="flex gap-1.5">
          <button className={control} disabled={cursors.length === 1 || loading} onClick={() => navigate(cursors.slice(0, -1))}><ChevronLeft size={12} />{tr("较新")}</button>
          <button className={control} disabled={!page?.nextBefore || loading} onClick={() => page?.nextBefore && navigate([...cursors, page.nextBefore])}>{tr("较早")}<ChevronRight size={12} /></button>
        </div>
      </div>
    </section>
  );
}

export function RouterLogsView() {
  const [range, setRange] = useState(allTime);
  const [source, setSource] = useState<Source>('system');
  const [level, setLevel] = useState('');
  const [input, setInput] = useState('');
  const [query, setQuery] = useState('');
  useEffect(() => {
    const timer = setTimeout(() => setQuery(input.trim()), 250);
    return () => clearTimeout(timer);
  }, [input]);
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2.5">
        <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-100 p-0.5 dark:border-zinc-800 dark:bg-zinc-900">
          {([{ id: 'system', name: tr("系统日志"), icon: FileText }, { id: 'kernel', name: tr("内核日志"), icon: Cpu }] as const).map(({ id, name, icon: Icon }) => (
            <button key={id} aria-pressed={id === source} onClick={() => setSource(id)} className="relative cursor-pointer rounded-md px-3 py-1.5">
              {id === source && <motion.span layoutId="log-source" className="absolute inset-0 rounded-md bg-white shadow-sm dark:bg-zinc-800" />}
              <span className="relative flex items-center gap-1.5 text-xs"><Icon size={13} />{name}</span>
            </button>
          ))}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <label className="relative">
            <Search size={13} className="absolute left-2 top-1/2 -translate-y-1/2 text-zinc-400" />
            <input type="search" aria-label={tr("搜索进程或消息")} placeholder={tr("搜索进程或消息")} value={input} onChange={(e) => setInput(e.target.value)} className={field + ' w-44 py-1.5 pl-7 pr-2 sm:w-56'} />
          </label>
          <select aria-label={tr("日志级别")} className={field + ' py-1.5 px-2'} value={level} onChange={(e) => setLevel(e.target.value)}>
            <option value="">{tr("全部级别")}</option>
            {Object.entries(levels).map(([value, label]) => <option key={value} value={value}>{tr(label)}</option>)}
          </select>
        </div>
      </div>
      <TimeRangeFilter value={range} onChange={setRange} wallClock={source === 'system'}/>
      <LogResults key={JSON.stringify([source, level, query, range])} source={source} level={level} query={query} range={range}/>
    </div>
  );
}
