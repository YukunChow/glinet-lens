import { serverText } from '../../utils/serverText';
import { tr } from '../../i18n';
import { useCallback, useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { LoaderCircle, RefreshCw } from 'lucide-react';

export type Section = 'adguard-upstreams' | 'port-forwards' | 'acl' | 'acceleration' | 'wifi-schedules' | 'reboot-schedule';
interface Page<T> {
  revision: string;
  data: T;
}
export interface Change {
  operation: 'create' | 'edit' | 'toggle' | 'delete' | 'order' | 'save';
  id?: string;
  ids?: string[];
  value?: unknown;
}

async function getPage<T>(section: Section, signal?: AbortSignal): Promise<Page<T>> {
  const res = await fetch('/api/manage/' + section, { signal, cache: 'no-store' });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || '读取路由器配置失败');
  return data;
}

export function useManagement<T>(section: Section) {
  const [page, setPage] = useState<Page<T> | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const writing = useRef(false);
  const request = useRef<AbortController | null>(null);

  const load = useCallback(async () => {
    request.current?.abort();
    const ctrl = new AbortController();
    request.current = ctrl;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      setPage(await getPage<T>(section, ctrl.signal));
    } catch (e) {
      if (!ctrl.signal.aborted) {
        setPage(null);
        setError((e as Error).message);
      }
    } finally {
      if (!ctrl.signal.aborted) setBusy(false);
    }
  }, [section]);

  useEffect(() => {
    setPage(null);
    void load();
    return () => {
      request.current?.abort();
    };
  }, [load]);

  async function save(change: Change) {
    if (!page || busy || writing.current) return false;
    writing.current = true;
    setBusy(true);
    setError('');
    setMessage('');
    let applied = false;
    try {
      const res = await fetch('/api/manage/' + section, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...change, revision: page.revision }),
      });
      const result = await res.json();
      if (!res.ok) {
        if (res.status === 409 || res.status >= 500) setPage(null);
        throw new Error(result.error || '路由器未能应用更改');
      }
      applied = true;
      setPage(await getPage<T>(section));
      setMessage("已保存到路由器");
    } catch (e) {
      if (applied || e instanceof TypeError) setPage(null);
      setError(applied ? '更改已提交，回读失败。请刷新确认。' : (e as Error).message);
    } finally {
      writing.current = false;
      setBusy(false);
    }
    return applied;
  }
  return { page, busy, error, message, load, save };
}

export function Refresh({ busy, onClick }: { busy: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      className="mg-btn"
      title={tr("刷新配置")}
      aria-label={tr("刷新配置")}
      disabled={busy}
      onClick={onClick}
    >
      <RefreshCw size={14} className={busy ? 'animate-spin' : ''} />
    </button>
  );
}
export function Feedback({
  error,
  message,
  loading,
}: {
  error: string;
  message?: string;
  loading?: boolean;
}) {
  if (error)
    return (
      <p role="alert" className="mg-error">
        {serverText(error)}
      </p>
    );
  if (loading)
    return (
      <p role="status" className="mg-muted flex items-center gap-2">
        <LoaderCircle size={14} className="animate-spin" />{tr("正在读取路由器…")}</p>
    );
  if (message)
    return (
      <p role="status" className="text-xs text-emerald-700 dark:text-emerald-400">
        {tr(message)}
      </p>
    );
  return null;
}
export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="mg-field">
      <span>{label}</span>
      {children}
    </label>
  );
}
export function zoneLabel(zone: string) {
  return ({ wan: 'WAN', lan: 'LAN', guest: tr("访客网络"), iot: 'IoT' } as Record<string, string>)[zone] || zone;
}
