<template>
  <div class="space-y-5">
    <!-- 绑定引导阶段 -->
    <div
      v-if="backupCodes.length === 0"
      class="space-y-5 animate-in fade-in slide-in-from-right-4 duration-300"
    >
      <div class="space-y-1">
        <h3 class="text-base font-semibold tracking-tight text-foreground">绑定认证器应用</h3>
        <p class="text-xs leading-relaxed text-muted-foreground">
          管理员已开启安全验证，首次登录需完成绑定
        </p>
      </div>

      <!-- 横向扫码卡片 + 可折叠手动密钥 -->
      <div class="rounded-2xl border border-border/70 bg-muted/35 p-4">
        <div class="flex flex-col items-center gap-4 sm:flex-row sm:items-center">
          <div
            class="shrink-0 rounded-xl bg-white p-2.5 shadow-sm ring-1 ring-black/5"
          >
            <img
              v-if="qrCode"
              :src="`data:image/png;base64,${qrCode}`"
              alt="认证器绑定二维码"
              class="h-28 w-28 object-contain sm:h-32 sm:w-32"
            />
            <div
              v-else
              class="flex h-28 w-28 items-center justify-center text-xs text-slate-400 sm:h-32 sm:w-32"
            >
              加载中...
            </div>
          </div>

          <div class="min-w-0 flex-1 space-y-2 text-center sm:text-left">
            <div class="text-sm font-medium text-foreground">使用认证器扫描二维码</div>
            <p class="text-xs leading-relaxed text-muted-foreground">
              支持 Google Authenticator、Microsoft Authenticator、1Password 或 Apple 密码
            </p>
            <button
              v-if="secret"
              type="button"
              class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
              @click="showManualKey = !showManualKey"
            >
              <KeyRound class="h-3.5 w-3.5" />
              {{ showManualKey ? '收起手动密钥' : '无法扫码？手动输入密钥' }}
            </button>
          </div>
        </div>

        <div
          v-if="showManualKey && secret"
          class="mt-3 flex items-center justify-between gap-2 border-t border-border/60 pt-3"
        >
          <code
            class="min-w-0 flex-1 break-all font-mono text-[11px] leading-relaxed tracking-wider text-foreground/90 select-all"
          >
            {{ formattedSecret }}
          </code>
          <Button
            type="button"
            variant="secondary"
            size="sm"
            class="h-7 shrink-0 rounded-lg px-2.5 text-xs"
            @click="copySecret"
          >
            <Check v-if="copiedSecret" class="mr-1 h-3.5 w-3.5 text-emerald-600" />
            <Copy v-else class="mr-1 h-3.5 w-3.5" />
            {{ copiedSecret ? '已复制' : '复制' }}
          </Button>
        </div>
      </div>

      <!-- 3 + 3 动态码输入 -->
      <div class="space-y-2.5">
        <div class="flex items-center justify-between">
          <label class="text-xs font-medium text-muted-foreground">输入 6 位动态码</label>
          <span class="text-[11px] text-muted-foreground/80">每 30 秒自动更新</span>
        </div>

        <div ref="pinInputRef" class="flex justify-center">
          <PinInput
            v-model="codeModel"
            type="text"
            inputmode="numeric"
            placeholder="○"
            autocomplete="one-time-code"
            class="flex items-center gap-2.5"
            @complete="handlePinComplete"
          >
            <PinInputGroup>
              <PinInputSlot
                v-for="index in [0, 1, 2]"
                :key="index"
                :index="index"
                class="h-12 w-11 text-lg font-semibold tabular-nums"
              />
            </PinInputGroup>
            <PinInputSeparator class="text-muted-foreground/50" />
            <PinInputGroup>
              <PinInputSlot
                v-for="index in [3, 4, 5]"
                :key="index"
                :index="index"
                class="h-12 w-11 text-lg font-semibold tabular-nums"
              />
            </PinInputGroup>
          </PinInput>
        </div>
      </div>

      <Button
        class="h-12 w-full rounded-xl bg-primary text-[15px] font-semibold text-primary-foreground shadow-sm shadow-primary/25 transition-all duration-200 hover:bg-primary/90 hover:shadow-md hover:shadow-primary/30 active:scale-[0.98] active:shadow-none disabled:cursor-not-allowed disabled:opacity-50"
        :style="brandButtonStyle"
        :disabled="codeModel.length !== 6 || loading"
        @click="$emit('submit')"
      >
        <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
        {{ loading ? '验证中...' : '验证并完成绑定' }}
      </Button>
    </div>

    <!-- 绑定成功：一次性展示备用恢复码 -->
    <div
      v-else
      class="space-y-5 animate-in fade-in slide-in-from-right-4 duration-300"
    >
      <div class="space-y-1.5">
        <span
          class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-600 dark:text-emerald-400"
        >
          <Check class="h-3.5 w-3.5" />
          绑定成功
        </span>
        <h3 class="text-base font-semibold tracking-tight text-foreground">保存备用恢复码</h3>
        <p class="text-xs leading-relaxed text-muted-foreground">
          仅展示一次，丢失认证器时可用于恢复登录
        </p>
      </div>

      <div class="grid grid-cols-2 gap-2 rounded-2xl border border-border/70 bg-muted/35 p-3.5">
        <div
          v-for="(item, idx) in backupCodes"
          :key="item"
          class="flex items-center gap-2 rounded-lg border border-border/50 bg-background/85 px-3 py-2"
        >
          <span class="w-4 shrink-0 font-mono text-[10px] text-muted-foreground/70 tabular-nums">
            {{ String(idx + 1).padStart(2, '0') }}
          </span>
          <span class="font-mono text-sm font-medium tracking-wider text-foreground tabular-nums select-all">
            {{ item }}
          </span>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-2.5">
        <Button
          type="button"
          variant="outline"
          class="h-10 rounded-xl text-xs font-medium"
          :disabled="loading"
          @click="copyAllBackupCodes"
        >
          <Check v-if="copiedBackup" class="mr-1.5 h-3.5 w-3.5 text-emerald-600" />
          <Copy v-else class="mr-1.5 h-3.5 w-3.5" />
          {{ copiedBackup ? '已复制' : '复制全部' }}
        </Button>
        <Button
          type="button"
          variant="outline"
          class="h-10 rounded-xl text-xs font-medium"
          :disabled="loading"
          @click="downloadBackupCodes"
        >
          <Download class="mr-1.5 h-3.5 w-3.5" />
          下载备份
        </Button>
      </div>

      <Button
        class="h-12 w-full rounded-xl bg-primary text-[15px] font-semibold text-primary-foreground shadow-sm shadow-primary/25 transition-all duration-200 hover:bg-primary/90 hover:shadow-md hover:shadow-primary/30 active:scale-[0.98] active:shadow-none disabled:cursor-not-allowed disabled:opacity-50"
        :style="brandButtonStyle"
        :disabled="loading"
        @click="$emit('finish')"
      >
        <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
        {{ loading ? '正在进入...' : '我已保存，进入系统' }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue';
import { useClipboard } from '@vueuse/core';
import { Check, Copy, Download, KeyRound, Loader2 } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Button } from '@cool/ui/components/ui/button';
import {
  PinInput,
  PinInputGroup,
  PinInputSeparator,
  PinInputSlot,
} from '@cool/ui/components/ui/pin-input';

