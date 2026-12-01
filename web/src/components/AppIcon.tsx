import {
  Cloud,
  Cpu,
  Film,
  Flame,
  Gamepad2,
  GitBranch,
  Globe,
  HardDrive,
  Heart,
  MessageCircle,
  Monitor,
  Music,
  PlayCircle,
  Send,
  ShieldAlert,
  ShoppingBag,
  Terminal,
  Tv,
} from 'lucide-react';

export function AppBadgeIcon({
  icon,
  color,
  size = 13,
}: {
  icon: string;
  color?: string;
  size?: number;
}) {
  const props = {
    size,
    strokeWidth: 1.75,
    style: color ? { color } : undefined,
  };
  switch (icon) {
    case 'message-circle':
      return <MessageCircle {...props} />;
    case 'tv':
      return <Tv {...props} />;
    case 'flame':
      return <Flame {...props} />;
    case 'play-circle':
      return <PlayCircle {...props} />;
    case 'cloud':
      return <Cloud {...props} />;
    case 'sparkles':
      return <Terminal {...props} />;
    case 'git-branch':
      return <GitBranch {...props} />;
    case 'gamepad-2':
      return <Gamepad2 {...props} />;
    case 'film':
      return <Film {...props} />;
    case 'music':
      return <Music {...props} />;
    case 'send':
      return <Send {...props} />;
    case 'heart':
      return <Heart {...props} />;
    case 'shopping-bag':
      return <ShoppingBag {...props} />;
    case 'cpu':
      return <Cpu {...props} />;
    case 'hard-drive':
      return <HardDrive {...props} />;
    case 'monitor':
      return <Monitor {...props} />;
    case 'shield-alert':
      return <ShieldAlert {...props} />;
    default:
      return <Globe {...props} />;
  }
}
