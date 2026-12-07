<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        variant="outline"
        role="combobox"
        :disabled="disabled"
        :class="[
          'group h-9 w-full justify-between font-normal',
          !modelValue && 'text-muted-foreground',
        ]"
      >
        <span v-if="modelValue" class="flex min-w-0 flex-1 items-center gap-1.5">
          <span class="truncate">{{ selectedLabel }}</span>
          <span v-if="selectedTel" class="shrink-0 rounded bg-muted px-1 py-0.5 text-[10px] font-mono text-muted-foreground">
            {{ selectedTel }}
          </span>
        </span>
        <span v-else>{{ placeholder }}</span>
        <span class="flex shrink-0 items-center gap-1">
          <X
            v-if="modelValue && !disabled"
            class="h-3.5 w-3.5 opacity-0 hover:text-destructive group-hover:opacity-50"
            @click.stop="clearSelection"
          />
          <ChevronsUpDown class="h-3.5 w-3.5 opacity-50" />
        </span>
      </Button>
    </PopoverTrigger>

    <PopoverContent
      class="w-[400px] p-0"
      align="start"
      :avoid-collisions="true"
    >
      <!-- 顶部面包屑 + 搜索 -->
      <div class="border-b">
        <!-- 当前选中路径 -->
        <div v-if="currentPath.length" class="flex items-center gap-1 px-3 py-2 text-xs text-muted-foreground">
          <template v-for="(node, i) in currentPath" :key="node.code">
            <Button
              variant="ghost"
              size="sm"
              class="h-auto px-1 py-0.5 text-xs"
              :class="i === currentPath.length - 1 ? 'font-medium text-foreground' : ''"
              @click="navigateTo(i)"
            >
              {{ node.name }}
            </Button>
            <ChevronRight v-if="i < currentPath.length - 1" class="h-3 w-3" />
          </template>
        </div>

        <!-- 搜索框 -->
        <div class="relative">
          <Search class="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="keyword"
            placeholder="搜索地区（支持省/市/区名称）"
            class="h-8 rounded-none border-0 border-t focus-visible:ring-0"
            @keydown.enter.prevent="selectFirstMatch"
          />
        </div>
      </div>

      <!-- 搜索结果（覆盖级联视图） -->
      <div v-if="keyword" class="max-h-[300px] overflow-y-auto p-1">
        <Button
          v-for="item in searchResults"
          :key="item.code"
          variant="ghost"
          size="sm"
          class="h-auto w-full justify-between rounded-sm px-2 py-1.5 text-left font-normal"
          :class="modelValue === item.code ? 'bg-accent' : ''"
          @click="selectMatch(item.code)"
        >
          <span class="flex items-center gap-1.5">
            <Check v-if="modelValue === item.code" class="h-3.5 w-3.5 text-primary" />
            <span>{{ item.label }}</span>
          </span>
          <span v-if="item.tel" class="font-mono text-[11px] text-muted-foreground">{{ item.tel }}</span>
        </Button>
        <div v-if="searchResults.length === 0" class="py-6 text-center text-sm text-muted-foreground">
          无匹配结果
        </div>
      </div>

      <!-- 级联视图 -->
      <div v-else class="flex max-h-[300px]">
        <!-- 省 -->
        <div class="flex-1 overflow-y-auto">
          <Button
            v-for="p in provinceList"
            :key="p.code"
            variant="ghost"
            size="sm"
            class="h-auto w-full justify-between rounded-none px-3 py-1.5 text-left font-normal"
            :class="currentProvince === p.code ? 'bg-accent font-medium text-foreground' : ''"
            @click="selectProvince(p.code)"
          >
            <span class="truncate">{{ p.name }}</span>
            <Check v-if="currentProvince === p.code" class="h-3.5 w-3.5 text-primary" />
          </Button>
        </div>

        <!-- 市 -->
        <div v-if="currentProvince && !isProvinceLevel" class="flex-1 overflow-y-auto border-l">
          <Button
            v-for="c in cityList"
            :key="c.code"
            variant="ghost"
            size="sm"
            class="h-auto w-full justify-between rounded-none px-3 py-1.5 text-left font-normal"
            :class="currentCity === c.code ? 'bg-accent font-medium text-foreground' : ''"
            @click="selectCity(c.code)"
          >
            <span class="flex min-w-0 flex-1 items-center justify-between gap-1.5">
              <span class="truncate">{{ c.name }}</span>
              <span v-if="getTelCode(c.code)" class="shrink-0 font-mono text-[10px] text-muted-foreground">
                {{ getTelCode(c.code) }}
              </span>
            </span>
            <Check v-if="currentCity === c.code" class="ml-1 h-3.5 w-3.5 shrink-0 text-primary" />
          </Button>
          <div v-if="cityList.length === 0" class="py-4 text-center text-xs text-muted-foreground">
            暂无数据
          </div>
        </div>

        <!-- 区 -->
        <div v-if="currentCity && isDistrictLevel" class="flex-1 overflow-y-auto border-l">
          <Button
            v-for="d in districtList"
            :key="d.code"
            variant="ghost"
            size="sm"
            class="h-auto w-full justify-between rounded-none px-3 py-1.5 text-left font-normal"
            :class="modelValue === d.code ? 'bg-accent font-medium text-foreground' : ''"
            @click="selectDistrict(d.code)"
          >
            <span class="truncate">{{ d.name }}</span>
            <Check v-if="modelValue === d.code" class="h-3.5 w-3.5 text-primary" />
          </Button>
          <div v-if="districtList.length === 0" class="py-4 text-center text-xs text-muted-foreground">
            暂无数据
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { Check, ChevronRight, ChevronsUpDown, Search, X } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { getTelCode } from './city-tel';
import {
  getProvinceList,
  getCityList,
  getDistrictList,
  parseRegion,
  type RegionLevel,
  type RegionNode,
} from '@/composables/useRegion';

