<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent
      class="!h-[640px] !w-[960px] !max-h-[640px] !max-w-[960px] border border-border bg-background p-0 shadow-xl"
      @interact-outside.prevent
      @pointer-down-outside.prevent
    >
      <div class="flex h-full min-h-0 w-full flex-col overflow-hidden rounded-lg bg-background">
        <DialogHeader class="shrink-0 px-5 py-4 pr-12 text-left">
          <div class="space-y-1.5">
            <DialogTitle class="text-xl font-semibold tracking-tight text-foreground">
              {{ formValue.id ? '编辑知识库' : '创建新知识库' }}
            </DialogTitle>
            <p class="text-sm text-muted-foreground">
              配置知识库的基础信息、模型、分块与图谱规则。
            </p>
          </div>
        </DialogHeader>

        <div v-if="loading" class="flex min-h-[420px] items-center justify-center">
          <div class="flex items-center gap-3 text-sm text-muted-foreground">
            <Spinner class="h-4 w-4" />
            <span>请稍候...</span>
          </div>
        </div>

        <form
          v-else
          class="flex min-h-0 flex-1 flex-col overflow-hidden"
          @submit.prevent="confirmForm"
        >
          <Tabs v-model="activeTab" class="flex min-h-0 flex-1 flex-col overflow-hidden">
            <div class="shrink-0 border-b border-border px-4 py-2">
              <TabsList>
                <TabsTrigger
                  value="basic"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <CircleHelp class="h-4 w-4" /> 基本信息
                </TabsTrigger>
                <TabsTrigger
                  value="model"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <Database class="h-4 w-4" /> 模型配置
                </TabsTrigger>
                <TabsTrigger
                  v-if="formValue.type === 'document'"
                  value="chunking"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <Blocks class="h-4 w-4" /> 分块设置
                </TabsTrigger>
                <TabsTrigger
                  v-if="formValue.type === 'document'"
                  value="graph"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <Share2 class="h-4 w-4" /> 知识图谱
                </TabsTrigger>
                <TabsTrigger
                  v-if="formValue.type === 'document'"
                  value="advanced"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <Settings2 class="h-4 w-4" /> 高级设置
                </TabsTrigger>
                <TabsTrigger
                  v-if="formValue.type === 'faq'"
                  value="faq"
                  class="[&>span]:!flex [&>span]:items-center [&>span]:gap-1.5"
                >
                  <MessageSquareQuote class="h-4 w-4" /> FAQ 设置
                </TabsTrigger>
              </TabsList>
            </div>

            <div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
              <TabsContent value="basic" class="mt-0 min-h-0 flex-1 overflow-hidden px-4 pb-4 pt-4">
                <ScrollArea class="h-full">
                  <div class="w-full space-y-4">
                    <SectionCard
                      title="基本配置"
                      description="设置知识库的名称、类型及描述信息，这是知识库的基础属性。"
                    >
                      <template #default>
                        <div class="space-y-6">
                          <FieldBlock
                            label="名称"
                            hint="为知识库起一个易于识别的名称"
                            :required="true"
                            :error="errors.name"
                          >
                            <Input
                              v-model="formValue.name"
                              placeholder="例如：产品技术文档"
                              class="h-11 rounded-lg"
                            />
                          </FieldBlock>

                          <Separator />

                          <FieldBlock
                            label="知识库类型"
                            hint="文档型用于非结构化文件，问答型用于 FAQ 对"
                            :required="true"
                            :error="errors.type"
                          >
                            <div class="grid gap-3 md:grid-cols-2">
                              <button
                                type="button"
                                class="group relative flex h-24 items-center gap-4 overflow-hidden rounded-xl border-2 p-4 text-left transition-all"
                                :class="typeCardClass('document')"
                                @click="formValue.type = 'document'"
                              >
                                <div
                                  class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full"
                                  :class="typeIconClass('document')"
                                >
                                  <FileText class="h-6 w-6" />
                                </div>
                                <div class="flex flex-col">
                                  <span
                                    class="text-base font-bold"
                                    :class="typeTextClass('document')"
                                    >文档型</span
                                  >
                                  <span class="text-xs" :class="typeHintClass('document')"
                                    >支持 PDF、Word 等文档解析</span
                                  >
                                </div>
                                <div
                                  v-if="formValue.type === 'document'"
                                  class="absolute right-0 top-0 rounded-bl-xl bg-blue-500 p-1 shadow-sm"
                                >
                                  <Check class="h-4 w-4 text-white" />
                                </div>
                              </button>

                              <button
                                type="button"
                                class="group relative flex h-24 items-center gap-4 overflow-hidden rounded-xl border-2 p-4 text-left transition-all"
                                :class="typeCardClass('faq')"
                                @click="formValue.type = 'faq'"
                              >
                                <div
                                  class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full"
                                  :class="typeIconClass('faq')"
                                >
                                  <MessageSquareQuote class="h-6 w-6" />
                                </div>
                                <div class="flex flex-col">
                                  <span class="text-base font-bold" :class="typeTextClass('faq')"
                                    >问答型</span
                                  >
                                  <span class="text-xs" :class="typeHintClass('faq')"
                                    >Q&A 问答对精准匹配</span
                                  >
                                </div>
                                <div
                                  v-if="formValue.type === 'faq'"
                                  class="absolute right-0 top-0 rounded-bl-xl bg-blue-500 p-1 shadow-sm"
                                >
                                  <Check class="h-4 w-4 text-white" />
                                </div>
                              </button>
                            </div>
                          </FieldBlock>

                          <Separator />

                          <FieldBlock label="描述" hint="简要描述该知识库的内容和用途">
                            <Textarea
                              v-model="formValue.description"
                              placeholder="请输入描述..."
                              class="min-h-[112px] rounded-lg"
                            />
                          </FieldBlock>
                        </div>
                      </template>
                    </SectionCard>
                  </div>
                </ScrollArea>
              </TabsContent>

              <TabsContent value="model" class="mt-0 min-h-0 flex-1 overflow-hidden px-5 pb-5 pt-5">
                <ScrollArea class="h-full">
                  <div class="w-full space-y-5">
                    <SectionCard
                      title="AI 模型选择"
                      description="选择用于处理和理解知识库内容的 AI 模型。"
                    >
                      <template #default>
                        <div class="space-y-6">
                          <FieldBlock
                            label="LLM 大语言模型"
                            hint="用于生成摘要、回答问题和处理复杂指令"
                            :required="true"
                            :error="errors.summaryModelId"
                          >
                            <AppSelect
                              :model-value="formValue.summaryModelId"
                              placeholder="请选择模型"
                              :options="llmOptions"
                              @update:model-value="formValue.summaryModelId = $event"
                            />
                          </FieldBlock>

                          <Separator />

                          <FieldBlock
                            label="Embedding 嵌入模型"
                            hint="将文本转换为向量以支持语义搜索"
                            :required="true"
                            :error="errors.embeddingModelId"
                          >
                            <AppSelect
                              :model-value="formValue.embeddingModelId"
                              placeholder="请选择模型"
                              :options="embeddingOptions"
                              :disabled="!!formValue.id"
                              @update:model-value="formValue.embeddingModelId = $event"
                            />
                            <Alert
                              v-if="formValue.id"
                              class="mt-3 border-amber-200 bg-amber-50/80 text-amber-800"
                            >
                              <AlertDescription
                                >知识库中已有文件，为保证检索一致性，无法修改 Embedding
                                模型</AlertDescription
                              >
                            </Alert>
                          </FieldBlock>
                        </div>
                      </template>
                    </SectionCard>
                  </div>
                </ScrollArea>
              </TabsContent>

              <TabsContent
                v-if="formValue.type === 'document'"
                value="chunking"
                class="mt-0 min-h-0 flex-1 overflow-hidden px-5 pb-5 pt-5"
              >
                <ScrollArea class="h-full">
                  <div class="w-full space-y-5">
                    <SectionCard
                      title="文档分块策略"
                      description="合理的文档分块策略能显著提升检索的准确性和上下文连贯性。"
                    >
                      <template #default>
                        <div class="space-y-6">
                          <FieldBlock
                            label="分块大小"
                            hint="每个文档片段包含的最大字符数 (100-4000)"
                          >
                            <SliderField
                              :model-value="formValue.chunkingConfig.chunkSize"
                              :min="100"
                              :max="4000"
                              :step="50"
                              unit="字符"
                              @update:model-value="formValue.chunkingConfig.chunkSize = $event"
                            />
                          </FieldBlock>

                          <Separator />

                          <FieldBlock
                            label="分块重叠"
                            hint="相邻分块间的重叠字符数，保持语义连贯性 (0-500)"
                          >
                            <SliderField
                              :model-value="formValue.chunkingConfig.chunkOverlap"
                              :min="0"
                              :max="500"
                              :step="10"
                              unit="字符"
                              @update:model-value="formValue.chunkingConfig.chunkOverlap = $event"
                            />
                          </FieldBlock>

                          <Separator />

                          <FieldBlock label="分隔符优先级" hint="按顺序尝试使用的文档切分符号">
                            <div class="space-y-3">
                              <div class="flex flex-wrap gap-2">
                                <button
                                  v-for="option in separatorOptions"
                                  :key="option.value"
                                  type="button"
                                  class="rounded-md border px-3 py-1.5 text-xs transition-colors"
                                  :class="
                                    formValue.chunkingConfig.separators.includes(option.value)
                                      ? 'border-primary bg-primary/10 text-primary'
                                      : 'border-border bg-background text-muted-foreground hover:bg-accent'
                                  "
                                  @click="toggleSeparator(option.value)"
                                >
                                  {{ option.label }}
                                </button>
                              </div>
                              <div class="flex gap-2">
                                <Input
                                  v-model="customSeparator"
                                  placeholder="输入自定义分隔符后点击添加"
                                  @keydown.enter.prevent="addCustomSeparator"
                                />
                                <Button type="button" variant="outline" @click="addCustomSeparator"
                                  >添加</Button
                                >
                              </div>
                              <div class="flex flex-wrap gap-2">
                                <Badge
                                  v-for="separator in formValue.chunkingConfig.separators"
                                  :key="separator"
                                  variant="secondary"
                                  class="flex items-center gap-1 rounded-md px-2.5 py-1"
                                >
                                  <span>{{ formatSeparator(separator) }}</span>
                                  <button
                                    type="button"
                                    class="rounded-sm hover:text-destructive"
                                    @click="removeSeparator(separator)"
                                  >
                                    <X class="h-3 w-3" />
                                  </button>
                                </Badge>
                              </div>
                            </div>
                          </FieldBlock>
                        </div>
                      </template>
                    </SectionCard>
                  </div>
                </ScrollArea>
              </TabsContent>

              <TabsContent
                v-if="formValue.type === 'document'"
                value="graph"
                class="mt-0 min-h-0 flex-1 overflow-hidden px-5 pb-5 pt-5"
              >
                <ScrollArea class="h-full">
                  <div class="w-full space-y-4">
                    <SectionCard
                      title="知识图谱"
                      description="配置知识图谱抽取参数，构建实体关系网络。"
                    >
                      <template #default>
                        <div class="space-y-6">
                          <div
                            class="flex items-center justify-between gap-6 rounded-2xl border border-border/70 bg-card/80 p-5 shadow-sm"
                          >
                            <div class="space-y-1">
                              <div class="text-sm font-medium text-gray-800">启用知识图谱</div>
                              <div class="text-xs text-muted-foreground"
                                >是否启用知识图谱构建功能</div
                              >
                            </div>
                            <div class="flex items-center gap-3">
                              <span class="text-xs text-muted-foreground">
                                {{ graphEnabled ? '开启' : '关闭' }}
                              </span>
                              <Switch v-model="graphEnabled" />
                            </div>
                          </div>

                          <template v-if="graphEnabled">
                            <Separator />

                            <FieldBlock
                              label="关系类型"
                              hint="定义要提取的关系类型标签，可自定义添加"
                            >
                              <div class="space-y-3">
                                <div class="flex gap-2">
                                  <Input
                                    v-model="graphTagInput"
                                    placeholder="输入关系类型后回车添加"
                                    @keydown.enter.prevent="addGraphTag"
                                  />
                                  <Button type="button" variant="outline" @click="addGraphTag"
                                    >添加</Button
                                  >
                                  <Button
                                    type="button"
                                    variant="outline"
                                    @click="generateRandomTags"
                                    class="shrink-0"
                                    >生成示例标签</Button
                                  >
                                </div>
                                <div class="flex flex-wrap gap-2">
                                  <Badge
                                    v-for="tag in localGraphExtract.tags"
                                    :key="tag"
                                    variant="secondary"
                                    class="flex items-center gap-1 rounded-md px-2.5 py-1"
                                  >
                                    <span>{{ tag }}</span>
                                    <button
                                      type="button"
                                      class="rounded-sm hover:text-destructive"
                                      @click="removeGraphTag(tag)"
                                    >
                                      <X class="h-3 w-3" />
                                    </button>
                                  </Badge>
                                </div>
                              </div>
                            </FieldBlock>

                            <Separator />

                            <FieldBlock label="示例文本" hint="用于测试实体关系提取的示例文本">
                              <div class="space-y-3">
                                <Textarea
                                  v-model="localGraphExtract.text"
                                  placeholder="请输入示例文本"
                                  class="min-h-[144px] rounded-lg"
                                />
                                <div class="flex gap-2">
                                  <Button
                                    type="button"
                                    variant="outline"
                                    @click="generateRandomText"
                                    >生成随机文本</Button
                                  >
                                </div>
                              </div>
                            </FieldBlock>

                            <Separator />

                            <div class="space-y-4">
                              <div class="space-y-1">
                                <div class="text-2xl font-semibold tracking-tight">管理实体</div>
                                <div class="text-sm text-muted-foreground">添加或删除实体节点</div>
                              </div>
                              <div class="flex items-center justify-between">
                                <div>
                                  <div class="text-base font-medium">实体列表</div>
                                  <div class="text-xs text-muted-foreground"
                                    >从文本中提取的实体及其属性</div
                                  >
                                </div>
                                <Button type="button" size="sm" @click="addNode">
                                  <Plus class="h-4 w-4" />
                                  添加实体
                                </Button>
                              </div>

                              <div class="space-y-4">
                                <div
                                  v-for="(node, index) in localGraphExtract.nodes"
                                  :key="index"
                                  class="rounded-2xl border border-border/70 bg-card/90 p-4 shadow-sm"
                                >
                                  <div class="mb-3 flex items-start gap-3">
                                    <div class="pt-2 text-primary">
                                      <User class="h-4 w-4" />
                                    </div>
                                    <Input
                                      v-model="node.name"
                                      placeholder="实体名称"
                                      class="flex-1 rounded-md"
                                    />
                                    <Button
                                      type="button"
                                      size="icon-sm"
                                      variant="ghost"
                                      class="text-destructive hover:text-destructive"
                                      @click="removeNode(index)"
                                    >
                                      <Trash2 class="h-4 w-4" />
                                    </Button>
                                  </div>
                                  <div class="space-y-2 pl-7">
                                    <div
                                      v-for="(attr, attrIndex) in node.attributes"
                                      :key="attrIndex"
                                      class="flex items-center gap-2"
                                    >
                                      <Input
                                        v-model="node.attributes[attrIndex]"
                                        placeholder="属性描述"
                                        class="h-8 rounded-md"
                                      />
                                      <Button
                                        type="button"
                                        size="icon-sm"
                                        variant="ghost"
                                        @click="removeAttribute(index, attrIndex)"
                                      >
                                        <X class="h-4 w-4" />
                                      </Button>
                                    </div>
                                    <Button
                                      type="button"
                                      size="sm"
                                      variant="outline"
                                      class="w-20"
                                      @click="addAttribute(index)"
                                    >
                                      添加属性
                                    </Button>
                                  </div>
                                </div>
                              </div>
                            </div>

                            <Separator />

                            <div class="space-y-4">
                              <div class="space-y-1">
                                <div class="text-2xl font-semibold tracking-tight">管理关系</div>
                                <div class="text-sm text-muted-foreground"
                                  >添加或删除实体间的关系</div
                                >
                              </div>
                              <div class="flex items-center justify-between">
                                <div>
                                  <div class="text-base font-medium">关系列表</div>
                                  <div class="text-xs text-muted-foreground"
                                    >定义实体之间的关系连接</div
                                  >
                                </div>
                                <Button type="button" size="sm" @click="addRelation">
                                  <Plus class="h-4 w-4" />
                                  添加关系
                                </Button>
                              </div>

                              <div class="space-y-3">
                                <div
                                  v-for="(relation, index) in localGraphExtract.relations"
                                  :key="index"
                                  class="grid items-center gap-3 rounded-2xl border border-border/70 bg-card/90 p-4 shadow-sm md:grid-cols-[1fr_auto_1fr_auto_1fr_auto]"
                                >
                                  <AppSelect
                                    :model-value="relation.node1"
                                    placeholder="源实体"
                                    :options="nodeOptions"
                                    @update:model-value="relation.node1 = $event"
                                  />
                                  <ArrowRight class="mx-auto h-4 w-4 text-muted-foreground" />
                                  <Input
                                    v-model="relation.type"
                                    placeholder="关系（可自定义）"
                                    class="rounded-md"
                                  />
                                  <ArrowRight class="mx-auto h-4 w-4 text-muted-foreground" />
                                  <AppSelect
                                    :model-value="relation.node2"
                                    placeholder="目标实体"
                                    :options="nodeOptions"
                                    @update:model-value="relation.node2 = $event"
                                  />
                                  <Button
                                    type="button"
                                    size="icon-sm"
                                    variant="ghost"
                                    class="text-destructive hover:text-destructive"
                                    @click="removeRelation(index)"
                                  >
                                    <Trash2 class="h-4 w-4" />
                                  </Button>
                                </div>
                              </div>
                            </div>

                            <Separator />

                            <div class="space-y-4">
                              <div class="space-y-1">
                                <div class="text-2xl font-semibold tracking-tight">提取操作</div>
                                <div class="text-sm text-muted-foreground"
                                  >执行实体关系提取或管理示例数据</div
                                >
                              </div>
                              <div class="flex flex-wrap gap-3">
                                <Button type="button" class="shadow-sm" @click="startExtraction"
                                  >开始提取</Button
                                >
                                <Button type="button" variant="outline" @click="defaultExample"
                                  >默认示例</Button
                                >
                                <Button type="button" variant="outline" @click="clearExample"
                                  >清除示例</Button
                                >
                              </div>
                            </div>
                          </template>
                        </div>
                      </template>
                    </SectionCard>
                  </div>
                </ScrollArea>
              </TabsContent>

              <TabsContent
                v-if="formValue.type === 'document'"
                value="advanced"
                class="mt-0 min-h-0 flex-1 overflow-hidden px-5 pb-5 pt-5"
              >
                <ScrollArea class="h-full">
                  <div class="w-full space-y-4">
                    <FeaturePanel
                      title="AI 问题生成"
                      description="预先生成相关问题，提高复杂查询的召回率（会增加处理时间）"
                      :enabled="questionGenerationEnabled"
                      @update:enabled="questionGenerationEnabled = $event"
                    >
                      <FieldBlock label="生成数量 (每分块)">
                        <div class="flex max-w-[240px] items-center gap-3">
                          <NumberField
                            v-model="formValue.questionGenerationConfig.questionCount"
                            :min="1"
                            :max="10"
                          >
                            <NumberFieldInput class="rounded-lg" />
                          </NumberField>
                          <span class="shrink-0 text-sm text-muted-foreground">个问题</span>
                        </div>
                      </FieldBlock>
                    </FeaturePanel>

                    <FeaturePanel
                      title="多模态理解"
                      description="启用图片、视频内容的解析与理解能力"
                      :enabled="multimodalEnabled"
                      @update:enabled="multimodalEnabled = $event"
                    >
                      <FieldBlock
                        label="视觉模型"
                        hint="用于解析图片、图表及视频帧内容的多模态模型"
                        :required="true"
                        :error="errors.vllmModelId"
                      >
                        <AppSelect
                          :model-value="formValue.multimodalConfig.vllmModelId"
                          placeholder="选择视觉模型"
                          :options="vlmOptions"
                          @update:model-value="formValue.multimodalConfig.vllmModelId = $event"
                        />
                      </FieldBlock>
                    </FeaturePanel>
                  </div>
                </ScrollArea>
              </TabsContent>

              <TabsContent
                v-if="formValue.type === 'faq'"
                value="faq"
                class="mt-0 min-h-0 flex-1 overflow-hidden px-5 pb-5 pt-5"
              >
                <ScrollArea class="h-full">
                  <div class="w-full space-y-5">
                    <SectionCard
                      title="问答策略"
                      description="配置 FAQ 知识库的索引模式，平衡检索精度与存储消耗。"
                    >
                      <template #default>
                        <div class="space-y-6">
                          <FieldBlock
                            label="内容索引范围"
                            hint="决定哪些内容会被向量化并参与检索"
                            :required="true"
                          >
                            <SegmentedChoices
                              :model-value="formValue.faqConfig.indexMode"
                              :options="faqIndexModeOptions"
                              @update:model-value="formValue.faqConfig.indexMode = $event"
                            />
                          </FieldBlock>

                          <Separator />

                          <FieldBlock
                            label="相似问处理"
                            hint="合并索引节省空间，分别索引提高匹配精度"
                            :required="true"
                          >
                            <SegmentedChoices
                              :model-value="formValue.faqConfig.questionIndexMode"
                              :options="faqQuestionModeOptions"
                              @update:model-value="formValue.faqConfig.questionIndexMode = $event"
                            />
                          </FieldBlock>

                          <Alert class="border-slate-200 bg-slate-50/80">
                            <AlertDescription class="flex items-start gap-2">
                              <CircleHelp class="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                              <span
                                >FAQ
                                条目包含标准问、相似问、反例和多个答案。您可以在创建后在详情页中批量导入或逐条编辑。</span
                              >
                            </AlertDescription>
                          </Alert>
                        </div>
                      </template>
                    </SectionCard>
                  </div>
                </ScrollArea>
              </TabsContent>
            </div>
          </Tabs>

          <DialogFooter class="shrink-0 px-5 py-3">
            <div class="flex justify-end gap-3">
              <Button
                type="button"
                variant="outline"
                size="lg"
                class="rounded-lg px-6"
                @click="closeForm"
                >取消</Button
              >
              <LoadingButton
                type="submit"
                :loading="formBtnLoading"
                size="lg"
                class="rounded-lg px-6"
              >
                确认{{ formValue.id ? '保存' : '创建' }}
              </LoadingButton>
            </div>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, defineComponent, h, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { UpdateKnowledge, CreateKnowledge, GetKnowledge } from '@/api/mindcore/v1/knowledge';
