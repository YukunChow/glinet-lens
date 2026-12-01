/**
 * Precision latest-generation hardware silhouette vector icons:
 * - macbook: Latest OLED MacBook Pro with floating pill Dynamic Island (detached from top bezel!)
 * - iphone: iPhone Pro with Titanium ultra-thin bezel & Dynamic Island pill
 * - ipad: Ultra-thin Tandem OLED iPad Pro (landscape front camera dot)
 * - ps5: PlayStation 5 Pro (curved outer wing plates + black center spine + 3 Pro gill stripes)
 * - mac_desktop: Mac Studio / Mac mini aluminum enclosure
 * - pc: Tempered-glass desktop workstation tower
 * - tv: Bezel-less 4K OLED TV on blade stand
 * - tv_box: Streaming box modelled on Apple TV 4K, with its slim Siri Remote
 * - projector: Home projector with front lens, vents and light rays
 * - mini_pc: NUC-style mini PC with front ports
 * - nas: 4-bay hot-swap NAS server
 * - vacuum: LiDAR robot vacuum cleaner
 * - iot_hub: Smart home Matter hub
 * - switch: Handheld gaming console
 * - android: Sharp-cornered flagship smartphone with punch-hole camera
 */

export interface HardwareIconOption {
  id: string;
  label: string;
}

export const HARDWARE_ICON_OPTIONS: HardwareIconOption[] = [
  { id: 'iphone', label: 'iPhone' },
  { id: 'macbook', label: 'MacBook Pro' },
  { id: 'ipad', label: 'iPad Pro' },
  { id: 'mac_desktop', label: 'Mac 台式' },
  { id: 'ps5', label: 'PS5 Pro' },
  { id: 'switch', label: 'Switch 掌机' },
  { id: 'pc', label: 'PC 工作站' },
  { id: 'tv', label: '智能电视' },
  { id: 'tv_box', label: '电视盒子' },
  { id: 'speaker', label: '音响' },
  { id: 'projector', label: '投影仪' },
  { id: 'mini_pc', label: 'Mini 主机' },
  { id: 'nas', label: 'NAS 存储' },
  { id: 'android', label: '安卓手机' },
  { id: 'vacuum', label: '扫地机' },
  { id: 'iot_hub', label: '智能中枢' },
];

