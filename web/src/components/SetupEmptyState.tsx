import { tr } from '../i18n';
import { motion } from 'motion/react';
import { ArrowRight } from 'lucide-react';
import { RouterLogo } from './RouterLogo';

const SOURCES = [
  { name: 'GL.iNet 路由器', desc: '终端列表、实时速率与流量，禁止联网 / 限速 / 保留 IP 直接用 GL 自己的功能' },
  { name: '路由器自带的 AdGuard Home', desc: 'DNS 请求、应用识别与拦截统计，用同一个管理密码读取' },
];

/** First-run page shown until a GL.iNet router is configured. */
export function SetupEmptyState({ onSetup }: { onSetup: () => void }) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ type: 'spring', stiffness: 260, damping: 28 }}
      className="flex min-h-[60vh] flex-col items-center justify-center px-6 text-center"
    >
      <div className="relative">
        <motion.div
          aria-hidden
          className="absolute inset-x-4 -bottom-2 h-6 rounded-full bg-zinc-900/10 dark:bg-white/5 blur-xl"
          animate={{ opacity: [0.5, 1, 0.5] }}
          transition={{ duration: 3, repeat: Infinity, ease: 'easeInOut' }}
        />
        <RouterLogo size={112} live={false} />
      </div>

      <h2 className="mt-6 text-[17px] font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">{tr("还没有连接 GL.iNet 路由器")}</h2>
      <p className="mt-1.5 max-w-sm text-[12.5px] leading-relaxed text-zinc-500 dark:text-zinc-400">{tr("填写路由器地址和管理密码，这里就会显示家里的终端、流量和 DNS 分析。数据只来自你自己的路由器。")}</p>

      <div className="mt-6 grid w-full max-w-md gap-2 text-left">
        {SOURCES.map((src, i) => (
          <motion.div
            key={tr(src.name)}
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.12 + i * 0.06, duration: 0.25 }}
            className="flex items-start gap-3 rounded-lg border border-zinc-200/80 dark:border-zinc-800 bg-zinc-50/60 dark:bg-zinc-900/40 px-3.5 py-2.5"
          >
            <span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-zinc-300 dark:bg-zinc-600" />
            <div>
              <div className="text-[12.5px] font-medium text-zinc-900 dark:text-zinc-100">{tr(src.name)}</div>
              <div className="text-[11.5px] text-zinc-500 dark:text-zinc-400">{tr(src.desc)}</div>
            </div>
          </motion.div>
        ))}
      </div>

      <motion.button
        type="button"
        onClick={onSetup}
        whileHover={{ y: -1 }}
        whileTap={{ scale: 0.97 }}
        className="group mt-6 inline-flex items-center gap-1.5 rounded-md bg-zinc-900 dark:bg-zinc-100 px-4 py-2 text-[12.5px] font-medium text-white dark:text-zinc-900 shadow-sm cursor-pointer"
      >{tr("开始配置")}<ArrowRight className="w-3.5 h-3.5 transition-transform group-hover:translate-x-0.5" />
      </motion.button>
    </motion.div>
  );
}
