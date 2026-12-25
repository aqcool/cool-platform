<script setup lang="ts">
import { ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { exportLicenseFile, type ExportLicenseFileResponse, type License } from '@cool/api/license/v1';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';

const props = defineProps<{
  open: boolean;
  license: License | null;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
}>();

const loading = ref(false);
const selectedAlg = ref('base64+ed25519');
const fingerprint = ref('');
const result = ref<ExportLicenseFileResponse | null>(null);

async function doExport() {
  if (!props.license) return;
  loading.value = true;
  try {
    result.value = await exportLicenseFile(props.license.id, {
      cert_alg: selectedAlg.value,
      fingerprint: fingerprint.value.trim() || undefined,
    });
  } catch (err: any) {
    toast.error(err?.message || '导出离线证书失败');
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.open,
  (val) => {
    if (!val || !props.license) return;
    selectedAlg.value = props.license.cert_alg || 'base64+ed25519';
    fingerprint.value = props.license.fingerprint || '';
    void doExport();
  },
);

async function copyContent() {
  if (!result.value?.content) return;
  await navigator.clipboard.writeText(result.value.content);
  toast.success('已复制');
}

function downloadFile() {
  if (!result.value?.content) return;
  const blob = new Blob([result.value.content], { type: 'application/octet-stream' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  const baseName = (props.license?.name || props.license?.product_slug || 'license')
    .trim()
    .replace(/[\\/:*?"<>|\s]+/g, '-')
    .slice(0, 48);
  const fp = fingerprint.value.trim();
  const fpSuffix = fp ? `-${fp.slice(0, 8)}` : '';
  a.download = `${baseName || 'license'}${fpSuffix}.lic`;
  a.click();
  URL.revokeObjectURL(url);
  toast.success('已开始下载');
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-xl overflow-hidden">
      <DialogHeader class="min-w-0">
        <DialogTitle>离线证书</DialogTitle>
        <p v-if="license" class="truncate text-xs text-muted-foreground">
          {{ license.name || '未命名' }}
        </p>
      </DialogHeader>

      <div class="min-w-0 space-y-3 py-1">
        <div class="grid min-w-0 grid-cols-1 gap-3 sm:grid-cols-[minmax(0,1fr)_160px]">
          <div class="min-w-0 space-y-1.5">
            <Label class="text-xs text-muted-foreground">设备指纹（可选）</Label>
            <div class="flex min-w-0 gap-2">
              <Input
                v-model="fingerprint"
                class="h-8 min-w-0 flex-1 rounded-xl font-mono text-xs"
                placeholder="留空为通用证书，填写则绑定单台设备"
                @keyup.enter="doExport"
              />
              <Button size="sm" variant="outline" class="h-8 shrink-0 rounded-xl text-xs" @click="doExport">
                重新生成
              </Button>
            </div>
          </div>
          <div class="min-w-0 space-y-1.5">
            <Label class="text-xs text-muted-foreground">证书格式</Label>
            <Select v-model="selectedAlg" @update:model-value="doExport">
              <SelectTrigger class="h-8 w-full rounded-xl text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="base64+ed25519">标准离线证书</SelectItem>
                <SelectItem value="aes-256-gcm+ed25519">加密离线证书</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <pre
          class="max-h-64 w-full overflow-auto rounded-xl border border-border bg-muted/40 p-3.5 text-xs font-mono leading-relaxed whitespace-pre-wrap break-all"
        >{{ loading ? '正在生成证书...' : result?.content || '' }}</pre>
      </div>

      <DialogFooter>
        <Button variant="outline" :disabled="!result?.content" @click="copyContent">复制</Button>
        <Button :disabled="!result?.content" @click="downloadFile">下载 .lic</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