import { ListModels, type Integration, type IntegrationItem } from '@/api/mindcore/v1/integration';
import { State, newState } from '../data';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import {
  Dialog,
  DialogFooter,
  DialogHeader,
  DialogScrollContent,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';
import { Slider } from '@/components/ui/slider';
import { Spinner } from '@/components/ui/spinner';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { useDictStore } from '@/store/modules/dict';
import {
  ArrowRight,
  Blocks,
  Check,
  CircleHelp,
  Database,
  FileText,
  MessageSquareQuote,
  Plus,
  Share2,
  Settings2,
  Trash2,
  User,
  X,
} from 'lucide-vue-next';

interface SelectOption {
  label: string;
  value: string;
}

const emit = defineEmits(['reloadTable']);
const dictStore = useDictStore();

const loading = ref(false);
const showModal = ref(false);
const activeTab = ref('basic');
const customSeparator = ref('');
const graphTagInput = ref('');

const formValue = ref<State>(newState(null));
const formBtnLoading = ref(false);
const llmOptions = ref<SelectOption[]>([]);
const vlmOptions = ref<SelectOption[]>([]);
const embeddingOptions = ref<SelectOption[]>([]);
const errors = ref<Record<string, string>>({});

const localGraphExtract = ref({
  text: '',
  tags: [] as string[],
  nodes: [] as Array<{ name: string; attributes: string[] }>,
  relations: [] as Array<{ node1: string; node2: string; type: string }>,
});

const separatorOptions: SelectOption[] = [
  { label: '双换行 (\\n\\n)', value: '\n\n' },
  { label: '单换行 (\\n)', value: '\n' },
  { label: '中文句号 (。)', value: '。' },
  { label: '中文感叹号 (！)', value: '！' },
  { label: '中文问号 (？)', value: '？' },
  { label: '英文分号 (;)', value: ';' },
  { label: '中文分号 (；)', value: '；' },
];

const faqIndexModeOptions = [
  { label: '仅问题', value: 'question_only' },
  { label: '问答对', value: 'qa_pair' },
];

const faqQuestionModeOptions = [
  { label: '合并索引', value: 'merged' },
  { label: '分别索引', value: 'separate' },
];

const nodeOptions = computed(() =>
  localGraphExtract.value.nodes
    .filter((node) => !!node.name)
    .map((node) => ({ label: node.name, value: node.name }))
);

const graphTagOptions = computed(() =>
  localGraphExtract.value.tags.map((tag) => ({ label: tag, value: tag }))
);

const graphEnabled = computed({
  get: () => formValue.value.nodeExtractConfig.enabled,
  set: (checked: boolean) => {
    formValue.value.nodeExtractConfig.enabled = checked;

    if (!checked) return;

    localGraphExtract.value = {
      text: formValue.value.nodeExtractConfig.text || '',
      tags: [...(formValue.value.nodeExtractConfig.tags || [])],
      nodes: formValue.value.nodeExtractConfig.nodes.map((node) => ({
        name: node.name,
        attributes: [...(node.attributes || [])],
      })),
      relations: formValue.value.nodeExtractConfig.relations.map((relation) => ({
        node1: relation.node1,
        node2: relation.node2,
        type: relation.type,
      })),
    };
  },
});

const questionGenerationEnabled = computed({
  get: () => formValue.value.questionGenerationConfig.enabled,
  set: (checked: boolean) => {
    formValue.value.questionGenerationConfig.enabled = checked;
  },
});

const multimodalEnabled = computed({
  get: () => formValue.value.multimodalConfig.enabled,
  set: (checked: boolean) => {
    formValue.value.multimodalConfig.enabled = checked;
  },
});

const FieldBlock = defineComponent({
  name: 'FieldBlock',
  props: {
    label: { type: String, required: true },
    hint: { type: String, default: '' },
    error: { type: String, default: '' },
    required: { type: Boolean, default: false },
  },
  setup(props, { slots }) {
    return () =>
      h('div', { class: 'space-y-2' }, [
        h('div', { class: 'space-y-0.5' }, [
          h('div', { class: 'text-sm font-medium text-foreground' }, [
            props.label,
            props.required ? h('span', { class: 'ml-1 text-red-500' }, '*') : null,
          ]),
          props.hint
            ? h('div', { class: 'text-xs leading-4 text-muted-foreground' }, props.hint)
            : null,
        ]),
        slots.default?.(),
        props.error
          ? h('div', { class: 'text-xs font-medium text-destructive' }, props.error)
          : null,
      ]);
  },
});

const SectionCard = defineComponent({
  name: 'SectionCard',
  props: {
    title: { type: String, required: true },
    description: { type: String, required: true },
  },
  setup(props, { slots }) {
    return () =>
      h(
        'div',
        {
          class: 'overflow-hidden rounded-lg border border-border bg-card shadow-sm',
        },
        [
          h('div', { class: 'border-b border-border bg-muted/30 px-4 py-3' }, [
            h(
              'div',
              {
                class: 'text-base font-semibold tracking-tight text-foreground',
              },
              props.title
            ),
            h('div', { class: 'text-xs leading-4 text-muted-foreground' }, props.description),
          ]),
          h('div', { class: 'px-4 py-4' }, slots.default?.()),
        ]
      );
  },
});

const AppSelect = defineComponent({
  name: 'AppSelect',
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '请选择' },
    disabled: { type: Boolean, default: false },
    options: {
      type: Array as () => SelectOption[],
      default: () => [],
    },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () =>
      h(
        Select,
        {
          modelValue: props.modelValue,
          disabled: props.disabled,
          'onUpdate:modelValue': (value: string) => emit('update:modelValue', value),
        },
        {
          default: () => [
            h(
              SelectTrigger,
              { class: 'h-11 rounded-lg border-border bg-background' },
              {
                default: () => h(SelectValue, { placeholder: props.placeholder }),
              }
            ),
            h(
              SelectContent,
              {},
              {
                default: () =>
                  h(
                    SelectGroup,
                    {},
                    {
                      default: () =>
                        props.options.map((option) =>
                          h(
                            SelectItem,
                            { value: option.value, key: option.value },
                            () => option.label
                          )
                        ),
                    }
                  ),
              }
            ),
          ],
        }
      );
  },
});

