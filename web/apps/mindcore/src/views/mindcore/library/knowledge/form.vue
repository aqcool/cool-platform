<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div class="min-w-0">
        <nav class="flex items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
          <button
            type="button"
            class="transition-colors hover:text-foreground"
            @click="goBack"
          >
            知识管理
          </button>
          <ChevronRight class="size-3.5 shrink-0 opacity-60" />
          <span class="font-medium text-foreground">
            {{ isEdit ? "编辑知识库" : "新建知识库" }}
          </span>
        </nav>
        <h1 class="mt-1.5 truncate text-2xl font-semibold tracking-tight text-foreground">
          {{ isEdit ? "编辑知识库" : "新建知识库" }}
        </h1>
      </div>
    </header>

    <div class="min-h-0 flex-1 overflow-y-auto pr-0.5 pb-6">
      <div
        v-if="loading"
        class="flex min-h-64 items-center justify-center rounded-2xl bg-surface/65 shadow-[var(--card-shadow)]"
      >
        <Spinner class="size-5" />
      </div>

      <form
        v-else
        id="knowledge-form"
        class="flex w-full max-w-4xl flex-col gap-5"
        @submit.prevent="save"
      >
        <section class="rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
          <FieldGroup class="grid gap-4 sm:grid-cols-[minmax(0,1fr)_12rem]">
            <Field :data-invalid="Boolean(errors.name)">
              <FieldLabel for="knowledge-name" class="text-xs font-medium text-foreground">
                名称 <span class="text-destructive">*</span>
              </FieldLabel>
              <Input
                id="knowledge-name"
                v-model="form.name"
                autofocus
                placeholder="输入知识库名称"
                class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
                :aria-invalid="Boolean(errors.name)"
              />
              <FieldError v-if="errors.name">{{ errors.name }}</FieldError>
            </Field>
            <Field>
              <FieldLabel for="knowledge-type" class="text-xs font-medium text-foreground">
                类型
              </FieldLabel>
              <Select v-model="form.type">
                <SelectTrigger
                  id="knowledge-type"
                  class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                >
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectItem value="corpus">通用</SelectItem>
                    <SelectItem value="faq">FAQ</SelectItem>
                    <SelectItem value="wiki">Wiki</SelectItem>
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
          </FieldGroup>
        </section>

        <Tabs v-model="tab" class="flex flex-col gap-4">
          <div class="border-b border-[var(--hairline)]">
            <TabsList class="-mb-px h-10 w-full justify-start gap-6 rounded-none bg-transparent p-0">
              <TabsTrigger
                value="processing"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                处理
              </TabsTrigger>
              <TabsTrigger
                value="models"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                模型
              </TabsTrigger>
              <TabsTrigger
                value="graph"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                图谱
              </TabsTrigger>
              <TabsTrigger
                value="metadata"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                元数据
              </TabsTrigger>
            </TabsList>
          </div>

          <TabsContent value="processing" class="mt-0 flex flex-col gap-4">
            <section class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
              <div class="flex items-center justify-between gap-4">
                <FieldLabel for="parent-child" class="text-sm font-semibold text-foreground">
                  父子分块
                </FieldLabel>
                <Switch id="parent-child" v-model="form.parentChild" />
              </div>
              <FieldGroup class="grid gap-4 sm:grid-cols-2">
                <Field>
                  <FieldLabel class="text-xs font-medium text-foreground">子分块大小</FieldLabel>
                  <NumberField v-model="form.chunkSize" :min="100" :max="8000" :step="100">
                    <NumberFieldInput
                      class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                    />
                  </NumberField>
                </Field>
                <Field>
                  <FieldLabel class="text-xs font-medium text-foreground">重叠长度</FieldLabel>
                  <NumberField v-model="form.chunkOverlap" :min="0" :max="2000" :step="20">
                    <NumberFieldInput
                      class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                    />
                  </NumberField>
                </Field>
                <Field v-if="form.parentChild">
                  <FieldLabel class="text-xs font-medium text-foreground">父分块大小</FieldLabel>
                  <NumberField v-model="form.parentChunkSize" :min="200" :max="16000" :step="200">
                    <NumberFieldInput
                      class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                    />
                  </NumberField>
                </Field>
              </FieldGroup>
            </section>

            <section
              v-if="showMultimodal"
              class="rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]"
            >
              <div class="flex items-center justify-between gap-4">
                <FieldLabel for="media-enabled" class="text-sm font-semibold text-foreground">
                  音视频解析
                </FieldLabel>
                <Switch id="media-enabled" v-model="form.mediaEnabled" />
              </div>
              <div
                v-if="form.mediaEnabled"
                class="mt-4 space-y-4 border-t border-[var(--hairline)] pt-4"
              >
                <FieldGroup class="grid gap-4 sm:grid-cols-2">
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">识别语言</FieldLabel>
                    <Input
                      v-model="form.mediaLanguage"
                      placeholder="留空自动识别，例如 zh"
                      class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
                    />
                  </Field>
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">
                      知识窗口（毫秒）
                    </FieldLabel>
                    <NumberField
                      v-model="form.retrievalWindowMs"
                      :min="1000"
                      :max="600000"
                      :step="1000"
                    >
                      <NumberFieldInput
                        class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                      />
                    </NumberField>
                  </Field>
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">
                      技术分片上限（毫秒）
                    </FieldLabel>
                    <NumberField
                      v-model="form.maxShardDurationMs"
                      :min="0"
                      :max="3600000"
                      :step="10000"
                    >
                      <NumberFieldInput
                        class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                      />
                    </NumberField>
                  </Field>
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">
                      分片重叠（毫秒）
                    </FieldLabel>
                    <NumberField v-model="form.shardOverlapMs" :min="0" :max="60000" :step="1000">
                      <NumberFieldInput
                        class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                      />
                    </NumberField>
                  </Field>
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">场景阈值</FieldLabel>
                    <NumberField v-model="form.sceneThreshold" :min="0.05" :max="1" :step="0.05">
                      <NumberFieldInput
                        class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                      />
                    </NumberField>
                  </Field>
                  <Field>
                    <FieldLabel class="text-xs font-medium text-foreground">
                      每场景关键帧
                    </FieldLabel>
                    <NumberField v-model="form.maxKeyframesPerScene" :min="1" :max="5" :step="1">
                      <NumberFieldInput
                        class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left tabular-nums shadow-none focus-visible:bg-surface"
                      />
                    </NumberField>
                  </Field>
                </FieldGroup>
                <FieldGroup class="grid gap-3 sm:grid-cols-2">
                  <div
                    class="flex min-h-10 items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2"
                  >
                    <FieldLabel
                      for="media-diarization"
                      class="text-xs font-medium text-foreground"
                    >
                      匿名说话人分离
                    </FieldLabel>
                    <Switch id="media-diarization" v-model="form.diarization" />
                  </div>
                  <div
                    class="flex min-h-10 items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2"
                  >
                    <FieldLabel for="media-scenes" class="text-xs font-medium text-foreground">
                      视频场景检测
                    </FieldLabel>
                    <Switch id="media-scenes" v-model="form.sceneDetection" />
                  </div>
                  <div
                    class="flex min-h-10 items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2"
                  >
                    <FieldLabel for="media-caption" class="text-xs font-medium text-foreground">
                      视觉描述
                    </FieldLabel>
                    <Switch
                      id="media-caption"
                      v-model="form.visionCaption"
                      :disabled="!form.sceneDetection"
                    />
                  </div>
                  <div
                    class="flex min-h-10 items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2"
                  >
                    <FieldLabel for="media-events" class="text-xs font-medium text-foreground">
                      非语言音频事件
                    </FieldLabel>
                    <Switch id="media-events" v-model="form.audioEvents" />
                  </div>
                  <div
                    class="flex min-h-10 items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2"
                  >
                    <FieldLabel for="media-index" class="text-xs font-medium text-foreground">
                      多模态向量索引
                    </FieldLabel>
                    <Switch id="media-index" v-model="form.multimodalIndex" />
                  </div>
                </FieldGroup>
              </div>
            </section>
          </TabsContent>

          <TabsContent value="models" class="mt-0 flex flex-col gap-4">
            <section class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
              <h2 class="text-sm font-semibold text-foreground">检索与解析</h2>
              <FieldGroup class="grid gap-4 sm:grid-cols-2">
                <Field :data-invalid="Boolean(errors.embeddingModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">
                    向量模型 <span class="text-destructive">*</span>
                  </FieldLabel>
                  <Select v-model="form.embeddingModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.embeddingModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in embeddingOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.embeddingModel">{{ errors.embeddingModel }}</FieldError>
                </Field>
                <Field :data-invalid="Boolean(errors.documentParserModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">文档解析</FieldLabel>
                  <Select v-model="form.documentParserModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.documentParserModel)"
                    >
                      <SelectValue placeholder="MindCore 内置解析" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">MindCore 内置解析</SelectItem>
                        <SelectItem
                          v-for="option in documentParserOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.documentParserModel">
                    {{ errors.documentParserModel }}
                  </FieldError>
                </Field>
              </FieldGroup>
            </section>

            <section
              v-if="showMultimodal"
              class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]"
            >
              <h2 class="text-sm font-semibold text-foreground">多模态</h2>
              <FieldGroup class="grid gap-4 sm:grid-cols-2">
                <Field :data-invalid="Boolean(errors.visionModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">视觉模型</FieldLabel>
                  <Select v-model="form.visionModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.visionModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in visionOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.visionModel">{{ errors.visionModel }}</FieldError>
                </Field>
                <Field :data-invalid="Boolean(errors.speechModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">语音模型</FieldLabel>
                  <Select v-model="form.speechModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.speechModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in speechOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.speechModel">{{ errors.speechModel }}</FieldError>
                </Field>
                <Field :data-invalid="Boolean(errors.ocrModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">OCR</FieldLabel>
                  <Select v-model="form.ocrModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.ocrModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in ocrOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.ocrModel">{{ errors.ocrModel }}</FieldError>
                </Field>
                <Field :data-invalid="Boolean(errors.audioEventModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">音频事件模型</FieldLabel>
                  <Select v-model="form.audioEventModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.audioEventModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in audioEventOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.audioEventModel">
                    {{ errors.audioEventModel }}
                  </FieldError>
                </Field>
                <Field :data-invalid="Boolean(errors.multimodalEmbeddingModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">
                    多模态向量模型
                  </FieldLabel>
                  <Select v-model="form.multimodalEmbeddingModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.multimodalEmbeddingModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in multimodalEmbeddingOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.multimodalEmbeddingModel">
                    {{ errors.multimodalEmbeddingModel }}
                  </FieldError>
                </Field>
              </FieldGroup>
            </section>

            <section
              v-if="form.graph.enabled"
              class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]"
            >
              <h2 class="text-sm font-semibold text-foreground">知识图谱</h2>
              <FieldGroup class="grid gap-4 sm:grid-cols-2">
                <Field :data-invalid="Boolean(errors.graphModel)">
                  <FieldLabel class="text-xs font-medium text-foreground">
                    抽取模型 <span class="text-destructive">*</span>
                  </FieldLabel>
                  <Select v-model="form.graphModel">
                    <SelectTrigger
                      class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                      :aria-invalid="Boolean(errors.graphModel)"
                    >
                      <SelectValue placeholder="未选择" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        <SelectItem value="none">未选择</SelectItem>
                        <SelectItem
                          v-for="option in graphOptions"
                          :key="option.value"
                          :value="option.value"
                        >
                          {{ option.label }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldError v-if="errors.graphModel">{{ errors.graphModel }}</FieldError>
                </Field>
              </FieldGroup>
            </section>
          </TabsContent>

          <TabsContent value="graph" class="mt-0">
            <div class="rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
              <GraphSchemaEditor v-model="form.graph" />
            </div>
          </TabsContent>

          <TabsContent value="metadata" class="mt-0">
            <section class="flex flex-col gap-3 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
              <div
                v-if="form.metadata.length === 0"
                class="rounded-xl border border-dashed border-[var(--hairline)] bg-canvas/45 py-8 text-center text-xs text-muted-foreground"
              >
                暂无字段
              </div>
              <FieldGroup
                v-for="(field, index) in form.metadata"
                :key="index"
                class="grid gap-2 sm:grid-cols-[1fr_1fr_9rem_auto]"
              >
                <Input
                  v-model="field.key"
                  placeholder="字段名"
                  class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
                />
                <Input
                  v-model="field.name"
                  placeholder="显示名称"
                  class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-visible:bg-surface"
                />
                <Select v-model="field.type">
                  <SelectTrigger
                    class="h-9 w-full rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none hover:bg-surface-hover"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="string">文本</SelectItem>
                      <SelectItem value="number">数字</SelectItem>
                      <SelectItem value="boolean">布尔</SelectItem>
                      <SelectItem value="date">日期</SelectItem>
                      <SelectItem value="datetime">日期时间</SelectItem>
                      <SelectItem value="string_array">文本数组</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  class="size-9 rounded-xl text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                  @click="form.metadata.splice(index, 1)"
                >
                  <Trash2 data-icon="inline-start" />
                </Button>
              </FieldGroup>
              <Button
                type="button"
                variant="outline"
                size="sm"
                class="h-9 self-start rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
                @click="addMetadata"
              >
                <Plus data-icon="inline-start" />添加字段
              </Button>
            </section>
          </TabsContent>
        </Tabs>

        <div class="flex items-center justify-end gap-2 pt-2">
          <Button
            type="button"
            variant="outline"
            class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
            :disabled="saving"
            @click="goBack"
          >
            取消
          </Button>
          <Button
            type="submit"
            class="h-9 rounded-xl px-4 shadow-sm"
            :disabled="saving"
          >
            <Spinner v-if="saving" data-icon="inline-start" />保存
          </Button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { toast } from "vue-sonner";
import {
  CreateKnowledge,
  GetKnowledge,
  UpdateKnowledge,
  type KnowledgeGraphConfig,
  type KnowledgeGraphPropertySchema,
  type KnowledgeGraphPropertyType,
  type KnowledgeMetadataField,
  type KnowledgeType,
} from "@cool/api/mindcore/v1/knowledge";
import {
  CAPABILITY_CATEGORY,
  GetIntegration,
  INTEGRATION_STATUS,
  isCapabilityRuntimeEnabled,
  isIntegrationRuntimeEnabled,
  ListIntegrations,
  type Integration,
} from "@cool/api/mindcore/v1/integration";
import {
  integrationToRuntimeModelOptions,
  runtimeModelReference,
  type RuntimeModelOption,
} from "@/views/mindcore/shared/model-options";
import { Button } from "@cool/ui/components/ui/button";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@cool/ui/components/ui/field";
import { Input } from "@cool/ui/components/ui/input";
import { NumberField, NumberFieldInput } from "@cool/ui/components/ui/number-field";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Switch } from "@cool/ui/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cool/ui/components/ui/tabs";
import { ChevronRight, Plus, Trash2 } from "lucide-vue-next";
import GraphSchemaEditor from "../components/knowledge-edit/GraphSchemaEditor.vue";

