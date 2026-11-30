<template>
  <div class="space-y-4">
    <Tabs v-model="activeTab" class="w-full">
      <TabsList>
        <TabsTrigger value="time">
          时间限制
          <Badge v-if="hasTimePolicy" variant="secondary" class="ml-2">已启用</Badge>
        </TabsTrigger>
        <TabsTrigger value="ip">
          IP 限制
          <Badge v-if="hasIPPolicy" variant="secondary" class="ml-2">已启用</Badge>
        </TabsTrigger>
        <TabsTrigger value="region">
          地域限制
          <Badge v-if="hasRegionPolicy" variant="secondary" class="ml-2">已启用</Badge>
        </TabsTrigger>
      </TabsList>

      <!-- 时间限制面板 -->
      <TabsContent value="time" class="space-y-4">
        <Card>
          <CardHeader>
            <div class="flex items-center justify-between">
              <CardTitle>时间限制</CardTitle>
              <Switch v-model:checked="timeEnabled" />
            </div>
            <CardDescription> 设置角色生效的时间范围和周期调度 </CardDescription>
          </CardHeader>
          <CardContent v-if="timeEnabled" class="space-y-4">
            <!-- 固定时间范围 -->
            <div class="grid grid-cols-2 gap-4">
              <Field>
                <FieldLabel>生效时间</FieldLabel>
                <Popover>
                  <PopoverTrigger as-child>
                    <Button variant="outline" class="w-full justify-start font-normal">
                      <CalendarIcon data-icon="inline-start" class="text-muted-foreground" />
                      {{
                        timePolicy.valid_from ? formatDateTime(timePolicy.valid_from) : '选择日期'
                      }}
                    </Button>
                  </PopoverTrigger>
                  <PopoverContent class="w-auto p-0">
                    <Calendar v-model="validFromDate" @update:model-value="onValidFromSelect" />
                  </PopoverContent>
                </Popover>
              </Field>
              <Field>
                <FieldLabel>失效时间</FieldLabel>
                <Popover>
                  <PopoverTrigger as-child>
                    <Button variant="outline" class="w-full justify-start font-normal">
                      <CalendarIcon data-icon="inline-start" class="text-muted-foreground" />
                      {{
                        timePolicy.valid_until ? formatDateTime(timePolicy.valid_until) : '选择日期'
                      }}
                    </Button>
                  </PopoverTrigger>
                  <PopoverContent class="w-auto p-0">
                    <Calendar v-model="validUntilDate" @update:model-value="onValidUntilSelect" />
                  </PopoverContent>
                </Popover>
              </Field>
            </div>

            <!-- 周期调度 -->
            <Separator />
            <div class="space-y-2">
              <FieldLabel>周期调度</FieldLabel>
              <div class="text-sm text-muted-foreground mb-2">
                设置每周允许访问的时间段（如周一至周五 09:00-18:00）
              </div>
              <div class="space-y-2">
                <div
                  v-for="(slot, index) in timePolicy.weekly_schedule"
                  :key="index"
                  class="flex items-center gap-2"
                >
                  <Select v-model="slot.day_of_week" class="w-32">
                    <SelectTrigger>
                      <SelectValue placeholder="选择星期" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem :value="1">周一</SelectItem>
                      <SelectItem :value="2">周二</SelectItem>
                      <SelectItem :value="3">周三</SelectItem>
                      <SelectItem :value="4">周四</SelectItem>
                      <SelectItem :value="5">周五</SelectItem>
                      <SelectItem :value="6">周六</SelectItem>
                      <SelectItem :value="7">周日</SelectItem>
                    </SelectContent>
                  </Select>
                  <Input v-model="slot.start_time" type="time" class="w-24" placeholder="09:00" />
                  <Input v-model="slot.end_time" type="time" class="w-24" placeholder="18:00" />
                  <Button variant="ghost" size="sm" @click="removeWeeklySlot(index)">
                    <Trash2Icon data-icon="inline-start" class="text-muted-foreground" />
                  </Button>
                </div>
                <Button variant="outline" size="sm" @click="addWeeklySlot">
                  <PlusIcon data-icon="inline-start" />
                  添加时段
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </TabsContent>

      <!-- IP 限制面板 -->
      <TabsContent value="ip" class="space-y-4">
        <Card>
          <CardHeader>
            <div class="flex items-center justify-between">
              <CardTitle>IP 限制</CardTitle>
              <Switch v-model:checked="ipEnabled" />
            </div>
            <CardDescription> 设置 IP 白名单或黑名单（CIDR 格式） </CardDescription>
          </CardHeader>
          <CardContent v-if="ipEnabled" class="space-y-4">
            <RadioGroup v-model="ipPolicy.mode" class="flex gap-4">
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="1" id="ip-whitelist" />
                <Label for="ip-whitelist" class="cursor-pointer">白名单</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="2" id="ip-blacklist" />
                <Label for="ip-blacklist" class="cursor-pointer">黑名单</Label>
              </div>
            </RadioGroup>

            <div class="space-y-2">
              <FieldLabel>CIDR 地址列表</FieldLabel>
              <div class="text-sm text-muted-foreground mb-2">
                输入 CIDR 格式的 IP 地址段，如 192.168.1.0/24
              </div>
              <Textarea
                v-model="ipCidrsText"
                placeholder="192.168.1.0/24&#10;10.0.0.0/8&#10;172.16.0.0/12"
                class="min-h-20"
              />
            </div>
          </CardContent>
        </Card>
      </TabsContent>

      <!-- 地域限制面板 -->
      <TabsContent value="region" class="space-y-4">
        <Card>
          <CardHeader>
            <div class="flex items-center justify-between">
              <CardTitle>地域限制</CardTitle>
              <Switch v-model:checked="regionEnabled" />
            </div>
            <CardDescription> 设置国家白名单或黑名单（ISO 国家码） </CardDescription>
          </CardHeader>
          <CardContent v-if="regionEnabled" class="space-y-4">
            <RadioGroup v-model="regionPolicy.mode" class="flex gap-4">
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="1" id="region-whitelist" />
                <Label for="region-whitelist" class="cursor-pointer">白名单</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="2" id="region-blacklist" />
                <Label for="region-blacklist" class="cursor-pointer">黑名单</Label>
              </div>
            </RadioGroup>

            <div class="space-y-2">
              <FieldLabel>国家选择</FieldLabel>
              <Combobox v-model="selectedCountries" multiple>
                <ComboboxAnchor>
                  <ComboboxTrigger class="w-full">
                    <ComboboxInput placeholder="选择国家..." />
                  </ComboboxTrigger>
                </ComboboxAnchor>
                <ComboboxList>
                  <ComboboxEmpty>未找到国家</ComboboxEmpty>
                  <ComboboxItem
                    v-for="country in countries"
                    :key="country.code"
                    :value="country.code"
                  >
                    {{ country.name }}
                  </ComboboxItem>
                </ComboboxList>
              </Combobox>
            </div>
          </CardContent>
        </Card>
      </TabsContent>
    </Tabs>

    <!-- 策略预览 -->
    <Separator />
    <div class="bg-muted/50 rounded-lg p-3 text-sm">
      <div class="font-medium mb-2">当前策略</div>
      <div class="text-muted-foreground">{{ policyDescription }}</div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, shallowRef, computed, watch } from 'vue';
