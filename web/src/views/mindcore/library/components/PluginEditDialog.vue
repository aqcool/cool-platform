<template>
  <TooltipProvider>
  <!-- Code Dialog -->
  <PluginCodeDialog ref="codeDialogRef" @success="handleImportSuccess" />
  <!-- Import Dialog -->
  <PluginImportDialog ref="importDialogRef" @success="handleImportSuccess" />

  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent class="!w-[520px] !h-[680px] border border-border bg-background p-0 shadow-xl" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex flex-col overflow-hidden rounded-lg bg-background">
        <!-- Header -->
        <DialogHeader class="shrink-0 px-6 py-4 border-b border-gray-100">
          <div class="flex items-center justify-between w-full pr-2">
            <DialogTitle class="text-lg font-semibold">
              新建插件
            </DialogTitle>
            <div class="flex items-center gap-1">
              <Button
                type="button"
                class="h-7 w-7 bg-primary hover:bg-primary/90"
                size="icon"
                @click="handleCodeView"
              >
                <Code class="h-4 w-4 text-white" />
              </Button>
              <Button
                type="button"
                class="h-7 px-3 bg-primary hover:bg-primary/90"
                size="sm"
                @click="handleImport"
              >
                导入
              </Button>
              <Separator orientation="vertical" class="h-5 mx-1" />
            </div>
          </div>
        </DialogHeader>

        <form class="flex flex-col overflow-hidden px-6 py-4" @submit.prevent="confirmForm">
          <div class="flex-1 overflow-y-auto space-y-4">
            <!-- 插件名称 -->
            <div class="space-y-1.5">
              <div class="flex items-center justify-between">
                <Label class="text-sm font-medium">
                  插件名称
                  <span class="text-red-500 ml-0.5">*</span>
                </Label>
                <button
                  type="button"
                  class="text-xs text-primary hover:underline"
                  @click="showExample"
                >
                  查看示例
                </button>
              </div>
              <Textarea
                v-model="formValue.name"
                placeholder="请输入插件名称，确保名称含义清晰且符合平台规范"
                class="min-h-[32px] max-h-[64px] resize-none text-sm"
                rows="1"
                maxlength="30"
              />
              <div class="flex justify-end">
                <span class="text-xs text-muted-foreground">{{ formValue.name.length }}/30</span>
              </div>
            </div>

            <!-- 一句话介绍 -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">
                一句话介绍
                <span class="text-red-500 ml-0.5">*</span>
              </Label>
              <Textarea
                v-model="formValue.brief_intro"
                placeholder="请用简洁的语言说明核心功能，必须包含核心关键词，如：自动读取 PDF、Word 文件并生成内容摘要"
                class="min-h-[48px] max-h-[96px] resize-none text-sm"
                rows="2"
                maxlength="50"
              />
              <div class="flex justify-end">
                <span class="text-xs text-muted-foreground">{{ (formValue.brief_intro || '').length }}/50</span>
              </div>
            </div>

            <!-- 插件图标 -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">
                插件图标
                <span class="text-red-500 ml-0.5">*</span>
              </Label>
              <Textarea
                v-model="formValue.icon_desc"
                placeholder="请详细描述插件的功能和用途，支持 Markdown 格式"
                class="min-h-[80px] max-h-[200px] resize-y text-sm"
                rows="4"
                maxlength="600"
              />
              <div class="flex justify-end">
                <span class="text-xs text-muted-foreground">{{ (formValue.icon_desc || '').length }}/600</span>
              </div>
            </div>

            <!-- 插件头像 -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">插件头像</Label>
              <div class="flex items-center gap-4">
                <div class="relative">
                  <img
                    v-if="formValue.icon_uri"
                    :src="formValue.icon_uri"
                    class="w-14 h-14 rounded-lg object-cover border border-gray-200"
                    alt=""
                  />
                  <div
                    v-else
                    class="w-14 h-14 rounded-lg bg-gradient-to-br from-blue-100 to-purple-100 flex items-center justify-center border border-gray-200"
                  >
                    <Puzzle class="h-6 w-6 text-blue-600" />
                  </div>
                </div>
                <div class="flex gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    class="h-8"
                    @click="triggerFileInput"
                  >
                    上传图片
                  </Button>
                  <input
                    ref="fileInputRef"
                    type="file"
                    accept="image/*"
                    class="hidden"
                    @change="handleFileChange"
                  />
                </div>
              </div>
            </div>

            <!-- 类型 -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">类型</Label>
              <Tabs v-model="formValue.plugin_type" class="w-full">
                <TabsList class="w-full">
                  <TabsTrigger value="local" class="flex-1">端插件</TabsTrigger>
                  <TabsTrigger value="mcp" class="flex-1">MCP</TabsTrigger>
                </TabsList>
              </Tabs>
            </div>

            <!-- MCP 配置字段 -->
            <div v-if="formValue.plugin_type === 'mcp'" class="space-y-4">
              <!-- 配置为知识库连接器 -->
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-1.5">
                  <Label for="knowledge-connector" class="text-sm font-medium">配置为知识库连接器</Label>
                  <Tooltip>
                    <TooltipTrigger as-child>
                      <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                        <Info class="h-4 w-4 text-muted-foreground" />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                      启用后，该插件将作为第三方知识库连接器使用
                    </TooltipContent>
                  </Tooltip>
                </div>
                <Switch
                  id="knowledge-connector"
                  :checked="formValue.is_knowledge_connector"
                  @update:checked="formValue.is_knowledge_connector = $event"
                />
              </div>

              <!-- 插件URL -->
              <div class="space-y-1.5">
                <Label class="text-sm font-medium">
                  插件URL
                  <span class="text-red-500 ml-0.5">*</span>
                </Label>
                <Input
                  v-model="formValue.mcp_url"
                  placeholder="请输入插件URL"
                  class="h-9"
                />
              </div>

              <!-- Header列表 -->
              <div class="space-y-2">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-1.5">
                    <Label class="text-sm font-medium">Header 列表</Label>
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                          <Info class="h-4 w-4 text-muted-foreground" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                        添加自定义 HTTP Header 用于插件请求
                      </TooltipContent>
                    </Tooltip>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    class="h-7 w-7"
                    @click="addHeader"
                  >
                    <Plus class="h-4 w-4 text-muted-foreground" />
                  </Button>
                </div>
                <div v-if="formValue.headers.length > 0" class="space-y-0">
                  <!-- Header Row -->
                  <div class="grid grid-cols-[1fr_1fr_48px] gap-2 px-3 py-2 bg-gray-50 rounded-t-lg border border-b-0">
                    <span class="text-xs font-medium text-muted-foreground">Key</span>
                    <span class="text-xs font-medium text-muted-foreground">Value</span>
                    <span class="text-xs font-medium text-muted-foreground text-center">操作</span>
                  </div>
                  <div
                    v-for="(header, index) in formValue.headers"
                    :key="index"
                    class="grid grid-cols-[1fr_1fr_48px] gap-2 px-3 py-2 border border-t-0 first:border-t last:rounded-b-lg"
                    :class="index === formValue.headers.length - 1 ? '' : 'border-b-0'"
                  >
                    <div class="relative">
                      <Input
                        v-model="header.key"
                        placeholder="Name"
                        maxlength="100"
                        class="h-8 text-sm pr-12"
                      />
                      <span class="absolute right-2 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ header.key.length }}/100</span>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="header.value"
                        placeholder="Value"
                        maxlength="2000"
                        class="h-8 text-sm pr-12"
                      />
                      <span class="absolute right-2 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ header.value.length }}/2000</span>
                    </div>
                    <div class="flex items-center justify-center">
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        class="h-7 w-7"
                        @click="removeHeader(index)"
                      >
                        <Trash2 class="h-3.5 w-3.5 text-muted-foreground" />
                      </Button>
                    </div>
                  </div>
                </div>
                <div v-else class="py-3 text-center text-xs text-muted-foreground rounded-lg border border-dashed">
                  暂无 Header，点击添加按钮创建
                </div>
              </div>

              <!-- 授权方式 -->
              <div class="space-y-3">
                <Label class="text-sm font-medium">授权方式</Label>
                <Select v-model="formValue.auth_type">
                  <SelectTrigger class="h-9">
                    <SelectValue placeholder="请选择授权方式" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">不需要授权</SelectItem>
                    <SelectSeparator />
                    <SelectGroup>
                      <SelectLabel>Service</SelectLabel>
                      <SelectItem value="service_token">Service token / API key</SelectItem>
                      <SelectItem value="service_oauth">OAuth 2.0 & OIDC</SelectItem>
                    </SelectGroup>
                    <SelectSeparator />
                    <SelectGroup>
                      <SelectLabel>OAuth</SelectLabel>
                      <SelectItem value="oauth_standard">standard</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>

                <!-- Service token / API key 配置 -->
                <div v-if="formValue.auth_type === 'service_token'" class="space-y-4 pt-2">
                  <!-- 位置 -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">位置</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          选择 Token/API Key 的传递位置
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <RadioGroup v-model="formValue.auth_location" class="flex gap-4">
                      <div class="flex items-center space-x-2">
                        <RadioGroupItem value="header" id="loc-header" />
                        <Label for="loc-header" class="font-normal text-sm">Header</Label>
                      </div>
                      <div class="flex items-center space-x-2">
                        <RadioGroupItem value="query" id="loc-query" />
                        <Label for="loc-query" class="font-normal text-sm">Query</Label>
                      </div>
                    </RadioGroup>
                  </div>

                  <!-- Parameter name -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">Parameter name</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          设置传递 Token/API Key 的参数名称
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.param_name"
                        placeholder="请输入 Parameter Name"
                        maxlength="100"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.param_name.length }}/100</span>
                    </div>
                  </div>

                  <!-- Service token / API key -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">Service token / API key</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          输入您的 Service Token 或 API Key
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.auth_value"
                        placeholder="请输入 service token / API key"
                        maxlength="2000"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.auth_value.length }}/2000</span>
                    </div>
                  </div>
                </div>

                <!-- OAuth 2.0 & OIDC 配置 -->
                <div v-if="formValue.auth_type === 'service_oauth'" class="space-y-4 pt-2">
                  <!-- grant_type -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">grant_type</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 授权类型
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_grant_type"
                      placeholder="请输入 grant_type"
                      class="h-9"
                    />
                  </div>

                  <!-- TokenExchange endpoint_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">endpoint_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          Token 交换端点地址
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_endpoint_url"
                        placeholder="请输入 endpoint_url"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_endpoint_url.length }}/600</span>
                    </div>
                  </div>

                  <!-- audience -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">audience</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 受众标识
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_audience"
                        placeholder="请输入 audience"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_audience.length }}/600</span>
                    </div>
                  </div>

                  <!-- scope -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">scope</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 权限范围
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_scope"
                        placeholder="请输入 scope"
                        maxlength="600"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_scope.length }}/600</span>
                    </div>
                  </div>

                  <!-- client_id -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_id</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 2.0 客户端 ID
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_id"
                        placeholder="请输入 client_id"
                        maxlength="200"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_id.length }}/200</span>
                    </div>
                  </div>
                </div>

                <!-- OAuth standard 配置 -->
                <div v-if="formValue.auth_type === 'oauth_standard'" class="space-y-4 pt-2">
                  <!-- client_id -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_id</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端 ID
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_id"
                        placeholder="请输入 client_id"
                        maxlength="100"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_id.length }}/100</span>
                    </div>
                  </div>

                  <!-- client_secret -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_secret</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端密钥
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_client_secret"
                        placeholder="请输入 client_secret"
                        maxlength="100"
                        type="password"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_client_secret.length }}/100</span>
                    </div>
                  </div>

                  <!-- client_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">client_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 客户端 URL
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_client_url"
                      placeholder="请输入 client_url"
                      class="h-9"
                    />
                  </div>

                  <!-- scope -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">scope</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 权限范围
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <div class="relative">
                      <Input
                        v-model="formValue.oauth_scope"
                        placeholder="请输入 scope"
                        maxlength="500"
                        class="h-9 pr-12"
                      />
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">{{ formValue.oauth_scope.length }}/500</span>
                    </div>
                  </div>

                  <!-- authorization_url -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">authorization_url</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          OAuth 授权地址
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_authorization_url"
                      placeholder="请输入 authorization_url"
                      class="h-9"
                    />
                  </div>

                  <!-- authorization_content_type -->
                  <div class="space-y-1.5">
                    <div class="flex items-center gap-1.5">
                      <Label class="text-sm font-medium">authorization_content_type</Label>
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-5 w-5 p-0">
                            <Info class="h-4 w-4 text-muted-foreground" />
                          </Button>
                        </TooltipTrigger>
                        <TooltipContent class="w-[280px] p-3 text-sm" side="top">
                          授权请求的内容类型
                        </TooltipContent>
                      </Tooltip>
                    </div>
                    <Input
                      v-model="formValue.oauth_authorization_content_type"
                      placeholder="请输入 authorization_content_type"
                      class="h-9"
                    />
                  </div>
                </div>
              </div>
            </div>

            </div>

          <!-- Footer -->
          <DialogFooter class="mt-4 pt-4 border-t border-gray-100 flex-row justify-between">
            <Button type="button" variant="outline" @click="closeForm">
              取消
            </Button>
            <LoadingButton type="submit" :loading="formBtnLoading" class="px-8">
              确认
            </LoadingButton>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>
