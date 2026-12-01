import { tr } from '../../i18n';
import { useEffect, useRef, useState } from 'react';
import { ArrowDown, ArrowRight, ArrowUp, ChevronRight, Pencil, Plus, Search, Trash2 } from 'lucide-react';
import { motion } from 'motion/react';
import type { Device } from '../../types';
import { getDeviceDisplayName } from '../../utils/format';
import { Feedback, Field, Refresh, useManagement, zoneLabel } from './shared';

type Kind = 'port-forwards' | 'acl';
interface Rule {
  id: string;
  name: string;
  src: string;
  dest: string;
  proto: string;
  enabled: boolean;
  dest_ip: string | string[];
  src_dport?: string;
  dest_port?: string;
  family?: string;
  target?: string;
  src_ip?: string[];
  src_port?: string;
}
interface RulesPage {
  rules: Rule[];
  zones: { externals: string[]; internals: string[] };
}
interface Editor {
  name: string;
  src: string;
  dest: string;
  proto: string;
  enabled: boolean;
  srcPort: string;
  destPort: string;
  srcIP: string;
  destIP: string;
  target: string;
  family: string;
}

const protocols: Record<string, string> = {
  'tcp udp': 'TCP + UDP',
  tcp: 'TCP',
  udp: 'UDP',
  icmp: 'ICMP',
  '': '任意协议',
};
const actions: Record<string, string> = { ACCEPT: '放行', DROP: '阻止', REJECT: '拒绝' };
function makeEditor(acl: boolean, zones: RulesPage['zones'], rule?: Rule, ip = ''): Editor {
  const defaultZone = (options: string[], preferred: string) =>
    options.includes(preferred) ? preferred : options[0] || '';
  return {
    name: rule?.name || '',
    src: rule?.src ?? defaultZone(zones.externals, acl ? 'lan' : 'wan'),
    dest: rule?.dest ?? defaultZone(zones.internals, acl ? 'wan' : 'lan'),
    proto: rule?.proto ?? (acl ? '' : 'tcp udp'),
    enabled: rule?.enabled ?? true,
    srcPort: (acl ? rule?.src_port : rule?.src_dport) || '',
    destPort: rule?.dest_port || '',
    destIP: Array.isArray(rule?.dest_ip) ? rule.dest_ip.join(', ') : rule?.dest_ip || ip,
    srcIP: rule?.src_ip?.join(', ') || '',
    target: rule?.target || 'ACCEPT',
    family: rule?.family || 'ipv4 ipv6',
  };
}
function splitIPs(input: string) {
  return input.trim()
    ? input
        .trim()
        .split(/[\s,，]+/)
        .filter(Boolean)
    : [''];
}
function payload(acl: boolean, v: Editor) {
  const base = { name: v.name.trim(), src: v.src, dest: v.dest, proto: v.proto, enabled: v.enabled };
  if (!acl)
    return {
      ...base,
      src_dport: v.srcPort.trim(),
      dest_ip: v.destIP.trim(),
      dest_port: v.destPort.trim() || v.srcPort.trim(),
    };
  const hasPorts = ['tcp', 'udp', 'tcp udp'].includes(v.proto);
  return {
    ...base,
    family: v.family,
    target: v.target,
    src_ip: splitIPs(v.srcIP),
    dest_ip: splitIPs(v.destIP),
    ...(hasPorts ? { src_port: v.srcPort.trim(), dest_port: v.destPort.trim() } : {}),
  };
}