const SliderField = defineComponent({
  name: 'SliderField',
  props: {
    modelValue: { type: Number, required: true },
    min: { type: Number, required: true },
    max: { type: Number, required: true },
    step: { type: Number, default: 1 },
    unit: { type: String, default: '' },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () =>
      h('div', { class: 'rounded-xl border border-border bg-muted/30 p-4' }, [
        h('div', { class: 'flex items-center gap-4' }, [
          h(Slider, {
            class: 'flex-1',
            min: props.min,
            max: props.max,
            step: props.step,
            modelValue: [props.modelValue],
            'onUpdate:modelValue': (value: number[]) =>
              emit('update:modelValue', value[0] ?? props.min),
          }),
          h(
            'div',
            {
              class:
                'w-28 rounded-lg border border-border bg-background px-3 py-2 text-center font-mono text-sm font-semibold text-primary',
            },
            `${props.modelValue} ${props.unit}`
          ),
        ]),
      ]);
  },
});

const FeaturePanel = defineComponent({
  name: 'FeaturePanel',
  props: {
    title: { type: String, required: true },
    description: { type: String, required: true },
    enabled: { type: Boolean, required: true },
  },
  emits: ['update:enabled'],
  setup(props, { emit, slots }) {
    return () =>
      h(
        'div',
        {
          class: 'overflow-hidden rounded-xl border border-border bg-card shadow-sm',
        },
        [
          h(
            'div',
            {
              class: 'flex items-center justify-between gap-5 bg-muted/30 px-5 py-4',
            },
            [
              h('div', { class: 'pr-8' }, [
                h(
                  'div',
                  {
                    class: 'mb-1 text-base font-semibold tracking-tight text-foreground',
                  },
                  props.title
                ),
                h('div', { class: 'text-sm leading-6 text-muted-foreground' }, props.description),
              ]),
              h('div', { class: 'flex items-center gap-3' }, [
                h(
                  'span',
                  {
                    class:
                      'inline-flex rounded-full border border-border bg-background px-2.5 py-1 text-[11px] font-medium text-muted-foreground',
                  },
                  props.enabled ? '开启' : '关闭'
                ),
                h(Switch, {
                  modelValue: props.enabled,
                  'onUpdate:modelValue': (value: boolean) => emit('update:enabled', value),
                }),
              ]),
            ]
          ),
          props.enabled
            ? h('div', { class: 'border-t border-border px-5 py-5' }, slots.default?.())
            : null,
        ]
      );
  },
});