</TooltipProvider>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Textarea } from '@/components/ui/textarea';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Separator } from '@/components/ui/separator';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectSeparator, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Puzzle, Code, Info, Plus, Trash2 } from 'lucide-vue-next';
import { Switch } from '@/components/ui/switch';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { useUserStore } from '@/store/modules/user';
import PluginImportDialog from './PluginImportDialog.vue';
import PluginCodeDialog from './PluginCodeDialog.vue';
import { RegisterPluginMeta } from '@/api/mindcore/v1/plugin';

const router = useRouter();
const emit = defineEmits(['reloadTable']);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

const showModal = ref(false);
const bindProjectId = ref('');
const formBtnLoading = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);
const importDialogRef = ref();
const codeDialogRef = ref();

interface HeaderItem {
  key: string;
  value: string;
}

interface FormState {
  name: string;
  brief_intro: string;
  icon_desc: string;
  icon_uri: string;
  plugin_type: string;
  is_knowledge_connector: boolean;
  mcp_url: string;
  headers: HeaderItem[];
  auth_type: string;
  auth_location: string;
  param_name: string;
  auth_value: string;
  oauth_grant_type: string;
  oauth_endpoint_url: string;
  oauth_audience: string;
  oauth_scope: string;
  oauth_client_id: string;
  oauth_client_secret: string;
  oauth_client_url: string;
  oauth_authorization_url: string;
  oauth_authorization_content_type: string;
}