type ModelOption = Pick<RuntimeModelOption, "label" | "value">;
type ModelField =
  | "embeddingModel"
  | "visionModel"
  | "speechModel"
  | "ocrModel"
  | "documentParserModel"
  | "graphModel"
  | "audioEventModel"
  | "multimodalEmbeddingModel";
type FormErrors = Partial<Record<"name" | ModelField, string>>;

interface FormState {
  id: string;
  name: string;
  type: KnowledgeType;
  parentChild: boolean;
  chunkSize: number;
  chunkOverlap: number;
  parentChunkSize: number;
  embeddingModel: string;
  visionModel: string;
  speechModel: string;
  ocrModel: string;
  documentParserModel: string;
  graphModel: string;
  audioEventModel: string;
  multimodalEmbeddingModel: string;
  mediaEnabled: boolean;
  mediaLanguage: string;
  diarization: boolean;
  maxShardDurationMs: number;
  shardOverlapMs: number;
  sceneDetection: boolean;
  sceneThreshold: number;
  maxKeyframesPerScene: number;
  visionCaption: boolean;
  audioEvents: boolean;
  multimodalIndex: boolean;
  retrievalWindowMs: number;
  graph: KnowledgeGraphConfig;
  metadata: KnowledgeMetadataField[];
}

const route = useRoute();
const router = useRouter();
const knowledgeId = computed(() => String(route.params.id || ""));
const isEdit = computed(() => Boolean(knowledgeId.value));