const SegmentedChoices = defineComponent({
  name: 'SegmentedChoices',
  props: {
    modelValue: { type: String, required: true },
    options: {
      type: Array as () => SelectOption[],
      default: () => [],
    },
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () =>
      h('div', { class: 'grid gap-3 md:grid-cols-2' }, [
        ...props.options.map((option) =>
          h(
            Button,
            {
              type: 'button',
              variant: props.modelValue === option.value ? 'default' : 'outline',
              class: 'justify-center rounded-lg border-border py-5 text-sm transition-all',
              onClick: () => emit('update:modelValue', option.value),
            },
            () => option.label
          )
        ),
      ]);
  },
});

async function loadModels() {
  dictStore.loadOptions(['model_type']);
  const modelRes = await ListModels({ page: 1, page_size: 100, integration_type: 'model' });
  const modelOptions = flattenModelItems(modelRes.items || []);

  llmOptions.value = modelOptions.filter(option => option.type === 'chat_model').map(toSelectOption);
  embeddingOptions.value = modelOptions.filter(option => option.type === 'embedding_model').map(toSelectOption);
  vlmOptions.value = modelOptions.filter(option => option.type === 'vision_model' || option.type === 'chat_model').map(toSelectOption);
}

function flattenModelItems(integrations: Integration[]) {
  return integrations.flatMap((integration) => {
    const providerLabel = integration.provider_type || integration.name;
    return (integration.items || []).map((item: IntegrationItem) => {
      let type = 'chat_model';
      try {
        const data = JSON.parse(item.data || '{}');
        type = data.type || type;
      } catch {
        // keep default
      }
      return {
        type,
        label: `${providerLabel} / ${item.name}`,
        value: `${providerLabel}/${item.item_key}`,
      };
    });
  });
}