function RuleEditor({
  acl,
  initial,
  zones,
  devices,
  busy,
  editing,
  onCancel,
  onSave,
}: {
  acl: boolean;
  initial: Editor;
  zones: RulesPage['zones'];
  devices: Device[];
  busy: boolean;
  editing: boolean;
  onCancel: () => void;
  onSave: (v: Editor) => void;
}) {
  const [form, setForm] = useState(initial);
  const root = useRef<HTMLFormElement>(null);
  useEffect(() => {
    root.current?.scrollIntoView({ block: 'nearest' });
    root.current?.querySelector('input')?.focus({ preventScroll: true });
  }, []);
  function field<K extends keyof Editor>(k: K, v: Editor[K]) {
    setForm((old) => ({ ...old, [k]: v }));
  }
  const ports = !acl || ['tcp', 'udp', 'tcp udp'].includes(form.proto);
  return (
    <motion.form
      ref={root}
      initial={{ opacity: 0, y: -4 }}
      animate={{ opacity: 1, y: 0 }}
      className="mg-section space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        onSave(form);
      }}
    >
      <h2 className="mg-title">{editing ? tr("编辑规则") : tr("新建规则")}</h2>
      <fieldset disabled={busy} className="mg-grid">
        <Field label={acl ? tr("规则名称") : tr("规则名称（选填）")}>
          <input
            className="mg-input"
            required={acl}
            value={form.name}
            onChange={(e) => field('name', e.target.value)}
          />
        </Field>
        <Field label={tr("协议")}>
          <select className="mg-input" value={form.proto} onChange={(e) => field('proto', e.target.value)}>
            {(acl ? ['', 'tcp udp', 'tcp', 'udp', 'icmp'] : ['tcp udp', 'tcp', 'udp']).map((p) => (
              <option key={p} value={p}>
                {tr(protocols[p])}
              </option>
            ))}
          </select>
        </Field>
        {acl && (
          <>
            <Field label={tr("处理动作")}>
              <select
                className="mg-input"
                value={form.target}
                onChange={(e) => field('target', e.target.value)}
              >
                <option value="ACCEPT">{tr("放行")}</option>
                <option value="DROP">{tr("阻止")}</option>
              </select>
            </Field>
            <Field label={tr("IP 版本")}>
              <select
                className="mg-input"
                value={form.family}
                onChange={(e) => field('family', e.target.value)}
              >
                <option value="ipv4 ipv6">IPv4 + IPv6</option>
                <option value="ipv4">IPv4</option>
                <option value="ipv6">IPv6</option>
              </select>
            </Field>
          </>
        )}
        <Field label={acl ? tr("来源区域") : tr("外部区域")}>
          <select
            required
            className="mg-input"
            value={form.src}
            onChange={(e) => field('src', e.target.value)}
          >
            {zones.externals.map((z) => (
              <option key={z} value={z}>
                {zoneLabel(z)}
              </option>
            ))}
          </select>
        </Field>
        <Field label={acl ? tr("目标区域") : tr("内部区域")}>
          <select
            required
            className="mg-input"
            value={form.dest}
            onChange={(e) => field('dest', e.target.value)}
          >
            {zones.internals.map((z) => (
              <option key={z} value={z}>
                {zoneLabel(z)}
              </option>
            ))}
          </select>
        </Field>
        {acl && (
          <Field label={tr("来源 IP 或网段")}>
            <input
              className="mg-input"
              placeholder={tr("任意地址，多个地址用逗号分隔")}
              value={form.srcIP}
              onChange={(e) => field('srcIP', e.target.value)}
            />
          </Field>
        )}
        <Field label={acl ? tr("目标 IP 或网段") : tr("目标设备 IP")}>
          <input
            required={!acl}
            list="mg-device-ips"
            className="mg-input"
            value={form.destIP}
            placeholder={acl ? tr("任意地址") : tr("选择设备或输入 IPv4 地址")}
            onChange={(e) => field('destIP', e.target.value)}
          />
        </Field>
        <datalist id="mg-device-ips">
          {devices
            .filter((d) => d.ip)
            .map((d) => (
              <option key={d.mac} value={d.ip}>
                {getDeviceDisplayName(d)}
              </option>
            ))}
        </datalist>
        {ports && (
          <>
            <Field label={acl ? tr("来源端口") : tr("外部端口")}>
              <input
                required={!acl}
                className="mg-input"
                placeholder={acl ? tr("任意端口") : tr("例如 443 或 8000-8009")}
                value={form.srcPort}
                onChange={(e) => field('srcPort', e.target.value)}
              />
            </Field>
            <Field label={acl ? tr("目标端口") : tr("内部端口")}>
              <input
                className="mg-input"
                placeholder={acl ? tr("任意端口") : tr("默认与外部端口相同")}
                value={form.destPort}
                onChange={(e) => field('destPort', e.target.value)}
              />
            </Field>
          </>
        )}
        <label className="flex items-center gap-2 text-xs">
          <input
            type="checkbox"
            checked={form.enabled}
            onChange={(e) => field('enabled', e.target.checked)}
          />{tr("启用规则")}</label>
      </fieldset>
      <div className="flex gap-2 justify-end">
        <button type="button" className="mg-btn" disabled={busy} onClick={onCancel}>{tr("取消")}</button>
        <button type="submit" className="mg-btn mg-primary" disabled={busy}>{tr("保存规则")}</button>
      </div>
    </motion.form>
  );
}