const loading = ref(true);
const saving = ref(false);
const tab = ref("processing");
let loadGeneration = 0;

const embeddingOptions = ref<ModelOption[]>([]);
const visionOptions = ref<ModelOption[]>([]);
const speechOptions = ref<ModelOption[]>([]);
const ocrOptions = ref<ModelOption[]>([]);
const documentParserOptions = ref<ModelOption[]>([]);
const graphOptions = ref<ModelOption[]>([]);
const audioEventOptions = ref<ModelOption[]>([]);
const multimodalEmbeddingOptions = ref<ModelOption[]>([]);
const form = reactive<FormState>(emptyForm());
const errors = reactive<FormErrors>({});
const showMultimodal = computed(() => form.type === "corpus");

const modelFields: ModelField[] = [
  "embeddingModel",
  "visionModel",
  "speechModel",
  "ocrModel",
  "documentParserModel",
  "graphModel",
  "audioEventModel",
  "multimodalEmbeddingModel",
];

function emptyForm(): FormState {
  return {
    id: "",
    name: "",
    type: "corpus",
    parentChild: true,
    chunkSize: 800,
    chunkOverlap: 120,
    parentChunkSize: 2400,
    embeddingModel: "none",
    visionModel: "none",
    speechModel: "none",
    ocrModel: "none",
    documentParserModel: "none",
    graphModel: "none",
    audioEventModel: "none",
    multimodalEmbeddingModel: "none",
    mediaEnabled: false,
    mediaLanguage: "",
    diarization: true,
    maxShardDurationMs: 0,
    shardOverlapMs: 0,
    sceneDetection: true,
    sceneThreshold: 0.3,
    maxKeyframesPerScene: 1,
    visionCaption: true,
    audioEvents: false,
    multimodalIndex: false,
    retrievalWindowMs: 30000,
    graph: emptyGraphConfig(),
    metadata: [],
  };
}

