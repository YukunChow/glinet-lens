import { Languages } from 'lucide-react';
import { selectLanguage, tr, useLanguage } from '../i18n';

export function LanguageToggle() {
  const next = useLanguage() === 'zh' ? 'en' : 'zh';
  const label = next === 'en' ? tr('切换到英文') : tr('切换到中文');
  return (
    <button
      type="button"
      onClick={() => selectLanguage(next)}
      aria-label={label}
      title={label}
      className="inline-flex shrink-0 cursor-pointer items-center gap-1.5 rounded-md border border-zinc-200 px-2 py-1 text-xs text-zinc-700 hover:bg-zinc-100 focus-visible:ring-2 dark:border-zinc-700 dark:text-zinc-300 dark:hover:bg-zinc-800"
    >
      <Languages size={14} aria-hidden="true" />
      <span lang={next}>{next === 'en' ? 'English' : '中文'}</span>
    </button>
  );
}