function toSelectOption(option: { label: string; value: string }): SelectOption {
  return { label: option.label, value: option.value };
}

function resetErrors() {
  errors.value = {};
}

function validateForm() {
  const nextErrors: Record<string, string> = {};

  if (!formValue.value.name.trim()) nextErrors.name = '请输入名称';
  if (!formValue.value.type) nextErrors.type = '请选择知识库类型';
  if (!formValue.value.summaryModelId) nextErrors.summaryModelId = '请选择摘要模型';
  if (!formValue.value.embeddingModelId) nextErrors.embeddingModelId = '请选择 Embedding 模型';

  if (formValue.value.type === 'document') {
    if (formValue.value.multimodalConfig.enabled && !formValue.value.multimodalConfig.vllmModelId) {
      nextErrors.vllmModelId = '请选择视觉模型';
    }
  }

  errors.value = nextErrors;
  return Object.keys(nextErrors).length === 0;
}

async function confirmForm() {
  formValue.value.nodeExtractConfig.text = localGraphExtract.value.text;
  formValue.value.nodeExtractConfig.tags = [...localGraphExtract.value.tags];
  formValue.value.nodeExtractConfig.nodes = localGraphExtract.value.nodes.map((node) => ({
    name: node.name,
    attributes: [...node.attributes],
  }));
  formValue.value.nodeExtractConfig.relations = localGraphExtract.value.relations.map(
    (relation) => ({
      node1: relation.node1,
      node2: relation.node2,
      type: relation.type,
    })
  );

  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }

  formBtnLoading.value = true;
  const isEdit = !!formValue.value.id;

  try {
    const extraConfig = JSON.stringify({
      faqConfig: formValue.value.faqConfig,
      chunkingConfig: formValue.value.chunkingConfig,
      multimodalConfig: formValue.value.multimodalConfig,
      nodeExtractConfig: formValue.value.nodeExtractConfig,
      questionGenerationConfig: formValue.value.questionGenerationConfig,
    });

    if (isEdit) {
      await UpdateKnowledge(formValue.value.id, {
        name: formValue.value.name,
        description: formValue.value.description,
        embedding_model: formValue.value.embeddingModelId,
        summary_model: formValue.value.summaryModelId,
        extra_config: extraConfig,
      });
    } else {
      await CreateKnowledge({
        name: formValue.value.name,
        description: formValue.value.description,
        format_type: formValue.value.type,
        embedding_model: formValue.value.embeddingModelId,
        summary_model: formValue.value.summaryModelId,
        extra_config: extraConfig,
      });
    }
    toast.success('操作成功');
    closeForm();
    emit('reloadTable');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  loading.value = false;
  activeTab.value = 'basic';
  customSeparator.value = '';
  graphTagInput.value = '';
  resetErrors();
}

