<template>
  <div class="h-full min-h-0">
    <!-- Loading State -->
    <div
      v-if="loading"
      class="h-full overflow-y-auto xl:grid xl:grid-cols-[430px_minmax(0,1fr)] xl:gap-5 xl:overflow-hidden 2xl:grid-cols-[480px_minmax(0,1fr)]"
    >
      <div class="flex flex-col gap-5 pb-8 xl:h-full xl:overflow-y-auto xl:pr-1">
        <div
          v-for="item in 4"
          :key="item"
          class="space-y-4 rounded-xl border border-[var(--hairline)] bg-surface p-6"
        >
          <Skeleton class="h-4 w-32" />
          <Skeleton class="h-24 w-full" />
        </div>
      </div>
      <div class="mt-5 rounded-xl border border-[var(--hairline)] bg-surface p-5 xl:mt-0">
        <Skeleton class="h-4 w-24" />
        <Skeleton class="mt-4 aspect-[16/10] w-full rounded-xl" />
      </div>
    </div>

    <!-- 双栏工作台：左侧舒适单列卡片配置 + 右侧宽屏 16:10 实时预览 -->
    <div
      v-else
      class="h-full overflow-y-auto xl:grid xl:grid-cols-[430px_minmax(0,1fr)] xl:gap-5 xl:overflow-hidden 2xl:grid-cols-[480px_minmax(0,1fr)]"
    >
      <div class="min-w-0 xl:h-full xl:overflow-y-auto xl:pr-1">
        <form class="flex flex-col gap-5 pb-8" @submit.prevent="triggerAutoSave">
          <!-- 卡片 1：品牌与外观 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">品牌与外观</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                配置登录页名称、系统主题、Logo 与深色外观选项
              </p>
            </div>

            <div class="space-y-5 p-6">
              <FormField v-slot="{ componentField }" name="projectName">
                <div class="space-y-2">
                  <FormLabel>项目名称</FormLabel>
                  <FormControl>
                    <Input
                      v-bind="componentField"
                      placeholder="Cool Platform"
                      @blur="triggerAutoSave"
                    />
                  </FormControl>
                </div>
              </FormField>

              <FormField name="brand_color">
                <div class="space-y-2">
                  <FormLabel>系统主题</FormLabel>
                  <div class="grid grid-cols-3 gap-2.5">
                    <button
                      v-for="palette in THEME_PALETTES"
                      :key="palette.theme"
                      type="button"
                      class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2.5 text-left text-xs transition-colors"
                      :class="
                        isThemeSelected(palette.dot)
                          ? 'border-pill-active-icon/50 bg-accent-soft font-medium text-pill-active-icon'
                          : 'border-[var(--hairline)] bg-background/40 text-foreground hover:bg-surface-hover'
                      "
                      @click="selectBrandColor(palette.dot)"
                    >
                      <div class="flex min-w-0 items-center gap-2">
                        <span
                          class="h-3.5 w-3.5 shrink-0 rounded-full ring-1 ring-black/10 dark:ring-white/15"
                          :style="{ backgroundColor: palette.dot }"
                        />
                        <span class="truncate">{{ palette.name }}</span>
                      </div>
                      <Check v-if="isThemeSelected(palette.dot)" class="h-3.5 w-3.5 shrink-0" />
                    </button>
                  </div>
                </div>
              </FormField>

              <FormField v-slot="{ componentField }" name="logo_url">
                <div class="space-y-2">
                  <FormLabel>登录页 Logo</FormLabel>
                  <div class="flex items-center gap-2.5">
                    <div
                      class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-[var(--hairline)] bg-canvas p-1"
                    >
                      <img
                        :src="effectiveLogoSrc"
                        alt="Logo 预览"
                        class="h-full w-full object-contain"
                        @error="errorImg"
                      />
                    </div>
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="留空则沿用站点 Logo"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                    <ImageUploader
                      :model-value="componentField.modelValue || ''"
                      category="branding"
                      :max-size-mb="5"
                      @update:model-value="handleSelectLogoAsset"
                    >
                      <template #default="{ uploading }">
                        <Button type="button" variant="outline" class="shrink-0" :disabled="uploading">
                          {{ uploading ? '上传中...' : '上传' }}
                        </Button>
                      </template>
                    </ImageUploader>
                  </div>
                </div>
              </FormField>

              <FormField v-slot="{ componentField }" name="favicon_url">
                <div class="space-y-2">
                  <FormLabel>浏览器图标（Favicon）</FormLabel>
                  <div class="flex items-center gap-2.5">
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="https://your.cdn.domain/favicon.ico"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                    <ImageUploader
                      :model-value="componentField.modelValue || ''"
                      category="branding"
                      :max-size-mb="5"
                      @update:model-value="
                        (val) => {
                          componentField['onUpdate:modelValue'](val);
                          void nextTick(() => void triggerAutoSave());
                        }
                      "
                    >
                      <template #default="{ uploading }">
                        <Button type="button" variant="outline" class="shrink-0" :disabled="uploading">
                          {{ uploading ? '上传中...' : '上传' }}
                        </Button>
                      </template>
                    </ImageUploader>
                  </div>
                </div>
              </FormField>

              <div
                class="flex items-center justify-between gap-4 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-3"
              >
                <div class="flex min-w-0 items-center gap-3">
                  <div
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
                  >
                    <Moon class="h-4 w-4" />
                  </div>
                  <div class="min-w-0">
                    <div class="text-sm font-medium text-foreground">深色模式</div>
                    <p class="mt-0.5 text-xs text-muted-foreground">允许用户在登录页切换深色外观</p>
                  </div>
                </div>
                <Switch
                  :model-value="Boolean(values.dark_mode_enable)"
                  @update:model-value="
                    (checked) => {
                      setFieldValue('dark_mode_enable', Boolean(checked));
                      void nextTick(() => void triggerAutoSave());
                    }
                  "
                />
              </div>
            </div>
          </section>

          <!-- 卡片 2：登录方式 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">登录方式</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                设置登录页支持提交的账号标识、密码找回途径与安全验证
              </p>
            </div>

            <div class="space-y-5 p-6">
              <!-- 登录标识与认证 -->
              <div class="space-y-2.5">
                <div class="flex items-center justify-between gap-2">
                  <Label class="text-sm font-medium">登录标识与认证</Label>
                  <DropdownMenu v-if="availableSignInIdentifiers.length > 0">
                    <DropdownMenuTrigger as-child>
                      <Button type="button" variant="outline" size="sm" class="h-7.5 gap-1 px-2.5 text-xs">
                        <Plus class="h-3.5 w-3.5" />
                        新增标识
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-36">
                      <DropdownMenuItem
                        v-for="item in availableSignInIdentifiers"
                        :key="item.value"
                        @click="addSignInMethod(item.value)"
                      >
                        {{ item.label }}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>

                <div class="space-y-2">
                  <div
                    v-for="method in values.signin_methods"
                    :key="method.identifier"
                    class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-2.5"
                  >
                    <div class="flex items-center gap-2.5">
                      <component
                        :is="getIdentifierIcon(method.identifier)"
                        class="h-4 w-4 text-muted-foreground"
                      />
                      <span class="text-sm font-medium text-foreground">
                        {{ getIdentifierName(method.identifier) }}
                      </span>
                    </div>

                    <div class="flex items-center gap-4">
                      <label class="flex cursor-pointer items-center gap-1.5 text-xs text-foreground">
                        <Checkbox
                          :model-value="method.password"
                          @update:model-value="
                            (checked) =>
                              updateSignInMethod(method.identifier, 'password', Boolean(checked))
                          "
                        />
                        <span>密码</span>
                      </label>

                      <label
                        v-if="method.identifier !== 'username'"
                        class="flex cursor-pointer items-center gap-1.5 text-xs text-foreground"
                      >
                        <Checkbox
                          :model-value="method.verification_code"
                          @update:model-value="
                            (checked) =>
                              updateSignInMethod(
                                method.identifier,
                                'verification_code',
                                Boolean(checked)
                              )
                          "
                        />
                        <span>验证码</span>
                      </label>

                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        class="h-7 w-7 text-muted-foreground hover:text-destructive"
                        :disabled="(values.signin_methods?.length || 0) <= 1"
                        @click="removeSignInMethod(method.identifier)"
                      >
                        <Minus class="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- 忘记密码方式 -->
              <div class="space-y-2.5">
                <div class="flex items-center justify-between gap-2">
                  <Label class="text-sm font-medium">忘记密码找回方式</Label>
                  <DropdownMenu v-if="availableForgotMethods.length > 0">
                    <DropdownMenuTrigger as-child>
                      <Button type="button" variant="outline" size="sm" class="h-7.5 gap-1 px-2.5 text-xs">
                        <Plus class="h-3.5 w-3.5" />
                        添加方式
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-36">
                      <DropdownMenuItem
                        v-for="item in availableForgotMethods"
                        :key="item.value"
                        @click="addForgotMethod(item.value)"
                      >
                        {{ item.label }}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>

                <div
                  class="flex min-h-[44px] flex-wrap items-center gap-2 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-2.5"
                >
                  <template v-if="(values.forgot_password_methods?.length || 0) > 0">
                    <span
                      v-for="method in values.forgot_password_methods"
                      :key="method"
                      class="inline-flex items-center gap-1.5 rounded-lg border border-[var(--hairline)] bg-surface px-2.5 py-1 text-xs font-medium text-foreground"
                    >
                      {{ getForgotMethodLabel(method) }}
                      <button
                        type="button"
                        class="text-muted-foreground hover:text-destructive"
                        @click="removeForgotMethod(method)"
                      >
                        <X class="h-3.5 w-3.5" />
                      </button>
                    </span>
                  </template>
                  <span v-else class="text-xs text-muted-foreground">未开启自助找回密码</span>
                </div>
              </div>

              <!-- 登录人机验证 -->
              <div class="space-y-3 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-3">
                <div class="flex items-center justify-between gap-4">
                  <div class="flex min-w-0 items-center gap-3">
                    <div
                      class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
                    >
                      <ShieldCheck class="h-4 w-4" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-sm font-medium text-foreground">登录安全验证</div>
                      <p class="mt-0.5 text-xs text-muted-foreground">开启后在登录环节触发人机校验</p>
                    </div>
                  </div>
                  <Switch
                    :model-value="values.captcha_enable === 1"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('captcha_enable', checked ? 1 : 2);
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </div>

                <div
                  v-if="values.captcha_enable === 1"
                  class="flex items-center justify-between gap-4 border-t border-[var(--hairline)] pt-3"
                >
                  <span class="text-xs font-medium text-muted-foreground">校验类型</span>
                  <Select
                    :model-value="String(values.captcha_type)"
                    @update:model-value="
                      (next) => {
                        if (!next) return;
                        setFieldValue('captcha_type', Number(next));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  >
                    <SelectTrigger class="h-8 w-44 text-xs">
                      <SelectValue placeholder="选择验证方式" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        v-for="option in CAPTCHA_TYPE_OPTIONS"
                        :key="option.value"
                        :value="String(option.value)"
                      >
                        {{ option.label }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>
            </div>
          </section>

          <!-- 卡片 3：第三方与无密登录 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">第三方与无密登录</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                启用社交账号、通行密钥及企业单点登录入口
              </p>
            </div>

            <div class="divide-y divide-[var(--hairline)]">
              <div class="flex items-center justify-between gap-4 px-6 py-4">
                <div class="flex min-w-0 items-center gap-3">
                  <div
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
                  >
                    <Share2 class="h-4 w-4" />
                  </div>
                  <div class="min-w-0">
                    <div class="flex items-center gap-2">
                      <span class="text-sm font-medium text-foreground">社交账号登录</span>
                      <RouterLink
                        to="/core/oauth-provider"
                        class="inline-flex shrink-0 items-center gap-0.5 text-xs text-pill-active-icon hover:underline"
                      >
                        {{ socialProviders.length > 0 ? `已启用 ${socialProviders.length} 个` : '去配置' }}
                        <ArrowUpRight class="h-3 w-3" />
                      </RouterLink>
                    </div>
                    <p class="mt-0.5 text-xs text-muted-foreground">允许通过已配置的 OAuth 连接器快速登录</p>
                  </div>
                </div>
                <Switch
                  :model-value="Boolean(values.social_login_enable)"
                  @update:model-value="
                    (checked) => {
                      setFieldValue('social_login_enable', Boolean(checked));
                      void nextTick(() => void triggerAutoSave());
                    }
                  "
                />
              </div>

              <div class="flex items-center justify-between gap-4 px-6 py-4">
                <div class="flex min-w-0 items-center gap-3">
                  <div
                    class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
                  >
                    <Fingerprint class="h-4 w-4" />
                  </div>
                  <div class="min-w-0">
                    <div class="text-sm font-medium text-foreground">通行密钥（Passkey）</div>
                    <p class="mt-0.5 text-xs text-muted-foreground">使用指纹、面容或硬件密钥进行无密登录</p>
                  </div>
                </div>
                <Switch
                  :model-value="Boolean(values.passkey_enable)"
                  @update:model-value="
                    (checked) => {
                      setFieldValue('passkey_enable', Boolean(checked));
                      void nextTick(() => void triggerAutoSave());
                    }
                  "
                />
              </div>
            </div>
          </section>

          <!-- 卡片 4：自助注册与账号规则 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="flex items-center justify-between gap-4 border-b border-[var(--hairline)] px-6 py-4">
              <div>
                <h3 class="text-sm font-semibold text-foreground">自助注册与账号规则</h3>
                <p class="mt-0.5 text-xs text-muted-foreground">控制新账号注册字段要求与用户名格式规范</p>
              </div>
              <div class="flex items-center gap-2">
                <span class="text-xs text-muted-foreground">开放注册</span>
                <Switch
                  :model-value="values.register_enable === 1"
                  @update:model-value="
                    (checked) => {
                      setFieldValue('register_enable', checked ? 1 : 2);
                      void nextTick(() => void triggerAutoSave());
                    }
                  "
                />
              </div>
            </div>

            <div class="space-y-5 p-6" :class="values.register_enable !== 1 ? 'opacity-60' : ''">
              <!-- 注册标识 -->
              <div class="space-y-2.5">
                <div class="flex items-center justify-between gap-2">
                  <Label class="text-sm font-medium">注册标识</Label>
                  <DropdownMenu v-if="availableSignupIdentifiers.length > 0">
                    <DropdownMenuTrigger as-child>
                      <Button type="button" variant="outline" size="sm" class="h-7.5 gap-1 px-2.5 text-xs">
                        <Plus class="h-3.5 w-3.5" />
                        新增标识
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-36">
                      <DropdownMenuItem
                        v-for="item in availableSignupIdentifiers"
                        :key="item.value"
                        @click="addSignupIdentifier(item.value)"
                      >
                        {{ item.label }}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>

                <div class="space-y-2">
                  <div
                    v-for="identifier in values.signup_identifiers"
                    :key="identifier"
                    class="flex items-center justify-between gap-2 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-2.5"
                  >
                    <div class="flex items-center gap-2.5">
                      <component
                        :is="getIdentifierIcon(identifier)"
                        class="h-4 w-4 text-muted-foreground"
                      />
                      <span class="text-sm font-medium text-foreground">
                        {{ getIdentifierName(identifier) }}
                      </span>
                    </div>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7 text-muted-foreground hover:text-destructive"
                      :disabled="(values.signup_identifiers?.length || 0) <= 1"
                      @click="removeSignupIdentifier(identifier)"
                    >
                      <Minus class="h-3.5 w-3.5" />
                    </Button>
                  </div>
                </div>
              </div>

              <!-- 注册验证要求 -->
              <div class="divide-y divide-[var(--hairline)] rounded-xl border border-[var(--hairline)] bg-background/40">
                <label class="flex cursor-pointer items-center justify-between gap-4 px-4 py-3">
                  <span class="text-sm font-medium text-foreground">注册时要求设置密码</span>
                  <Checkbox
                    :model-value="Boolean(values.signup_require_password)"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('signup_require_password', Boolean(checked));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </label>

                <label
                  class="flex items-center justify-between gap-4 px-4 py-3"
                  :class="hasVerifiableSignupIdentifier ? 'cursor-pointer' : 'cursor-not-allowed opacity-50'"
                >
                  <span class="text-sm font-medium text-foreground">注册时验证邮箱或手机号</span>
                  <Checkbox
                    :disabled="!hasVerifiableSignupIdentifier"
                    :model-value="Boolean(values.signup_verify_required)"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('signup_verify_required', Boolean(checked));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </label>
              </div>

              <!-- 用户名策略 -->
              <div
                class="flex items-center justify-between gap-4 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-3"
              >
                <div class="min-w-0">
                  <div class="text-sm font-medium text-foreground">用户名策略</div>
                  <div class="mt-0.5 truncate text-xs text-muted-foreground">
                    {{ currentUsernamePolicy.min_length }}-{{ currentUsernamePolicy.max_length }} 位 ·
                    {{ usernameCharsetSummary }} ·
                    {{ currentUsernamePolicy.case_sensitive ? '区分大小写' : '不区分大小写' }}
                  </div>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="shrink-0"
                  @click="openUsernamePolicyModal"
                >
                  配置规则
                </Button>
              </div>
            </div>
          </section>

          <!-- 卡片 5：新用户默认配置 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">新用户默认配置</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                自助注册或首次创建账号时自动赋予的初始属性与归属
              </p>
            </div>

            <div class="space-y-5 p-6">
              <FormField v-slot="{ componentField }" name="avatar">
                <div
                  class="flex items-center justify-between gap-3 rounded-xl border border-[var(--hairline)] bg-background/40 px-4 py-3"
                >
                  <div class="flex min-w-0 items-center gap-3">
                    <div
                      class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-[var(--hairline)] bg-canvas"
                    >
                      <img
                        v-if="componentField.modelValue && avatarUrl"
                        :src="avatarUrl"
                        alt="默认头像"
                        class="h-full w-full object-cover"
                        @error="errorImg"
                      />
                      <ImagePlus v-else class="h-4 w-4 text-muted-foreground" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-sm font-medium text-foreground">默认头像</div>
                      <p class="mt-0.5 text-xs text-muted-foreground">未设置个人头像时展示</p>
                    </div>
                  </div>

                  <div class="flex shrink-0 items-center gap-1.5">
                    <ImageUploader
                      :model-value="componentField.modelValue || ''"
                      category="avatar"
                      :max-size-mb="2"
                      @update:model-value="
                        (val) => {
                          componentField['onUpdate:modelValue'](val);
                          void nextTick(() => void triggerAutoSave());
                        }
                      "
                    >
                      <template #default="{ uploading }">
                        <Button type="button" variant="outline" size="sm" class="shrink-0" :disabled="uploading">
                          {{ uploading ? '上传中...' : componentField.modelValue ? '更换' : '上传' }}
                        </Button>
                      </template>
                    </ImageUploader>
                    <Button
                      v-if="componentField.modelValue"
                      type="button"
                      variant="ghost"
                      size="sm"
                      class="shrink-0 text-muted-foreground hover:text-destructive"
                      @click="
                        () => {
                          componentField['onUpdate:modelValue']('');
                          void nextTick(() => void triggerAutoSave());
                        }
                      "
                    >
                      移除
                    </Button>
                  </div>
                </div>
              </FormField>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
                <FormField v-slot="{ componentField }" name="role_id">
                  <div class="space-y-2">
                    <FormLabel>默认角色</FormLabel>
                    <FormControl>
                      <TreeSelect
                        :model-value="componentField.modelValue"
                        :options="options.role"
                        key-field="value"
                        label-field="label"
                        children-field="children"
                        placeholder="请选择默认角色"
                        class="w-full"
                        clearable
                        @update:model-value="
                          (val) => {
                            componentField['onUpdate:modelValue'](val);
                            void nextTick(() => void triggerAutoSave());
                          }
                        "
                      />
                    </FormControl>
                  </div>
                </FormField>

                <FormField v-slot="{ componentField }" name="group_ids">
                  <div class="space-y-2">
                    <FormLabel>默认用户组</FormLabel>
                    <FormControl>
                      <TreeSelect
                        :model-value="componentField.modelValue"
                        :options="options.group"
                        key-field="value"
                        label-field="label"
                        multiple
                        placeholder="请选择默认用户组"
                        class="w-full"
                        clearable
                        @update:model-value="
                          (val) => {
                            componentField['onUpdate:modelValue'](val);
                            void nextTick(() => void triggerAutoSave());
                          }
                        "
                      />
                    </FormControl>
                  </div>
                </FormField>
              </div>
            </div>
          </section>

          <!-- 卡片 6：条款与帮助支持 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">条款与帮助支持</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                配置服务条款确认方式、合规链接与用户技术支持信息
              </p>
            </div>

            <div class="space-y-5 p-6">
              <FormField v-slot="{ value }" name="agree_to_terms_policy">
                <div class="space-y-2">
                  <FormLabel>同意条款策略</FormLabel>
                  <Select
                    :model-value="String(value || 'manual')"
                    @update:model-value="
                      (next) => {
                        if (!next) return;
                        setFieldValue(
                          'agree_to_terms_policy',
                          next as 'automatic' | 'manual_registration' | 'manual'
                        );
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  >
                    <SelectTrigger class="w-full">
                      <SelectValue placeholder="选择同意条款策略" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="automatic">自动同意（展示文末提示）</SelectItem>
                      <SelectItem value="manual_registration">仅注册时手动勾选</SelectItem>
                      <SelectItem value="manual">登录与注册均需手动勾选</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </FormField>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <FormField v-slot="{ componentField }" name="terms_of_use_url">
                  <div class="space-y-2">
                    <FormLabel>使用条款 URL</FormLabel>
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="https://your.terms.of.use/"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                  </div>
                </FormField>

                <FormField v-slot="{ componentField }" name="privacy_policy_url">
                  <div class="space-y-2">
                    <FormLabel>隐私政策 URL</FormLabel>
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="https://your.privacy.policy/"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                  </div>
                </FormField>

                <FormField v-slot="{ componentField }" name="support_email">
                  <div class="space-y-2">
                    <FormLabel>支持邮箱</FormLabel>
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="support@email.com"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                  </div>
                </FormField>

                <FormField v-slot="{ componentField }" name="support_website_url">
                  <div class="space-y-2">
                    <FormLabel>支持网站</FormLabel>
                    <FormControl>
                      <Input
                        v-bind="componentField"
                        placeholder="https://your.website/support"
                        @blur="triggerAutoSave"
                      />
                    </FormControl>
                  </div>
                </FormField>
              </div>
            </div>
          </section>

          <!-- 卡片 7：语言与会话 -->
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h3 class="text-sm font-semibold text-foreground">语言与会话</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">
                管理认证页面的国际化展示策略及未知会话跳转地址
              </p>
            </div>

            <div class="space-y-5 p-6">
              <FormField v-slot="{ value }" name="default_language">
                <div class="space-y-2">
                  <FormLabel>默认语言</FormLabel>
                  <Select
                    :model-value="String(value || 'zh-CN')"
                    @update:model-value="
                      (next) => {
                        if (!next) return;
                        setFieldValue('default_language', String(next));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  >
                    <SelectTrigger class="w-full">
                      <SelectValue placeholder="选择默认语言" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        v-for="lang in languageOptions"
                        :key="lang.value"
                        :value="lang.value"
                      >
                        {{ lang.label }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </FormField>

              <div class="divide-y divide-[var(--hairline)] rounded-xl border border-[var(--hairline)] bg-background/40">
                <div class="flex items-center justify-between gap-4 px-4 py-3">
                  <div class="flex min-w-0 items-center gap-3">
                    <div
                      class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
                    >
                      <Globe class="h-4 w-4" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-sm font-medium text-foreground">登录页语言切换</div>
                      <p class="mt-0.5 text-xs text-muted-foreground">在登录页右上角提供语言切换入口</p>
                    </div>
                  </div>
                  <Switch
                    :model-value="values.i18n_switch === true"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('i18n_switch', Boolean(checked));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </div>

                <div class="flex items-center justify-between gap-4 px-4 py-3">
                  <div class="min-w-0 pl-11">
                    <div class="text-sm font-medium text-foreground">自动检测浏览器语言</div>
                    <p class="mt-0.5 text-xs text-muted-foreground">首次访问时按浏览器偏好自动匹配界面语言</p>
                  </div>
                  <Switch
                    :model-value="Boolean(values.auto_detect_language)"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('auto_detect_language', Boolean(checked));
                        void nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </div>
              </div>

              <FormField v-slot="{ componentField }" name="unknown_session_redirect_url">
                <div class="space-y-2">
                  <FormLabel>未知会话重定向 URL</FormLabel>
                  <FormControl>
                    <Input
                      v-bind="componentField"
                      placeholder="https://your.website.com/login"
                      @blur="triggerAutoSave"
                    />
                  </FormControl>
                </div>
              </FormField>
            </div>
          </section>
        </form>
      </div>

      <!-- 右侧宽屏 16:10 实时预览工作台 -->
      <div class="mt-5 xl:mt-0 xl:h-full xl:overflow-y-auto">
        <LoginPreview
          :config="previewConfig"
          :logo-src="effectiveLogoSrc"
          :social-providers="socialProviders"
        />
      </div>
    </div>

    <!-- 用户名策略弹窗 -->
    <Dialog v-model:open="usernamePolicyDialogOpen">
      <DialogContent class="sm:max-w-[460px]">
        <DialogHeader>
          <DialogTitle>用户名策略</DialogTitle>
        </DialogHeader>

        <div class="space-y-5 py-2">
          <div class="space-y-2">
            <Label>用户名长度</Label>
            <div class="grid grid-cols-2 gap-3">
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">最小值</span>
                <NumberField
                  v-model="policyDraft.min_length"
                  :min="1"
                  :max="64"
                  :format-options="{ useGrouping: false }"
                >
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">最大值</span>
                <NumberField
                  v-model="policyDraft.max_length"
                  :min="1"
                  :max="128"
                  :format-options="{ useGrouping: false }"
                >
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>
            </div>
          </div>

          <div class="space-y-2.5">
            <Label>允许的字符类型</Label>
            <div class="grid grid-cols-2 gap-2.5">
              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-[var(--hairline)] px-3 py-2 text-xs"
              >
                <Checkbox
                  :model-value="policyDraft.allow_uppercase"
                  @update:model-value="(val) => (policyDraft.allow_uppercase = Boolean(val))"
                />
                <span>大写字母（A-Z）</span>
              </label>
              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-[var(--hairline)] px-3 py-2 text-xs"
              >
                <Checkbox
                  :model-value="policyDraft.allow_lowercase"
                  @update:model-value="(val) => (policyDraft.allow_lowercase = Boolean(val))"
                />
                <span>小写字母（a-z）</span>
              </label>
              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-[var(--hairline)] px-3 py-2 text-xs"
              >
                <Checkbox
                  :model-value="policyDraft.allow_numbers"
                  @update:model-value="(val) => (policyDraft.allow_numbers = Boolean(val))"
                />
                <span>数字（0-9）</span>
              </label>
              <label
                class="flex cursor-pointer items-center gap-2 rounded-lg border border-[var(--hairline)] px-3 py-2 text-xs"
              >
                <Checkbox
                  :model-value="policyDraft.allow_underscore"
                  @update:model-value="(val) => (policyDraft.allow_underscore = Boolean(val))"
                />
                <span>下划线（_）</span>
              </label>
            </div>
          </div>

          <div
            class="flex items-center justify-between gap-4 rounded-xl border border-[var(--hairline)] bg-background/40 px-3.5 py-3"
          >
            <div class="text-sm font-medium text-foreground">区分大小写</div>
            <Switch
              :model-value="policyDraft.case_sensitive"
              @update:model-value="(val) => (policyDraft.case_sensitive = Boolean(val))"
            />
          </div>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="usernamePolicyDialogOpen = false">
            取消
          </Button>
          <Button type="button" @click="saveUsernamePolicy">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { useForm, type TypedSchema } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import {
  ArrowUpRight,
  Check,
  Fingerprint,
  Globe,
  ImagePlus,
  Mail,
  Minus,
  Moon,
  Phone,
  Plus,
  Share2,
  ShieldCheck,
  User,
  X,
} from 'lucide-vue-next';

import { listGroups } from '@cool/api/polaris/v1/group';
import { listOAuthProviderConfigs } from '@cool/api/polaris/v1/oauth-provider';
import { listRoles } from '@cool/api/polaris/v1/role';
import { CAPTCHA_TYPE_OPTIONS } from '@cool/api/polaris/v1/site';
import {
  DEFAULT_SIGNIN_METHODS,
  DEFAULT_USERNAME_POLICY,
  LoginConfigSchema,
  type LoginConfig,
  type SignInMethodItem,
  type UsernamePolicy,
} from '@cool/api/polaris/v1/configuration-schema';
import { CONFIG_GROUP_BASIC, CONFIG_GROUP_LOGIN } from '@cool/api/constants/configuration';
import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { THEME_PALETTES } from '@cool/shared/settings/projectSetting';
import { useUserStore } from '@cool/shared/store/modules/user';
import ImageUploader from '@/components/ImageUploader.vue';
import defaultPlatformLogo from '@cool/shared/assets/brands/polaris.svg';
import { errorImg } from '@/utils/hotgo';
import { TreeSelect } from '@cool/ui/components/tree-select';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { FormControl, FormField, FormLabel } from '@cool/ui/components/ui/form';
import { Input } from '@cool/ui/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';
import LoginPreview from './components/login-preview.vue';

type IdentifierKey = 'username' | 'email' | 'mobile';

interface TreeOption {
  label: string;
  value: number;
  children?: TreeOption[];
}

const IDENTIFIER_OPTIONS: Array<{ value: IdentifierKey; label: string }> = [
  { value: 'username', label: '用户名' },
  { value: 'email', label: '邮件地址' },
  { value: 'mobile', label: '手机号码' },
];

const FORGOT_METHOD_OPTIONS = [
  { value: 'email', label: '邮箱验证码' },
  { value: 'mobile', label: '手机验证码' },
];

const BASE_LANGUAGE_OPTIONS = [
  { value: 'zh-CN', label: '简体中文（zh-CN）' },
  { value: 'en-US', label: 'English（en-US）' },
  { value: 'zh-TW', label: '繁體中文（zh-TW）' },
];

function normalizeNumberValue(value: unknown): number | null {
  if (value === null || value === undefined || value === '') {
    return null;
  }
  const num = Number(value);
  return Number.isNaN(num) ? null : num;
}

function clampInt(val: unknown, min: number, max: number, fallback: number): number {
  const num = Number(val);
  if (Number.isNaN(num)) return fallback;
  return Math.min(max, Math.max(min, Math.trunc(num)));
}

const userStore = useUserStore();

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const group = ref(CONFIG_GROUP_LOGIN);
const loading = ref(false);
const saving = ref(false);
const pendingAutoSave = ref(false);
const initialSnapshot = ref('');

const usernamePolicyDialogOpen = ref(false);
const policyDraft = reactive<UsernamePolicy>({ ...DEFAULT_USERNAME_POLICY });

const basicLogoUrl = ref('');
const avatarUrl = ref('');
const socialProviders = ref<Array<{ key: string; label: string }>>([]);

const options = ref<{
  role: TreeOption[];
  group: Array<{ label: string; value: string }>;
}>({
  role: [],
  group: [],
});

const formSchema = toTypedSchema(LoginConfigSchema) as unknown as TypedSchema<LoginConfig>;

const { setValues, setFieldValue, values, validate } = useForm<LoginConfig>({
  validationSchema: formSchema,
  initialValues: LoginConfigSchema.parse({}),
});

function snapshotValues() {
  return JSON.stringify(values);
}

watch(
  () => values.avatar,
  (key) => {
    avatarUrl.value = key || '';
  },
  { immediate: true }
);

const effectiveLogoSrc = computed(() => {
  const customLogo = values.logo_url?.trim();
  if (customLogo) return customLogo;
  if (basicLogoUrl.value) return basicLogoUrl.value;
  return defaultPlatformLogo;
});

function isThemeSelected(dot: string): boolean {
  return (values.brand_color?.trim() || '#18181B').toUpperCase() === dot.toUpperCase();
}

const languageOptions = computed(() => {
  const current = values.default_language?.trim();
  if (!current || BASE_LANGUAGE_OPTIONS.some((item) => item.value === current)) {
    return BASE_LANGUAGE_OPTIONS;
  }
  return [...BASE_LANGUAGE_OPTIONS, { value: current, label: current }];
});

const availableSignupIdentifiers = computed(() => {
  const selected = new Set(values.signup_identifiers || []);
  return IDENTIFIER_OPTIONS.filter((item) => !selected.has(item.value));
});

const hasVerifiableSignupIdentifier = computed(() =>
  (values.signup_identifiers || []).some((id) => id === 'email' || id === 'mobile')
);

const availableSignInIdentifiers = computed(() => {
  const selected = new Set((values.signin_methods || []).map((item) => item.identifier));
  return IDENTIFIER_OPTIONS.filter((item) => !selected.has(item.value));
});

const availableForgotMethods = computed(() => {
  const selected = new Set(values.forgot_password_methods || []);
  return FORGOT_METHOD_OPTIONS.filter((item) => !selected.has(item.value));
});

const currentUsernamePolicy = computed<UsernamePolicy>(
  () => values.username_policy ?? DEFAULT_USERNAME_POLICY
);

const usernameCharsetSummary = computed(() => {
  const p = currentUsernamePolicy.value;
  const parts: string[] = [];
  if (p.allow_uppercase) parts.push('A-Z');
  if (p.allow_lowercase) parts.push('a-z');
  if (p.allow_numbers) parts.push('0-9');
  if (p.allow_underscore) parts.push('_');
  return parts.length > 0 ? parts.join(' / ') : '无字符限制';
});

const previewConfig = computed<LoginConfig>(() => ({
  register_enable: values.register_enable ?? 1,
  captcha_enable: values.captcha_enable ?? 1,
  captcha_type: values.captcha_type ?? 0,
  avatar: values.avatar ?? '',
  role_id: values.role_id ?? null,
  group_ids: values.group_ids ?? [],
  i18n_switch: Boolean(values.i18n_switch),
  default_language: values.default_language ?? 'zh-CN',
  projectName: values.projectName ?? 'Cool Platform',
  brand_color: values.brand_color ?? '#18181B',
  logo_url: values.logo_url ?? '',
  favicon_url: values.favicon_url ?? '',
  dark_mode_enable: values.dark_mode_enable ?? true,
  custom_css: values.custom_css ?? '',
  signup_identifiers: values.signup_identifiers ?? ['username'],
  signup_require_password: values.signup_require_password ?? true,
  signup_verify_required: Boolean(values.signup_verify_required),
  signin_methods: values.signin_methods ?? DEFAULT_SIGNIN_METHODS,
  forgot_password_methods: values.forgot_password_methods ?? ['email'],
  social_login_enable: values.social_login_enable ?? true,
  passkey_enable: Boolean(values.passkey_enable),
  sso_enable: Boolean(values.sso_enable),
  username_policy: values.username_policy ?? DEFAULT_USERNAME_POLICY,
  unknown_session_redirect_url: values.unknown_session_redirect_url ?? '',
  terms_of_use_url: values.terms_of_use_url ?? '',
  privacy_policy_url: values.privacy_policy_url ?? '',
  agree_to_terms_policy: values.agree_to_terms_policy ?? 'manual',
  support_email: values.support_email ?? '',
  support_website_url: values.support_website_url ?? '',
  auto_detect_language: values.auto_detect_language ?? true,
  mfa_enable: values.mfa_enable ?? 2,
  mfa_trigger_new_device: values.mfa_trigger_new_device ?? 1,
  mfa_trigger_new_ip: values.mfa_trigger_new_ip ?? 0,
  mfa_trigger_blacklist: values.mfa_trigger_blacklist ?? 1,
  mfa_risk_threshold: values.mfa_risk_threshold ?? 50,
  mfa_sensitive_actions: values.mfa_sensitive_actions ?? ['transfer', 'delete_account'],
  mfa_methods: values.mfa_methods ?? ['totp'],
  mfa_trust_days: values.mfa_trust_days ?? 30,
}));

function getIdentifierIcon(key: string) {
  if (key === 'email') return Mail;
  if (key === 'mobile') return Phone;
  return User;
}

function getIdentifierName(key: string) {
  return IDENTIFIER_OPTIONS.find((item) => item.value === key)?.label || key;
}

function getForgotMethodLabel(key: string) {
  return FORGOT_METHOD_OPTIONS.find((item) => item.value === key)?.label || key;
}

function addSignupIdentifier(key: IdentifierKey) {
  const current = values.signup_identifiers || [];
  if (current.includes(key)) return;
  setFieldValue('signup_identifiers', [...current, key]);
  void nextTick(() => void triggerAutoSave());
}

function removeSignupIdentifier(key: string) {
  const current = values.signup_identifiers || [];
  if (current.length <= 1) return;
  const next = current.filter((item) => item !== key);
  setFieldValue('signup_identifiers', next);
  if (!next.some((item) => item === 'email' || item === 'mobile')) {
    setFieldValue('signup_verify_required', false);
  }
  void nextTick(() => void triggerAutoSave());
}

function addSignInMethod(key: IdentifierKey) {
  const current = values.signin_methods || [];
  if (current.some((item) => item.identifier === key)) return;
  const nextItem: SignInMethodItem = {
    identifier: key,
    password: key === 'username' || key === 'email',
    verification_code: key !== 'username',
  };
  setFieldValue('signin_methods', [...current, nextItem]);
  void nextTick(() => void triggerAutoSave());
}

function removeSignInMethod(key: string) {
  const current = values.signin_methods || [];
  if (current.length <= 1) return;
  setFieldValue(
    'signin_methods',
    current.filter((item) => item.identifier !== key)
  );
  void nextTick(() => void triggerAutoSave());
}

function updateSignInMethod(
  key: IdentifierKey,
  field: 'password' | 'verification_code',
  checked: boolean
) {
  const current = values.signin_methods || [];
  const next = current.map((item) => {
    if (item.identifier !== key) return item;
    return Object.assign({}, item, { [field]: checked });
  });
  setFieldValue('signin_methods', next);
  void nextTick(() => void triggerAutoSave());
}

function addForgotMethod(key: string) {
  const current = values.forgot_password_methods || [];
  if (current.includes(key)) return;
  setFieldValue('forgot_password_methods', [...current, key]);
  void nextTick(() => void triggerAutoSave());
}

function removeForgotMethod(key: string) {
  const current = values.forgot_password_methods || [];
  setFieldValue(
    'forgot_password_methods',
    current.filter((item) => item !== key)
  );
  void nextTick(() => void triggerAutoSave());
}

function selectBrandColor(color: string) {
  setFieldValue('brand_color', color);
  void nextTick(() => void triggerAutoSave());
}

function handleSelectLogoAsset(assetUrl: string) {
  if (!assetUrl) return;
  setFieldValue('logo_url', assetUrl);
  void nextTick(() => void triggerAutoSave());
}

function openUsernamePolicyModal() {
  Object.assign(policyDraft, currentUsernamePolicy.value);
  usernamePolicyDialogOpen.value = true;
}

function saveUsernamePolicy() {
  const minLen = clampInt(policyDraft.min_length, 1, 64, 3);
  const maxLen = clampInt(policyDraft.max_length, minLen, 128, Math.max(minLen, 32));
  setFieldValue('username_policy', {
    min_length: minLen,
    max_length: maxLen,
    allow_uppercase: Boolean(policyDraft.allow_uppercase),
    allow_lowercase: Boolean(policyDraft.allow_lowercase),
    allow_numbers: Boolean(policyDraft.allow_numbers),
    allow_underscore: Boolean(policyDraft.allow_underscore),
    case_sensitive: Boolean(policyDraft.case_sensitive),
  });
  usernamePolicyDialogOpen.value = false;
  void nextTick(() => void triggerAutoSave());
}

async function loadOptions() {
  const [roleRes, groupRes, basicRes, oauthRes] = await Promise.allSettled([
    listRoles({ page: 1, page_size: 200, app_id: '0' }),
    listGroups({ page: 1, page_size: 200 }),
    fetchGroupConfig(CONFIG_GROUP_BASIC),
    listOAuthProviderConfigs(),
  ]);

  if (roleRes.status === 'fulfilled' && roleRes.value.items?.length) {
    options.value.role = roleRes.value.items.map((item) => ({
      label: item.name ?? '',
      value: Number(item.id),
    }));
  }
  if (groupRes.status === 'fulfilled' && groupRes.value.items?.length) {
    options.value.group = groupRes.value.items.map((item) => ({
      label: item.name ?? '',
      value: String(item.id),
    }));
  }
  if (basicRes.status === 'fulfilled' && basicRes.value.basicLogo) {
    basicLogoUrl.value = basicRes.value.basicLogo;
  }
  if (oauthRes.status === 'fulfilled' && oauthRes.value.items?.length) {
    socialProviders.value = oauthRes.value.items
      .filter((item) => item.status === 1)
      .map((item) => ({
        key: item.name || item.id,
        label: item.display_name || item.name || item.provider_type,
      }));
  }
}

async function triggerAutoSave() {
  if (loading.value || !initialSnapshot.value) return;
  const currentSnapshot = snapshotValues();
  if (currentSnapshot === initialSnapshot.value) return;

  const validation = await validate();
  if (!validation.valid) {
    toast.error('请检查登录注册配置中的输入格式');
    return;
  }

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    // 读取最新完整配置，确保保存登录注册配置时保留「多因素认证」页签中的 MFA 字段
    const latest = await fetchGroupConfig(group.value);
    const payload = LoginConfigSchema.parse({
      ...values,
      role_id: normalizeNumberValue(values.role_id),
      group_ids: (values.group_ids || []).map(String),
      mfa_enable: latest.mfa_enable,
      mfa_trigger_new_device: latest.mfa_trigger_new_device,
      mfa_trigger_new_ip: latest.mfa_trigger_new_ip,
      mfa_trigger_blacklist: latest.mfa_trigger_blacklist,
      mfa_risk_threshold: latest.mfa_risk_threshold,
      mfa_sensitive_actions: latest.mfa_sensitive_actions,
      mfa_methods: latest.mfa_methods,
      mfa_trust_days: latest.mfa_trust_days,
    });
    await saveGroupConfig(group.value, payload);
    initialSnapshot.value = currentSnapshot;
    emit('save-state', 'saved');
    void userStore.LoadLoginConfig().catch(() => undefined);
  } catch {
    emit('save-state', 'idle');
    toast.error('保存失败');
  } finally {
    saving.value = false;
    if (pendingAutoSave.value) {
      pendingAutoSave.value = false;
      if (snapshotValues() !== initialSnapshot.value) {
        void triggerAutoSave();
      }
    }
  }
}

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    setValues({
      ...config,
      role_id: normalizeNumberValue(config.role_id),
      group_ids: (config.group_ids || []).map(String),
    });
    await nextTick();
    initialSnapshot.value = snapshotValues();
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await Promise.all([load(), loadOptions()]);
});
</script>