const formValue = reactive<FormState>({
  name: '',
  brief_intro: '',
  icon_desc: '',
  icon_uri: '',
  plugin_type: 'local',
  is_knowledge_connector: false,
  mcp_url: '',
  headers: [],
  auth_type: 'none',
  auth_location: 'header',
  param_name: '',
  auth_value: '',
  oauth_grant_type: '',
  oauth_endpoint_url: '',
  oauth_audience: '',
  oauth_scope: '',
  oauth_client_id: '',
  oauth_client_secret: '',
  oauth_client_url: '',
  oauth_authorization_url: '',
  oauth_authorization_content_type: '',
});

function resetForm() {
  formValue.name = '';
  formValue.brief_intro = '';
  formValue.icon_desc = '';
  formValue.icon_uri = '';
  formValue.plugin_type = 'local';
  formValue.is_knowledge_connector = false;
  formValue.mcp_url = '';
  formValue.headers = [];
  formValue.auth_type = 'none';
  formValue.auth_location = 'header';
  formValue.param_name = '';
  formValue.auth_value = '';
  formValue.oauth_grant_type = '';
  formValue.oauth_endpoint_url = '';
  formValue.oauth_audience = '';
  formValue.oauth_scope = '';
  formValue.oauth_client_id = '';
  formValue.oauth_client_secret = '';
  formValue.oauth_client_url = '';
  formValue.oauth_authorization_url = '';
  formValue.oauth_authorization_content_type = '';
}

