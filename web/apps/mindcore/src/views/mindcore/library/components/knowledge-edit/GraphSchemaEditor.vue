<script setup lang="ts">
import { computed } from "vue";
import type {
  KnowledgeGraphConfig,
  KnowledgeGraphEntitySchema,
  KnowledgeGraphRelationSchema,
} from "@cool/api/mindcore/v1/knowledge";
import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import { Label } from "@cool/ui/components/ui/label";
import { NumberField, NumberFieldInput } from "@cool/ui/components/ui/number-field";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Switch } from "@cool/ui/components/ui/switch";
import { Textarea } from "@cool/ui/components/ui/textarea";
import { Plus, Trash2 } from "lucide-vue-next";
import GraphPropertyList from "./GraphPropertyList.vue";

const graph = defineModel<KnowledgeGraphConfig>({ required: true });

const entityOptions = computed(() =>
  graph.value.entity_types.filter((entity) => entity.key.trim())
);

function addEntity() {
  const entity: KnowledgeGraphEntitySchema = {
    key: "",
    name: "",
    description: "",
    properties: [],
  };
  graph.value.entity_types.push(entity);
}

function removeEntity(index: number) {
  const key = graph.value.entity_types[index]?.key;
  graph.value.entity_types.splice(index, 1);
  if (!key) return;
  for (const relation of graph.value.relation_types) {
    relation.source_entity_types = relation.source_entity_types.filter((value) => value !== key);
    relation.target_entity_types = relation.target_entity_types.filter((value) => value !== key);
  }
}

function addRelation() {
  const firstEntity = entityOptions.value[0]?.key || "";
  const relation: KnowledgeGraphRelationSchema = {
    key: "",
    name: "",
    description: "",
    source_entity_types: firstEntity ? [firstEntity] : [],
    target_entity_types: firstEntity ? [firstEntity] : [],
    directed: true,
    prior_weight: 1,
    properties: [],
  };
  graph.value.relation_types.push(relation);
}

function endpointValue(values: string[]) {
  return values[0] || "";
}

function setEndpoint(relation: KnowledgeGraphRelationSchema, field: "source" | "target", value: unknown) {
  const next = typeof value === "string" && value ? [value] : [];
  if (field === "source") relation.source_entity_types = next;
  else relation.target_entity_types = next;
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between rounded-2xl border border-[var(--hairline)] bg-canvas/45 px-4 py-3.5">
      <Label for="graph-enabled" class="text-sm font-semibold text-foreground">知识图谱</Label>
      <Switch id="graph-enabled" v-model="graph.enabled" />
    </div>

    <template v-if="graph.enabled">
      <Textarea
        v-model="graph.instructions"
        class="min-h-20 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
        placeholder="抽取规则（可选）"
      />

      <section class="space-y-2.5">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold text-foreground">实体类型</h3>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="h-8 rounded-xl border-[var(--hairline)] bg-surface text-xs hover:bg-surface-hover"
            @click="addEntity"
          >
            <Plus data-icon="inline-start" />添加实体
          </Button>
        </div>
        <div
          v-if="graph.entity_types.length === 0"
          class="rounded-2xl border border-dashed border-[var(--hairline)] bg-canvas/45 py-6 text-center text-xs text-muted-foreground"
        >
          暂无实体类型
        </div>
        <div
          v-for="(entity, index) in graph.entity_types"
          :key="index"
          class="space-y-3 rounded-2xl border border-[var(--hairline)] bg-canvas/45 p-4"
        >
          <div class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
            <Input
              v-model="entity.key"
              placeholder="key，例如 person"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
            <Input
              v-model="entity.name"
              placeholder="名称，例如 人物"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon"
              class="size-9 rounded-xl text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
              @click="removeEntity(index)"
            >
              <Trash2 />
            </Button>
          </div>
          <Input
            v-model="entity.description"
            placeholder="说明（可选）"
            class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
          />
          <GraphPropertyList v-model="entity.properties" />
        </div>
      </section>

      <section class="space-y-2.5">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold text-foreground">关系类型</h3>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="h-8 rounded-xl border-[var(--hairline)] bg-surface text-xs hover:bg-surface-hover"
            :disabled="entityOptions.length === 0"
            @click="addRelation"
          >
            <Plus data-icon="inline-start" />添加关系
          </Button>
        </div>
        <div
          v-if="graph.relation_types.length === 0"
          class="rounded-2xl border border-dashed border-[var(--hairline)] bg-canvas/45 py-6 text-center text-xs text-muted-foreground"
        >
          暂无关系类型
        </div>
        <div
          v-for="(relation, index) in graph.relation_types"
          :key="index"
          class="space-y-3 rounded-2xl border border-[var(--hairline)] bg-canvas/45 p-4"
        >
          <div class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
            <Input
              v-model="relation.key"
              placeholder="key，例如 works_for"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
            <Input
              v-model="relation.name"
              placeholder="名称，例如 任职于"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
            />
            <Button
              type="button"
              variant="ghost"
              size="icon"
              class="size-9 rounded-xl text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
              @click="graph.relation_types.splice(index, 1)"
            >
              <Trash2 />
            </Button>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">起点实体</Label>
              <Select
                :model-value="endpointValue(relation.source_entity_types)"
                @update:model-value="setEndpoint(relation, 'source', $event)"
              >
                <SelectTrigger class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none">
                  <SelectValue placeholder="请选择" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem v-for="entity in entityOptions" :key="entity.key" :value="entity.key">
                      {{ entity.name || entity.key }}
                    </SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">终点实体</Label>
              <Select
                :model-value="endpointValue(relation.target_entity_types)"
                @update:model-value="setEndpoint(relation, 'target', $event)"
              >
                <SelectTrigger class="h-9 w-full rounded-xl border-[var(--hairline)] bg-surface shadow-none">
                  <SelectValue placeholder="请选择" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem v-for="entity in entityOptions" :key="entity.key" :value="entity.key">
                      {{ entity.name || entity.key }}
                    </SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </div>
          </div>

          <Input
            v-model="relation.description"
            placeholder="说明（可选）"
            class="h-9 rounded-xl border-[var(--hairline)] bg-surface shadow-none"
          />
          <div class="grid items-end gap-3 sm:grid-cols-2">
            <label class="flex h-9 items-center justify-between rounded-xl border border-[var(--hairline)] bg-surface px-3 text-xs">
              有向关系
              <Switch v-model="relation.directed" />
            </label>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">先验权重</Label>
              <NumberField v-model="relation.prior_weight" :min="0" :max="10" :step="0.1">
                <NumberFieldInput
                  class="h-9 rounded-xl border-[var(--hairline)] bg-surface px-3 text-left tabular-nums shadow-none"
                />
              </NumberField>
            </div>
          </div>
          <GraphPropertyList v-model="relation.properties" />
        </div>
      </section>
    </template>
  </div>
</template>