const props = defineProps<{
  loading: boolean;
  secret: string;
  qrCode: string;
  backupCodes: string[];
  brandButtonStyle?: Record<string, string>;
}>();

const emit = defineEmits<{
  (e: 'submit'): void;
  (e: 'finish'): void;
}>();

const codeModel = defineModel<string[]>('code', { required: true });

const { copy } = useClipboard();
const pinInputRef = ref<HTMLElement | null>(null);
const showManualKey = ref(false);
const copiedSecret = ref(false);
const copiedBackup = ref(false);

const formattedSecret = computed(() =>
  props.secret ? props.secret.replace(/(.{4})/g, '$1 ').trim() : ''
);

function handlePinComplete() {
  if (!props.loading && codeModel.value.length === 6) {
    emit('submit');
  }
}

async function copySecret() {
  if (!props.secret) return;
  await copy(props.secret);
  copiedSecret.value = true;
  toast.success('密钥已复制');
  setTimeout(() => {
    copiedSecret.value = false;
  }, 2000);
}

async function copyAllBackupCodes() {
  if (!props.backupCodes.length) return;
  await copy(props.backupCodes.join('\n'));
  copiedBackup.value = true;
  toast.success('备用恢复码已复制');
  setTimeout(() => {
    copiedBackup.value = false;
  }, 2000);
}

function downloadBackupCodes() {
  if (!props.backupCodes.length) return;
  const content = [
    'Cool Platform 备用恢复码（每个恢复码仅可使用一次）',
    `导出时间：${new Date().toLocaleString('zh-CN')}`,
    '',
    ...props.backupCodes.map((item, idx) => `${String(idx + 1).padStart(2, '0')}. ${item}`),
    '',
  ].join('\n');
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = 'cool-platform-recovery-codes.txt';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

onMounted(() => {
  void nextTick(() => {
    pinInputRef.value?.querySelector('input')?.focus();
  });
});
</script>
