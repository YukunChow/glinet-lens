import { tr } from '../i18n';
import { useState } from 'react';
import { CalendarRange } from 'lucide-react';

export interface TimeRange {
  start: string;
  end: string;
}
export const allTime: TimeRange = { start: '', end: '' };

export function timeParams(range: TimeRange, wallClock = false) {
  const params = new URLSearchParams();
  for (const [key, value] of [
    ['from', range.start],
    ['to', range.end],
  ]) {
    if (!value) continue;
    // For syslog, preserve the date as typed, irrespective of browser/controller offsets.
    const t = new Date(value + ':00' + (wallClock ? 'Z' : ''));
    if (key === 'to') t.setTime(t.getTime() + 60_000);
    const iso = t.toISOString();
    params.set(key, wallClock ? iso.slice(0, 19) : iso);
  }
  return params;
}

export function TimeRangeFilter({
  value,
  onChange,
  wallClock = false,
}: {
  value: TimeRange;
  onChange: (range: TimeRange) => void;
  wallClock?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState(value);
  const active = !!(value.start || value.end);
  const invalid = draft.start && draft.end && draft.start > draft.end;
  const display = (s: string) => s.replace('T', ' ');
  const button = 'mg-btn';
  return (
    <div className="flex flex-wrap items-center gap-2">
      <button
        type="button"
        className={button}
        aria-expanded={open}
        onClick={() => {
          setDraft(value);
          setOpen(!open);
        }}
      >
        <CalendarRange size={13} />
        {active
          ? (value.start ? display(value.start) : tr("最早")) + tr(" 至 ") + (value.end ? display(value.end) : tr("现在"))
          : tr("时间范围")}
      </button>
      {active && (
        <button
          type="button"
          className={button}
          onClick={() => {
            onChange(allTime);
            setOpen(false);
          }}
        >{tr("清除范围")}</button>
      )}
      {open && (
        <form
          className="mg-section w-full flex flex-wrap items-end gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            if (invalid) return;
            onChange(draft);
            setOpen(false);
          }}
        >
          <p className="w-full mg-muted">
            {wallClock ? tr('按路由器本地时间筛选，包含结束分钟。') : tr('按浏览器本地时间筛选，包含结束分钟。')}
          </p>
          {(['start', 'end'] as const).map((key) => (
            <label key={key} className="mg-field min-w-0">
              {key === 'start' ? tr("开始时间") : tr("结束时间")}
              <input
                type="datetime-local"
                step="60"
                className="mg-input"
                value={draft[key]}
                onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
              />
            </label>
          ))}
          <button type="submit" disabled={!!invalid} className="mg-btn mg-primary">{tr("查询")}</button>
          {invalid && (
            <span role="alert" className="text-xs text-red-600">{tr("结束时间早于开始时间")}</span>
          )}
        </form>
      )}
    </div>
  );
}
