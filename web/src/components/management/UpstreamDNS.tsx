import { tr } from '../../i18n';
import { useState } from 'react';
import { Pencil } from 'lucide-react';
import { Feedback, Field, Refresh, useManagement } from './shared';

type ListKey = 'upstream_dns' | 'fallback_dns' | 'bootstrap_dns';
type Config = Record<ListKey, string[] | null> & { upstream_mode: string | null; upstream_dns_file: string };
const lists: { key: ListKey; label: string; empty: string }[] = [
  { key: 'upstream_dns', label: '主上游', empty: '使用默认上游' },
  { key: 'fallback_dns', label: '备用上游', empty: '未配置' },
  { key: 'bootstrap_dns', label: '引导 DNS', empty: '使用默认引导 DNS' },
];
const modes: Record<string, string> = {
  load_balance: '负载均衡',
  parallel: '并行请求',
  fastest_addr: '最快 IP 地址',
};
const lines = (v: string) =>
  v
    .split(/\r?\n/)
    .map((s) => s.trim())
    .filter(Boolean);

export function UpstreamDNS() {
  const { page, busy, error, message, load, save } = useManagement<Config>('adguard-upstreams');
  const data = page?.data;
  const [draft, setDraft] = useState<Record<string, string> | null>(null);
  function edit() {
    if (!data) return;
    setDraft({
      ...Object.fromEntries(lists.map(({ key }) => [key, (data[key] || []).join('\n')])),
      upstream_mode: data.upstream_mode || 'load_balance',
    });
  }
  const patch: Partial<Record<ListKey | 'upstream_mode', string[] | string>> = {};
  if (draft && data) {
    for (const { key } of lists) {
      if (key === 'upstream_dns' && data.upstream_dns_file) continue;
      if (draft[key] === (data[key] || []).join('\n')) continue;
      const next = lines(draft[key]);
      if (JSON.stringify(next) !== JSON.stringify(data[key] || [])) patch[key] = next;
    }
    if (data.upstream_mode != null && draft.upstream_mode !== (data.upstream_mode || 'load_balance'))
      patch.upstream_mode = draft.upstream_mode;
  }
  return (
    <section className="mg-card" aria-label={tr("上游 DNS 配置")}>
      <div className="mg-head">
        <h2 className="mg-title">{tr("上游 DNS")}</h2>
        <div className="flex gap-2">
          <Refresh
            busy={busy || (!!draft && !!page)}
            onClick={() => {
              setDraft(null);
              void load();
            }}
          />
          {!!data && !draft && (
            <button type="button" className="mg-btn" disabled={busy} onClick={edit}>
              <Pencil size={13} />{tr("编辑上游")}</button>
          )}
        </div>
      </div>
      <Feedback error={error} message={message} loading={!page && busy} />
      {data &&
        (draft ? (
          <form
            className="space-y-3"
            onSubmit={async (e) => {
              e.preventDefault();
              if (await save({ operation: 'save', value: patch })) setDraft(null);
            }}
          >
            <p className="mg-muted">{tr("每行一个条目，支持 AdGuard Home 的加密上游和按域名分流语法。")}</p>
            <fieldset disabled={busy} className="grid gap-3 md:grid-cols-3">
              {lists.map(({ key, label }) =>
                key === 'upstream_dns' && data.upstream_dns_file ? (
                  <div key={key} className="mg-field">{tr("主上游由文件提供 ")}<code className="break-all">{data.upstream_dns_file}</code>
                  </div>
                ) : (
                  <Field key={key} label={tr(label)}>
                    <textarea
                      rows={4}
                      className="mg-input font-mono"
                      value={draft[key]}
                      onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
                    />
                  </Field>
                ),
              )}
              {data.upstream_mode != null && (
                <Field label={tr("上游选择策略")}>
                  <select
                    className="mg-input"
                    value={draft.upstream_mode}
                    onChange={(e) => setDraft({ ...draft, upstream_mode: e.target.value })}
                  >
                    {Object.entries(modes).map(([k, v]) => (
                      <option key={k} value={k}>
                        {tr(v)}
                      </option>
                    ))}
                  </select>
                </Field>
              )}
            </fieldset>
            {lists.some(({ key }) => Array.isArray(patch[key]) && !patch[key]?.length) && (
              <p className="mg-muted">{tr("清空主上游或引导 DNS 会恢复 AdGuard 默认值，清空备用上游会停用备用列表。")}</p>
            )}
            <div className="flex gap-2 justify-end">
              <button type="button" className="mg-btn" disabled={busy} onClick={() => setDraft(null)}>{tr("取消")}</button>
              <button className="mg-btn mg-primary" disabled={busy || !Object.keys(patch).length}>{tr("保存上游配置")}</button>
            </div>
          </form>
        ) : (
          <>
            <div className="grid gap-3 sm:grid-cols-3">
              {lists.map(({ key, label, empty }) => (
                <div key={key} className="mg-section min-w-0">
                  <h3 className="mb-2 text-xs font-medium">{tr(label)}</h3>
                  {key === 'upstream_dns' && data.upstream_dns_file ? (
                    <p className="mg-muted break-all">{tr("配置文件 ")}<code>{data.upstream_dns_file}</code>
                    </p>
                  ) : data[key]?.length ? (
                    <ul className="space-y-1 break-all font-mono text-xs">
                      {data[key].map((v, i) => (
                        <li key={i}>{tr(v)}</li>
                      ))}
                    </ul>
                  ) : (
                    <span className="mg-muted">{tr(empty)}</span>
                  )}
                </div>
              ))}
            </div>
            {data.upstream_mode != null && (
              <p className="mg-muted">{tr("选择策略 · ")}{tr(modes[data.upstream_mode || 'load_balance'] || data.upstream_mode)}
              </p>
            )}
          </>
        ))}
    </section>
  );
}