function handleModalOpenChange(open: boolean) {
  if (open) {
    showModal.value = true;
    return;
  }
  closeForm();
}

async function openModal(state: State | any) {
  showModal.value = true;
  activeTab.value = 'basic';
  customSeparator.value = '';
  graphTagInput.value = '';
  resetErrors();
  await loadModels();

  if (!state || (!state.id && !state.ref_id && !state.refId)) {
    formValue.value = newState(null);
    localGraphExtract.value = {
      text: formValue.value.nodeExtractConfig.text || '',
      tags: [...(formValue.value.nodeExtractConfig.tags || [])],
      nodes: [...(formValue.value.nodeExtractConfig.nodes || [])],
      relations: [...(formValue.value.nodeExtractConfig.relations || [])],
    };
    return;
  }

  loading.value = true;
  try {
    // Use ref_id if available (from resource table), otherwise use id (from knowledge table)
    // Support both snake_case and camelCase field names
    const knowledgeId = state.refId || state.ref_id || state.id;
    const res = await GetKnowledge(knowledgeId);
    formValue.value = newState(res);
    localGraphExtract.value = {
      text: formValue.value.nodeExtractConfig.text || '',
      tags: [...(formValue.value.nodeExtractConfig.tags || [])],
      nodes: [...(formValue.value.nodeExtractConfig.nodes || [])],
      relations: [...(formValue.value.nodeExtractConfig.relations || [])],
    };
  } finally {
    loading.value = false;
  }
}

