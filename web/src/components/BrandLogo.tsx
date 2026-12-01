import { ShieldOff } from 'lucide-react';

/**
 * Offline, zero-network crisp vector SVG logos for popular websites/apps & device brands.
 */
export function SiteLogo({
  appId,
  domain = '',
  size = 16,
  className = '',
}: {
  appId: string;
  domain?: string;
  size?: number;
  className?: string;
}) {
  const s = size;

  switch (appId) {
    case 'youtube':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="1.5" y="4.5" width="21" height="15" rx="4.5" fill="#FF0033" />
          <polygon points="10,8.5 16.2,12 10,15.5" fill="#FFFFFF" />
        </svg>
      );

    case 'bilibili':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" fill="none" className={`shrink-0 ${className}`}>
          <rect x="2" y="6.5" width="20" height="14" rx="4" fill="#00AEEC" />
          <path d="M7.5 3.2L10.5 6.5M16.5 3.2L13.5 6.5" stroke="#00AEEC" strokeWidth="2" strokeLinecap="round" />
          <rect x="6.5" y="11" width="2.8" height="4" rx="1.2" fill="#FFFFFF" />
          <rect x="14.7" y="11" width="2.8" height="4" rx="1.2" fill="#FFFFFF" />
        </svg>
      );

    case 'google':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <path
            fill="#4285F4"
            d="M21.6 12.23c0-.71-.06-1.4-.18-2.05H12v3.88h5.38a4.6 4.6 0 0 1-2 3.02v2.5h3.24c1.89-1.74 2.98-4.3 2.98-7.35z"
          />
          <path
            fill="#34A853"
            d="M12 22c2.7 0 4.96-.9 6.62-2.42l-3.24-2.5c-.9.6-2.04.96-3.38.96-2.6 0-4.8-1.76-5.59-4.12H3.07v2.58A9.99 9.99 0 0 0 12 22z"
          />
          <path
            fill="#FBBC05"
            d="M6.41 13.92a6.02 6.02 0 0 1 0-3.84V7.5H3.07a9.99 9.99 0 0 0 0 9l3.34-2.58z"
          />
          <path
            fill="#EA4335"
            d="M12 5.96c1.47 0 2.78.5 3.82 1.5l2.86-2.86C16.95 2.99 14.7 2 12 2A9.99 9.99 0 0 0 3.07 7.5l3.34 2.58C7.2 7.72 9.4 5.96 12 5.96z"
          />
        </svg>
      );

    case 'wechat':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#07C160" />
          <ellipse cx="9.6" cy="10.4" rx="5.2" ry="4.3" fill="#FFFFFF" />
          <circle cx="7.9" cy="9.7" r="0.7" fill="#07C160" />
          <circle cx="11.2" cy="9.7" r="0.7" fill="#07C160" />
          <ellipse cx="14.9" cy="13.9" rx="4.2" ry="3.5" fill="#E8FFF1" stroke="#07C160" strokeWidth="0.9" />
          <circle cx="13.6" cy="13.5" r="0.6" fill="#07C160" />
          <circle cx="16.3" cy="13.5" r="0.6" fill="#07C160" />
        </svg>
      );

    case 'douyin':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#161823" />
          <path
            d="M14.5 6v8.2a2.7 2.7 0 1 1-2.1-2.63V9.3a4.9 4.9 0 1 0 4.3 4.86V9.7c.85.62 1.88.98 3 .98V8.5a3.3 3.3 0 0 1-3-2.5h-2.2z"
            fill="#FFFFFF"
          />
        </svg>
      );

    case 'apple':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 text-zinc-800 dark:text-zinc-100 ${className}`} fill="currentColor">
          <path d="M16.36 12.76c.02 2.32 2.04 3.1 2.06 3.11-.02.06-.32 1.1-1.06 2.18-.64.94-1.31 1.87-2.36 1.89-1.03.02-1.36-.61-2.54-.61-1.18 0-1.55.59-2.52.63-1.01.04-1.79-1.01-2.44-1.95-1.32-1.91-2.33-5.4-.97-7.76.67-1.17 1.88-1.91 3.19-1.93 1-.02 1.94.67 2.55.67.61 0 1.75-.83 2.95-.71.5.02 1.91.2 2.82 1.53-.07.05-1.68.98-1.68 2.95zM14.43 6.95c.54-.65.9-1.56.8-2.46-.78.03-1.72.52-2.28 1.17-.5.57-.94 1.5-.82 2.38.87.07 1.76-.44 2.3-1.09z" />
        </svg>
      );

    case 'github':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 text-zinc-900 dark:text-zinc-100 ${className}`} fill="currentColor">
          <path
            fillRule="evenodd"
            clipRule="evenodd"
            d="M12 2C6.47 2 2 6.59 2 12.25c0 4.53 2.87 8.37 6.84 9.73.5.09.68-.22.68-.49 0-.24-.01-1.04-.01-1.89-2.78.62-3.37-1.21-3.37-1.21-.45-1.18-1.11-1.5-1.11-1.5-.91-.64.07-.63.07-.63 1 .07 1.53 1.06 1.53 1.06.89 1.57 2.34 1.12 2.91.85.09-.66.35-1.12.63-1.37-2.22-.26-4.56-1.14-4.56-5.07 0-1.12.39-2.03 1.03-2.75-.1-.26-.45-1.3.1-2.71 0 0 .84-.28 2.75 1.05a9.36 9.36 0 0 1 5 0c1.91-1.33 2.75-1.05 2.75-1.05.55 1.41.2 2.45.1 2.71.64.72 1.03 1.63 1.03 2.75 0 3.94-2.34 4.81-4.57 5.06.36.32.68.94.68 1.9 0 1.37-.01 2.48-.01 2.81 0 .27.18.59.69.49A10.26 10.26 0 0 0 22 12.25C22 6.59 17.52 2 12 2z"
          />
        </svg>
      );

    case 'openai':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#10A37F" />
          <circle cx="12" cy="12" r="5.2" fill="none" stroke="#FFFFFF" strokeWidth="1.9" strokeDasharray="4.2 1.6" />
          <circle cx="12" cy="12" r="1.8" fill="#FFFFFF" />
        </svg>
      );

    case 'anthropic':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#D97757" />
          <path d="M12 5.5v13M5.5 12h13M7.4 7.4l9.2 9.2M16.6 7.4l-9.2 9.2" stroke="#FFFFFF" strokeWidth="1.9" strokeLinecap="round" />
        </svg>
      );

    case 'steam':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <circle cx="12" cy="12" r="10" fill="#1B2838" />
          <circle cx="15.2" cy="9.4" r="3" fill="none" stroke="#66C0F4" strokeWidth="1.8" />
          <circle cx="9.2" cy="15.6" r="2.2" fill="#66C0F4" />
          <path d="M9.5 15.4L14.2 10.8" stroke="#66C0F4" strokeWidth="2.2" strokeLinecap="round" />
        </svg>
      );

    case 'playstation':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#00439C" />
          <path d="M9.5 6.5v11M9.5 6.8c2.8 0 4.5 1.1 4.5 3.1 0 1.9-1.7 3-4.5 2.8M6 16.8c2.8 1.2 9.5 1.2 12-.4" stroke="#FFFFFF" strokeWidth="1.9" strokeLinecap="round" fill="none" />
        </svg>
      );

    case 'netflix':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="4.5" fill="#141414" />
          <path d="M8 5.5v13M16 5.5v13M8 5.5l8 13" stroke="#E50914" strokeWidth="2.8" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );

    case 'spotify':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <circle cx="12" cy="12" r="10" fill="#1DB954" />
          <path d="M7.2 9.6c3.4-1 7-.8 10 .8M7.8 12.8c2.8-.8 5.8-.6 8.4.7M8.5 15.8c2.2-.6 4.5-.4 6.5.5" stroke="#000000" strokeWidth="1.8" strokeLinecap="round" fill="none" />
        </svg>
      );

    case 'netease_music':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <circle cx="12" cy="12" r="10" fill="#C20C0C" />
          <circle cx="12" cy="12.5" r="4.6" fill="none" stroke="#FFFFFF" strokeWidth="1.8" />
          <circle cx="12" cy="12.5" r="1.4" fill="#FFFFFF" />
          <path d="M13.5 6.5l2.5 1.2" stroke="#FFFFFF" strokeWidth="1.8" strokeLinecap="round" />
        </svg>
      );

    case 'telegram':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <circle cx="12" cy="12" r="10" fill="#26A5E4" />
          <path d="M17.2 7.4L6.2 11.7c-.6.24-.58.82.04 1.02l2.8.88 6.4-4.05-4.95 4.9v2.3c0 .44.52.66.84.34l1.55-1.5 2.72 2.02c.5.36 1.18.09 1.31-.52l1.82-8.84c.13-.62-.46-1.1-1.03-.85z" fill="#FFFFFF" />
        </svg>
      );

    case 'microsoft':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="3" y="3" width="8.4" height="8.4" fill="#F25022" />
          <rect x="12.6" y="3" width="8.4" height="8.4" fill="#7FBA00" />
          <rect x="3" y="12.6" width="8.4" height="8.4" fill="#00A4EF" />
          <rect x="12.6" y="12.6" width="8.4" height="8.4" fill="#FFB900" />
        </svg>
      );

    case 'docker':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#2496ED" />
          <path d="M5.5 13h12.2c.6 0 1.3-.4 1.6-1-.8-.3-1.4-.1-1.8.2-.2-1-.9-1.5-1.6-1.7-.4.5-.5 1.2-.2 1.8H5.5c-.2 2.8 1.5 4.7 4.8 4.7 3.8 0 6.4-1.8 7.3-4" fill="#FFFFFF" />
          <rect x="7.5" y="9.5" width="2.2" height="2.2" fill="#FFFFFF" />
          <rect x="10.2" y="9.5" width="2.2" height="2.2" fill="#FFFFFF" />
          <rect x="10.2" y="6.8" width="2.2" height="2.2" fill="#FFFFFF" />
          <rect x="12.9" y="9.5" width="2.2" height="2.2" fill="#FFFFFF" />
        </svg>
      );

    case 'taobao':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#FF5000" />
          <text x="12" y="16.2" textAnchor="middle" fill="#FFFFFF" fontSize="12" fontWeight="700" fontFamily="sans-serif">
            淘
          </text>
        </svg>
      );

    case 'jd':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#E1251B" />
          <text x="12" y="15.8" textAnchor="middle" fill="#FFFFFF" fontSize="10.5" fontWeight="700" fontFamily="sans-serif">
            JD
          </text>
        </svg>
      );

    case 'xiaohongshu':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#FF2442" />
          <text x="12" y="15.8" textAnchor="middle" fill="#FFFFFF" fontSize="9.5" fontWeight="700" fontFamily="sans-serif">
            红书
          </text>
        </svg>
      );

    case 'xiaomi_iot':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5.5" fill="#FF6900" />
          <path d="M6.5 16V8.5h4.3c1.3 0 2.1.8 2.1 2.1V16M9.8 11.5V16M16.2 8.5V16" stroke="#FFFFFF" strokeWidth="1.9" strokeLinecap="round" fill="none" />
        </svg>
      );

    case 'synology':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <rect x="2" y="2" width="20" height="20" rx="5" fill="#0B68A8" />
          <text x="12" y="15.8" textAnchor="middle" fill="#FFFFFF" fontSize="10.5" fontWeight="700" fontFamily="monospace">
            NAS
          </text>
        </svg>
      );

    case 'cloudflare':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <g fill="#F38020">
            <circle cx="9.6" cy="11.6" r="4.4" />
            <circle cx="14.6" cy="10.6" r="5" />
            <circle cx="19" cy="14" r="3.2" />
            <circle cx="5.4" cy="14.6" r="2.6" />
            <rect x="5.4" y="13.2" width="13.6" height="4" rx="2" />
          </g>
          <rect x="4.6" y="16.2" width="15.6" height="1.6" rx="0.8" fill="#FBAD41" />
        </svg>
      );

    case 'amazon':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" fill="none" className={`shrink-0 ${className}`}>
          <rect x="1.5" y="1.5" width="21" height="21" rx="5" fill="#232F3E" />
          <path d="M5.6 13.4C9.4 16.2 14.6 16.2 18.2 13.6" stroke="#FF9900" strokeWidth="1.9" strokeLinecap="round" />
          <path d="M15.6 12.6L18.6 13.3L17.8 16.2" stroke="#FF9900" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
          <path d="M8.2 7.2h6.2" stroke="#FFFFFF" strokeWidth="1.6" strokeLinecap="round" opacity="0.9" />
        </svg>
      );

    case 'baidu':
      return (
        <svg width={s} height={s} viewBox="0 0 24 24" className={`shrink-0 ${className}`}>
          <g fill="#2932E1">
            <ellipse cx="6.2" cy="10.6" rx="1.9" ry="2.4" transform="rotate(-18 6.2 10.6)" />
            <ellipse cx="9.7" cy="6.4" rx="1.9" ry="2.5" />
            <ellipse cx="14.3" cy="6.4" rx="1.9" ry="2.5" />
            <ellipse cx="17.8" cy="10.6" rx="1.9" ry="2.4" transform="rotate(18 17.8 10.6)" />
            <path d="M12 11.2c2.2 0 3.4 2 4.6 3.6 1.3 1.7 1.3 4.6-1.4 4.9-1.3.2-2.1-.4-3.2-.4s-1.9.6-3.2.4c-2.7-.3-2.7-3.2-1.4-4.9 1.2-1.6 2.4-3.6 4.6-3.6z" />
          </g>
        </svg>
      );

    case 'ads_tracker':
      return (
        <span
          style={{ width: s, height: s }}
          className={`inline-flex shrink-0 items-center justify-center rounded-[4px] bg-amber-500/15 text-amber-600 dark:text-amber-400 ${className}`}
        >
          <ShieldOff size={Math.max(10, s - 4)} strokeWidth={2} />
        </span>
      );

    default: {
      // Clean initial-letter tile derived from second-level domain
      const parts = domain.replace(/^www\./, '').split('.');
      const mainPart = parts.length >= 2 ? parts[parts.length - 2] : parts[0] || '?';
      const initial = (mainPart[0] || 'D').toUpperCase();
      return (
        <span
          style={{ width: s, height: s }}
          className={`inline-flex shrink-0 items-center justify-center rounded-[4px] bg-zinc-200/80 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 font-mono text-[10px] font-semibold leading-none ${className}`}
        >
          {initial}
        </span>
      );
    }
  }
}