interface Props {
  /** 行政区划代码（2/4/6 位） */
  modelValue?: string;
  /** 允许选择的最深层级 */
  level?: RegionLevel;
  /** 占位提示 */
  placeholder?: string;
  /** 禁用 */
  disabled?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: '',
  level: 'district',
  placeholder: '请选择地区',
  disabled: false,
});

const emit = defineEmits<{
  'update:modelValue': [code: string];
  change: [code: string, label: string];
}>();

const open = ref(false);
const keyword = ref('');
const currentProvince = ref('');
const currentCity = ref('');
const currentDistrict = ref('');

const isProvinceLevel = computed(() => props.level === 'province');
const isDistrictLevel = computed(() => props.level === 'district');

const provinceList = computed(() => getProvinceList());
const cityList = computed(() => getCityList(currentProvince.value));
const districtList = computed(() => getDistrictList(currentCity.value));

// 当前选中信息
const selectedInfo = computed(() => (props.modelValue ? parseRegion(props.modelValue) : null));
const selectedLabel = computed(() => selectedInfo.value?.label || '');
const selectedTel = computed(() => selectedInfo.value?.tel || '');

// 面包屑路径（基于当前面板内的临时选中状态）
const currentPath = computed(() => {
  const path: RegionNode[] = [];
  const provinces = getProvinceList();
  if (currentProvince.value) {
    const p = provinces.find((x) => x.code === currentProvince.value);
    if (p) path.push(p);
  }
  if (currentCity.value) {
    const c = cityList.value.find((x) => x.code === currentCity.value);
    if (c) path.push(c);
  } else if (currentProvince.value && cityList.value.length === 0) {
    // 直辖市省级即终端
  }
  if (currentDistrict.value) {
    const d = districtList.value.find((x) => x.code === currentDistrict.value);
    if (d) path.push(d);
  }
  return path;
});