import { format } from 'date-fns';
import { zhCN } from 'date-fns/locale';
import { parseDate, getLocalTimeZone, type DateValue } from '@internationalized/date';
import type { AccessPolicy, TimePolicy, IPPolicy, RegionPolicy } from '@/api/types/core/v1/role';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card';
import { Switch } from '@/components/ui/switch';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Combobox,
  ComboboxAnchor,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
  ComboboxTrigger,
} from '@/components/ui/combobox';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Calendar } from '@/components/ui/calendar';
import { Field, FieldLabel } from '@/components/ui/field';
import { CalendarIcon, PlusIcon, Trash2Icon } from 'lucide-vue-next';

const props = defineProps<{
  modelValue?: AccessPolicy | null;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: AccessPolicy | null): void;
}>();

// Tab 状态
const activeTab = ref('time');

// 时间策略状态
const timeEnabled = ref(false);
const timePolicy = ref<TimePolicy>({
  valid_from: undefined,
  valid_until: undefined,
  weekly_schedule: [],
});
const validFromDate = shallowRef<DateValue | undefined>(undefined);
const validUntilDate = shallowRef<DateValue | undefined>(undefined);

// IP 策略状态
const ipEnabled = ref(false);
const ipPolicy = ref<IPPolicy>({
  mode: 1,
  cidrs: [],
});
const ipCidrsText = ref('');

// 地域策略状态
const regionEnabled = ref(false);
const regionPolicy = ref<RegionPolicy>({
  mode: 1,
  country_codes: [],
});
const selectedCountries = ref<string[]>([]);

// 国家列表（常用国家）
const countries = [
  { code: 'CN', name: '中国' },
  { code: 'US', name: '美国' },
  { code: 'JP', name: '日本' },
  { code: 'KR', name: '韩国' },
  { code: 'GB', name: '英国' },
  { code: 'DE', name: '德国' },
  { code: 'FR', name: '法国' },
  { code: 'AU', name: '澳大利亚' },
  { code: 'CA', name: '加拿大' },
  { code: 'RU', name: '俄罗斯' },
  { code: 'IN', name: '印度' },
  { code: 'BR', name: '巴西' },
  { code: 'IT', name: '意大利' },
  { code: 'ES', name: '西班牙' },
  { code: 'SG', name: '新加坡' },
  { code: 'HK', name: '香港' },
  { code: 'TW', name: '台湾' },
];

// 计算属性：是否启用了各个策略
const hasTimePolicy = computed(
  () =>
    timeEnabled.value &&
    (timePolicy.value.valid_from ||
      timePolicy.value.valid_until ||
      (timePolicy.value.weekly_schedule && timePolicy.value.weekly_schedule.length > 0))
);