function formatSeparator(separator: string) {
  if (separator === '\n\n') return '\\n\\n';
  if (separator === '\n') return '\\n';
  return separator;
}

function toggleSeparator(separator: string) {
  const list = formValue.value.chunkingConfig.separators;
  if (list.includes(separator)) {
    formValue.value.chunkingConfig.separators = list.filter((item) => item !== separator);
    return;
  }
  formValue.value.chunkingConfig.separators = [...list, separator];
}

function addCustomSeparator() {
  if (!customSeparator.value) return;
  if (!formValue.value.chunkingConfig.separators.includes(customSeparator.value)) {
    formValue.value.chunkingConfig.separators = [
      ...formValue.value.chunkingConfig.separators,
      customSeparator.value,
    ];
  }
  customSeparator.value = '';
}

function removeSeparator(separator: string) {
  formValue.value.chunkingConfig.separators = formValue.value.chunkingConfig.separators.filter(
    (item) => item !== separator
  );
}

function addGraphTag() {
  const value = graphTagInput.value.trim();
  if (!value) return;
  if (!localGraphExtract.value.tags.includes(value)) {
    localGraphExtract.value.tags = [...localGraphExtract.value.tags, value];
  }
  graphTagInput.value = '';
}

function removeGraphTag(tag: string) {
  localGraphExtract.value.tags = localGraphExtract.value.tags.filter((item) => item !== tag);
}