// 搜索
interface SearchItem {
  code: string;
  label: string;
  tel: string;
}
const searchResults = computed<SearchItem[]>(() => {
  const kw = keyword.value.trim();
  if (!kw) return [];
  const results: SearchItem[] = [];
  const lower = kw.toLowerCase();

  // 搜省
  getProvinceList().forEach((p) => {
    if (p.name.includes(kw) || p.code.includes(lower)) {
      const info = parseRegion(p.code);
      results.push({ code: p.code, label: info.label, tel: info.tel });
    }
  });
  // 搜市（带省级前缀）
  getProvinceList().forEach((p) => {
    getCityList(p.code).forEach((c) => {
      if (c.name.includes(kw) || c.code.includes(lower)) {
        const info = parseRegion(c.code);
        results.push({ code: c.code, label: info.label, tel: info.tel });
      }
    });
  });
  // 搜区
  if (isDistrictLevel.value) {
    getProvinceList().forEach((p) => {
      getCityList(p.code).forEach((c) => {
        getDistrictList(c.code).forEach((d) => {
          if (d.name.includes(kw) || d.code.includes(lower)) {
            const info = parseRegion(d.code);
            results.push({ code: d.code, label: info.label, tel: info.tel });
          }
        });
      });
    });
  }
  // 限制 50 条，优先按名称精确匹配排序
  return results
    .toSorted((a, b) => {
      const aStart = a.label.startsWith(kw) ? 0 : 1;
      const bStart = b.label.startsWith(kw) ? 0 : 1;
      return aStart - bStart;
    })
    .slice(0, 50);
});

// 外部 modelValue 变化时同步面板状态
watch(
  () => props.modelValue,
  (code) => syncFromModel(code),
  { immediate: true },
);

// 弹窗打开时重置搜索
watch(open, (o) => {
  if (o) keyword.value = '';
});

function syncFromModel(code: string) {
  if (!code) {
    currentProvince.value = '';
    currentCity.value = '';
    currentDistrict.value = '';
    return;
  }
  const info = parseRegion(code);
  currentProvince.value = info.province?.code || '';
  currentCity.value = info.city?.code || '';
  currentDistrict.value = info.district?.code || '';
}

function emitValue(code: string) {
  if (!code) return;
  emit('update:modelValue', code);
  emit('change', code, parseRegion(code).label);
}

function selectProvince(code: string) {
  currentProvince.value = code;
  // 直辖市/省，若层级仅到省，或选中的省没有下级地市（如港澳），直接确认
  const cities = getCityList(code);
  if (isProvinceLevel.value || cities.length === 0) {
    currentCity.value = '';
    currentDistrict.value = '';
    emitValue(code);
    open.value = false;
    return;
  }
  // 自动选中第一个市（直辖市只有 1 个子节点，避免多余点击）
  if (cities.length === 1) {
    selectCity(cities[0].code);
  } else {
    currentCity.value = '';
    currentDistrict.value = '';
  }
}

function selectCity(code: string) {
  currentCity.value = code;
  currentDistrict.value = '';
  // 层级不到区，或该市无下级区县，直接确认
  if (!isDistrictLevel.value || getDistrictList(code).length === 0) {
    emitValue(code);
    open.value = false;
  }
}

function selectDistrict(code: string) {
  currentDistrict.value = code;
  emitValue(code);
  open.value = false;
}

function navigateTo(level: number) {
  // 面包屑点击：level 0=省，1=市
  if (level === 0) {
    currentCity.value = '';
    currentDistrict.value = '';
  } else if (level === 1) {
    currentDistrict.value = '';
  }
}

function selectFirstMatch() {
  if (searchResults.value.length > 0) {
    selectMatch(searchResults.value[0].code);
  }
}

function selectMatch(code: string) {
  const info = parseRegion(code);
  const lvl = parseRegion(code);
  // 仅在允许层级内才接受
  if (props.level === 'province' && info.city) return;
  if (props.level === 'city' && info.district) return;
  void lvl;
  emitValue(code);
  keyword.value = '';
  open.value = false;
}

function clearSelection() {
  currentProvince.value = '';
  currentCity.value = '';
  currentDistrict.value = '';
  emit('update:modelValue', '');
  emit('change', '', '');
  open.value = false;
}
</script>