export function DeviceMappings({ device, onOpen }: { device: Device; onOpen: (ip: string) => void }) {
  const model = useManagement<RulesPage>('port-forwards');
  const ip = device.ip || device.staticIp;
  const matches = model.page?.data.rules.filter((r) => r.dest_ip === ip) || [];
  return (
    <div className="space-y-2">
      <div className="mg-head">
        <span className="font-medium">{tr("端口转发")}</span>
        <button type="button" disabled={!ip} className="mg-btn" onClick={() => onOpen(ip)}>{tr("管理映射 ")}<ChevronRight size={12} />
        </button>
      </div>
      <Feedback error={model.error} loading={!model.page && model.busy} />
      {model.page &&
        (!matches.length ? (
          <p className="mg-muted">{ip ? tr("暂无指向此 IP 的转发规则") : tr("该终端尚无 IPv4 地址")}</p>
        ) : (
          matches.map((r) => (
            <div key={r.id} className="mg-line text-xs">
              <span>
                {r.name || tr(protocols[r.proto] ?? r.proto)} · {r.src_dport} → {r.dest_port}
              </span>
              <span className="mg-state" data-on={r.enabled}>
                {r.enabled ? tr("启用") : tr("停用")}
              </span>
            </div>
          ))
        ))}
    </div>
  );
}

function endpoint(zone: string, ips?: string | string[], port?: string) {
  const addresses = Array.isArray(ips) ? ips.filter(Boolean).join(', ') : ips;
  return [zoneLabel(zone), addresses, port && tr("端口 ") + port].filter(Boolean).join(' · ');
}

