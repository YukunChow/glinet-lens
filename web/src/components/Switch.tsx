import { motion } from 'motion/react';

interface SwitchProps {
  checked: boolean;
  onChange: (next: boolean) => void;
  disabled?: boolean;
  tone?: 'default' | 'danger' | 'success';
  label?: string;
  size?: 'sm' | 'md';
}

export function Switch({
  checked,
  onChange,
  disabled = false,
  tone = 'default',
  size = 'sm',
  label,
}: SwitchProps) {
  const isSm = size === 'sm';
  const activeBg =
    tone === 'danger'
      ? 'bg-red-600 dark:bg-red-500'
      : tone === 'success' ? 'bg-emerald-700 dark:bg-emerald-500' : 'bg-zinc-900 dark:bg-zinc-100';

  const thumbColor =
    checked && tone === 'default'
      ? 'bg-white dark:bg-zinc-900'
      : 'bg-white';

  return (
    <button
      type="button"
      role="switch"
      aria-label={label}
      aria-checked={checked}
      disabled={disabled}
      onClick={(e) => {
        e.stopPropagation();
        if (!disabled) onChange(!checked);
      }}
      className={`relative inline-flex shrink-0 items-center rounded-full transition-colors duration-150 cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed ${
        isSm ? 'h-[18px] w-[32px] p-[2px]' : 'h-[22px] w-[38px] p-[2px]'
      } ${
        checked
          ? activeBg
          : 'bg-zinc-200 dark:bg-zinc-800 border border-zinc-300/70 dark:border-zinc-700'
      }`}
    >
      <motion.span
        layout
        transition={{ type: 'spring', stiffness: 600, damping: 38 }}
        className={`block rounded-full shadow-2xs ${thumbColor} ${
          isSm ? 'h-[14px] w-[14px]' : 'h-[18px] w-[18px]'
        } ${checked ? 'ml-auto' : 'mr-auto'}`}
      />
    </button>
  );
}
