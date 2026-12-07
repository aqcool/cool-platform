import type {
  CapabilityBillingMetric,
  CapabilityBillingRate,
  DiscoveredCapability,
} from "@cool/api/mindcore/v1/integration";

const unitLabels: Record<CapabilityBillingMetric, string> = {
  CAPABILITY_BILLING_METRIC_REQUEST: "次",
  CAPABILITY_BILLING_METRIC_INPUT_TOKENS: "tokens",
  CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS: "tokens",
  CAPABILITY_BILLING_METRIC_IMAGE: "张",
  CAPABILITY_BILLING_METRIC_VIDEO: "个视频",
  CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS: "音频时长",
  CAPABILITY_BILLING_METRIC_CHARACTER: "字符",
  CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE: "页",
};

function metricPrefix(metric: CapabilityBillingMetric) {
  if (metric === "CAPABILITY_BILLING_METRIC_INPUT_TOKENS") return "输入";
  if (metric === "CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS") return "输出";
  return "";
}

function formatPrice(price: number) {
  if (price === 0) return "免费";
  return `¥${Number(price.toFixed(4))}`;
}

function formatQuantity(rate: CapabilityBillingRate) {
  if (
    (rate.metric === "CAPABILITY_BILLING_METRIC_INPUT_TOKENS" ||
      rate.metric === "CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS") &&
    rate.unit_quantity === 1_000_000
  ) {
    return "百万 tokens";
  }
  if (
    rate.metric === "CAPABILITY_BILLING_METRIC_CHARACTER" &&
    rate.unit_quantity === 1_000
  ) {
    return "千字符";
  }
  if (
    rate.metric === "CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS" &&
    rate.unit_quantity % 60_000 === 0
  ) {
    const minutes = rate.unit_quantity / 60_000;
    return minutes === 1 ? "分钟" : `${minutes} 分钟`;
  }
  if (
    rate.metric === "CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS" &&
    rate.unit_quantity % 1_000 === 0
  ) {
    const seconds = rate.unit_quantity / 1_000;
    return seconds === 1 ? "秒" : `${seconds} 秒`;
  }
  const unit = unitLabels[rate.metric];
  return rate.unit_quantity === 1 ? unit : `${rate.unit_quantity} ${unit}`;
}

export function visibleBillingRates(item: DiscoveredCapability) {
  return (item.billing_rates || []).filter(
    (rate) => rate.price === undefined || rate.price === null || rate.currency === "CNY"
  );
}

export function hasBillingDeclaration(item: DiscoveredCapability) {
  return visibleBillingRates(item).length > 0;
}

export function formatBillingDeclaration(item: DiscoveredCapability) {
  const rates = visibleBillingRates(item);
  if (!rates.length) return "";
  const pricedRates = rates.filter((rate) => rate.price !== undefined && rate.price !== null);
  if (pricedRates.length === rates.length && pricedRates.every((rate) => rate.price === 0)) {
    return "免费";
  }
  return rates
    .map((rate) => {
      const prefix = metricPrefix(rate.metric);
      const quantity = formatQuantity(rate);
      if (rate.price === undefined || rate.price === null) {
        return `${prefix}按${quantity}计费`;
      }
      return `${prefix}${formatPrice(rate.price)}/${quantity}`;
    })
    .join(" · ");
}