function emptyGraphConfig(): KnowledgeGraphConfig {
  return {
    enabled: false,
    entity_types: [],
    relation_types: [],
    instructions: "",
    examples: [],
  };
}

function normalizeGraphPropertyType(value: unknown): KnowledgeGraphPropertyType {
  const numberTypes: Record<number, KnowledgeGraphPropertyType> = {
    1: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_STRING",
    2: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_NUMBER",
    3: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_INTEGER",
    4: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_BOOLEAN",
    5: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATE",
    6: "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATETIME",
  };
  if (typeof value === "number" && numberTypes[value]) return numberTypes[value];
  if (typeof value === "string" && value.startsWith("KNOWLEDGE_GRAPH_PROPERTY_TYPE_")) {
    return value as KnowledgeGraphPropertyType;
  }
  return "KNOWLEDGE_GRAPH_PROPERTY_TYPE_STRING";
}

function normalizeGraphProperties(values?: KnowledgeGraphPropertySchema[]) {
  return (values || []).map((property) => ({
    key: property.key || "",
    name: property.name || "",
    type: normalizeGraphPropertyType(property.type),
    required: Boolean(property.required),
    multiple: Boolean(property.multiple),
    enum_values: [...(property.enum_values || [])],
    description: property.description || "",
  }));
}

