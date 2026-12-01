import { serverText } from '../utils/serverText';
import { tr } from '../i18n';
import { useEffect, useState } from 'react';
import { timeParams, type TimeRange } from './TimeRangeFilter';

export function useRecordHistory<T>(
  kind: 'dns' | 'events',
  range: TimeRange,
  filters?: { app?: string; verdict?: string },
) {
  const active = !!(range.start || range.end);
  const query = timeParams(range);
  if (filters?.app) query.set('app', filters.app);
  if (filters?.verdict) query.set('verdict', filters.verdict);
  const key = '/api/history/' + kind + '?' + query.toString();
  const [nav, setNav] = useState({ key: '', cursors: [''] });
  const cursors = nav.key === key ? nav.cursors : [''];
  const cursor = cursors[cursors.length - 1];
  const url = cursor ? key + '&before=' + encodeURIComponent(cursor) : key;
  const [page, setPage] = useState<{ url: string; entries: T[]; nextBefore: string; error?: string } | null>(
    null,
  );
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    if (!active) {
      setPage(null);
      return;
    }
    const ctrl = new AbortController();
    setPage(null);
    (async () => {
      try {
        const res = await fetch(url, { signal: ctrl.signal, cache: 'no-store' });
        const body = await res.json();
        if (!res.ok) throw new Error(body.error || '读取历史记录失败');
        if (!ctrl.signal.aborted) setPage({ url, entries: body.entries, nextBefore: body.nextBefore });
      } catch (e) {
        if (!ctrl.signal.aborted) setPage({ url, entries: [], nextBefore: '', error: (e as Error).message });
      }
    })();
    return () => ctrl.abort();
  }, [active, url, revision]);
  // Discard pagination even if the user later returns to the same range.
  useEffect(() => {
    setNav({ key, cursors: [''] });
  }, [key]);
  const current = page?.url === url ? page : null;
  return {
    active,
    entries: current?.entries ?? [],
    loading: active && !current,
    error: current?.error,
    number: cursors.length,
    canPrev: cursors.length > 1,
    canNext: !!current?.nextBefore,
    prev: () => setNav({ key, cursors: cursors.slice(0, -1) }),
    next: () => {
      if (current?.nextBefore) setNav({ key, cursors: [...cursors, current.nextBefore] });
    },
    retry: () => setRevision((n) => n + 1),
  };
}

export function HistoryPages({ history }: { history: ReturnType<typeof useRecordHistory> }) {
  if (!history.active) return null;
  return (
    <div className="mg-head border-t border-zinc-200 dark:border-zinc-800 px-4 py-2 text-xs text-zinc-500">
      {history.error ? (
        <span role="alert">
          {serverText(history.error)}{' '}
          <button className="mg-btn" onClick={history.retry}>{tr("重试")}</button>
        </span>
      ) : (
        <span>
          {history.loading ? tr("正在查询…") : tr("第 {0} 页 · {1} 条", history.number, history.entries.length)}
        </span>
      )}
      <div className="flex gap-2">
        <button className="mg-btn" disabled={!history.canPrev || history.loading} onClick={history.prev}>{tr("较新")}</button>
        <button className="mg-btn" disabled={!history.canNext || history.loading} onClick={history.next}>{tr("较早")}</button>
      </div>
    </div>
  );
}