const hasIPPolicy = computed(() => ipEnabled.value && ipPolicy.value.cidrs.length > 0);

const hasRegionPolicy = computed(
  () => regionEnabled.value && regionPolicy.value.country_codes.length > 0
);

// 策略描述文本
const policyDescription = computed(() => {
  const parts: string[] = [];

  if (hasTimePolicy.value) {
    const timeParts: string[] = [];
    if (timePolicy.value.valid_from || timePolicy.value.valid_until) {
      const from = timePolicy.value.valid_from
        ? formatDateTime(timePolicy.value.valid_from)
        : '不限';
      const until = timePolicy.value.valid_until
        ? formatDateTime(timePolicy.value.valid_until)
        : '不限';
      timeParts.push(`生效时间: ${from} 至 ${until}`);
    }
    if (timePolicy.value.weekly_schedule && timePolicy.value.weekly_schedule.length > 0) {
      const slots = timePolicy.value.weekly_schedule
        .map((s) => `${getDayName(s.day_of_week)} ${s.start_time}-${s.end_time}`)
        .join(', ');
      timeParts.push(`周期: ${slots}`);
    }
    parts.push(`时间限制: ${timeParts.join('; ')}`);
  }

  if (hasIPPolicy.value) {
    const mode = ipPolicy.value.mode === 1 ? '白名单' : '黑名单';
    parts.push(`IP ${mode}: ${ipPolicy.value.cidrs.join(', ')}`);
  }

  if (hasRegionPolicy.value) {
    const mode = regionPolicy.value.mode === 1 ? '白名单' : '黑名单';
    const names = regionPolicy.value.country_codes
      .map((code) => countries.find((c) => c.code === code)?.name || code)
      .join(', ');
    parts.push(`地域 ${mode}: ${names}`);
  }

  return parts.length > 0 ? parts.join('\n') : '无访问限制';
});

// 格式化日期时间
function formatDateTime(dateStr: string | undefined): string {
  if (!dateStr) return '';
  try {
    const date = new Date(dateStr);
    return format(date, 'yyyy-MM-dd HH:mm', { locale: zhCN });
  } catch {
    return dateStr;
  }
}

// 获取星期名称
function getDayName(dayOfWeek: number): string {
  const days = ['', '周一', '周二', '周三', '周四', '周五', '周六', '周日'];
  return days[dayOfWeek] || '';
}

// 日期选择回调
function onValidFromSelect(date: DateValue | undefined) {
  if (date) {
    timePolicy.value.valid_from = date.toDate(getLocalTimeZone()).toISOString();
    validFromDate.value = date;
  }
}

function onValidUntilSelect(date: DateValue | undefined) {
  if (date) {
    timePolicy.value.valid_until = date.toDate(getLocalTimeZone()).toISOString();
    validUntilDate.value = date;
  }
}

// 周期调度操作
function addWeeklySlot() {
  if (!timePolicy.value.weekly_schedule) {
    timePolicy.value.weekly_schedule = [];
  }
  timePolicy.value.weekly_schedule.push({
    day_of_week: 1,
    start_time: '09:00',
    end_time: '18:00',
  });
}

function removeWeeklySlot(index: number) {
  if (timePolicy.value.weekly_schedule) {
    timePolicy.value.weekly_schedule.splice(index, 1);
  }
}

// 监听 IP CIDR 文本变化
watch(ipCidrsText, (text) => {
  ipPolicy.value.cidrs = text
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0);
});

// 监听国家选择变化
watch(selectedCountries, (codes) => {
  regionPolicy.value.country_codes = codes;
});

// 监听策略变化，更新 modelValue
watch(
  [timeEnabled, timePolicy, ipEnabled, ipPolicy, regionEnabled, regionPolicy],
  () => {
    const policy: AccessPolicy | null = {
      time: timeEnabled.value ? timePolicy.value : undefined,
      ip: ipEnabled.value ? ipPolicy.value : undefined,
      region: regionEnabled.value ? regionPolicy.value : undefined,
    };

    // 如果所有策略都未启用，返回 null
    if (!policy.time && !policy.ip && !policy.region) {
      emit('update:modelValue', null);
    } else {
      emit('update:modelValue', policy);
    }
  },
  { deep: true }
);

// 初始化：从 props 加载策略
watch(
  () => props.modelValue,
  (policy) => {
    if (policy) {
      if (policy.time) {
        timeEnabled.value = true;
        timePolicy.value = policy.time;
        if (policy.time.valid_from) {
          validFromDate.value = parseDate(policy.time.valid_from.slice(0, 10));
        }
        if (policy.time.valid_until) {
          validUntilDate.value = parseDate(policy.time.valid_until.slice(0, 10));
        }
      }
      if (policy.ip) {
        ipEnabled.value = true;
        ipPolicy.value = policy.ip;
        ipCidrsText.value = policy.ip.cidrs.join('\n');
      }
      if (policy.region) {
        regionEnabled.value = true;
        regionPolicy.value = policy.region;
        selectedCountries.value = policy.region.country_codes;
      }
    }
  },
  { immediate: true }
);
</script>