function generateRandomTags() {
  localGraphExtract.value.tags = ['作者', '别名', '出生地', '职业', '成就', '亲属'];
}

function generateRandomText() {
  localGraphExtract.value.text =
    '《红楼梦》，又名《石头记》，是清代作家曹雪芹创作的中国古典四大名著之一，被誉为中国封建社会的百科全书。该书前80回由曹雪芹所著，后40回一般认为是高鹗所续。小说以贾、史、王、薛四大家族的兴衰为背景，以贾宝玉、林黛玉和薛宝钗的爱情悲剧为主线，刻画了以贾宝玉和金陵十二钗为中心的正邪两赋、贤愚并出的高度复杂的人物群像。成书于乾隆年间（1743年前后），是中国文学史上现实主义的高峰，对后世影响深远。';
}

function addAttribute(nodeIndex: number) {
  if (!localGraphExtract.value.nodes[nodeIndex].attributes) {
    localGraphExtract.value.nodes[nodeIndex].attributes = [];
  }
  localGraphExtract.value.nodes[nodeIndex].attributes.push('');
}

function removeAttribute(nodeIndex: number, attrIndex: number) {
  localGraphExtract.value.nodes[nodeIndex].attributes.splice(attrIndex, 1);
}

function addNode() {
  localGraphExtract.value.nodes.push({ name: '', attributes: [] });
}

function removeNode(index: number) {
  localGraphExtract.value.nodes.splice(index, 1);
}

function addRelation() {
  localGraphExtract.value.relations.push({ node1: '', node2: '', type: '' });
}

function removeRelation(index: number) {
  localGraphExtract.value.relations.splice(index, 1);
}

function clearExample() {
  localGraphExtract.value.text = '';
  localGraphExtract.value.nodes = [];
  localGraphExtract.value.relations = [];
}

function defaultExample() {
  localGraphExtract.value.text =
    '《红楼梦》，又名《石头记》，是清代作家曹雪芹创作的中国古典四大名著之一，被誉为中国封建社会的百科全书。该书前80回由曹雪芹所著，后40回一般认为是高鹗所续。小说以贾、史、王、薛四大家族的兴衰为背景，以贾宝玉、林黛玉和薛宝钗的爱情悲剧为主线，刻画了以贾宝玉和金陵十二钗为中心的正邪两赋、贤愚并出的高度复杂的人物群像。成书于乾隆年间（1743年前后），是中国文学史上现实主义的高峰，对后世影响深远。';
  localGraphExtract.value.tags = ['作者', '别名'];
  localGraphExtract.value.nodes = [
    {
      name: '红楼梦',
      attributes: ['中国古典四大名著之一', '又名《石头记》', '被誉为中国封建社会的百科全书'],
    },
    { name: '石头记', attributes: ['《红楼梦》的别名'] },
    { name: '曹雪芹', attributes: ['清代作家', '《红楼梦》前 80 回的作者'] },
    { name: '高鹗', attributes: ['一般认为是《红楼梦》后 40 回的续写者'] },
  ];
  localGraphExtract.value.relations = [
    { node1: '红楼梦', node2: '石头记', type: '别名' },
    { node1: '红楼梦', node2: '曹雪芹', type: '作者' },
    { node1: '红楼梦', node2: '高鹗', type: '作者' },
  ];
}

function startExtraction() {
  toast.loading('正在提取中...');
  setTimeout(() => {
    defaultExample();
    toast.success('提取完成');
  }, 1000);
}

function typeCardClass(type: 'document' | 'faq') {
  return formValue.value.type === type
    ? 'border-blue-500 bg-blue-50/50 shadow-md shadow-blue-500/10'
    : 'border-border bg-background hover:border-blue-300 hover:bg-accent';
}

function typeIconClass(type: 'document' | 'faq') {
  return formValue.value.type === type
    ? 'bg-blue-500 text-white shadow-lg shadow-blue-500/30'
    : 'bg-muted text-muted-foreground group-hover:bg-background group-hover:text-blue-500';
}

function typeTextClass(type: 'document' | 'faq') {
  return formValue.value.type === type ? 'text-blue-700' : 'text-foreground';
}

function typeHintClass(type: 'document' | 'faq') {
  return formValue.value.type === type ? 'text-blue-600/80' : 'text-muted-foreground';
}

watch(
  () => formValue.value.type,
  (type) => {
    if (type === 'faq' && ['chunking', 'graph', 'advanced'].includes(activeTab.value)) {
      activeTab.value = 'faq';
    }
    if (type === 'document' && activeTab.value === 'faq') {
      activeTab.value = 'basic';
    }
  }
);

defineExpose({
  openModal,
});
</script>