function normalizeGraphConfig(value?: KnowledgeGraphConfig): KnowledgeGraphConfig {
  if (!value) return emptyGraphConfig();
  return {
    enabled: Boolean(value.enabled),
    instructions: value.instructions || "",
    examples: (value.examples || []).map((example) => ({
      text: example.text || "",
      entities: [...(example.entities || [])],
      relations: [...(example.relations || [])],
    })),
    entity_types: (value.entity_types || []).map((entity) => ({
      key: entity.key || "",
      name: entity.name || "",
      description: entity.description || "",
      properties: normalizeGraphProperties(entity.properties),
    })),
    relation_types: (value.relation_types || []).map((relation) => ({
      key: relation.key || "",
      name: relation.name || "",
      description: relation.description || "",
      source_entity_types: [...(relation.source_entity_types || [])],
      target_entity_types: [...(relation.target_entity_types || [])],
      directed: Boolean(relation.directed),
      prior_weight: Number(relation.prior_weight || 0),
      properties: normalizeGraphProperties(relation.properties),
    })),
  };
}

function resetForm(next = emptyForm()) {
  Object.assign(form, next);
}

function resetErrors() {
  delete errors.name;
  modelFields.forEach((field) => delete errors[field]);
}

function modelValue(value: unknown) {
  return typeof value === "string" && value ? value : "none";
}

