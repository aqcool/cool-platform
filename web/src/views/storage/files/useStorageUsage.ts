import { ref } from 'vue'

export interface StorageUsageCardData {
  id: string
  name: string
  used: number
  total: number
  percent: number
  accentColor: string
  trackClass: string
  iconBgClass: string
  icon: 'cloud' | 'image' | 'document' | 'media'
}

const GB = 1024 ** 3

export function useStorageUsage() {
  const loading = ref(false)
  const cards = ref<StorageUsageCardData[]>([])

  async function loadUsage() {
    // 暂无真实存储配额统计接口，保持空态避免展示虚假数据
    cards.value = []
  }

  return { loading, cards, loadUsage }
}

export function formatStorageGb(bytes: number) {
  if (bytes <= 0) return '0 GB'
  const gb = bytes / GB
  return gb >= 10 ? `${Math.round(gb)} GB` : `${gb.toFixed(1)} GB`
}