export function HardwareIcon({
  icon,
  size = 20,
  className = '',
}: {
  icon: string;
  size?: number;
  className?: string;
}) {
  const common = `shrink-0 text-zinc-700 dark:text-zinc-200 ${className}`;

  switch (icon) {
    case 'iphone':
      // iPhone Pro: rounded Titanium frame + floating pill Dynamic Island + home bar
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect
            x="6.2"
            y="2.2"
            width="11.6"
            height="19.6"
            rx="2.7"
            stroke="currentColor"
            strokeWidth="1.5"
          />
          {/* Floating Dynamic Island Pill */}
          <rect x="9.8" y="4.1" width="4.4" height="1.35" rx="0.68" fill="currentColor" />
          {/* Subtle Side Buttons */}
          <line x1="5.4" y1="7.5" x2="5.4" y2="9.5" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          <line x1="18.6" y1="8.2" x2="18.6" y2="10.8" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          {/* Bottom Home Indicator */}
          <line x1="10" y1="19.9" x2="14" y2="19.9" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" opacity="0.55" />
        </svg>
      );

    case 'macbook':
      // Latest OLED MacBook Pro: ultra-thin display bezel + floating pill Dynamic Island (NOT a connected notch!)
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          {/* Screen Lid */}
          <rect
            x="3.6"
            y="4.2"
            width="16.8"
            height="11.6"
            rx="1.5"
            stroke="currentColor"
            strokeWidth="1.45"
          />
          {/* Floating Pill Dynamic Island detached below the top screen bezel */}
          <rect x="10.1" y="5.55" width="3.8" height="1.15" rx="0.58" fill="currentColor" />
          {/* Tapered Unibody Aluminum Base */}
          <path
            d="M1.8 16.2H22.2L21.3 18.1C21.05 18.55 20.6 18.8 20.1 18.8H3.9C3.4 18.8 2.95 18.55 2.7 18.1L1.8 16.2Z"
            stroke="currentColor"
            strokeWidth="1.4"
            strokeLinejoin="round"
          />
          {/* Trackpad Thumb Lip */}
          <line x1="10.2" y1="16.3" x2="13.8" y2="16.3" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
        </svg>
      );

    case 'ipad':
      // Ultra-thin Tandem OLED iPad Pro (landscape orientation with ultra-slim uniform bezel & top camera dot)
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect
            x="2.6"
            y="4.6"
            width="18.8"
            height="14.8"
            rx="2.1"
            stroke="currentColor"
            strokeWidth="1.5"
          />
          {/* Landscape Centered Ultra-Wide Camera Dot */}
          <circle cx="12" cy="6.25" r="0.65" fill="currentColor" />
          {/* Home Indicator */}
          <line x1="9.8" y1="17.6" x2="14.2" y2="17.6" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" opacity="0.5" />
        </svg>
      );

    case 'ps5':
      // PlayStation 5 Pro: flared outer curved plates + recessed dark center core + 3 Pro horizontal gill stripes
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          {/* Left Flared Wing Plate */}
          <path
            d="M6.8 3.2C7.4 6.5 7.5 14.5 7.2 20.5H9.3V4.3L6.8 3.2Z"
            stroke="currentColor"
            strokeWidth="1.35"
            strokeLinejoin="round"
          />
          {/* Right Flared Wing Plate */}
          <path
            d="M17.2 3.2C16.6 6.5 16.5 14.5 16.8 20.5H14.7V4.3L17.2 3.2Z"
            stroke="currentColor"
            strokeWidth="1.35"
            strokeLinejoin="round"
          />
          {/* Center Glossy Core */}
          <rect x="9.6" y="4.5" width="4.8" height="16" rx="0.8" fill="currentColor" fillOpacity="0.18" stroke="currentColor" strokeWidth="1.2" />
          {/* PS5 Pro 3 Signature Horizontal Gill Stripes */}
          <line x1="6.9" y1="10.6" x2="9.3" y2="10.2" stroke="currentColor" strokeWidth="1.1" />
          <line x1="6.9" y1="12.0" x2="9.3" y2="11.6" stroke="currentColor" strokeWidth="1.1" />
          <line x1="14.7" y1="10.2" x2="17.1" y2="10.6" stroke="currentColor" strokeWidth="1.1" />
          <line x1="14.7" y1="11.6" x2="17.1" y2="12.0" stroke="currentColor" strokeWidth="1.1" />
          {/* Circular Stand Base */}
          <line x1="6.2" y1="20.8" x2="17.8" y2="20.8" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
        </svg>
      );

    case 'mac_desktop':
      // Mac Studio / Mac mini compact aluminum cube
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="3.5" y="7" width="17" height="10" rx="2.4" stroke="currentColor" strokeWidth="1.5" />
          {/* Front Thunderbolt / SD Slots & Power LED */}
          <line x1="7.2" y1="13.8" x2="8.8" y2="13.8" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
          <line x1="10.4" y1="13.8" x2="12.0" y2="13.8" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
          <circle cx="16.8" cy="13.8" r="0.8" fill="currentColor" />
          <path d="M6.5 17.2H17.5" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" opacity="0.6" />
        </svg>
      );

    case 'switch':
      // Handheld Console with Joy-Cons
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="2.2" y="6.2" width="19.6" height="11.6" rx="3.2" stroke="currentColor" strokeWidth="1.45" />
          <line x1="6.8" y1="6.2" x2="6.8" y2="17.8" stroke="currentColor" strokeWidth="1.2" />
          <line x1="17.2" y1="6.2" x2="17.2" y2="17.8" stroke="currentColor" strokeWidth="1.2" />
          <circle cx="4.5" cy="10.2" r="1" fill="currentColor" />
          <circle cx="19.5" cy="13.2" r="1" fill="currentColor" />
        </svg>
      );

    case 'tv':
      // Bezel-less 4K OLED TV with minimalist blade feet
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="2.4" y="4.6" width="19.2" height="12.2" rx="1.2" stroke="currentColor" strokeWidth="1.5" />
          <path d="M7 16.9L5.4 19.6M17 16.9L18.6 19.6" stroke="currentColor" strokeWidth="1.45" strokeLinecap="round" />
        </svg>
      );

    case 'tv_box':
      // Apple TV 4K-style streaming box (top face visible) beside its slim Siri Remote
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <path
            d="M5.4 11.4H13.6Q14.3 11.4 14.7 12L15.7 13.6Q15.9 13.9 15.9 14.3V17.6Q15.9 18.9 14.6 18.9H4.4Q3.1 18.9 3.1 17.6V14.3Q3.1 13.9 3.3 13.6L4.3 12Q4.7 11.4 5.4 11.4Z"
            stroke="currentColor"
            strokeWidth="1.45"
            strokeLinejoin="round"
            fill="currentColor"
            fillOpacity="0.08"
          />
          <path d="M3.3 14.2H15.7" stroke="currentColor" strokeWidth="1.1" opacity="0.7" />
          <path d="M6.4 12.75H9" stroke="currentColor" strokeWidth="0.9" strokeLinecap="round" opacity="0.45" />
          <circle cx="9.5" cy="16.6" r="0.55" fill="currentColor" />
          {/* Siri Remote: clickpad + two buttons */}
          <rect x="18.3" y="5.2" width="3.3" height="13.7" rx="1.65" stroke="currentColor" strokeWidth="1.35" />
          <circle cx="19.95" cy="8.3" r="1.05" stroke="currentColor" strokeWidth="1" />
          <circle cx="19.95" cy="11.4" r="0.5" fill="currentColor" />
          <circle cx="19.95" cy="13.1" r="0.5" fill="currentColor" />
        </svg>
      );

    case 'speaker':
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" aria-hidden="true" className={common}>
          <path d="M5.2 7.2C5.4 4.2 7.9 2.8 12 2.8s6.6 1.4 6.8 4.4c.3 3.1.3 6.5 0 9.4-.3 3.1-2.8 4.6-6.8 4.6s-6.5-1.5-6.8-4.6c-.3-2.9-.3-6.3 0-9.4Z" fill="currentColor" fillOpacity=".06" stroke="currentColor" strokeWidth="1.5" />
          <ellipse cx="12" cy="5.9" rx="4.9" ry="1.6" fill="currentColor" fillOpacity=".16" stroke="currentColor" strokeWidth="1" />
          <path d="M8 10.6l8 6.4m-9-3.8 6.7 5.4m-3-8.1 6.2 5m-.9-4.9-8 6.4m9-3.8-6.7 5.4m3-8.1-6.2 5" stroke="currentColor" strokeOpacity=".36" strokeWidth=".8" strokeLinecap="round" />
        </svg>
      );

    case 'projector':
      // Home projector: front lens, side vents, light rays, feet
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="2.4" y="9.2" width="19.2" height="9.2" rx="2.6" stroke="currentColor" strokeWidth="1.5" fill="currentColor" fillOpacity="0.06" />
          <circle cx="8" cy="13.8" r="3.1" stroke="currentColor" strokeWidth="1.4" />
          <circle cx="8" cy="13.8" r="1.4" fill="currentColor" fillOpacity="0.35" stroke="currentColor" strokeWidth="0.9" />
          <path d="M14.2 12.2H19M14.2 13.8H19M14.2 15.4H17.2" stroke="currentColor" strokeWidth="1.15" strokeLinecap="round" opacity="0.75" />
          <path d="M5.2 7.6L4.1 5.6M8 7.1V4.8M10.8 7.6L11.9 5.6" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" opacity="0.7" />
          <path d="M5.4 18.6V19.8M18.6 18.6V19.8" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
        </svg>
      );

    case 'mini_pc':
      // NUC-style mini PC (top face visible): power button, two USB ports, status LED, feet
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <path
            d="M6.2 6.8H17.8Q18.5 6.8 18.9 7.4L20.4 9.6Q20.6 9.9 20.6 10.3V16.6Q20.6 17.9 19.3 17.9H4.7Q3.4 17.9 3.4 16.6V10.3Q3.4 9.9 3.6 9.6L5.1 7.4Q5.5 6.8 6.2 6.8Z"
            stroke="currentColor"
            strokeWidth="1.45"
            strokeLinejoin="round"
            fill="currentColor"
            fillOpacity="0.06"
          />
          <path d="M3.6 10.2H20.4" stroke="currentColor" strokeWidth="1.1" opacity="0.7" />
          <circle cx="12" cy="8.5" r="0.7" fill="currentColor" opacity="0.5" />
          <circle cx="6.4" cy="14" r="1" stroke="currentColor" strokeWidth="1.1" />
          <rect x="9.2" y="13.2" width="2.7" height="1.6" rx="0.35" stroke="currentColor" strokeWidth="1" />
          <rect x="12.7" y="13.2" width="2.7" height="1.6" rx="0.35" stroke="currentColor" strokeWidth="1" />
          <circle cx="17.9" cy="14" r="0.55" fill="currentColor" />
          <path d="M6.4 19.6H8.6M15.4 19.6H17.6" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" opacity="0.45" />
        </svg>
      );

    case 'nas':
      // 4-Bay NAS Enclosure
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="3.5" y="4.5" width="17" height="15" rx="2" stroke="currentColor" strokeWidth="1.5" />
          <line x1="7.8" y1="6.8" x2="7.8" y2="17.2" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          <line x1="11.2" y1="6.8" x2="11.2" y2="17.2" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          <line x1="14.6" y1="6.8" x2="14.6" y2="17.2" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          <circle cx="17.8" cy="8" r="0.75" fill="currentColor" />
          <circle cx="17.8" cy="10.5" r="0.75" fill="currentColor" opacity="0.6" />
          <circle cx="17.8" cy="16" r="1" stroke="currentColor" strokeWidth="1.1" />
        </svg>
      );

    case 'pc':
      // Modern Glass-Panel Desktop Workstation Tower
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="5.5" y="2.8" width="13" height="18.4" rx="1.8" stroke="currentColor" strokeWidth="1.5" />
          <rect x="7.8" y="5.2" width="6.2" height="10.2" rx="0.8" stroke="currentColor" strokeWidth="1.1" opacity="0.65" />
          <line x1="16.2" y1="5.5" x2="16.2" y2="18.2" stroke="currentColor" strokeWidth="1.2" strokeDasharray="1.8 1.6" />
          <circle cx="10.9" cy="9.2" r="1.6" stroke="currentColor" strokeWidth="1.1" />
          <line x1="8.5" y1="18.2" x2="13.2" y2="18.2" stroke="currentColor" strokeWidth="1.3" strokeLinecap="round" />
        </svg>
      );

    case 'vacuum':
      // Robot Vacuum with Top LiDAR Turret
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <circle cx="12" cy="12" r="8.8" stroke="currentColor" strokeWidth="1.5" />
          <path d="M5.8 8.2A7.2 7.2 0 0 1 18.2 8.2" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" opacity="0.6" />
          {/* Raised LiDAR Turret */}
          <circle cx="12" cy="13.2" r="2.6" stroke="currentColor" strokeWidth="1.35" />
          <circle cx="12" cy="13.2" r="0.7" fill="currentColor" />
        </svg>
      );

    case 'iot_hub':
      // Smart Home Matter Hub
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="4.5" y="4.5" width="15" height="15" rx="4.2" stroke="currentColor" strokeWidth="1.5" />
          <circle cx="12" cy="12" r="3.4" stroke="currentColor" strokeWidth="1.25" opacity="0.75" />
          <circle cx="12" cy="12" r="1.1" fill="currentColor" />
        </svg>
      );

    case 'android':
    default:
      // Flagship Sharp-Cornered Android Smartphone with Punch-Hole Camera
      return (
        <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={common}>
          <rect x="6.3" y="2.3" width="11.4" height="19.4" rx="1.6" stroke="currentColor" strokeWidth="1.5" />
          <circle cx="12" cy="4.2" r="0.75" fill="currentColor" />
          <line x1="10.2" y1="19.8" x2="13.8" y2="19.8" stroke="currentColor" strokeWidth="1.1" strokeLinecap="round" opacity="0.5" />
        </svg>
      );
  }
}