function addMetadata() {
  form.metadata.push({ key: "", name: "", type: "string", filterable: true });
}

function goBack() {
  void router.push("/mindcore/knowledge");
}

function processorOptions(integrations: Integration[], type: string): ModelOption[] {
  return integrations.flatMap((integration) =>
    (integration.capabilities || [])
      .filter(
        (capability) =>
          isIntegrationRuntimeEnabled(integration) &&
          capability.category === CAPABILITY_CATEGORY.PROCESSOR &&
          capability.capability_type === type &&
          isCapabilityRuntimeEnabled(capability)
      )
      .map((capability) => ({
        label: `${integration.name || integration.provider_key} / ${
          capability.name || capability.external_id
        }`,
        value: runtimeModelReference(integration, capability),
      }))
  );
}

async function loadModels() {
  const result = await ListIntegrations({
    page: 1,
    page_size: 100,
    status: INTEGRATION_STATUS.ACTIVE,
  });
  const integrations = await Promise.all(
    (result.items || []).map((item) => GetIntegration(item.id))
  );
  embeddingOptions.value = integrationToRuntimeModelOptions(integrations, { type: "embedding" });
  visionOptions.value = integrationToRuntimeModelOptions(integrations, { type: "chat" }).filter(
    (option) => option.imageSupport
  );
  speechOptions.value = processorOptions(integrations, "asr");
  ocrOptions.value = processorOptions(integrations, "ocr");
  documentParserOptions.value = processorOptions(integrations, "document_parse");
  graphOptions.value = integrationToRuntimeModelOptions(integrations, { type: "chat" });
  audioEventOptions.value = processorOptions(integrations, "audio_event");
  multimodalEmbeddingOptions.value = integrationToRuntimeModelOptions(integrations, {
    type: "embedding",
  }).filter((option) => {
    const modalities = new Set(option.inputModalities || []);
    return (
      modalities.has("text") &&
      modalities.has("audio") &&
      modalities.has("image")
    );
  });
}

function optionExists(value: string, options: ModelOption[]) {
  return value !== "none" && options.some((option) => option.value === value);
}

function validateOptionalModel(
  field: ModelField,
  value: string,
  options: ModelOption[],
  label: string
) {
  if (value !== "none" && !optionExists(value, options)) {
    errors[field] = `${label}不可用，请重新选择`;
  }
}

