<script setup lang="ts">
import { ref, watch } from 'vue';
import { Plus, Braces, Eye } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Textarea } from '@cool/ui/components/ui/textarea';
import ParamRow, { type ParamNode } from './ParamRow.vue';

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

let idCounter = 0;
function genId(): string {
  return `param_${++idCounter}_${Date.now().toString(36)}`;
}

function createEmptyParam(): ParamNode {
  return {
    id: genId(),
    name: '',
    description: '',
    type: 'string',
    location: 'query',
    is_required: false,
    sub_parameters: [],
  };
}

/* ── OpenAPI JSON <-> ParamNode[] conversion ── */

function firstOperation(jsonValue: string): { path: string; method: string; operation: Record<string, any> } | null {
  if (!jsonValue.trim()) return null;
  try {
    const parsed = JSON.parse(jsonValue);
    const paths = parsed?.paths || {};
    const preferredMethods = ['get', 'post', 'put', 'patch', 'delete'];
    for (const [path, methods] of Object.entries(paths)) {
      if (!methods || typeof methods !== 'object') continue;
      const methodMap = methods as Record<string, any>;
      const method = preferredMethods.find((item) => methodMap[item]);
      if (method && methodMap[method] && typeof methodMap[method] === 'object') {
        return { path, method, operation: methodMap[method] };
      }
    }
  } catch {
    return null;
  }
  return null;
}

function paramNodesToOpenApi(nodes: ParamNode[]): Record<string, any> {
  const existing = firstOperation(props.modelValue);
  const path = existing?.path || '/default';
  const method = existing?.method || 'post';
  const operation = { ...existing?.operation };
  const parameters = nodes.map(node => {
    const param: Record<string, any> = {
      name: node.name,
      in: node.location,
      required: node.is_required,
      schema: { type: node.type },
    };
    if (node.description) {
      param.description = node.description;
    }

    if ((node.type === 'object' || node.type === 'array') && node.sub_parameters.length > 0) {
      param['x-sub-parameters'] = node.sub_parameters.map(sub => ({
        name: sub.name,
        description: sub.description,
        type: sub.type,
        location: sub.location,
        is_required: sub.is_required,
        sub_parameters: sub.sub_parameters,
      }));
    }

    if (node.type === 'object' && node.sub_parameters.length > 0) {
      param.schema.properties = {};
      for (const sub of node.sub_parameters) {
        param.schema.properties[sub.name] = {
          type: sub.type,
        };
        if (sub.description) {
          param.schema.properties[sub.name].description = sub.description;
        }
        if (sub.type === 'object' && sub.sub_parameters.length > 0) {
          param.schema.properties[sub.name].properties = {};
          for (const s2 of sub.sub_parameters) {
            param.schema.properties[sub.name].properties[s2.name] = {
              type: s2.type,
            };
            if (s2.description) {
              param.schema.properties[sub.name].properties[s2.name].description = s2.description;
            }
          }
        }
        if (sub.type === 'array' && sub.sub_parameters.length > 0) {
          param.schema.properties[sub.name].items = {
            type: sub.sub_parameters[0].type,
          };
          if (sub.sub_parameters[0].description) {
            param.schema.properties[sub.name].items.description = sub.sub_parameters[0].description;
          }
        }
      }
    }

    if (node.type === 'array' && node.sub_parameters.length > 0) {
      param.schema.items = {
        type: node.sub_parameters[0].type,
      };
      if (node.sub_parameters[0].description) {
        param.schema.items.description = node.sub_parameters[0].description;
      }
    }

    return param;
  });

  return {
    openapi: '3.0.0',
    paths: {
      [path]: {
        [method]: {
          ...operation,
          operationId: operation.operationId || 'defaultOperation',
          parameters,
        },
      },
    },
  };
}

function openApiToParamNodes(jsonValue: string): ParamNode[] {
  if (!jsonValue.trim()) return [];
  try {
    const parsed = JSON.parse(jsonValue);
    const params = firstOperation(jsonValue)?.operation?.parameters || parsed?.parameters || [];

    function revive(list: any[]): ParamNode[] {
      return list.map((p: any) => ({
        id: genId(),
        name: p.name || '',
        description: p.description || '',
        type: (p.schema?.type || p.type || 'string') as ParamNode['type'],
        location: (p.in || p.location || 'query') as ParamNode['location'],
        is_required: !!p.required,
        sub_parameters: p['x-sub-parameters']
          ? revive(p['x-sub-parameters'])
          : [],
      }));
    }

    return revive(params);
  } catch {
    return [];
  }
}