function addHeader() {
  formValue.headers.push({ key: '', value: '' });
}

function removeHeader(index: number) {
  formValue.headers.splice(index, 1);
}

function handleImport() {
  showModal.value = false;
  importDialogRef.value?.openModal(bindProjectId.value);
}

function handleCodeView() {
  showModal.value = false;
  codeDialogRef.value?.openModal(bindProjectId.value);
}

function handleImportSuccess() {
  closeForm();
  emit('reloadTable');
}

function showExample() {
  importDialogRef.value?.openModal(bindProjectId.value);
}

function triggerFileInput() {
  fileInputRef.value?.click();
}

async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;

  if (file.size > 2 * 1024 * 1024) {
    toast.error('图片大小不能超过 2MB');
    return;
  }

  if (!file.type.startsWith('image/')) {
    toast.error('请选择图片文件');
    return;
  }

  const reader = new FileReader();
  reader.onload = (e) => {
    formValue.icon_uri = e.target?.result as string;
  };
  reader.readAsDataURL(file);

  toast.success('图标已设置为本地预览（保存时将写入 icon_uri）');
}

async function confirmForm() {
  if (!formValue.name.trim()) {
    toast.error('请输入插件名称');
    return;
  }
  if (!formValue.brief_intro?.trim()) {
    toast.error('请输入一句话介绍');
    return;
  }

  formBtnLoading.value = true;

  try {
    const res = await RegisterPluginMeta({
      name: formValue.name,
      desc: formValue.brief_intro,
      url: formValue.mcp_url || undefined,
      icon: formValue.icon_uri ? { uri: formValue.icon_uri, url: '' } : undefined,
      tenant_id: currentTenantId.value || 0,
      project_id: bindProjectId.value ? Number(bindProjectId.value) : undefined,
    });

    toast.success('插件创建成功');
    closeForm();
    emit('reloadTable');

    if (res?.plugin_id) {
      router.push({
        path: '/mindcore/library/plugin',
        query: { id: String(res.plugin_id) },
      });
    }
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  resetForm();
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeForm();
  }
}

function openModal(projectId?: string) {
  bindProjectId.value = projectId ?? '';
  showModal.value = true;
  resetForm();
}

defineExpose({
  openModal,
});
</script>