function validateForm() {
  resetErrors();
  if (!form.name.trim()) errors.name = "请输入名称";

  if (form.embeddingModel === "none") {
    errors.embeddingModel = "请选择向量模型";
  } else if (!optionExists(form.embeddingModel, embeddingOptions.value)) {
    errors.embeddingModel = "向量模型不可用，请重新选择";
  }

  if (showMultimodal.value) {
    validateOptionalModel("visionModel", form.visionModel, visionOptions.value, "视觉模型");
    validateOptionalModel("speechModel", form.speechModel, speechOptions.value, "语音模型");
    validateOptionalModel("ocrModel", form.ocrModel, ocrOptions.value, "OCR 能力");
    validateOptionalModel(
      "documentParserModel",
      form.documentParserModel,
      documentParserOptions.value,
      "文档解析能力"
    );
    validateOptionalModel(
      "audioEventModel",
      form.audioEventModel,
      audioEventOptions.value,
      "音频事件模型"
    );
    validateOptionalModel(
      "multimodalEmbeddingModel",
      form.multimodalEmbeddingModel,
      multimodalEmbeddingOptions.value,
      "多模态向量模型"
    );
    if (form.mediaEnabled) {
      if (form.speechModel === "none") errors.speechModel = "启用音视频知识后必须选择语音模型";
      if (form.visionCaption && form.visionModel === "none") {
        errors.visionModel = "启用视觉描述后必须选择视觉模型";
      }
      if (form.audioEvents && form.audioEventModel === "none") {
        errors.audioEventModel = "启用音频事件后必须选择音频事件模型";
      }
      if (form.multimodalIndex && form.multimodalEmbeddingModel === "none") {
        errors.multimodalEmbeddingModel = "启用多模态索引后必须选择多模态向量模型";
      }
    }
  }
  if (form.graph.enabled) {
    if (form.graphModel === "none") {
      errors.graphModel = "请选择图谱抽取模型";
    } else if (!optionExists(form.graphModel, graphOptions.value)) {
      errors.graphModel = "图谱抽取模型不可用，请重新选择";
    }
  }

  if (modelFields.some((field) => Boolean(errors[field]))) tab.value = "models";
  return !errors.name && !modelFields.some((field) => Boolean(errors[field]));
}

async function initPage() {
  const currentGeneration = ++loadGeneration;
  loading.value = true;
  tab.value = "processing";
  resetForm();
  resetErrors();
  try {
    await loadModels();
    if (currentGeneration !== loadGeneration) return;
    if (!knowledgeId.value) return;
    const current = await GetKnowledge(knowledgeId.value);
    if (currentGeneration !== loadGeneration) return;
    const processing = current.processing_config || {};
    const media = processing.media;
    const bindings = current.model_bindings || {};
    resetForm({
      id: current.id,
      name: current.name,
      type: current.type,
      parentChild: processing.parent_child,
      chunkSize: processing.chunk_size || 800,
      chunkOverlap: processing.chunk_overlap,
      parentChunkSize: processing.parent_chunk_size || 2400,
      embeddingModel: modelValue(bindings.embedding),
      visionModel: modelValue(bindings.vision),
      speechModel: modelValue(bindings.asr),
      ocrModel: modelValue(bindings.ocr),
      documentParserModel: modelValue(bindings.document_parse),
      graphModel: modelValue(bindings.graph_extract),
      audioEventModel: modelValue(bindings.audio_event),
      multimodalEmbeddingModel: modelValue(bindings.multimodal_embedding),
      mediaEnabled: Boolean(media?.enabled),
      mediaLanguage: media?.language || "",
      diarization: media?.diarization ?? true,
      maxShardDurationMs: Number(media?.max_shard_duration_ms || 0),
      shardOverlapMs: Number(media?.shard_overlap_ms || 0),
      sceneDetection: media?.scene_detection ?? true,
      sceneThreshold: Number(media?.scene_threshold || 0.3),
      maxKeyframesPerScene: Number(media?.max_keyframes_per_scene || 1),
      visionCaption: media?.vision_caption ?? true,
      audioEvents: Boolean(media?.audio_events),
      multimodalIndex: Boolean(media?.multimodal_index),
      retrievalWindowMs: Number(media?.retrieval_window_ms || 30000),
      graph: normalizeGraphConfig(processing.graph),
      metadata: (current.metadata_schema || []).map((field) => Object.assign({}, field)),
    });
  } catch (error) {
    if (currentGeneration === loadGeneration) {
      toast.error(error instanceof Error ? error.message : "加载知识库配置失败");
    }
  } finally {
    if (currentGeneration === loadGeneration) {
      loading.value = false;
    }
  }
}

