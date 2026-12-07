<script setup lang="ts">
import { ref, computed } from 'vue';
import {
  Plus,
  Trash2,
  ChevronDown,
  ChevronRight,
} from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Label } from '@cool/ui/components/ui/label';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@cool/ui/components/ui/collapsible';

export interface ParamNode {
  id: string;
  name: string;
  description: string;
  type: 'string' | 'integer' | 'number' | 'boolean' | 'object' | 'array';
  location: 'path' | 'query' | 'body' | 'header';
  is_required: boolean;
  sub_parameters: ParamNode[];
}

const props = defineProps<{
  param: ParamNode;
  depth?: number;
}>();

const emit = defineEmits<{
  (e: 'update'): void;
  (e: 'remove'): void;
}>();

const open = ref(true);
const depth = computed(() => props.depth || 0);
const indentClass = computed(() => {
  if (depth.value === 0) return '';
  return 'pl-4 border-l-2 border-border';
});
const canHaveSub = computed(() => {
  const t = props.param.type;
  return t === 'object' || t === 'array';
});

function update() {
  emit('update');
}

function addSub() {
  if (!props.param.sub_parameters) props.param.sub_parameters = [];
  props.param.sub_parameters.push({
    id: `param_${Date.now()}_${Math.random().toString(36).slice(2)}`,
    name: '',
    description: '',
    type: 'string',
    location: props.param.location || 'query',
    is_required: false,
    sub_parameters: [],
  });
  open.value = true;
  update();
}

function removeSub(idx: number) {
  props.param.sub_parameters.splice(idx, 1);
  update();
}
</script>

<template>
  <Collapsible v-model:open="open">
    <!-- header -->
    <div class="flex items-center gap-2 px-3 py-2 bg-muted/20">
      <CollapsibleTrigger
        v-if="canHaveSub"
        class="flex items-center justify-center h-5 w-5 shrink-0 rounded hover:bg-muted"
      >
        <ChevronDown v-if="open" class="h-3.5 w-3.5 text-muted-foreground" />
        <ChevronRight v-else class="h-3.5 w-3.5 text-muted-foreground" />
      </CollapsibleTrigger>
      <div v-else class="h-5 w-5 shrink-0" />
      <span class="text-xs font-medium text-muted-foreground w-16 shrink-0">
        {{ depth > 0 ? '子参数' : '参数' }}
      </span>
      <div class="flex-1 min-w-0" />
      <Button
        variant="ghost"
        size="icon-sm"
        class="h-6 w-6 shrink-0 text-muted-foreground hover:text-destructive"
        @click="$emit('remove')"
      >
        <Trash2 class="h-3.5 w-3.5" />
      </Button>
    </div>

    <CollapsibleContent>
      <div class="space-y-3 px-3 py-3">
        <!-- name -->
        <div class="space-y-1">
          <Label class="text-xs">名称</Label>
          <Input
            v-model="param.name"
            placeholder="参数名称"
            class="h-8 text-sm"
            @update:model-value="update"
          />
        </div>

        <!-- description -->
        <div class="space-y-1">
          <Label class="text-xs">描述</Label>
          <Textarea
            v-model="param.description"
            placeholder="参数描述"
            class="min-h-[50px] text-sm"
            rows="2"
            @update:model-value="update"
          />
        </div>

        <!-- type & location -->
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <Label class="text-xs">类型</Label>
            <Select v-model="param.type" @update:model-value="update">
              <SelectTrigger class="h-8 text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="string">String</SelectItem>
                <SelectItem value="integer">Integer</SelectItem>
                <SelectItem value="number">Number</SelectItem>
                <SelectItem value="boolean">Bool</SelectItem>
                <SelectItem value="object">Object</SelectItem>
                <SelectItem value="array">Array</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="space-y-1">
            <Label class="text-xs">位置</Label>
            <Select v-model="param.location" @update:model-value="update">
              <SelectTrigger class="h-8 text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="path">Path</SelectItem>
                <SelectItem value="query">Query</SelectItem>
                <SelectItem value="body">Body</SelectItem>
                <SelectItem value="header">Header</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <!-- required -->
        <div class="flex items-center gap-2">
          <Checkbox
            :checked="param.is_required"
            @update:checked="param.is_required = $event; update()"
          />
          <Label
            class="text-xs cursor-pointer"
            @click="param.is_required = !param.is_required; update()"
          >
            必填
          </Label>
        </div>

        <!-- sub params toggle -->
        <div v-if="canHaveSub" class="pt-1">
          <Button variant="ghost" size="sm" class="gap-1 text-xs h-7" @click="addSub">
            <Plus class="h-3 w-3" />
            添加子参数
          </Button>
        </div>
      </div>

      <!-- sub parameters -->
      <div
        v-if="param.sub_parameters && param.sub_parameters.length > 0"
        :class="`space-y-2 pb-2 ${indentClass}`"
      >
        <ParamRow
          v-for="(sub, idx) in param.sub_parameters"
          :key="sub.id"
          :param="sub"
          :depth="depth + 1"
          @update="update"
          @remove="removeSub(idx)"
        />
      </div>
    </CollapsibleContent>
  </Collapsible>
</template>
