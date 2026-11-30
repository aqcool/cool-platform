import type { Component } from 'vue';
import { renderIcon } from '@/utils/index';
import {
  Activity,
  AlertCircle,
  Award,
  BarChart3,
  Bell,
  BookOpen,
  Bookmark,
  Brain,
  Briefcase,
  Building2,
  Calendar,
  CheckCircle,
  Cloud,
  Code,
  CreditCard,
  Database,
  FileText,
  Filter,
  Flag,
  FolderOpen,
  Globe,
  GraduationCap,
  Grid,
  Heart,
  HelpCircle,
  Home,
  Image,
  Info,
  LayoutDashboard,
  Layers,
  List,
  LucideProps,
  Mail,
  MessageSquare,
  Monitor,
  Music,
  Package,
  PieChart,
  Rocket,
  Search,
  Server,
  Settings,
  Shield,
  Smartphone,
  Star,
  Table,
  Tag,
  Target,
  Terminal,
  TrendingUp,
  Trophy,
  UserCog,
  Users,
  Video,
  Wrench,
  XCircle,
  Zap,
} from 'lucide-vue-next';
import * as LucideIcons from 'lucide-vue-next';

type IconComponent = Component<LucideProps>;

const lucideKeywordMap: Record<string, IconComponent> = {
  home: Home,
  dashboard: LayoutDashboard,
  console: LayoutDashboard,
  index: Home,
  users: Users,
  user: Users,
  account: UserCog,
  profile: UserCog,
  team: Users,
  member: Users,
  settings: Settings,
  setting: Settings,
  config: Settings,
  system: Settings,
  preferences: Settings,
  file: FileText,
  document: FileText,
  article: FileText,
  post: FileText,
  content: FileText,
  text: FileText,
  note: FileText,
  database: Database,
  data: Database,
  storage: Database,
  server: Server,
  cloud: Cloud,
  brain: Brain,
  ai: Brain,
  intelligence: Brain,
  robot: Brain,
  chat: MessageSquare,
  message: MessageSquare,
  folder: FolderOpen,
  directory: FolderOpen,
  archive: FolderOpen,
  shopping: Package,
  cart: Package,
  order: Package,
  product: Package,
  goods: Package,
  package: Package,
  payment: CreditCard,
  finance: CreditCard,
  money: CreditCard,
  wallet: CreditCard,
  bill: CreditCard,
  notification: Bell,
  bell: Bell,
  security: Shield,
  shield: Shield,
  lock: Shield,
  permission: Shield,
  role: Shield,
  auth: Shield,
  organization: Building2,
  company: Building2,
  building: Building2,
  department: Building2,
  email: Mail,
  mail: Mail,
  contact: Mail,
  calendar: Calendar,
  schedule: Calendar,
  image: Image,
  photo: Image,
  picture: Image,
  video: Video,
  music: Music,
  audio: Music,
  media: Image,
  resource: Image,
  book: BookOpen,
  education: GraduationCap,
  study: GraduationCap,
  course: GraduationCap,
  learn: GraduationCap,
  work: Briefcase,
  project: Briefcase,
  task: Briefcase,
  job: Briefcase,
  business: Briefcase,
  favorite: Heart,
  like: Heart,
  star: Star,
  rating: Star,
  bookmark: Bookmark,
  tag: Tag,
  label: Tag,
  category: Tag,
  layers: Layers,
  globe: Globe,
  global: Globe,
  network: Globe,
  web: Globe,
  monitor: Monitor,
  desktop: Monitor,
  mobile: Smartphone,
  phone: Smartphone,
  code: Code,
  develop: Code,
  api: Code,
  terminal: Terminal,
  wrench: Wrench,
  utility: Wrench,
  search: Search,
  filter: Filter,
  list: List,
  grid: Grid,
  table: Table,
  chart: BarChart3,
  'bar-chart': BarChart3,
  'pie-chart': PieChart,
  statistics: BarChart3,
  analytics: BarChart3,
  report: BarChart3,
  trend: TrendingUp,
  activity: Activity,
  zap: Zap,
  power: Zap,
  rocket: Rocket,
  launch: Rocket,
  target: Target,
  goal: Target,
  award: Award,
  trophy: Trophy,
  achievement: Trophy,
  flag: Flag,
  alert: AlertCircle,
  warning: AlertCircle,
  error: XCircle,
  success: CheckCircle,
  check: CheckCircle,
  info: Info,
  help: HelpCircle,
  question: HelpCircle,
  support: HelpCircle,
};

const lucideAliases: Record<string, IconComponent> = {
  dashboardoutlined: LayoutDashboard,
  appstoreoutlined: Grid,
  settingoutlined: Settings,
  useroutlined: Users,
  teamoutlined: Users,
  filetextoutlined: FileText,
  readoutlined: BookOpen,
  belloutlined: Bell,
  cloudserveroutlined: Cloud,
  codeoutlined: Code,
  safetycertificateoutlined: Shield,
  fileprotectoutlined: Shield,
  robotoutlined: Brain,
  editoutlined: FileText,
  barchartoutlined: BarChart3,
  mailoutlined: Mail,
  creditcardoutlined: CreditCard,
  tagsoutlined: Tag,
};

function normalizeIconName(name: string) {
  return name.replace(/\s+/g, '').trim();
}

function toPascalCaseIconName(name: string) {
  return name
    .trim()
    .split(/[-_\s]+/)
    .filter(Boolean)
    .map((part) => `${part.charAt(0).toUpperCase()}${part.slice(1)}`)
    .join('');
}

function resolveLucideExact(name: string): IconComponent | undefined {
  return LucideIcons[name as keyof typeof LucideIcons] as IconComponent | undefined;
}

export function getLucideIconComponent(name?: string): IconComponent {
  if (!name || typeof name !== 'string') {
    return LayoutDashboard;
  }

  const rawName = normalizeIconName(name);
  const exactMatch = resolveLucideExact(rawName);
  if (exactMatch) {
    return exactMatch;
  }

  // The API uses Lucide's kebab-case names; Vue exports PascalCase components.
  const pascalCaseMatch = resolveLucideExact(toPascalCaseIconName(name));
  if (pascalCaseMatch) {
    return pascalCaseMatch;
  }

  const normalized = rawName.toLowerCase();

  if (lucideAliases[normalized]) {
    return lucideAliases[normalized];
  }

  if (lucideKeywordMap[normalized]) {
    return lucideKeywordMap[normalized];
  }

  const parts = normalized.split(/[-_]/);
  for (const part of parts) {
    if (lucideKeywordMap[part]) {
      return lucideKeywordMap[part];
    }
  }

  for (const [key, icon] of Object.entries(lucideKeywordMap)) {
    if (normalized.includes(key) || key.includes(normalized)) {
      return icon;
    }
  }

  return LayoutDashboard;
}

export const iconRenderMap: Record<string, ReturnType<typeof renderIcon>> = {};
export const lucideIconNames = Object.keys(LucideIcons).filter((name) => name !== 'default');

for (const [name, icon] of Object.entries(LucideIcons)) {
  if (name === 'default') {
    continue;
  }
  iconRenderMap[name] = renderIcon(icon as Component);
}

export function getIconRender(name?: string) {
  if (!name || typeof name !== 'string') {
    return null;
  }

  return iconRenderMap[name] || renderIcon(getLucideIconComponent(name));
}