/* ── state ── */

const mode = ref<'visual' | 'json'>('visual');
const parameters = ref<ParamNode[]>([]);
const jsonText = ref('');
const jsonError = ref('');

// init from modelValue
const initialNodes = openApiToParamNodes(props.modelValue);
if (initialNodes.length > 0) {
  parameters.value = initialNodes;
}

function syncToModel() {
  const obj = paramNodesToOpenApi(parameters.value);
  const str = JSON.stringify(obj, null, 2);
  jsonText.value = str;
  emit('update:modelValue', str);
}

function syncFromJson() {
  jsonError.value = '';
  try {
    if (!jsonText.value.trim()) {
      parameters.value = [];
      emit('update:modelValue', '');
      return;
    }
    JSON.parse(jsonText.value); // validate
    parameters.value = openApiToParamNodes(jsonText.value);
    emit('update:modelValue', jsonText.value);
  } catch (e: any) {
    jsonError.value = 'JSON 格式错误：' + e.message;
  }
}

watch(
  () => props.modelValue,
  (val) => {
    if (mode.value === 'json') {
      jsonText.value = val;
    } else {
      parameters.value = openApiToParamNodes(val);
    }
  },
  { immediate: false }
);

/* ── visual editor actions ── */

function addParam() {
  parameters.value.push(createEmptyParam());
  syncToModel();
}

function removeParam(index: number) {
  parameters.value.splice(index, 1);
  syncToModel();
}

function onParamChange() {
  syncToModel();
}

/* ── mode toggle ── */

function setModeVisual() {
  syncFromJson();
  if (!jsonError.value) {
    mode.value = 'visual';
  }
}

function setModeJson() {
  jsonText.value = props.modelValue || JSON.stringify(paramNodesToOpenApi(parameters.value), null, 2);
  mode.value = 'json';
}

function formatJson() {
  jsonError.value = '';
  try {
    const parsed = JSON.parse(jsonText.value);
    jsonText.value = JSON.stringify(parsed, null, 2);
    emit('update:modelValue', jsonText.value);
  } catch (e: any) {
    jsonError.value = 'JSON 格式错误：' + e.message;
  }
}
</script>

<template>
  <div class="space-y-3">
    <!-- mode toggle -->
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          :class="mode === 'visual' ? 'bg-muted' : ''"
          @click="setModeVisual"
        >
          <Eye class="mr-1.5 h-3.5 w-3.5" />
          可视化
        </Button>
        <Button
          variant="outline"
          size="sm"
          :class="mode === 'json' ? 'bg-muted' : ''"
          @click="setModeJson"
        >
          <Braces class="mr-1.5 h-3.5 w-3.5" />
          高级模式
        </Button>
      </div>
    </div>

    <!-- visual editor -->
    <div v-if="mode === 'visual'" class="space-y-3">
      <div
        v-if="parameters.length === 0"
        class="rounded-lg border border-dashed border-border py-8 text-center text-sm text-muted-foreground"
      >
        暂无参数，点击“添加参数”开始编辑
      </div>

      <div
        v-for="(param, idx) in parameters"
        :key="param.id"
        class="rounded-lg border border-border bg-card shadow-sm"
      >
        <ParamRow
          :param="param"
          @update="onParamChange"
          @remove="removeParam(idx)"
        />
      </div>

      <Button variant="outline" size="sm" class="gap-1" @click="addParam">
        <Plus class="h-3.5 w-3.5" />
        添加参数
      </Button>
    </div>

    <!-- json editor -->
    <div v-else class="space-y-2">
      <Textarea
        v-model="jsonText"
        class="min-h-[280px] font-mono text-sm"
        placeholder='{"openapi":"3.0.0","paths":{"/default":{"post":{"operationId":"defaultOperation","parameters":[]}}}}'
        @blur="syncFromJson"
      />
      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" @click="formatJson">
          <Braces class="mr-1.5 h-3.5 w-3.5" />
          格式化
        </Button>
        <span v-if="jsonError" class="text-xs text-destructive">{{ jsonError }}</span>
      </div>
    </div>
  </div>
</template>
