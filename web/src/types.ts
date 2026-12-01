/** Router connection settings. One GL.iNet admin password covers the router API and its AdGuard Home. */
export interface Settings {
  routerUrl: string;
  /** Never returned by the server; send empty to keep the saved password. */
  routerPassword: string;
  hasPassword?: boolean;
  /** Optional override; empty = http://<router>:3000. */
  adguardUrl: string;
  adguardProtection: boolean;
  /** Poll interval while a dashboard is open. */
  pollIntervalSec: number;
  /** Poll interval while nobody is looking. */
  idlePollSec: number;
  adguardPollSec: number;
  adguardQueryLimit: number;
}

export interface RouterBoardInfo {
  fanRpm?: number;
  storage?: { totalBytes: number; freeBytes: number };
  network?: NetworkDiagnostics;
  networkNote?: string;
  hostname: string;
  model: string;
  firmwareVersion: string;
  openwrtVersion: string;
  kernel: string;
  uptimeSeconds: number;
  wanIp: string;
  wanGateway: string;
  wanProto: string;
  lanIp: string;
  /** GL network acceleration: per-client stats run low and QoS limits do not apply. */
  networkAccel: boolean;
  adguardEnabled: boolean;
  accessControlMode: string;
  /** GL-native controls and why one is unavailable. */
  blockAvailable: boolean;
  blockNote: string;
  rateLimitAvailable: boolean;
  rateLimitNote: string;
  staticLeaseAvailable: boolean;
  staticLeaseNote: string;
}

export interface SystemPoint {
  wan?: { timestamp: number; router: string; device: string; rxBps: number; txBps: number };
  timestamp: number;
  cpuLoad: number;
  memoryUsedPct: number;
  tempCelsius: number;
  wanRxBps: number;
  wanTxBps: number;
  onlineDevices: number;
  conntrack: number;
  dnsQps: number;
  dnsBlockedPct: number;
}

export interface DeviceAppUsage {
  appId: string;
  appName: string;
  category: string;
  color: string;
  icon: string;
  queryCount: number;
  blockedCount: number;
  sharePct: number;
  lastSeen: number;
}

export interface DomainStat {
  domain: string;
  appId: string;
  appName: string;
  color: string;
  queryCount: number;
  blockedCount: number;
  avgLatencyMs: number;
}

export interface Device {
  wifiLinks?: WiFiLink[];
  lease?: DHCPLease;
  leases6?: DHCPLease[];
  mac: string;
  ip: string;
  hostname: string;
  /** Non-empty only when the user renamed the device; auto-identification never touches it. */
  nickname: string;
  /** Non-empty only when the user picked an icon; auto-identification never touches it. */
  customIcon: string;
  /** nickname if set, otherwise the auto-identified default name. */
  displayName: string;
  /** customIcon if set, otherwise the auto-identified default icon. */
  displayIcon: string;
  /** What auto-identification would show; preview for "restore automatic". */
  autoName: string;
  autoIcon: string;
  vendor: string;
  /** wifi_mlo = Wi-Fi 7 multi-link. */
  connectionType: 'wifi_5g' | 'wifi_6g' | 'wifi_2g' | 'wifi_mlo' | 'wired' | string;
  /** GL's raw label: cable, 2.4G, 5G, 6G, mld. */
  interfaceName: string;
  liveDownBps: number;
  liveUpBps: number;
  totalRxBytes: number;
  totalTxBytes: number;
  online: boolean;
  blocked: boolean;
  rateLimitDownKbps: number;
  rateLimitUpKbps: number;
  staticIp: string;
  dnsQueriesTotal: number;
  dnsBlockedTotal: number;
  topApps: DeviceAppUsage[];
  firstSeen: number;
  lastSeen: number;
}

export interface IdentityPatch {
  nickname?: string;
  customIcon?: string;
  staticIp?: string;
}

export interface DeviceEvent {
  id: number;
  timestamp: number;
  mac: string;
  deviceName: string;
  eventType: string;
  summary: string;
  commandHint: string;
  severity: 'info' | 'success' | 'warning' | 'danger' | string;
}

export interface DnsQueryRecord {
  id: number;
  timestamp: number;
  clientIp: string;
  clientMac: string;
  deviceName: string;
  domain: string;
  queryType: string;
  blocked: boolean;
  reason: string;
  /** Matched AdGuard rule text, e.g. `||adcolony.com^$dnsrewrite=NOERROR;;` */
  rule: string;
  upstream: string;
  elapsedMs: number;
  answer: string;
  appId: string;
  appName: string;
  category: string;
  appColor: string;
  appIcon: string;
}

export interface DpiSummary {
  totalQueries: number;
  blockedQueries: number;
  blockRatePct: number;
  avgLatencyMs: number;
  activeAppsCount: number;
  protectionActive: boolean;
  topApps: DeviceAppUsage[];
  topDomains: DomainStat[];
  topBlocked: DomainStat[];
}

export interface DashboardSnapshot {
  generatedAt: number;
  /** false = first run: show setup. */
  configured: boolean;
  /** The router's AdGuard Home is on and being read. */
  adguardEnabled: boolean;
  /** Latest poll errors, empty when healthy. */
  lastError: string;
  board: RouterBoardInfo;
  latestPoint: SystemPoint;
  history: SystemPoint[];
  devices: Device[];
  dpiSummary: DpiSummary;
  recentDns: DnsQueryRecord[];
  events: DeviceEvent[];
}

export interface DeviceDetailResponse {
  device: Device;
  dpiSummary: DpiSummary;
  recentDns: DnsQueryRecord[];
  events: DeviceEvent[];
}

export interface DHCPLease {
  ip: string;
  hostname?: string;
  expiresAt?: number;
}
export interface Uplink {
  name: string;
  device: string;
  lowerDevice?: string;
  proto: string;
  ip?: string;
  ipv6?: string;
  gateway?: string;
  dns?: string[];
  uptime: number;
  metric: number;
}
interface InterfaceCounters {
  rx_bytes?: number;
  tx_bytes?: number;
  rx_errors?: number;
  tx_errors?: number;
  rx_dropped?: number;
  tx_dropped?: number;
}
export interface Radio {
  device: string;
  ssid?: string;
  channel?: number;
  frequency?: number;
  htmode?: string;
  txpower?: number;
  stationCount?: number;
}
export interface WiFiLink {
  device: string;
  channel?: number;
  signal?: number;
  noise?: number;
  rxKbps?: number;
  txKbps?: number;
  retries?: number;
  failed?: number;
  connected?: number;
}
export interface NetworkDiagnostics {
  sampledAt: number;
  counterDevice?: string;
  uplinks?: Uplink[];
  wanCounters?: InterfaceCounters;
  ports?: {
    name: string;
    carrier: boolean;
    speed?: number;
    duplex?: string;
    counters: InterfaceCounters;
  }[];
  radios?: Radio[];
  load?: number[];
  memoryTotal?: number;
  memoryAvailable?: number;
  swapTotal?: number;
  swapFree?: number;
  connections?: number;
  connectionLimit?: number;
  leaseCount?: number;
  lease6Count?: number;
  mounts?: { mount: string; size: number; avail?: number }[];
}