async function save() {
  if (!validateForm()) return;
  const metadata = form.metadata
    .filter((field) => field.key.trim() && field.name.trim())
    .map((field) => Object.assign({}, field, { key: field.key.trim(), name: field.name.trim() }));
  const processing_config = {
    parent_child: form.parentChild,
    chunk_size: form.chunkSize,
    chunk_overlap: form.chunkOverlap,
    parent_chunk_size: form.parentChunkSize,
    graph: form.graph,
    media: {
      enabled: showMultimodal.value && form.mediaEnabled,
      language: form.mediaLanguage.trim(),
      diarization: showMultimodal.value && form.mediaEnabled && form.diarization,
      max_shard_duration_ms: form.maxShardDurationMs,
      shard_overlap_ms: form.shardOverlapMs,
      scene_detection: showMultimodal.value && form.mediaEnabled && form.sceneDetection,
      scene_threshold: form.sceneThreshold,
      max_keyframes_per_scene: form.maxKeyframesPerScene,
      vision_caption:
        showMultimodal.value && form.mediaEnabled && form.sceneDetection && form.visionCaption,
      audio_events: showMultimodal.value && form.mediaEnabled && form.audioEvents,
      multimodal_index: showMultimodal.value && form.mediaEnabled && form.multimodalIndex,
      retrieval_window_ms: form.retrievalWindowMs,
    },
  };
  const model_bindings = {
    embedding: form.embeddingModel === "none" ? "" : form.embeddingModel,
    vision: showMultimodal.value && form.visionModel !== "none" ? form.visionModel : "",
    asr: showMultimodal.value && form.speechModel !== "none" ? form.speechModel : "",
    ocr: showMultimodal.value && form.ocrModel !== "none" ? form.ocrModel : "",
    document_parse:
      showMultimodal.value && form.documentParserModel !== "none" ? form.documentParserModel : "",
    graph_extract: form.graph.enabled && form.graphModel !== "none" ? form.graphModel : "",
    audio_event:
      showMultimodal.value && form.audioEventModel !== "none" ? form.audioEventModel : "",
    multimodal_embedding:
      showMultimodal.value && form.multimodalEmbeddingModel !== "none"
        ? form.multimodalEmbeddingModel
        : "",
  };
  saving.value = true;
  try {
    if (form.id) {
      await UpdateKnowledge(form.id, {
        name: form.name.trim(),
        type: form.type,
        processing_config,
        model_bindings,
        metadata_schema: metadata,
        replace_metadata_schema: true,
      });
    } else {
      await CreateKnowledge({
        name: form.name.trim(),
        type: form.type,
        processing_config,
        model_bindings,
        metadata_schema: metadata,
      });
    }
    toast.success("已保存");
    goBack();
  } finally {
    saving.value = false;
  }
}

watch(knowledgeId, () => {
  void initPage();
}, { immediate: true });

watch(
  () => form.type,
  (type) => {
    if (type !== "corpus") {
      form.visionModel = "none";
      form.speechModel = "none";
      form.ocrModel = "none";
      form.documentParserModel = "none";
      form.audioEventModel = "none";
      form.multimodalEmbeddingModel = "none";
      form.mediaEnabled = false;
    }
    modelFields.forEach((field) => delete errors[field]);
  }
);

watch(
  () => form.graph.enabled,
  (enabled) => {
    if (!enabled) form.graphModel = "none";
    delete errors.graphModel;
  }
);

watch(
  () => form.name,
  () => delete errors.name
);

modelFields.forEach((field) => {
  watch(
    () => form[field],
    () => delete errors[field]
  );
});
</script>
