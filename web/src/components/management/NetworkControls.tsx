import { tr } from '../../i18n';
import { useEffect, useRef, useState } from 'react';
import { CalendarClock, Clock3, Wifi } from 'lucide-react';
import { Feedback, Field, Refresh, useManagement } from './shared';

interface Acceleration {
  enable: boolean;
  wifi_reload: boolean;
  blockers: string[];
}

// Mount only after the switch is pressed so dashboard updates don't fetch extra router configuration.
export function AccelerationConfirmation({
  target,
  onCancel,
  onReported,
}: {
  target: boolean;
  onCancel: () => void;
  onReported: (enabled: boolean) => void;
}) {
  const { page, busy, error, message, load, save } = useManagement<Acceleration>('acceleration');
  const state = page?.data;
  const blockers = target ? state?.blockers : undefined;
  const canConfirm = state && state.enable !== target && !blockers?.length && !error && !message;
  const cancelButton = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    cancelButton.current?.focus();
  }, []);
  useEffect(() => {
    if (state?.enable === target) onReported(target);
  }, [state, target, onReported]);

  return (
    <div
      role="group"
      aria-label={tr("确认切换网络加速")}
      className="mg-section mt-2 space-y-2"
      onKeyDown={(e) => {
        if (e.key === 'Escape' && !(busy && page)) onCancel();
      }}
    >
      <Feedback error={error} loading={!page && !error} />
      {state && !error && (
        <p className="mg-muted">
          {blockers?.length
            ? tr("开启前请先关闭{0}。", blockers.map(label => tr(label)).join(tr('、')))
            : message
              ? tr("路由器仍报告原来的状态，请刷新确认。")
              : target
                ? tr("开启后，终端速率统计可能偏低，单设备限速无法生效。")
                : tr("关闭后，路由器将恢复常规转发。")}
          {canConfirm && state.wifi_reload && <> {tr("切换可能短暂中断 Wi-Fi。")}</>}
        </p>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <button
          type="button"
          ref={cancelButton}
          className="mg-btn"
          disabled={busy && !!page}
          onClick={onCancel}
        >
          {canConfirm || (!state && !error) ? tr("取消") : tr("关闭")}
        </button>
        {error || message ? (
          <button type="button" className="mg-btn" disabled={busy} onClick={load}>{tr("刷新")}</button>
        ) : (
          canConfirm && (
            <button
              type="button"
              className="mg-btn mg-primary"
              disabled={busy}
              onClick={() => save({ operation: 'save', value: { enabled: target } })}
            >
              {target ? tr("确认开启") : tr("确认关闭")}
            </button>
          )
        )}
      </div>
    </div>
  );
}

interface Reboot {
  enable: boolean;
  week?: number[];
  hour?: string;
  min?: string;
}
interface WiFi {
  enable: boolean;
  week?: number[];
  band: string;
  guest: number;
  func: string;
  turnon_hour?: string;
  turnon_min?: string;
  turnoff_hour?: string;
  turnoff_min?: string;
}
const allDays = [1, 2, 3, 4, 5, 6, 0];
const dayLabels = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
function daysText(days: number[] = []) {
  if (days.length === 7) return tr("每天");
  return allDays
    .filter((d) => days.includes(d))
    .map((d) => tr(dayLabels[d]))
    .join(tr('、'));
}
function bandLabel(band: string) {
  return (
    ({ '2G': '2.4 GHz', '5G': '5 GHz', '6G': '6 GHz', MLD: 'MLO' } as Record<string, string>)[
      band.toUpperCase()
    ] || band
  );
}
function clock(h: string | undefined, m: string | undefined, fallback: string) {
  return h && m ? h.padStart(2, '0') + ':' + m.padStart(2, '0') : fallback;
}
function times(row: Reboot | WiFi) {
  if ('band' in row)
    return [
      clock(row.turnon_hour, row.turnon_min, '07:00'),
      clock(row.turnoff_hour, row.turnoff_min, '22:00'),
    ];
  return [clock(row.hour, row.min, '03:00')];
}
function ScheduleEditor({
  row,
  busy,
  onSave,
  onClose,
}: {
  row: WiFi | Reboot;
  busy: boolean;
  onSave: (value: WiFi | Reboot) => void;
  onClose: () => void;
}) {
  const [enabled, setEnabled] = useState(row.enable);
  const [days, setDays] = useState(row.week?.length ? row.week : allDays);
  const [when, setWhen] = useState(() => times(row));
  const wifi = 'band' in row;
  const invalid = enabled && (days.length === 0 || when.some((t) => !t) || (wifi && when[0] === when[1]));
  function submit() {
    if (invalid) return;
    const [h, m] = when[0].split(':');
    if ('band' in row) {
      const [hh, mm] = when[1].split(':');
      onSave({
        ...row,
        enable: enabled,
        week: days,
        turnon_hour: h,
        turnon_min: m,
        turnoff_hour: hh,
        turnoff_min: mm,
      });
    } else onSave({ enable: enabled, week: days, hour: h, min: m });
  }
  return (
    <form
      className="mg-section space-y-3"
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
    >
      <label className="flex gap-2 items-center text-xs">
        <input
          disabled={busy}
          type="checkbox"
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />{tr("启用计划")}</label>
      <fieldset disabled={!enabled || busy} className="space-y-3 disabled:opacity-50">
        <legend className="mg-muted mb-2">{tr("重复日期")}</legend>
        <div className="flex flex-wrap gap-1">
          {allDays.map((d) => (
            <button
              type="button"
              key={d}
              aria-pressed={days.includes(d)}
              className={'mg-btn ' + (days.includes(d) ? 'mg-primary' : '')}
              onClick={() =>
                setDays((old) => (old.includes(d) ? old.filter((v) => v !== d) : [...old, d].sort()))
              }
            >{tr(dayLabels[d])}</button>
          ))}
        </div>
        <div className="mg-grid">
          {when.map((t, i) => (
            <Field key={i} label={wifi ? (i === 0 ? tr("开启时间") : tr("关闭时间")) : tr("重启时间")}>
              <input
                required
                type="time"
                className="mg-input"
                value={t}
                onChange={(e) => setWhen((old) => old.map((v, j) => (j === i ? e.target.value : v)))}
              />
            </Field>
          ))}
        </div>
        {invalid && <p className="mg-muted">{tr("请选择至少一天，并填写有效且不同的时间。")}</p>}
      </fieldset>
      <div className="flex justify-end gap-2">
        <button type="button" disabled={busy} className="mg-btn" onClick={onClose}>{tr("取消")}</button>
        <button className="mg-btn mg-primary" type="submit" disabled={busy || invalid}>{tr("保存计划")}</button>
      </div>
    </form>
  );
}
function ScheduleRow({
  name,
  row,
  editing,
  busy,
  onEdit,
  onClose,
  onSave,
}: {
  name: string;
  row: WiFi | Reboot;
  editing: boolean;
  busy: boolean;
  onEdit: () => void;
  onClose: () => void;
  onSave: (v: WiFi | Reboot) => void;
}) {
  const when = times(row);
  return (
    <div className="mg-item space-y-3">
      <div className="mg-head">
        <div>
          <div className="flex items-center gap-2">
            <b>{name}</b>
            <span className="mg-state" data-on={row.enable}>
              {row.enable ? tr("已启用") : tr("已停用")}
            </span>
          </div>
          {row.enable && (
            <p className="mg-muted mt-1">
              {daysText(row.week)} ·{' '}
              {when.length === 2 ? tr("{0} 开启，{1} 关闭", when[0], when[1]) : tr("{0} 重启", when[0])}
            </p>
          )}
        </div>
        {!editing && (
          <button className="mg-btn" aria-label={tr("编辑 ") + name} disabled={busy} onClick={onEdit}>{tr("编辑计划")}</button>
        )}
      </div>
      {editing && <ScheduleEditor row={row} busy={busy} onClose={onClose} onSave={onSave} />}
    </div>
  );
}
function RebootTimer() {
  const { page, busy, error, message, load, save } = useManagement<Reboot>('reboot-schedule');
  const [editing, setEditing] = useState(false);
  return (
    <article className="mg-card">
      <div className="mg-head">
        <h2 className="mg-title flex items-center gap-2">
          <Clock3 size={16} />{tr("定时重启")}</h2>
        <Refresh
          busy={busy || (editing && !!page)}
          onClick={() => {
            setEditing(false);
            void load();
          }}
        />
      </div>
      <Feedback error={error} message={message} loading={!page && busy} />
      {page && (
        <ScheduleRow
          name={tr("路由器重启")}
          row={page.data}
          editing={editing}
          busy={busy}
          onEdit={() => setEditing(true)}
          onClose={() => setEditing(false)}
          onSave={async (v) => {
            if (await save({ operation: 'save', value: v })) setEditing(false);
          }}
        />
      )}
    </article>
  );
}
function WiFiTimers() {
  const { page, busy, error, message, load, save } = useManagement<WiFi[]>('wifi-schedules');
  const [editing, setEditing] = useState('');
  return (
    <article className="mg-card">
      <div className="mg-head">
        <h2 className="mg-title flex items-center gap-2">
          <Wifi size={16} />{tr("Wi-Fi 定时开关")}</h2>
        <Refresh
          busy={busy || (!!editing && !!page)}
          onClick={() => {
            setEditing('');
            void load();
          }}
        />
      </div>
      <Feedback error={error} message={message} loading={!page && busy} />
      {page && (
        <>
          {page.data.map((row) => {
            const id = row.band + '-' + row.guest;
            return (
              <ScheduleRow
                key={id}
                name={bandLabel(row.band) + (row.guest ? tr(" 访客网络") : tr(" 主网络"))}
                row={row}
                editing={editing === id}
                busy={busy || (!!editing && editing !== id)}
                onEdit={() => setEditing(id)}
                onClose={() => setEditing('')}
                onSave={async (v) => {
                  if (await save({ operation: 'save', value: v })) setEditing('');
                }}
              />
            );
          })}
          {!page.data.length && <p className="mg-muted">{tr("固件当前没有提供可编辑的 Wi-Fi 定时开关。")}</p>}
          {page.data.length > 0 && !page.data.some((r) => r.guest) && (
            <p className="mg-muted">{tr("当前固件仅提供主网络的定时开关。")}</p>
          )}
        </>
      )}
    </article>
  );
}
export function NetworkSchedules() {
  return (
    <section className="mg-page">
      <p className="mg-muted flex items-center gap-2">
        <CalendarClock size={15} />{tr("所有计划按路由器本地时间执行。")}</p>
      <WiFiTimers />
      <RebootTimer />
    </section>
  );
}
