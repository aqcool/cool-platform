<script setup lang="ts">
import { computed } from "vue";
import type {
  KnowledgeGraphConfig,
  KnowledgeGraphEntitySchema,
  KnowledgeGraphRelationSchema,
} from "@/api/mindcore/v1/knowledge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NumberField, NumberFieldInput } from "@/components/ui/number-field";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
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
    <div class="flex items-center justify-between rounded-lg bg-muted/35 px-3 py-2.5">
      <Label for="graph-enabled">知识图谱</Label>
      <Switch id="graph-enabled" v-model="graph.enabled" />
    </div>

    <template v-if="graph.enabled">
      <Textarea v-model="graph.instructions" class="min-h-20" placeholder="抽取规则（可选）" />

      <section class="space-y-2">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-medium">实体类型</h3>
          <Button type="button" variant="outline" size="sm" @click="addEntity">
            <Plus data-icon="inline-start" />添加实体
          </Button>
        </div>
        <div v-if="graph.entity_types.length === 0" class="rounded-lg bg-muted/30 py-6 text-center text-xs text-muted-foreground">
          暂无实体类型
        </div>
        <div
          v-for="(entity, index) in graph.entity_types"
          :key="index"
          class="space-y-3 rounded-lg bg-muted/30 p-3"
        >
          <div class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
            <Input v-model="entity.key" placeholder="key，例如 person" />
            <Input v-model="entity.name" placeholder="名称，例如 人物" />
            <Button type="button" variant="ghost" size="icon" @click="removeEntity(index)">
              <Trash2 />
            </Button>
          </div>
          <Input v-model="entity.description" placeholder="说明（可选）" />
          <GraphPropertyList v-model="entity.properties" />
        </div>
      </section>

      <section class="space-y-2">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-medium">关系类型</h3>
          <Button type="button" variant="outline" size="sm" :disabled="entityOptions.length === 0" @click="addRelation">
            <Plus data-icon="inline-start" />添加关系
          </Button>
        </div>
        <div v-if="graph.relation_types.length === 0" class="rounded-lg bg-muted/30 py-6 text-center text-xs text-muted-foreground">
          暂无关系类型
        </div>
        <div
          v-for="(relation, index) in graph.relation_types"
          :key="index"
          class="space-y-3 rounded-lg bg-muted/30 p-3"
        >
          <div class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
            <Input v-model="relation.key" placeholder="key，例如 works_for" />
            <Input v-model="relation.name" placeholder="名称，例如 任职于" />
            <Button type="button" variant="ghost" size="icon" @click="graph.relation_types.splice(index, 1)">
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
                <SelectTrigger class="w-full"><SelectValue placeholder="请选择" /></SelectTrigger>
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
                <SelectTrigger class="w-full"><SelectValue placeholder="请选择" /></SelectTrigger>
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

          <Input v-model="relation.description" placeholder="说明（可选）" />
          <div class="grid items-end gap-3 sm:grid-cols-2">
            <label class="flex h-9 items-center justify-between rounded-md bg-background/70 px-3 text-xs">
              有向关系
              <Switch v-model="relation.directed" />
            </label>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">先验权重</Label>
              <NumberField v-model="relation.prior_weight" :min="0" :max="10" :step="0.1">
                <NumberFieldInput />
              </NumberField>
            </div>
          </div>
          <GraphPropertyList v-model="relation.properties" />
        </div>
      </section>
    </template>
  </div>
</template>
