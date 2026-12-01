import { LanguageToggle } from './LanguageToggle';
import { serverText } from '../utils/serverText';
import { tr } from '../i18n';
import { useEffect, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { CheckCircle2, ChevronDown, Loader2, X, XCircle } from 'lucide-react';
import type { Settings } from '../types';

interface SettingsModalProps {
  open: boolean;
  /** First run: nothing configured yet, so greet instead of "edit settings". */
  firstRun?: boolean;
  onClose: () => void;
  onSaved: () => void;
}

interface TestResult {
  routerOk?: boolean;
  routerError?: string;
  model?: string;
  firmware?: string;
  clients?: number;
  adguardOk?: boolean;
  adguardError?: string;
  adguardVersion?: string;
}

const EMPTY: Settings = {
  routerUrl: '',
  routerPassword: '',
  hasPassword: false,
  adguardUrl: '',
  adguardProtection: true,
  pollIntervalSec: 2,
  idlePollSec: 10,
  adguardPollSec: 4,
  adguardQueryLimit: 80,
};

export function SettingsModal({ open, firstRun = false, onClose, onSaved }: SettingsModalProps) {
  const [form, setForm] = useState<Settings>(EMPTY);
  const [testing, setTesting] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState('');
  const [testResult, setTestResult] = useState<TestResult | null>(null);
  const [advanced, setAdvanced] = useState(false);

  useEffect(() => {
    if (!open) return;
    setTestResult(null);
    setSaveError('');
    fetch('/api/settings')
      .then((r) => r.json())
      .then((cfg: Settings) => setForm({ ...EMPTY, ...cfg, routerPassword: '' }))
      .catch(() => {});
  }, [open]);

  const canSubmit = !!form.routerUrl.trim() && (!!form.routerPassword || !!form.hasPassword);

  const post = (path: string, method: 'POST' | 'PUT') =>
    fetch(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(form) });

  const handleTest = async () => {
    setTesting(true);
    setTestResult(null);
    try {
      setTestResult(await (await post('/api/settings/test', 'POST')).json());
    } catch (e) {
      setTestResult({ routerOk: false, routerError: String(e) });
    } finally {
      setTesting(false);
    }
  };

  const handleSave = async () => {
    setSaving(true);
    setSaveError('');
    try {
      const res = await post('/api/settings', 'PUT');
      if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        setSaveError(data.error || `保存失败 (HTTP ${res.status})`);
        return;
      }
      onSaved();
      onClose();
    } catch {
      setSaveError('保存失败：无法连接 GL.iNet Lens');
    } finally {
      setSaving(false);
    }
  };

  const inputCls =
    'w-full rounded-md border border-zinc-300 dark:border-zinc-700 bg-white dark:bg-zinc-900 px-2.5 py-1.5 text-xs text-zinc-900 dark:text-zinc-100 outline-none focus:border-zinc-900 dark:focus:border-zinc-300 placeholder:text-zinc-400';
  const num = (v: string, fallback: number) => Math.max(1, Number(v) || fallback);

  return (
    <AnimatePresence>
      {open && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.14 }}
            onClick={onClose}
            className="fixed inset-0 bg-black/25 dark:bg-black/60"
          />

          <motion.div
            initial={{ opacity: 0, scale: 0.97, y: 6 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.98, y: 4 }}
            transition={{ type: 'spring', stiffness: 520, damping: 38 }}
            className="relative z-10 w-full max-w-md rounded-lg border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-[#111113] shadow-2xl overflow-hidden"
          >
            <div className="px-5 py-3.5 border-b border-zinc-200 dark:border-zinc-800 flex items-start justify-between gap-3">
              <div>
                <h2 className="text-[14px] font-semibold text-zinc-900 dark:text-zinc-100">
                  {firstRun ? tr("连接你的 GL.iNet 路由器") : tr("路由器连接")}
                </h2>
                <p className="mt-0.5 text-[11.5px] text-zinc-500">{tr("用 GL 后台的管理密码登录，路由器自带的 AdGuard Home 也一并读取。")}</p>
              </div>
              <LanguageToggle />
              <button
                type="button"
                aria-label={tr("关闭窗口")}
                onClick={onClose}
                className="rounded p-1 text-zinc-400 hover:text-zinc-800 dark:hover:text-zinc-200 cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <form
              className="p-5 space-y-3.5 max-h-[72vh] overflow-y-auto"
              onSubmit={(e) => {
                e.preventDefault();
                if (canSubmit && !saving) handleSave();
              }}
            >
              <div>
                <label className="block text-[11px] text-zinc-500 mb-1">{tr("路由器地址")}</label>
                <input
                  autoFocus
                  value={form.routerUrl}
                  onChange={(e) => setForm({ ...form, routerUrl: e.target.value })}
                  placeholder="192.168.8.1"
                  className={`${inputCls} font-mono`}
                />
              </div>

              <div>
                <label className="block text-[11px] text-zinc-500 mb-1">{tr("管理密码（账号固定为 root）")}</label>
                <input
                  type="password"
                  autoComplete="current-password"
                  value={form.routerPassword}
                  onChange={(e) => setForm({ ...form, routerPassword: e.target.value })}
                  placeholder={form.hasPassword ? tr("已保存，留空则不修改") : tr("GL 后台的登录密码")}
                  className={inputCls}
                />
              </div>

              <button
                type="button"
                onClick={() => setAdvanced((v) => !v)}
                className="flex items-center gap-1 text-[11px] text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200 cursor-pointer"
              >
                <ChevronDown className={`w-3 h-3 transition-transform ${advanced ? 'rotate-180' : ''}`} />{tr("高级")}</button>
              <AnimatePresence initial={false}>
                {advanced && (
                  <motion.div
                    initial={{ height: 0, opacity: 0 }}
                    animate={{ height: 'auto', opacity: 1 }}
                    exit={{ height: 0, opacity: 0 }}
                    transition={{ type: 'spring', stiffness: 420, damping: 38 }}
                    className="overflow-hidden"
                  >
                    <div className="space-y-3 pt-0.5">
                      <div className="grid grid-cols-2 gap-3">
                        <div>
                          <label className="block text-[11px] text-zinc-500 mb-1">{tr("打开页面时刷新 (秒)")}</label>
                          <input
                            type="number"
                            min={1}
                            value={form.pollIntervalSec}
                            onChange={(e) => setForm({ ...form, pollIntervalSec: num(e.target.value, 2) })}
                            className={`${inputCls} font-mono`}
                          />
                        </div>
                        <div>
                          <label className="block text-[11px] text-zinc-500 mb-1">{tr("无人查看时刷新 (秒)")}</label>
                          <input
                            type="number"
                            min={2}
                            value={form.idlePollSec}
                            onChange={(e) => setForm({ ...form, idlePollSec: num(e.target.value, 10) })}
                            className={`${inputCls} font-mono`}
                          />
                        </div>
                      </div>
                      <div>
                        <label className="block text-[11px] text-zinc-500 mb-1">{tr("AdGuard Home 地址")}</label>
                        <input
                          value={form.adguardUrl}
                          onChange={(e) => setForm({ ...form, adguardUrl: e.target.value })}
                          placeholder={tr("留空使用路由器自带的（端口 3000）")}
                          className={`${inputCls} font-mono`}
                        />
                      </div>
                    </div>
                  </motion.div>
                )}
              </AnimatePresence>

              {saveError && (
                <div className="flex items-center gap-2 rounded-md border border-red-500/25 bg-red-500/[0.06] px-3 py-2 text-xs text-red-700 dark:text-red-400">
                  <XCircle className="w-3.5 h-3.5 shrink-0" />
                  {serverText(saveError)}
                </div>
              )}

              {testResult && (
                <motion.div
                  initial={{ opacity: 0, y: 4 }}
                  animate={{ opacity: 1, y: 0 }}
                  className="rounded-md border border-zinc-200 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-900/60 p-3 space-y-1.5 text-xs"
                >
                  <div className="flex items-start gap-2">
                    {testResult.routerOk ? (
                      <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0 mt-px" />
                    ) : (
                      <XCircle className="w-3.5 h-3.5 text-red-500 shrink-0 mt-px" />
                    )}
                    <span className="text-zinc-700 dark:text-zinc-300">
                      {testResult.routerOk
                        ? tr("{0} · 固件 {1} · {2} 台设备", testResult.model, testResult.firmware, testResult.clients)
                        : serverText(testResult.routerError) || tr("连接失败")}
                    </span>
                  </div>
                  {testResult.routerOk && (
                    <div className="flex items-start gap-2">
                      {testResult.adguardOk ? (
                        <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0 mt-px" />
                      ) : (
                        <XCircle className="w-3.5 h-3.5 text-amber-500 shrink-0 mt-px" />
                      )}
                      <span className="text-zinc-700 dark:text-zinc-300">
                        AdGuard Home：
                        {testResult.adguardOk ? tr("正常 ({0})", testResult.adguardVersion) : serverText(testResult.adguardError)}
                      </span>
                    </div>
                  )}
                </motion.div>
              )}
              <button type="submit" className="hidden" />
            </form>

            <div className="px-5 py-3 border-t border-zinc-200 dark:border-zinc-800 bg-zinc-50/60 dark:bg-zinc-900/40 flex items-center justify-between">
              <button
                type="button"
                disabled={testing || !canSubmit}
                onClick={handleTest}
                className="inline-flex items-center gap-1.5 rounded-md border border-zinc-300 dark:border-zinc-700 bg-white dark:bg-zinc-900 px-3 py-1.5 text-xs font-medium text-zinc-700 dark:text-zinc-200 hover:bg-zinc-50 dark:hover:bg-zinc-800 cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
              >
                {testing && <Loader2 className="w-3.5 h-3.5 animate-spin" />}{tr("测试连接")}</button>

              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={onClose}
                  className="rounded-md px-3 py-1.5 text-xs font-medium text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200 cursor-pointer"
                >
                  {firstRun ? tr("稍后") : tr("取消")}
                </button>
                <button
                  type="button"
                  disabled={saving || !canSubmit}
                  onClick={handleSave}
                  className="rounded-md bg-zinc-900 dark:bg-zinc-100 px-3.5 py-1.5 text-xs font-medium text-white dark:text-zinc-900 hover:opacity-90 cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                >
                  {saving ? tr("连接中...") : firstRun ? tr("连接") : tr("保存")}
                </button>
              </div>
            </div>
          </motion.div>
        </div>
      )}
    </AnimatePresence>
  );
}
