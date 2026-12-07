<script setup lang="ts">
import type {
  KnowledgeGraphPropertySchema,
  KnowledgeGraphPropertyType,
} from "@cool/api/mindcore/v1/knowledge";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Switch } from "@cool/ui/components/ui/switch";
import { Plus, Trash2 } from "lucide-vue-next";

const properties = defineModel<KnowledgeGraphPropertySchema[]>({ required: true });

const propertyTypes: Array<{ value: KnowledgeGraphPropertyType; label: string }> = [
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_STRING", label: "文本" },
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_NUMBER", label: "数字" },
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_INTEGER", label: "整数" },
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_BOOLEAN", label: "布尔" },
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATE", label: "日期" },
  { value: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATETIME", label: "日期时间" },
];

function addProperty() {
  properties.value.push({
    key: "",
    name: "",
    type: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_STRING",
    required: false,
    multiple: false,
    enum_values: [],
    description: "",
  });
}
</script>

<template>
  <div class="space-y-2">
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-muted-foreground">属性</span>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        class="h-7 rounded-lg px-2 text-xs text-muted-foreground hover:bg-surface-hover hover:text-foreground"
        @click="addProperty"
      >
        <Plus data-icon="inline-start" />添加
      </Button>
    </div>

    <div
      v-if="properties.length === 0"
      class="rounded-xl border border-dashed border-[var(--hairline)] bg-surface/65 py-3 text-center text-xs text-muted-foreground"
    >
      无属性
    </div>

    <div
      v-for="(property, index) in properties"
      :key="index"
      class="grid gap-2 rounded-xl border border-[var(--hairline)] bg-surface p-2.5 sm:grid-cols-[1fr_1fr_7rem_auto]"
    >
      <Input
        v-model="property.key"
        class="h-8 rounded-lg border-[var(--hairline)] bg-canvas/55 shadow-none"
        placeholder="字段 key"
      />
      <Input
        v-model="property.name"
        class="h-8 rounded-lg border-[var(--hairline)] bg-canvas/55 shadow-none"
        placeholder="名称"
      />
      <Select v-model="property.type">
        <SelectTrigger class="h-8 w-full rounded-lg border-[var(--hairline)] bg-canvas/55 shadow-none">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            <SelectItem v-for="option in propertyTypes" :key="option.value" :value="option.value">
              {{ option.label }}
            </SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="size-8 rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
        @click="properties.splice(index, 1)"
      >
        <Trash2 />
      </Button>

      <Input
        v-model="property.description"
        class="h-8 rounded-lg border-[var(--hairline)] bg-canvas/55 shadow-none sm:col-span-2"
        placeholder="说明"
      />
      <label class="flex h-8 items-center gap-2 text-xs text-muted-foreground">
        <Switch v-model="property.required" />必填
      </label>
      <label class="flex h-8 items-center gap-2 text-xs text-muted-foreground">
        <Switch v-model="property.multiple" />多值
      </label>
    </div>
  </div>
</template>
