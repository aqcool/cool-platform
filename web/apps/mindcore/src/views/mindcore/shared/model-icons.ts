import turboOcrIcon from "@/assets/images/models/turboocr.png";

const modelIcons: Record<string, string> = {
  turboocr: turboOcrIcon,
};
const iconModules = import.meta.glob("@/assets/svg/models/*.svg", {
  eager: true,
  import: "default",
});

for (const path in iconModules) {
  const iconKey = path.split("/").pop()?.replace(".svg", "").toLowerCase();
  if (iconKey) modelIcons[iconKey] = iconModules[path] as string;
}

const iconAliases: Record<string, string[]> = {
  aliyun_dashscope: ["bailian", "alibabacloud", "qwen"],
  baidu_qianfan: ["baiducloud", "baidu"],
  "black-forest-labs": ["flux"],
  "bytedance-seed": ["doubao"],
  "deepseek-ai": ["deepseek"],
  funaudiollm: ["qwen", "alibabacloud"],
  minimaxai: ["minimax"],
  moonshotai: ["moonshot"],
  openai_compatible: ["openai"],
  paddlepaddle: ["paddleocr", "baidu"],
  "stepfun-ai": ["stepfun"],
  tencent: ["hunyuan"],
  volcengine_ark: ["volcengine", "doubao"],
  "wan-ai": ["qwen", "alibabacloud"],
  xiaomi_mimo: ["xiaomi"],
  "zai-org": ["zai", "zhipu"],
};

const modelFamilyIconRules: Array<{ pattern: RegExp; icon: string }> = [
  { pattern: /paddleocr/, icon: "paddleocr" },
  { pattern: /deepseek/, icon: "deepseek" },
  { pattern: /(?:^|[/-])(qwen|qwq|qvq|wan2|wanx|cosyvoice|sensevoice)/, icon: "qwen" },
  { pattern: /(?:^|[/-])flux/, icon: "flux" },
  { pattern: /(?:^|[/-])bge-/, icon: "baai" },
  { pattern: /(?:^|[/-])(glm|cogview|cogvideo)/, icon: "zhipu" },
  { pattern: /(?:^|[/-])kimi/, icon: "moonshot" },
  { pattern: /minimax/, icon: "minimax" },
  { pattern: /(?:^|[/-])ernie/, icon: "baidu" },
  { pattern: /(?:^|[/-])(doubao|seed-|seedream)/, icon: "doubao" },
  { pattern: /hunyuan/, icon: "hunyuan" },
  { pattern: /(?:^|[/-])step[-_]?/, icon: "stepfun" },
  { pattern: /(?:^|[/-])mimo/, icon: "xiaomi" },
  { pattern: /(?:^|[/-])jina/, icon: "jina" },
  { pattern: /(?:^|[/-])(gemini|gemma)/, icon: "google" },
  { pattern: /(?:^|[/-])(gpt-|o1|o3|o4|whisper|dall-e)/, icon: "openai" },
];

const aggregatorProviderKeys = new Set(["openai_compatible", "siliconflow"]);
const darkBackgroundIconKeys = new Set(["openai"]);

function normalizeIconKey(value: string) {
  return value.trim().toLowerCase();
}

function iconCandidates(value: string) {
  const normalized = normalizeIconKey(value);
  if (!normalized) return [];
  return [normalized, ...(iconAliases[normalized] || [])];
}

function resolveIconKey(values: string[]) {
  for (const value of values) {
    for (const candidate of iconCandidates(value)) {
      if (modelIcons[candidate]) return candidate;
    }
  }
  return undefined;
}

function modelNamespaceCandidates(modelId: string) {
  return normalizeIconKey(modelId)
    .split("/")
    .map((segment) => segment.trim())
    .filter(Boolean);
}

function resolveModelIconKey(modelId: string, providerKey = "") {
  const normalizedModelId = normalizeIconKey(modelId);
  for (const rule of modelFamilyIconRules) {
    if (rule.pattern.test(normalizedModelId) && modelIcons[rule.icon]) {
      return rule.icon;
    }
  }
  const normalizedProviderKey = normalizeIconKey(providerKey);
  const candidates = modelNamespaceCandidates(modelId);
  if (normalizedProviderKey && !aggregatorProviderKeys.has(normalizedProviderKey)) {
    candidates.push(normalizedProviderKey);
  }
  return resolveIconKey(candidates);
}

export function getProviderIcon(providerKey: string, declaredIcon = "") {
  const iconKey = resolveIconKey([declaredIcon, providerKey]);
  return iconKey ? modelIcons[iconKey] : undefined;
}

export function getModelIcon(modelId: string, providerKey = "") {
  const iconKey = resolveModelIconKey(modelId, providerKey);
  return iconKey ? modelIcons[iconKey] : undefined;
}

export function usesDarkModelIconBackground(modelId: string, providerKey = "") {
  const iconKey = resolveModelIconKey(modelId, providerKey);
  return iconKey ? darkBackgroundIconKeys.has(iconKey) : false;
}

export function usesDarkProviderIconBackground(providerKey: string, declaredIcon = "") {
  const iconKey = resolveIconKey([declaredIcon, providerKey]);
  return iconKey ? darkBackgroundIconKeys.has(iconKey) : false;
}
