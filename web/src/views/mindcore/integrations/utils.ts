import {
  Bot, Boxes, FileImage, Github, GitlabIcon as Gitlab,
  Mail, MessageSquare, Mic, Sparkles, Workflow, type LucideIcon
} from 'lucide-vue-next';

export const iconMap: Record<string, LucideIcon> = {
  model: Bot,
  image_gen: FileImage,
  speech: Mic,
  web_search: Sparkles,
  content_processing: Workflow,
  feishu: MessageSquare,
  email: Mail,
  figma: Boxes,
  github: Github,
  gitlab: Gitlab,
};

export const iconBgMap: Record<string, string> = {
  model: 'bg-blue-50',
  image_gen: 'bg-pink-50',
  speech: 'bg-amber-50',
  web_search: 'bg-purple-50',
  content_processing: 'bg-emerald-50',
  feishu: 'bg-sky-50',
  email: 'bg-blue-50',
  figma: 'bg-orange-50',
  github: 'bg-zinc-100',
  gitlab: 'bg-orange-50',
};

export const iconColorMap: Record<string, string> = {
  model: 'text-blue-600',
  image_gen: 'text-pink-600',
  speech: 'text-amber-600',
  web_search: 'text-purple-600',
  content_processing: 'text-emerald-600',
  feishu: 'text-sky-600',
  email: 'text-blue-600',
  figma: 'text-orange-600',
  github: 'text-zinc-900',
  gitlab: 'text-orange-600',
};

// 加载模型提供商 SVG 图标
const modelIcons: Record<string, string> = {};
const modules = import.meta.glob('@/assets/svg/models/*.svg', { eager: true, import: 'default' });

for (const path in modules) {
  const fileName = path.split('/').pop()?.replace('.svg', '').toLowerCase();
  if (fileName) {
    modelIcons[fileName] = modules[path] as string;
  }
}

const providerIconAliases: Record<string, string[]> = {
  openai_compatible: ['openai'],
  aliyun_dashscope: ['qwen', 'alibabacloud'],
  baidu_qianfan: ['baiducloud', 'baidu'],
  google_search: ['google'],
};

export function getIcon(type: string, provider?: string) {
  // 如果是 model 类型且有 provider，尝试使用 SVG 图标
  if (type === 'model' && provider) {
    // 从 provider 中提取关键部分 (例如 "google/gemma" -> "google")
    const providerKey = provider.split('/')[0].toLowerCase();
    const candidates = [providerKey, ...(providerIconAliases[providerKey] || [])];
    for (const candidate of candidates) {
      if (modelIcons[candidate]) {
        return modelIcons[candidate];
      }
    }
  }
  return iconMap[type] || Boxes;
}

export function getIconBg(type: string) {
  return iconBgMap[type] || 'bg-gray-50';
}

export function getIconColor(type: string) {
  return iconColorMap[type] || 'text-gray-600';
}

// 判断是否是 SVG 图标
export function isSvgIcon(icon: any): icon is string {
  return typeof icon === 'string';
}
