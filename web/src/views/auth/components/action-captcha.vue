<template>
  <div v-if="show" class="mt-2">
    <component
      v-if="!isTraditional"
      :is="compTag"
      :config="config"
      :data="data"
      :events="events"
      ref="captchaRef"
    />

    <!-- 传统验证码 UI -->
    <div v-else class="p-4 w-full flex flex-col gap-4">
      <div class="flex justify-between items-center">
        <span class="text-gray-700 font-medium">安全验证</span>
        <Button
          variant="ghost"
          size="icon"
          class="h-8 w-8 text-gray-400 hover:text-gray-600"
          @click="show = false"
        >
          <X class="h-5 w-5" />
        </Button>
      </div>

      <div class="relative group">
        <div
          class="flex justify-center items-center bg-gray-50 rounded-md border border-gray-200 h-[100px] cursor-pointer overflow-hidden"
          @click="handleRefresh"
        >
          <img
            v-if="data.image"
            :src="data.image"
            class="block w-full h-full object-contain p-2 transition-transform duration-300 group-hover:scale-105"
          />
          <div v-else class="flex flex-col items-center gap-2 text-gray-400">
            <Spinner class="h-4 w-4" />
            <span class="text-xs">加载验证码...</span>
          </div>
        </div>

        <!-- 刷新提示遮罩 -->
        <div
          class="absolute inset-0 bg-black/5 rounded-md flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer pointer-events-none"
        >
          <div class="bg-black/60 text-white text-xs px-2 py-1 rounded shadow-sm backdrop-blur-sm">
            点击刷新
          </div>
        </div>
      </div>

      <div class="flex gap-2">
        <div class="relative flex-1">
          <Key class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            v-model="inputValue"
            placeholder="请输入图中字符"
            class="pl-9"
            @keyup.enter="handleTraditionalConfirm"
          />
        </div>
        <Button
          type="button"
          :disabled="!inputValue"
          class="px-6"
          @click="handleTraditionalConfirm"
        >
          验证
        </Button>
      </div>
    </div>
  </div>
  <div class="mt-2 text-muted-foreground text-sm flex items-center gap-1" v-if="verified">
    <CheckCircle2 class="h-4 w-4 text-green-500" />
    <span>验证通过</span>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, watch, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import { GetActionCaptcha, VerifyActionCaptcha } from '@/api/core/v1/site';
import { X, Key, CheckCircle2 } from 'lucide-vue-next';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

interface Props {
  type?:
    | 'click'
    | 'chap_click'
    | 'slide'
    | 'slide_region'
    | 'rotate'
    | 'digit'
    | 'string'
    | 'math'
    | 'chinese';
  enabled?: boolean;
  prefetch?: {
    key?: string;
    data?: {
      image?: string;
      thumb?: string;
      x?: number;
      y?: number;
      width?: number;
      height?: number;
      angle?: number;
      thumbSize?: number;
    };
  };
}
const props = withDefaults(defineProps<Props>(), {
  type: 'slide',
  enabled: true,
  prefetch: undefined,
});

const emit = defineEmits<{
  (
    e: 'pass',
    payload: {
      captchaType: string;
      captchaKey: string;
      captchaValue: string | number;
    }
  ): void;
  (e: 'click-refresh'): void;
}>();

const captchaRef = ref<any>(null);
const show = ref(false);
const verified = ref(false);
const key = ref<string>('');
const inputValue = ref('');
const isTraditional = computed(() => {
  return ['digit', 'string', 'math', 'chinese'].includes(props.type || '');
});
const compTag = computed(() => {
  switch (props.type) {
    case 'click':
    case 'chap_click':
      return 'gocaptcha-click';
    case 'slide':
      return 'gocaptcha-slide';
    case 'slide_region':
      return 'gocaptcha-slide-region';
    case 'rotate':
      return 'gocaptcha-rotate';
    default:
      return 'gocaptcha-slide';
  }
});

const config = computed(() => {
  return {
    width: 300,
    height: 220,
    showTheme: false,
    title: '请完成行为验证码',
  };
});

const data = ref<any>({});

// 行为验证码事件集合
const events = computed(() => {
  if (props.type === 'click' || props.type === 'chap_click') {
    return {
      refresh: handleRefresh,
      confirm: ((dots: Array<{ x: number; y: number }>, reset: () => void) => {
        return handleConfirmClick(dots, reset);
      }) as any,
      close: () => {
        show.value = false;
      },
    };
  }
  if (props.type === 'slide' || props.type === 'slide_region') {
    return {
      refresh: handleRefresh,
      confirm: ((point: { x: number; y: number }, reset: () => void) => {
        return handleConfirmSlide(point, reset);
      }) as any,
      close: () => {
        show.value = false;
      },
    };
  }
  return {
    refresh: handleRefresh,
    confirm: ((angle: number, reset: () => void) => {
      return handleConfirmRotate(angle, reset);
    }) as any,
    close: () => {
      show.value = false;
    },
  };
});