export function FirewallRules({
  kind,
  devices,
  deviceIP = '',
}: {
  kind: Kind;
  devices: Device[];
  deviceIP?: string;
}) {
  const acl = kind === 'acl';
  const { page, busy, error, message, load, save } = useManagement<RulesPage>(kind);
  const [query, setQuery] = useState('');
  const [editor, setEditor] = useState<{ id?: string; initial: Editor } | null>(null);
  const [deleteID, setDeleteID] = useState('');
  const data = page?.data;
  const rows = (data?.rules || []).map((r) => ({ ...r, id: String(r.id) }));
  const search = query.trim().toLowerCase();
  const nameForIP = (ip: unknown) => {
    const d = devices.find((d) => d.ip === ip);
    return d ? getDeviceDisplayName(d) : '';
  };
  const filtered = rows.filter(
    (r) =>
      (!deviceIP || r.dest_ip === deviceIP) &&
      [
        r.name,
        r.id,
        r.src,
        r.dest,
        r.proto,
        r.src_dport,
        r.dest_port,
        r.src_port,
        r.dest_ip,
        r.src_ip,
        tr(actions[r.target || ''] || ''),
        nameForIP(r.dest_ip),
      ]
        .join(' ')
        .toLowerCase()
        .includes(search),
  );
  function edit(r?: Rule) {
    if (data) {
      setDeleteID('');
      setEditor({ id: r?.id, initial: makeEditor(acl, data.zones, r, deviceIP) });
    }
  }
  async function move(id: string, step: number) {
    const ids = rows.map((r) => r.id),
      i = ids.indexOf(id);
    if (i + step < 0 || i + step >= ids.length) return;
    [ids[i], ids[i + step]] = [ids[i + step], ids[i]];
    await save({ operation: 'order', ids });
  }
  const locked = busy || !!editor || !!deleteID;
  return (
    <section className="mg-page">
      <div className="mg-head">
        <div>
          <h2 className="text-lg font-semibold">{acl ? tr("访问规则") : tr("转发规则")}</h2>
          {data && (
            <p className="mg-muted mt-1">{tr("共 {0} 条 · {1} 条启用 · 自上而下匹配", rows.length, rows.filter((r) => r.enabled).length)}</p>
          )}
        </div>
        <div className="flex gap-2">
          <Refresh
            busy={busy || (!!editor && !!page)}
            onClick={() => {
              setEditor(null);
              setDeleteID('');
              void load();
            }}
          />
          <button className="mg-btn mg-primary" disabled={!data || locked} onClick={() => edit()}>
            <Plus size={14} />{tr("新建规则")}</button>
        </div>
      </div>
      {deviceIP && (
        <div className="mg-section mg-line">
          <span>{tr("目标设备 ")}<b>{nameForIP(deviceIP) || deviceIP}</b> · {deviceIP}
          </span>
          <a href="#port-forwards" className="mg-btn">{tr("查看全部规则")}</a>
        </div>
      )}
      <Feedback error={error} message={message} loading={!page && busy} />
      {data && (
        <>
          {editor && (
            <RuleEditor
              key={editor.id || 'new'}
              acl={acl}
              initial={editor.initial}
              devices={devices}
              zones={data.zones}
              busy={busy}
              editing={!!editor.id}
              onCancel={() => setEditor(null)}
              onSave={async (v) => {
                if (
                  await save({
                    operation: editor.id ? 'edit' : 'create',
                    id: editor.id,
                    value: payload(acl, v),
                  })
                )
                  setEditor(null);
              }}
            />
          )}
          <label className="relative block">
            <Search size={14} className="absolute left-3 top-2.5 text-zinc-400" />
            <input
              aria-label={tr("搜索规则")}
              type="search"
              className="mg-input pl-8"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={tr("搜索规则名称、设备、地址或端口")}
            />
          </label>
          <ol className="space-y-2">
            {filtered.map((r) => {
              const pos = rows.indexOf(r),
                name = r.name || tr("未命名规则");
              const ipName = !acl && nameForIP(r.dest_ip);
              return (
                <li className="mg-item space-y-2" key={r.id}>
                  <div className="mg-head">
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                      <span className="font-mono text-xs text-zinc-500">#{pos + 1}</span>
                      <strong className="break-all">{name}</strong>
                      <span className="text-[11px] text-zinc-500">{tr(protocols[r.proto] ?? r.proto)}</span>
                      {acl && (
                        <span className="text-xs">
                          {tr(actions[r.target || ''] || r.target || '')} · {r.family?.toUpperCase()}
                        </span>
                      )}
                    </div>
                    <button
                      type="button"
                      className="mg-btn"
                      aria-label={(r.enabled ? tr("停用 ") : tr("启用 ")) + name}
                      disabled={locked}
                      onClick={() => save({ operation: 'toggle', id: r.id, value: { enabled: !r.enabled } })}
                    >
                      <span className="mg-state" data-on={r.enabled}>
                        {r.enabled ? tr("已启用") : tr("已停用")}
                      </span>
                    </button>
                  </div>
                  <div className="mg-line">
                    <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 break-all text-xs">
                      <span>
                        {endpoint(r.src, acl ? r.src_ip : undefined, acl ? r.src_port : r.src_dport)}
                      </span>
                      <ArrowRight size={13} className="text-zinc-400" />
                      <span>
                        {endpoint(r.dest, r.dest_ip, r.dest_port)}
                        {ipName && ' · ' + ipName}
                      </span>
                    </div>
                    <div className="flex gap-1">
                      {!deviceIP && !search && (
                        <>
                          <button
                            className="mg-btn"
                            title={tr("提高优先级")}
                            aria-label={tr("上移 ") + name}
                            disabled={locked || pos === 0}
                            onClick={() => move(r.id, -1)}
                          >
                            <ArrowUp size={13} />
                          </button>
                          <button
                            className="mg-btn"
                            title={tr("降低优先级")}
                            aria-label={tr("下移 ") + name}
                            disabled={locked || pos === rows.length - 1}
                            onClick={() => move(r.id, 1)}
                          >
                            <ArrowDown size={13} />
                          </button>
                        </>
                      )}
                      <button
                        className="mg-btn"
                        aria-label={tr("编辑 ") + name}
                        title={tr("编辑")}
                        disabled={locked}
                        onClick={() => edit(r)}
                      >
                        <Pencil size={13} />
                      </button>
                      <button
                        className="mg-btn"
                        aria-label={tr("删除 ") + name}
                        title={tr("删除")}
                        disabled={locked}
                        onClick={() => setDeleteID(r.id)}
                      >
                        <Trash2 size={13} />
                      </button>
                    </div>
                  </div>
                  {deleteID === r.id && (
                    <div className="mg-section mg-line">
                      <span>{tr("删除「{0}」？", name)}</span>
                      <div className="flex gap-2">
                        <button className="mg-btn" disabled={busy} onClick={() => setDeleteID('')}>{tr("取消")}</button>
                        <button
                          className="mg-btn text-red-600"
                          disabled={busy}
                          onClick={async () => {
                            if (await save({ operation: 'delete', id: r.id })) setDeleteID('');
                          }}
                        >{tr("确认删除")}</button>
                      </div>
                    </div>
                  )}
                </li>
              );
            })}
          </ol>
          {!filtered.length && (
            <div className="mg-section mg-muted text-center py-8">
              {search ? tr("没有匹配的规则") : deviceIP ? tr("暂无指向此设备的规则") : tr("暂无规则")}
            </div>
          )}
        </>
      )}
    </section>
  );
}
