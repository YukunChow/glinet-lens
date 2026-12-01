import { tr } from '../../i18n';
import { lazy, Suspense, useCallback, useRef, useState } from 'react';
import { Switch } from '../Switch';

const AccelerationConfirmation = lazy(() =>
  import('./NetworkControls').then((m) => ({ default: m.AccelerationConfirmation })),
);

export function AccelerationSwitch({
  enabled,
  onReported,
}: {
  enabled: boolean | null;
  onReported: (enabled: boolean) => void;
}) {
  const [target, setTarget] = useState<boolean | null>(null);
  const control = useRef<HTMLDivElement>(null);
  const close = useCallback(() => {
    setTarget(null);
    requestAnimationFrame(() =>
      control.current?.querySelector<HTMLButtonElement>('[role="switch"]')?.focus(),
    );
  }, []);
  const finish = useCallback(
    (value: boolean) => {
      close();
      onReported(value);
    },
    [close, onReported],
  );

  return (
    <div>
      <div ref={control} className="flex items-center justify-between gap-2 text-zinc-500">
        <span>{tr("网络加速")}</span>
        <div className="flex items-center gap-2">
          <span
            className={
              enabled ? 'text-emerald-700 dark:text-emerald-400' : 'text-zinc-700 dark:text-zinc-300'
            }
          >
            {enabled === null ? '—' : enabled ? tr("已开启") : tr("关闭")}
          </span>
          <Switch
            label={tr("网络加速")}
            checked={enabled === true}
            disabled={enabled === null || target !== null}
            tone="success"
            onChange={setTarget}
          />
        </div>
      </div>
      {target !== null && enabled !== null && (
        <Suspense
          fallback={
            <p role="status" className="mg-muted">{tr("正在读取路由器…")}</p>
          }
        >
          <AccelerationConfirmation target={target} onCancel={close} onReported={finish} />
        </Suspense>
      )}
    </div>
  );
}