/** 打开行为验证码 */
function openCaptcha() {
  if (!props.enabled) {
    return;
  }
  show.value = true;
  verified.value = false;
  if (!key.value && props.prefetch?.key) {
    key.value = String(props.prefetch.key || '');
    inputValue.value = '';
    const d = props.prefetch?.data || {};
    data.value = {
      image: d.image,
      thumb: d.thumb,
      thumbX: d.x,
      thumbY: d.y,
      thumbWidth: d.width,
      thumbHeight: d.height,
      angle: d.angle,
      thumbSize: d.thumbSize,
    };
    captchaRef.value?.reset?.();
    return;
  }
  fetchCaptcha();
}

/** 预加载行为验证码 */
async function preloadCaptcha() {
  if (!props.enabled) {
    return;
  }
  try {
    const resp = await GetActionCaptcha({ type: props.type });
    key.value = resp.captcha_key;
    inputValue.value = '';
    data.value = {
      image: resp.captcha_image,
      thumb: resp.thumb,
      thumbX: resp.x,
      thumbY: resp.y,
      thumbWidth: resp.width,
      thumbHeight: resp.height,
      angle: resp.angle,
      thumbSize: resp.thumb_size,
    };
  } catch {
    // 预加载失败无需提示
  }
}
defineExpose({ openCaptcha, preloadCaptcha, fetchCaptcha });

/** 用户点击刷新按钮触发 */
function handleRefresh() {
  emit('click-refresh');
}

/** 刷新/获取行为验证码 */
async function fetchCaptcha() {
  inputValue.value = '';
  try {
    const resp = await GetActionCaptcha({ type: props.type });
    key.value = resp.captcha_key;
    data.value = {
      image: resp.captcha_image,
      thumb: resp.thumb,
      thumbX: resp.x,
      thumbY: resp.y,
      thumbWidth: resp.width,
      thumbHeight: resp.height,
      angle: resp.angle,
      thumbSize: resp.thumb_size,
    };
    captchaRef.value?.reset?.();
  } catch {
    toast.error('获取行为验证码失败');
  }
}

/** 传统验证码确认回调 */
function handleTraditionalConfirm() {
  if (!inputValue.value) {
    toast.warning('请输入验证码');
    return;
  }
  verified.value = true;
  emit('pass', {
    captchaType: String(props.type || ''),
    captchaKey: key.value,
    captchaValue: inputValue.value,
  });
  show.value = false;
}

/** 点选验证码确认回调 */
function handleConfirmClick(dots: Array<{ x: number; y: number }>, reset: () => void): boolean {
  const val = dots.map((d) => `${d.x},${d.y}`).join(',');
  verifyClick(val, reset).then((pass) => {
    if (pass) {
      captchaRef.value?.close?.();
    }
  });
  return false;
}

/** 滑动验证码确认回调 */
function handleConfirmSlide(point: { x: number; y: number }, reset: () => void): boolean {
  const val = `${point.x},${point.y}`;
  verifySlide(val, reset).then((pass) => {
    if (pass) {
      captchaRef.value?.close?.();
    }
  });
  return false;
}

/** 旋转验证码确认回调 */
function handleConfirmRotate(angle: number, reset: () => void): boolean {
  verifyRotate(angle, reset).then((pass) => {
    if (pass) {
      captchaRef.value?.close?.();
    }
  });
  return false;
}

/** 调用后端进行点选校验 */
async function verifyClick(val: string, reset: () => void): Promise<boolean> {
  const { success } = await VerifyActionCaptcha({
    type: props.type,
    key: key.value,
    value: val,
  });
  if (success) {
    verified.value = true;
    emit('pass', {
      captchaType: props.type,
      captchaKey: key.value,
      captchaValue: val,
    });
    show.value = false;
    return true;
  }
  toast.error('点选校验失败，请重试');
  reset();
  return false;
}

/** 调用后端进行滑动校验 */
async function verifySlide(val: string, reset: () => void): Promise<boolean> {
  const { success } = await VerifyActionCaptcha({
    type: props.type,
    key: key.value,
    value: val,
  });
  if (success) {
    verified.value = true;
    emit('pass', {
      captchaType: props.type,
      captchaKey: key.value,
      captchaValue: val,
    });
    show.value = false;
    return true;
  }
  toast.error('滑动校验失败，请重试');
  reset();
  return false;
}

/** 调用后端进行旋转校验 */
async function verifyRotate(val: number, reset: () => void): Promise<boolean> {
  const { success } = await VerifyActionCaptcha({
    type: props.type,
    key: key.value,
    value: val,
  });
  if (success) {
    verified.value = true;
    emit('pass', {
      captchaType: props.type,
      captchaKey: key.value,
      captchaValue: val,
    });
    show.value = false;
    return true;
  }
  toast.error('旋转校验失败，请重试');
  reset();
  return false;
}

watch(
  () => props.type,
  () => {
    if (show.value) {
      fetchCaptcha();
    }
  }
);

onMounted(() => {});
</script>
