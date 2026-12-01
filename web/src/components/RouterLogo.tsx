import { motion } from 'motion/react';

/**
 * Brand mark: a wide desktop Wi-Fi 7 router in the spirit of GL.iNet Flint 4, seen slightly from above —
 * low landscape chassis, six foldable antennas on the rear edge, and a small touchscreen on the top surface.
 * The screen doubles as the live-sync indicator (emerald = connected, amber = reconnecting).
 */
const ANTENNA_BASE_Y = 10.8;
const ANTENNA_TOP_Y = 1.6;
const ANTENNAS = [
  { x: 7.4, tilt: -1.6 },
  { x: 10.8, tilt: -0.85 },
  { x: 14.3, tilt: -0.3 },
  { x: 17.7, tilt: 0.3 },
  { x: 21.2, tilt: 0.85 },
  { x: 24.6, tilt: 1.6 },
];

// Chassis silhouette: rear top edge -> top surface in perspective -> front face with rounded bottom corners.
const BODY =
  'M6.6 10.8H25.4Q26.1 10.8 26.5 11.4L29.3 15.2Q29.6 15.6 29.6 16.1V19.6Q29.6 21.2 28 21.2H4Q2.4 21.2 2.4 19.6V16.1Q2.4 15.6 2.7 15.2L5.5 11.4Q5.9 10.8 6.6 10.8Z';
// Touchscreen lying on the top surface (trapezoid follows the same perspective).
const SCREEN = 'M13 11.9H19L19.7 14.4H12.3Z';

export function RouterLogo({
  size = 30,
  live = true,
  animated = true,
  className = '',
}: {
  size?: number;
  live?: boolean;
  animated?: boolean;
  className?: string;
}) {
  const screen = live ? '#10B981' : '#F59E0B';
  return (
    <svg
      width={size}
      height={(size * 24) / 32}
      viewBox="0 0 32 24"
      fill="none"
      className={`shrink-0 text-zinc-900 dark:text-zinc-100 ${className}`}
    >
      {/* Six foldable antennas on the rear edge, fanned slightly outward; they unfold once on load */}
      {ANTENNAS.map((a, i) => (
        <motion.line
          key={a.x}
          x1={a.x}
          y1={ANTENNA_BASE_Y}
          x2={a.x + a.tilt}
          y2={ANTENNA_TOP_Y}
          stroke="currentColor"
          strokeWidth={1.6}
          strokeLinecap="round"
          opacity={i === 0 || i === ANTENNAS.length - 1 ? 1 : 0.82}
          initial={animated ? { pathLength: 0 } : false}
          animate={{ pathLength: 1 }}
          transition={{ delay: 0.08 + Math.abs(i - 2.5) * 0.06, type: 'spring', stiffness: 260, damping: 22 }}
        />
      ))}

      {/* Chassis */}
      <path d={BODY} fill="currentColor" fillOpacity="0.06" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" />
      {/* Top surface, slightly lit */}
      <path d="M6.6 10.8H25.4Q26.1 10.8 26.5 11.4L29.3 15.2Q29.6 15.6 29.6 16.1H2.4Q2.4 15.6 2.7 15.2L5.5 11.4Q5.9 10.8 6.6 10.8Z" fill="currentColor" fillOpacity="0.08" />
      {/* Edge between top surface and front face */}
      <line x1="2.6" y1="16.1" x2="29.4" y2="16.1" stroke="currentColor" strokeWidth="1.1" opacity="0.7" />

      {/* Top-mounted touchscreen */}
      <motion.path
        d={SCREEN}
        fill={screen}
        stroke={screen}
        strokeWidth="0.5"
        strokeLinejoin="round"
        animate={live ? { opacity: 1 } : { opacity: [1, 0.35, 1] }}
        transition={live ? { duration: 0.2 } : { duration: 1.4, repeat: Infinity, ease: 'easeInOut' }}
      />
      <path d="M13.7 12.6H16.4" stroke="#fff" strokeOpacity="0.6" strokeWidth="0.7" strokeLinecap="round" />

      {/* Front status LEDs */}
      <circle cx="22.6" cy="18.7" r="0.6" fill="currentColor" fillOpacity="0.55" />
      <circle cx="24.9" cy="18.7" r="0.6" fill="currentColor" fillOpacity="0.55" />
      <circle cx="27.2" cy="18.7" r="0.6" fill="currentColor" fillOpacity="0.55" />

      {/* Feet */}
      <line x1="6" y1="22.6" x2="8.6" y2="22.6" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" opacity="0.45" />
      <line x1="23.4" y1="22.6" x2="26" y2="22.6" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" opacity="0.45" />
    </svg>
  );
}
