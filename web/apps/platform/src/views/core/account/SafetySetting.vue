<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-foreground">{{ t('accountCenter.security.title') }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ t('accountCenter.security.subtitle') }}
      </p>
    </div>

    <Alert
      v-if="passwordStatus?.expired || passwordStatus?.expiring_soon"
      :variant="passwordStatus.expired ? 'destructive' : 'default'"
    >
      <AlertCircle class="h-4 w-4" />
      <AlertDescription class="flex items-center justify-between gap-4">
        <span>{{ passwordReminderText }}</span>
        <Button size="sm" variant="outline" @click="showPasswordModal = true">{{ t('accountCenter.security.changeNow') }}</Button>
      </AlertDescription>
    </Alert>

    <!-- 1. 用户名 -->
    <section class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.username') }}</h2>
      <div class="overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="w-32 shrink-0 text-sm font-medium text-foreground">{{ t('accountCenter.security.sections.username') }}</div>
            <div class="min-w-0 flex-1 truncate text-sm text-foreground">
              {{ profile?.username || '-' }}
            </div>
          </div>
          <span class="shrink-0 text-xs text-muted-foreground">{{ t('common.immutable') }}</span>
        </div>
      </div>
    </section>

    <!-- 2. 邮箱 / 手机号 -->
    <section class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.contact') }}</h2>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <Mail class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span>{{ t('accountCenter.security.sections.email') }}</span>
            </div>
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <span
                class="truncate text-sm"
                :class="profile?.email ? 'text-foreground' : 'text-muted-foreground'"
              >
                {{ profile?.email || t('common.notSet') }}
              </span>
              <span
                v-if="profile?.email"
                class="inline-flex shrink-0 items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
                :class="
                  profile.email_verified
                    ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : 'bg-amber-500/10 text-amber-600 dark:text-amber-400'
                "
              >
                {{ profile.email_verified ? t('common.verified') : t('common.unverified') }}
              </span>
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-3">
            <button
              v-if="profile?.email && !profile.email_verified"
              type="button"
              class="text-sm font-medium text-amber-600 transition-opacity hover:opacity-80 dark:text-amber-400"
              @click="openEmailModal('verify')"
            >
              {{ t('common.verify') }}
            </button>
            <button
              type="button"
              class="text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
              @click="openEmailModal('change')"
            >
              {{ profile?.email ? t('common.change') : t('common.add') }}
            </button>
          </div>
        </div>

        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <Smartphone class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span>{{ t('accountCenter.security.sections.mobile') }}</span>
            </div>
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <span
                class="truncate text-sm"
                :class="profile?.mobile ? 'text-foreground' : 'text-muted-foreground'"
              >
                {{ profile?.mobile || t('common.notSet') }}
              </span>
              <span
                v-if="profile?.mobile"
                class="inline-flex shrink-0 items-center rounded-full px-2 py-0.5 text-[11px] font-medium"
                :class="
                  profile.phone_verified
                    ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : 'bg-amber-500/10 text-amber-600 dark:text-amber-400'
                "
              >
                {{ profile.phone_verified ? t('common.verified') : t('common.unverified') }}
              </span>
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-3">
            <button
              v-if="profile?.mobile && !profile.phone_verified"
              type="button"
              class="text-sm font-medium text-amber-600 transition-opacity hover:opacity-80 dark:text-amber-400"
              @click="openMobileModal('verify')"
            >
              {{ t('common.verify') }}
            </button>
            <button
              type="button"
              class="text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
              @click="openMobileModal('change')"
            >
              {{ profile?.mobile ? t('common.change') : t('common.add') }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 3. 密码 -->
    <section class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.password') }}</h2>
      <div class="overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <KeyRound class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span>{{ t('accountCenter.security.sections.password') }}</span>
            </div>
            <div class="flex min-w-0 flex-1 items-center">
              <span
                class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="
                  passwordStatus?.expired
                    ? 'bg-destructive/10 text-destructive'
                    : passwordStatus?.expiring_soon
                      ? 'bg-amber-500/10 text-amber-600 dark:text-amber-400'
                      : 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                "
              >
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="
                    passwordStatus?.expired
                      ? 'bg-destructive'
                      : passwordStatus?.expiring_soon
                        ? 'bg-amber-500'
                        : 'bg-emerald-500'
                  "
                />
                {{
                  passwordStatus?.expired
                    ? t('accountCenter.security.passwordStatus.expired')
                    : passwordStatus?.expiring_soon
                      ? t('accountCenter.security.passwordStatus.expiringSoon')
                      : t('accountCenter.security.passwordStatus.configured')
                }}
              </span>
            </div>
          </div>
          <button
            type="button"
            class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
            @click="showPasswordModal = true"
          >
            {{ t('common.change') }}
          </button>
        </div>
      </div>
    </section>

    <!-- 4. 两步验证 -->
    <section class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.mfa') }}</h2>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="min-w-0 flex-1 space-y-0.5">
            <div class="text-sm font-medium text-foreground">两步验证</div>
            <p class="text-xs text-muted-foreground">
              {{
                is2FAEnabled
                  ? '你的两步验证已开启，登录时将验证动态验证码。'
                  : '你的两步验证偏好已关闭。安全策略仍可能要求进行额外验证。'
              }}
            </p>
          </div>
          <Switch
            :model-value="is2FAEnabled"
            @update:model-value="handleToggle2FA"
          />
        </div>

        <!-- 通行密钥 -->
        <div class="px-5 py-4">
          <div class="flex items-center justify-between gap-4">
            <div class="flex min-w-0 flex-1 items-center gap-4">
              <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
                <Fingerprint class="h-4 w-4 shrink-0 text-muted-foreground" />
                <span>通行密钥</span>
              </div>
              <div class="flex min-w-0 flex-1 items-center gap-2">
                <span
                  v-if="passkeys.length > 0"
                  class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-600 dark:text-emerald-400"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                  已添加 {{ passkeys.length }} 个
                </span>
                <span v-else-if="!webAuthnSupported" class="text-sm text-muted-foreground">
                  当前浏览器不支持
                </span>
                <span v-else class="text-sm text-muted-foreground">未设置</span>
              </div>
            </div>
            <button
              type="button"
              :disabled="!webAuthnSupported || addingPasskey"
              class="inline-flex shrink-0 items-center gap-1.5 text-sm font-medium transition-opacity"
              :class="
                webAuthnSupported && !addingPasskey
                  ? 'text-primary hover:opacity-80'
                  : 'cursor-not-allowed text-muted-foreground/50'
              "
              @click="handleRegisterPasskey"
            >
              <Loader2 v-if="addingPasskey" class="h-3.5 w-3.5 animate-spin" />
              {{ addingPasskey ? '验证中...' : '添加' }}
            </button>
          </div>

          <!-- 已添加的通行密钥内联列表 -->
          <div v-if="passkeys.length > 0" class="mt-3 space-y-2 pl-0 sm:pl-36">
            <div
              v-for="item in passkeys"
              :key="item.id"
              class="flex items-center justify-between gap-3 rounded-xl bg-muted/40 px-3.5 py-2.5"
            >
              <div class="min-w-0 flex-1">
                <div v-if="editingPasskeyId === item.id" class="flex items-center gap-2">
                  <Input
                    v-model="editingPasskeyName"
                    maxlength="64"
                    class="h-7 text-sm"
                    :disabled="savingPasskeyId === item.id"
                    @keyup.enter="savePasskeyName(item)"
                  />
                  <Button
                    size="sm"
                    class="h-7 shrink-0 px-2.5 text-xs"
                    :disabled="savingPasskeyId === item.id || !editingPasskeyName.trim()"
                    @click="savePasskeyName(item)"
                  >
                    保存
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    class="h-7 shrink-0 px-2 text-xs"
                    @click="editingPasskeyId = null"
                  >
                    取消
                  </Button>
                </div>
                <template v-else>
                  <div class="truncate text-sm font-medium text-foreground">
                    {{ item.display_name || '通行密钥' }}
                  </div>
                  <div class="mt-0.5 text-xs text-muted-foreground">
                    添加于 {{ formatDateTime(item.created_at) }}
                    <template v-if="item.last_used_at">
                      · 最近使用 {{ formatDateTime(item.last_used_at) }}
                    </template>
                  </div>
                </template>
              </div>
              <div v-if="editingPasskeyId !== item.id" class="flex shrink-0 items-center gap-1.5">
                <button
                  type="button"
                  title="重命名"
                  class="rounded p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  @click="startEditPasskeyName(item)"
                >
                  <Pencil class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  title="删除"
                  :disabled="deletingPasskeyId === item.id"
                  class="rounded p-1 text-destructive transition-opacity hover:opacity-80 disabled:opacity-50"
                  @click="handleDeletePasskey(item)"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- 身份验证器应用 -->
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <ScanFace class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span>身份验证器应用</span>
            </div>
            <div class="flex min-w-0 flex-1 items-center">
              <span
                v-if="is2FAEnabled"
                class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-600 dark:text-emerald-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                已设置
              </span>
              <span v-else class="text-sm text-muted-foreground">未设置</span>
            </div>
          </div>
          <button
            type="button"
            class="shrink-0 text-sm font-medium transition-opacity hover:opacity-80"
            :class="is2FAEnabled ? 'text-destructive' : 'text-pill-active-icon'"
            @click="is2FAEnabled ? (showDisable2FADialog = true) : startEnable2FA()"
          >
            {{ is2FAEnabled ? '停用' : '添加' }}
          </button>
        </div>

        <!-- 备用码 -->
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <FileKey2 class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span>备用码</span>
            </div>
            <div
              class="min-w-0 flex-1 truncate text-sm"
              :class="is2FAEnabled ? 'text-foreground' : 'text-muted-foreground'"
            >
              {{ is2FAEnabled ? '已生成（可重新生成）' : '未设置' }}
            </div>
          </div>
          <button
            type="button"
            :disabled="!is2FAEnabled || regeneratingBackupCodes"
            class="shrink-0 text-sm font-medium transition-opacity"
            :class="
              is2FAEnabled
                ? 'text-pill-active-icon hover:opacity-80'
                : 'cursor-not-allowed text-muted-foreground/50'
            "
            @click="handleRegenerateBackupCodes"
          >
            {{ regeneratingBackupCodes ? '生成中...' : is2FAEnabled ? '重新生成' : '添加' }}
          </button>
        </div>
      </div>
    </section>

    <!-- 5. 第三方账号绑定（有启用提供方时展示） -->
    <section v-if="oauthProviders.length > 0" class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.social') }}</h2>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div
          v-for="provider in oauthProviders"
          :key="provider.name"
          class="flex items-center justify-between gap-4 px-5 py-4"
        >
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <div class="flex w-32 shrink-0 items-center gap-2.5 text-sm font-medium text-foreground">
              <Link2 class="h-4 w-4 shrink-0 text-muted-foreground" />
              <span class="truncate">{{ provider.display_name || provider.name }}</span>
            </div>
            <div class="min-w-0 flex-1 truncate text-sm">
              <span
                v-if="oauthBindings[provider.name]"
                class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-600 dark:text-emerald-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                {{ oauthBindings[provider.name]?.nickname || '已绑定' }}
              </span>
              <span v-else class="text-muted-foreground">未绑定</span>
            </div>
          </div>
          <button
            v-if="oauthBindings[provider.name]"
            type="button"
            :disabled="unbindingProvider === provider.name"
            class="shrink-0 text-sm font-medium text-destructive transition-opacity hover:opacity-80 disabled:opacity-50"
            @click="handleUnbindOAuth(provider)"
          >
            {{ unbindingProvider === provider.name ? '解绑中...' : '解绑' }}
          </button>
          <button
            v-else
            type="button"
            class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
            @click="handleBindOAuth(provider)"
          >
            绑定
          </button>
        </div>
      </div>
    </section>

    <!-- 6. 活跃会话 -->
    <section class="space-y-2">
      <div class="flex items-center justify-between">
        <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.sessions') }}</h2>
        <button
          v-if="activeSessions.length > 0"
          type="button"
          :disabled="loggingOutAll"
          class="text-xs font-medium text-destructive transition-opacity hover:opacity-80 disabled:opacity-50"
          @click="handleLogoutAll"
        >
          全部下线
        </button>
      </div>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div v-if="sessionsLoading" class="px-5 py-6 text-center text-xs text-muted-foreground">
          正在加载活跃会话...
        </div>
        <div v-else-if="activeSessions.length === 0" class="px-5 py-6 text-center text-xs text-muted-foreground">
          暂无活跃会话
        </div>
        <div
          v-for="session in activeSessions"
          v-else
          :key="session.id"
          class="flex items-center justify-between gap-4 px-5 py-3.5"
        >
          <div class="flex min-w-0 flex-1 items-center gap-3">
            <Monitor class="h-4 w-4 shrink-0 text-muted-foreground" />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span
                  class="truncate text-sm font-medium text-foreground"
                  :title="session.user_agent || session.device_info || ''"
                >
                  {{ session.device_info || '未知设备' }}
                </span>
                <span
                  v-if="session.is_current"
                  class="rounded-full bg-accent-soft px-2 py-0.5 text-[11px] font-medium text-pill-active-icon"
                >
                  当前设备
                </span>
                <span
                  v-else
                  class="rounded-full bg-emerald-500/10 px-2 py-0.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400"
                >
                  活跃
                </span>
              </div>
              <div class="mt-0.5 truncate text-xs text-muted-foreground">
                {{ session.ip_address || '-' }} · 最近活跃 {{ formatDateTime(session.last_active_at) }}
              </div>
            </div>
          </div>
          <span v-if="session.is_current" class="shrink-0 text-xs text-muted-foreground">
            当前会话
          </span>
          <button
            v-else
            type="button"
            :disabled="revokingSessionId === session.id"
            class="shrink-0 text-sm font-medium text-destructive transition-opacity hover:opacity-80 disabled:opacity-50"
            @click="handleRevokeSession(session)"
          >
            撤销
          </button>
        </div>
      </div>

      <div v-if="!sessionsLoading && historySessions.length > 0" class="space-y-2 pt-1">
        <button
          type="button"
          class="text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
          @click="showHistorySessions = !showHistorySessions"
        >
          {{ showHistorySessions ? '收起历史会话' : `查看历史会话（${historySessions.length}）` }}
        </button>

        <div
          v-if="showHistorySessions"
          class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface/70 shadow-[var(--card-shadow)]"
        >
          <div
            v-for="session in historySessions"
            :key="session.id"
            class="flex items-center justify-between gap-4 px-5 py-3"
          >
            <div class="flex min-w-0 flex-1 items-center gap-3">
              <Monitor class="h-4 w-4 shrink-0 text-muted-foreground/70" />
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span
                    class="truncate text-sm text-foreground/85"
                    :title="session.user_agent || session.device_info || ''"
                  >
                    {{ session.device_info || '未知设备' }}
                  </span>
                  <span class="text-[11px] text-muted-foreground">
                    {{ formatSessionStatus(session.status) }}
                  </span>
                </div>
                <div class="mt-0.5 truncate text-xs text-muted-foreground">
                  {{ session.ip_address || '-' }} · 最近活跃 {{ formatDateTime(session.last_active_at) }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 7. 可信设备 -->
    <section class="space-y-2">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('accountCenter.security.sections.trustedDevices') }}</h2>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div v-if="devicesLoading" class="px-5 py-6 text-center text-xs text-muted-foreground">
          正在加载可信设备...
        </div>
        <div
          v-else-if="trustedDevices.length === 0"
          class="px-5 py-6 text-center text-xs text-muted-foreground"
        >
          暂无已信任设备
        </div>
        <div
          v-for="device in trustedDevices"
          v-else
          :key="device.id"
          class="flex items-center justify-between gap-4 px-5 py-3.5"
        >
          <div class="flex min-w-0 flex-1 items-center gap-3">
            <Laptop class="h-4 w-4 shrink-0 text-muted-foreground" />
            <div class="min-w-0 flex-1">
              <div
                class="truncate text-sm font-medium text-foreground"
                :title="device.user_agent || device.device_name || ''"
              >
                {{ device.device_name || '未知设备' }}
              </div>
              <div class="mt-0.5 truncate text-xs text-muted-foreground">
                {{ device.ip_address || '-' }} · 信任到期 {{ formatDateTime(device.expires_at) }}
              </div>
            </div>
          </div>
          <button
            type="button"
            :disabled="removingDeviceId === device.id"
            class="shrink-0 text-sm font-medium text-destructive transition-opacity hover:opacity-80 disabled:opacity-50"
            @click="handleRemoveTrustedDevice(device)"
          >
            移除
          </button>
        </div>
      </div>
    </section>

    <!-- 个人数据与账号注销 -->
    <section class="space-y-3">
      <h2 class="px-1 text-xs font-medium tracking-wider text-muted-foreground">
        隐私与账号注销
      </h2>
      <div
        class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
      >
        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium text-foreground">导出个人数据</div>
            <div class="mt-0.5 text-xs text-muted-foreground">
              下载您的个人档案、登录会话与安全绑定数据副本（JSON 格式）
            </div>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="h-8 shrink-0 text-xs"
            :disabled="exportingMyData"
            @click="handleExportMyData"
          >
            <Download class="mr-1.5 h-3.5 w-3.5" />
            {{ exportingMyData ? '导出中...' : '导出数据' }}
          </Button>
        </div>

        <div class="flex items-center justify-between gap-4 px-5 py-4">
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium text-destructive">注销账号</div>
            <div v-if="props.profile?.deletion_scheduled_at" class="mt-0.5 text-xs text-amber-600 dark:text-amber-400">
              账号已进入 7 天注销冷静期，计划于 {{ formatDateTime(props.profile.deletion_scheduled_at) }} 永久注销，期间可随时撤销。
            </div>
            <div v-else class="mt-0.5 text-xs text-muted-foreground">
              提交注销申请后将进入 7 天冷静期，冷静期结束后账号将被永久注销
            </div>
          </div>
          <Button
            v-if="props.profile?.deletion_scheduled_at"
            variant="outline"
            size="sm"
            class="h-8 shrink-0 text-xs"
            :disabled="cancellingDeletion"
            @click="handleCancelDeletion"
          >
            {{ cancellingDeletion ? '撤销中...' : '撤销注销' }}
          </Button>
          <Button
            v-else
            variant="destructive"
            size="sm"
            class="h-8 shrink-0 text-xs"
            @click="openDeletionDialog"
          >
            <UserX class="mr-1.5 h-3.5 w-3.5" />
            申请注销
          </Button>
        </div>
      </div>
    </section>

    <!-- 申请注销账号对话框 -->
    <Dialog v-model:open="showDeletionDialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-2">
          <DialogTitle class="flex items-center gap-2 text-lg text-destructive">
            <UserX class="h-5 w-5" />
            申请注销账号（7 天冷静期）
          </DialogTitle>
          <DialogDescription>
            请输入当前登录密码以确认注销申请。提交后有 7 天冷静期，您随时可以登录撤销。
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-3 py-2">
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-foreground">当前密码</label>
            <Input
              v-model="deletionPassword"
              type="password"
              autocomplete="current-password"
              placeholder="请输入当前登录密码"
            />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-foreground">注销原因（可选）</label>
            <Input v-model="deletionReason" placeholder="如：不再使用该账号" />
          </div>
        </div>
        <DialogFooter class="gap-2">
          <Button variant="outline" @click="showDeletionDialog = false">取消</Button>
          <Button
            variant="destructive"
            :disabled="requestingDeletion || !deletionPassword.trim()"
            @click="handleRequestDeletion"
          >
            {{ requestingDeletion ? '提交中...' : '确认申请注销' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 修改密码对话框 -->
    <Dialog v-model:open="showPasswordModal">
      <DialogContent
        class="gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)] sm:max-w-[440px]"
      >
        <DialogHeader class="flex-row items-center gap-3.5 space-y-0 px-6 pt-6 pb-4 text-left">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
          >
            <KeyRound class="h-5 w-5" />
          </div>
          <div class="min-w-0 space-y-1">
            <DialogTitle class="text-base font-semibold tracking-tight text-foreground">
              修改登录密码
            </DialogTitle>
            <DialogDescription class="text-xs leading-relaxed text-muted-foreground">
              修改成功后当前登录会话将失效，需要重新登录
            </DialogDescription>
          </div>
        </DialogHeader>

        <Form
          v-slot="{ values }"
          :validation-schema="passwordSchema"
          :initial-values="{ old_password: '', new_password: '', confirm_password: '' }"
          @submit="onPasswordSubmit"
        >
          <div class="space-y-4 px-6 pb-5">
            <FormField v-slot="{ componentField }" name="old_password">
              <FormItem class="space-y-1.5">
                <FormLabel class="text-xs font-medium text-foreground">当前密码</FormLabel>
                <FormControl>
                  <div class="relative">
                    <Input
                      :type="showOldPassword ? 'text' : 'password'"
                      autocomplete="current-password"
                      v-bind="componentField"
                      placeholder="请输入当前密码"
                      class="h-10 rounded-xl pr-10"
                    />
                    <button
                      type="button"
                      class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                      :aria-label="showOldPassword ? '隐藏当前密码' : '显示当前密码'"
                      @click="showOldPassword = !showOldPassword"
                    >
                      <EyeOff v-if="showOldPassword" class="h-4 w-4" />
                      <Eye v-else class="h-4 w-4" />
                    </button>
                  </div>
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>

            <FormField v-slot="{ componentField }" name="new_password">
              <FormItem class="space-y-1.5">
                <FormLabel class="text-xs font-medium text-foreground">新密码</FormLabel>
                <FormControl>
                  <div class="relative">
                    <Input
                      :type="showNewPassword ? 'text' : 'password'"
                      autocomplete="new-password"
                      v-bind="componentField"
                      :placeholder="`请输入至少 ${effectiveMinLength} 位新密码`"
                      class="h-10 rounded-xl pr-10"
                    />
                    <button
                      type="button"
                      class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                      :aria-label="showNewPassword ? '隐藏新密码' : '显示新密码'"
                      @click="showNewPassword = !showNewPassword"
                    >
                      <EyeOff v-if="showNewPassword" class="h-4 w-4" />
                      <Eye v-else class="h-4 w-4" />
                    </button>
                  </div>
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>

            <!-- 实时密码强度与规则校验卡片 -->
            <div class="space-y-2.5 rounded-xl border border-[var(--hairline)] bg-muted/25 px-3.5 py-3">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium text-muted-foreground">密码强度</span>
                <span
                  v-if="getPasswordCheckState(values.new_password).strengthLabel"
                  class="font-medium"
                  :class="getPasswordCheckState(values.new_password).textColorClass"
                >
                  {{ getPasswordCheckState(values.new_password).strengthLabel }}
                </span>
                <span v-else class="text-muted-foreground/70">未输入</span>
              </div>
              <div class="grid grid-cols-4 gap-1.5">
                <span
                  v-for="seg in 4"
                  :key="seg"
                  class="h-1 rounded-full transition-colors duration-200"
                  :class="
                    seg <= getPasswordCheckState(values.new_password).strengthLevel
                      ? getPasswordCheckState(values.new_password).barColorClass
                      : 'bg-border/60'
                  "
                />
              </div>
              <div class="grid grid-cols-2 gap-x-3 gap-y-1.5 pt-0.5 text-xs">
                <div
                  v-for="rule in getPasswordCheckState(values.new_password).rules"
                  :key="rule.key"
                  class="flex items-center gap-1.5 transition-colors"
                  :class="rule.passed ? 'text-foreground' : 'text-muted-foreground'"
                >
                  <Check
                    v-if="rule.passed"
                    class="h-3.5 w-3.5 shrink-0 text-emerald-600 dark:text-emerald-400"
                  />
                  <span v-else class="mx-1 h-1.5 w-1.5 shrink-0 rounded-full bg-muted-foreground/45" />
                  <span class="truncate">{{ rule.label }}</span>
                </div>
              </div>
            </div>

            <FormField v-slot="{ componentField }" name="confirm_password">
              <FormItem class="space-y-1.5">
                <FormLabel class="text-xs font-medium text-foreground">确认新密码</FormLabel>
                <FormControl>
                  <div class="relative">
                    <Input
                      :type="showConfirmPassword ? 'text' : 'password'"
                      autocomplete="new-password"
                      v-bind="componentField"
                      placeholder="请再次输入新密码"
                      class="h-10 rounded-xl pr-10"
                    />
                    <button
                      type="button"
                      class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground transition-colors hover:text-foreground"
                      :aria-label="showConfirmPassword ? '隐藏确认密码' : '显示确认密码'"
                      @click="showConfirmPassword = !showConfirmPassword"
                    >
                      <EyeOff v-if="showConfirmPassword" class="h-4 w-4" />
                      <Eye v-else class="h-4 w-4" />
                    </button>
                  </div>
                </FormControl>
                <FormMessage />
              </FormItem>
            </FormField>
          </div>

          <DialogFooter class="flex-row items-center justify-end gap-2.5 border-t border-[var(--hairline)] bg-muted/15 px-6 py-4">
            <Button
              type="button"
              variant="outline"
              class="h-9 rounded-xl px-4"
              @click="showPasswordModal = false"
            >
              取消
            </Button>
            <Button type="submit" :disabled="passwordSubmitting" class="h-9 rounded-xl px-5">
              <Loader2 v-if="passwordSubmitting" class="mr-2 h-4 w-4 animate-spin" />
              确认修改
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 修改/验证手机对话框 -->
    <Dialog v-model:open="showMobileModal">
      <DialogContent
        class="gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)] sm:max-w-[440px]"
      >
        <DialogHeader class="flex-row items-center gap-3.5 space-y-0 px-6 pt-6 pb-4 text-left">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
          >
            <Smartphone class="h-5 w-5" />
          </div>
          <div class="min-w-0 space-y-1">
            <DialogTitle class="text-base font-semibold tracking-tight text-foreground">
              {{ mobileModalMode === 'verify' ? '验证手机号' : profile?.mobile ? '更换手机号' : '绑定手机号' }}
            </DialogTitle>
            <DialogDescription class="text-xs leading-relaxed text-muted-foreground">
              {{
                mobileModalMode === 'verify'
                  ? '向当前手机号发送短信验证码以完成核验'
                  : '验证码将发送至新手机号，校验通过后立即生效'
              }}
            </DialogDescription>
          </div>
        </DialogHeader>

        <form @submit.prevent="onMobileSubmit">
          <div class="space-y-4 px-6 pb-5">
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-foreground">
                {{ mobileModalMode === 'verify' ? '当前手机号' : profile?.mobile ? '新手机号' : '手机号' }}
              </label>
              <Input
                v-model="mobileForm.target"
                type="tel"
                autocomplete="tel"
                placeholder="请输入手机号"
                :readonly="mobileModalMode === 'verify'"
                :class="[
                  'h-10 rounded-xl',
                  mobileModalMode === 'verify' ? 'bg-muted/35 text-muted-foreground' : '',
                ]"
              />
            </div>

            <div class="space-y-1.5">
              <label class="text-xs font-medium text-foreground">短信验证码</label>
              <div class="flex gap-2.5">
                <Input
                  v-model="mobileForm.code"
                  inputmode="numeric"
                  maxlength="6"
                  placeholder="请输入 6 位验证码"
                  class="h-10 flex-1 rounded-xl font-mono tracking-widest"
                />
                <Button
                  type="button"
                  variant="outline"
                  :disabled="mobileSending || mobileCounting > 0"
                  class="h-10 min-w-28 shrink-0 rounded-xl text-xs"
                  @click="sendMobileCode"
                >
                  {{ mobileSending ? '发送中...' : mobileCounting > 0 ? `${mobileCounting}s 后重发` : '发送验证码' }}
                </Button>
              </div>
            </div>

            <p v-if="mobileError" class="text-xs text-destructive">{{ mobileError }}</p>
          </div>

          <DialogFooter class="flex-row items-center justify-end gap-2.5 border-t border-[var(--hairline)] bg-muted/15 px-6 py-4">
            <Button
              type="button"
              variant="outline"
              class="h-9 rounded-xl px-4"
              @click="showMobileModal = false"
            >
              取消
            </Button>
            <Button type="submit" :disabled="mobileSubmitting" class="h-9 rounded-xl px-5">
              <Loader2 v-if="mobileSubmitting" class="mr-2 h-4 w-4 animate-spin" />
              {{ mobileModalMode === 'verify' ? '确认验证' : '确认绑定' }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 修改/验证邮箱对话框 -->
    <Dialog v-model:open="showEmailModal">
      <DialogContent
        class="gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)] sm:max-w-[440px]"
      >
        <DialogHeader class="flex-row items-center gap-3.5 space-y-0 px-6 pt-6 pb-4 text-left">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon"
          >
            <Mail class="h-5 w-5" />
          </div>
          <div class="min-w-0 space-y-1">
            <DialogTitle class="text-base font-semibold tracking-tight text-foreground">
              {{ emailModalMode === 'verify' ? '验证邮箱' : profile?.email ? '更换邮箱' : '绑定邮箱' }}
            </DialogTitle>
            <DialogDescription class="text-xs leading-relaxed text-muted-foreground">
              {{
                emailModalMode === 'verify'
                  ? '向当前邮箱发送 6 位验证码以完成核验'
                  : '验证码将发送至新邮箱地址，校验通过后立即生效'
              }}
            </DialogDescription>
          </div>
        </DialogHeader>

        <form @submit.prevent="onEmailSubmit">
          <div class="space-y-4 px-6 pb-5">
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-foreground">
                {{ emailModalMode === 'verify' ? '当前邮箱' : profile?.email ? '新邮箱地址' : '邮箱地址' }}
              </label>
              <Input
                v-model="emailForm.target"
                type="email"
                autocomplete="email"
                placeholder="请输入邮箱地址"
                :readonly="emailModalMode === 'verify'"
                :class="[
                  'h-10 rounded-xl',
                  emailModalMode === 'verify' ? 'bg-muted/35 text-muted-foreground' : '',
                ]"
              />
            </div>

            <div class="space-y-1.5">
              <label class="text-xs font-medium text-foreground">邮箱验证码</label>
              <div class="flex gap-2.5">
                <Input
                  v-model="emailForm.code"
                  inputmode="numeric"
                  maxlength="6"
                  placeholder="请输入 6 位验证码"
                  class="h-10 flex-1 rounded-xl font-mono tracking-widest"
                />
                <Button
                  type="button"
                  variant="outline"
                  :disabled="emailSending || emailCounting > 0"
                  class="h-10 min-w-28 shrink-0 rounded-xl text-xs"
                  @click="sendEmailCode"
                >
                  {{ emailSending ? '发送中...' : emailCounting > 0 ? `${emailCounting}s 后重发` : '发送验证码' }}
                </Button>
              </div>
            </div>

            <p v-if="emailError" class="text-xs text-destructive">{{ emailError }}</p>
          </div>

          <DialogFooter class="flex-row items-center justify-end gap-2.5 border-t border-[var(--hairline)] bg-muted/15 px-6 py-4">
            <Button
              type="button"
              variant="outline"
              class="h-9 rounded-xl px-4"
              @click="showEmailModal = false"
            >
              取消
            </Button>
            <Button type="submit" :disabled="emailSubmitting" class="h-9 rounded-xl px-5">
              <Loader2 v-if="emailSubmitting" class="mr-2 h-4 w-4 animate-spin" />
              {{ emailModalMode === 'verify' ? '确认验证' : '确认绑定' }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 启用两步验证对话框 -->
    <Dialog v-model:open="showEnable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="h-5 w-5 text-pill-active-icon" />
            启用两步验证
          </DialogTitle>
          <DialogDescription>按照以下步骤启用基于 TOTP 的两步验证</DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <div v-if="setupStep === 1" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              1. 在您的手机上安装 Google Authenticator 或类似的验证器应用
            </p>
            <p class="text-sm text-muted-foreground">2. 扫描下方的二维码或手动输入密钥</p>
            <div class="flex justify-center py-4">
              <img v-if="qrCodeUrl" :src="qrCodeUrl" alt="2FA QR Code" class="h-48 w-48" />
              <div v-else class="flex h-48 w-48 items-center justify-center rounded-lg bg-muted">
                <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
              </div>
            </div>
            <div class="flex items-center gap-2 rounded-lg bg-muted p-3">
              <code class="flex-1 break-all text-sm">{{ setupSecret }}</code>
              <Button variant="ghost" size="sm" @click="copySecret">复制</Button>
            </div>
          </div>
          <div v-else-if="setupStep === 2" class="space-y-4">
            <p class="text-sm text-muted-foreground">3. 输入验证器应用中的 6 位验证码以完成设置</p>
            <div class="flex justify-center">
              <PinInput v-model="verifyCode" type="text" inputmode="numeric" placeholder="○">
                <PinInputSlot
                  v-for="(id, index) in 6"
                  :key="id"
                  :index="index"
                  class="h-11 w-10 text-center text-lg font-semibold"
                />
              </PinInput>
            </div>
            <Alert v-if="verifyError" variant="destructive">
              <AlertCircle class="h-4 w-4" />
              <AlertDescription>{{ verifyError }}</AlertDescription>
            </Alert>
          </div>
          <div v-else-if="setupStep === 3" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              请妥善保存以下备用码。如果您无法使用验证器应用，可以使用备用码登录。
            </p>
            <p class="text-sm font-medium text-destructive">每个备用码只能使用一次！</p>
            <div class="grid grid-cols-2 gap-2">
              <div
                v-for="(code, index) in backupCodes"
                :key="index"
                class="rounded bg-muted p-2 text-center font-mono text-sm"
              >
                {{ code }}
              </div>
            </div>
            <Button variant="outline" class="w-full" @click="downloadBackupCodes">
              下载备用码
            </Button>
          </div>
        </div>
        <DialogFooter class="gap-3 sm:gap-0">
          <Button v-if="setupStep === 1" @click="setupStep = 2">下一步</Button>
          <Button
            v-else-if="setupStep === 2"
            :disabled="verifyCode.length !== 6"
            @click="verifyAndEnable"
          >
            验证并启用
          </Button>
          <Button
            v-else
            @click="
              showEnable2FADialog = false;
              setupStep = 1;
            "
          >
            完成
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 禁用两步验证对话框 -->
    <Dialog v-model:open="showDisable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="h-5 w-5 text-pill-active-icon" />
            禁用两步验证
          </DialogTitle>
          <DialogDescription>请输入验证码以确认禁用两步验证</DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <PinInput v-model="disableCode" type="text" inputmode="numeric" placeholder="○">
            <PinInputSlot
              v-for="(id, index) in 6"
              :key="id"
              :index="index"
              class="h-11 w-10 text-center text-lg font-semibold"
            />
          </PinInput>
          <Alert v-if="disableError" variant="destructive">
            <AlertCircle class="h-4 w-4" />
            <AlertDescription>{{ disableError }}</AlertDescription>
          </Alert>
        </div>
        <DialogFooter class="gap-3 sm:gap-0">
          <Button
            type="button"
            variant="outline"
            class="h-11 min-w-24"
            @click="showDisable2FADialog = false"
          >
            取消
          </Button>
          <Button
            variant="destructive"
            :disabled="disableCode.length !== 6"
            class="h-11 min-w-24"
            @click="disable2FAHandler"
          >
            确认禁用
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 2FA 备用码展示对话框 -->
    <Dialog v-model:open="showBackupCodesDialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-2">
          <DialogTitle class="flex items-center gap-2 text-lg">
            <KeyRound class="h-5 w-5 text-primary" />
            新的 2FA 备用码
          </DialogTitle>
          <DialogDescription>
            旧备用码已立即失效。请妥善保存以下一次性备用码，关闭后将无法再次查看。
          </DialogDescription>
        </DialogHeader>
        <div class="grid grid-cols-2 gap-2 py-2">
          <div
            v-for="(code, index) in backupCodes"
            :key="index"
            class="rounded bg-muted p-2 text-center font-mono text-sm"
          >
            {{ code }}
          </div>
        </div>
        <DialogFooter class="gap-2 sm:gap-2">
          <Button variant="outline" @click="copyBackupCodes">复制全部</Button>
          <Button variant="outline" @click="downloadBackupCodes">下载备用码</Button>
          <Button @click="showBackupCodesDialog = false">我已保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { toast } from 'vue-sonner';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import {
  AlertCircle,
  Check,
  Download,
  Eye,
  EyeOff,
  FileKey2,
  Fingerprint,
  KeyRound,
  Laptop,
  Link2,
  Loader2,
  Mail,
  Monitor,
  Pencil,
  ScanFace,
  Smartphone,
  Trash2,
  UserX,
} from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Switch } from '@cool/ui/components/ui/switch';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Alert, AlertDescription } from '@cool/ui/components/ui/alert';
import { PinInput, PinInputSlot } from '@cool/ui/components/ui/pin-input';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@cool/ui/components/ui/form';
import type { OAuthBindingInfo, OAuthProvider } from '@cool/api/common-types';
import type { Account, PasswordPolicyStatus } from '@cool/api/types/polaris/v1/account';
import type { LoginSession, TrustedDevice } from '@cool/api/types/polaris/v1/auth';
import type { Credential as WebAuthnCredential } from '@cool/api/types/polaris/v1/webauthn';
import { PageEnum } from '@cool/shared/enums/pageEnum';
import { TABS_ROUTES } from '@cool/shared/store/mutation-types';
import { useUserStore } from '@cool/shared/store/modules/user';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import {
  disable2FA,
  enable2FA,
  generateBackupCodes,
  getOAuthAuthUrl,
  listOAuthBindings,
  listSessions,
  listTrustedDevices,
  logoutAll,
  removeTrustedDevice,
  revokeSession,
  unbindOAuthProvider,
  verifyAndEnable2FA,
} from '@cool/api/polaris/v1/auth';
import {
  deleteWebAuthnCredential,
  finishWebAuthnRegistration,
  formatWebAuthnError,
  isWebAuthnSupported,
  listWebAuthnCredentials,
  parseCreationOptions,
  serializeRegistrationCredential,
  startWebAuthnRegistration,
  updateWebAuthnCredential,
} from '@cool/api/polaris/v1/webauthn';
import {
  cancelAccountDeletion,
  changePassword,
  exportMyData,
  getPasswordPolicyStatus,
  requestAccountDeletion,
  sendContactCode,
  verifyContact,
} from '@cool/api/polaris/v1/account';

interface Props {
  profile: Account | null;
}

interface Emits {
  (e: 'refresh'): void;
}

const { t } = useI18n();
const props = defineProps<Props>();
const emit = defineEmits<Emits>();
const userStore = useUserStore();
const confirm = useConfirm();

// 对话框状态
const showPasswordModal = ref(false);
const showMobileModal = ref(false);
const showEmailModal = ref(false);
const showEnable2FADialog = ref(false);
const showDisable2FADialog = ref(false);
const showBackupCodesDialog = ref(false);
const is2FAEnabled = ref(Boolean(props.profile?.totp_enabled));
const regeneratingBackupCodes = ref(false);
const exportingMyData = ref(false);
const showDeletionDialog = ref(false);
const deletionPassword = ref('');
const deletionReason = ref('');
const requestingDeletion = ref(false);
const cancellingDeletion = ref(false);

async function handleExportMyData() {
  exportingMyData.value = true;
  try {
    const res = await exportMyData();
    const blob = new Blob([res.json_content || '{}'], {
      type: res.content_type || 'application/json;charset=utf-8',
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = res.filename || `my-data-${Date.now()}.json`;
    link.click();
    URL.revokeObjectURL(url);
    toast.success('个人数据已导出');
  } catch (err: any) {
    toast.error(err?.message || '导出个人数据失败');
  } finally {
    exportingMyData.value = false;
  }
}

function openDeletionDialog() {
  deletionPassword.value = '';
  deletionReason.value = '';
  showDeletionDialog.value = true;
}

async function handleRequestDeletion() {
  if (!deletionPassword.value.trim()) {
    toast.error('请输入当前登录密码');
    return;
  }
  requestingDeletion.value = true;
  try {
    const res = await requestAccountDeletion({
      password: deletionPassword.value,
      reason: deletionReason.value.trim() || undefined,
    });
    showDeletionDialog.value = false;
    toast.success(`已提交注销申请，冷静期 ${res.cooldown_days || 7} 天`);
    emit('refresh');
  } catch (err: any) {
    toast.error(err?.message || '提交注销申请失败');
  } finally {
    requestingDeletion.value = false;
  }
}

async function handleCancelDeletion() {
  cancellingDeletion.value = true;
  try {
    await cancelAccountDeletion();
    toast.success('已撤销账号注销申请');
    emit('refresh');
  } catch (err: any) {
    toast.error(err?.message || '撤销失败');
  } finally {
    cancellingDeletion.value = false;
  }
}

watch(
  () => props.profile?.totp_enabled,
  (enabled) => {
    if (typeof enabled === 'boolean') {
      is2FAEnabled.value = enabled;
    }
  },
  { immediate: true }
);

const setupStep = ref(1);
const setupSecret = ref('');
const qrCodeUrl = ref('');
const verifyCode = ref<string[]>([]);
const verifyError = ref('');
const disableCode = ref<string[]>([]);
const disableError = ref('');
const backupCodes = ref<string[]>([]);
const passwordStatus = ref<PasswordPolicyStatus | null>(null);

// 第三方绑定状态
const oauthProviders = ref<OAuthProvider[]>([]);
const oauthBindings = ref<Record<string, OAuthBindingInfo>>({});
const unbindingProvider = ref<string | null>(null);

// 会话与可信设备状态
const sessions = ref<LoginSession[]>([]);
const sessionsLoading = ref(false);
const showHistorySessions = ref(false);
const revokingSessionId = ref<string | null>(null);
const loggingOutAll = ref(false);
const trustedDevices = ref<TrustedDevice[]>([]);
const devicesLoading = ref(false);
const removingDeviceId = ref<string | null>(null);

const activeSessions = computed(() =>
  sessions.value
    .filter((item) => item.status === 1)
    .sort((a, b) => Number(Boolean(b.is_current)) - Number(Boolean(a.is_current)))
);
const historySessions = computed(() => sessions.value.filter((item) => item.status !== 1));

// 通行密钥状态
const webAuthnSupported = isWebAuthnSupported();
const passkeys = ref<WebAuthnCredential[]>([]);
const addingPasskey = ref(false);
const editingPasskeyId = ref<string | null>(null);
const editingPasskeyName = ref('');
const savingPasskeyId = ref<string | null>(null);
const deletingPasskeyId = ref<string | null>(null);

// 提交状态
const passwordSubmitting = ref(false);
const mobileSubmitting = ref(false);
const emailSubmitting = ref(false);

// 密码明暗文切换
const showOldPassword = ref(false);
const showNewPassword = ref(false);
const showConfirmPassword = ref(false);

watch(showPasswordModal, (open) => {
  if (!open) {
    showOldPassword.value = false;
    showNewPassword.value = false;
    showConfirmPassword.value = false;
  }
});

// 验证码发送与倒计时状态
const mobileModalMode = ref<'verify' | 'change'>('change');
const emailModalMode = ref<'verify' | 'change'>('change');
const mobileForm = reactive({ target: '', code: '' });
const emailForm = reactive({ target: '', code: '' });
const mobileError = ref('');
const emailError = ref('');
const mobileSending = ref(false);
const emailSending = ref(false);
const mobileCounting = ref(0);
const emailCounting = ref(0);
let mobileTimer: ReturnType<typeof setInterval> | null = null;
let emailTimer: ReturnType<typeof setInterval> | null = null;

function clearContactTimers() {
  if (mobileTimer) {
    clearInterval(mobileTimer);
    mobileTimer = null;
  }
  if (emailTimer) {
    clearInterval(emailTimer);
    emailTimer = null;
  }
}

onBeforeUnmount(() => {
  clearContactTimers();
});

function openMobileModal(mode: 'verify' | 'change') {
  mobileModalMode.value = mode;
  mobileForm.target = mode === 'verify' ? props.profile?.mobile || '' : '';
  mobileForm.code = '';
  mobileError.value = '';
  showMobileModal.value = true;
}

function openEmailModal(mode: 'verify' | 'change') {
  emailModalMode.value = mode;
  emailForm.target = mode === 'verify' ? props.profile?.email || '' : '';
  emailForm.code = '';
  emailError.value = '';
  showEmailModal.value = true;
}

function startCountdown(channel: 'sms' | 'email') {
  if (channel === 'sms') {
    if (mobileTimer) clearInterval(mobileTimer);
    mobileCounting.value = 60;
    mobileTimer = setInterval(() => {
      mobileCounting.value--;
      if (mobileCounting.value <= 0 && mobileTimer) {
        clearInterval(mobileTimer);
        mobileTimer = null;
      }
    }, 1000);
    return;
  }
  if (emailTimer) clearInterval(emailTimer);
  emailCounting.value = 60;
  emailTimer = setInterval(() => {
    emailCounting.value--;
    if (emailCounting.value <= 0 && emailTimer) {
      clearInterval(emailTimer);
      emailTimer = null;
    }
  }, 1000);
}

const effectiveMinLength = computed(() => passwordStatus.value?.min_length || 8);
const passwordReminderText = computed(() =>
  passwordStatus.value?.expired
    ? t('accountCenter.security.passwordExpired')
    : t('accountCenter.security.passwordExpiringSoon', {
        days: passwordStatus.value?.days_remaining ?? 0,
      })
);

function getPasswordCheckState(raw: unknown) {
  const value = typeof raw === 'string' ? raw : '';
  const rules = [
    { key: 'length', label: `至少 ${effectiveMinLength.value} 位`, passed: value.length >= effectiveMinLength.value },
    { key: 'upper', label: '包含大写字母', passed: /[A-Z]/.test(value) },
    { key: 'lower', label: '包含小写字母', passed: /[a-z]/.test(value) },
    { key: 'digit', label: '包含数字', passed: /[0-9]/.test(value) },
  ];
  if (passwordStatus.value?.require_special) {
    rules.push({ key: 'special', label: '包含特殊字符', passed: /[\p{P}\p{S}]/u.test(value) });
  }
  const passedCount = rules.filter((item) => item.passed).length;
  const totalCount = rules.length;

  let strengthLevel = 0;
  let strengthLabel = '';
  let barColorClass = 'bg-border/60';
  let textColorClass = 'text-muted-foreground';

  if (value.length > 0) {
    const ratio = passedCount / totalCount;
    if (ratio >= 1) {
      strengthLevel = 4;
      strengthLabel = '强';
      barColorClass = 'bg-emerald-500';
      textColorClass = 'text-emerald-600 dark:text-emerald-400';
    } else if (ratio >= 0.75) {
      strengthLevel = 3;
      strengthLabel = '良好';
      barColorClass = 'bg-sky-500';
      textColorClass = 'text-sky-600 dark:text-sky-400';
    } else if (ratio >= 0.5) {
      strengthLevel = 2;
      strengthLabel = '一般';
      barColorClass = 'bg-amber-500';
      textColorClass = 'text-amber-600 dark:text-amber-400';
    } else {
      strengthLevel = 1;
      strengthLabel = '较弱';
      barColorClass = 'bg-rose-500';
      textColorClass = 'text-rose-600 dark:text-rose-400';
    }
  }

  return {
    rules,
    passedCount,
    totalCount,
    strengthLevel,
    strengthLabel,
    barColorClass,
    textColorClass,
  };
}

const passwordFormSchema = computed(() => {
  let newPasswordSchema = z
    .string({ required_error: '请输入新密码' })
    .min(effectiveMinLength.value, `密码至少 ${effectiveMinLength.value} 位`)
    .regex(/[A-Z]/, '密码需包含大写字母')
    .regex(/[a-z]/, '密码需包含小写字母')
    .regex(/[0-9]/, '密码需包含数字');
  if (passwordStatus.value?.require_special) {
    newPasswordSchema = newPasswordSchema.regex(/[\p{P}\p{S}]/u, '密码需包含特殊字符');
  }
  return z
    .object({
      old_password: z.string({ required_error: '请输入当前密码' }).min(1, '请输入当前密码'),
      new_password: newPasswordSchema,
      confirm_password: z.string({ required_error: '请再次输入新密码' }).min(1, '请再次输入新密码'),
    })
    .refine((data: PasswordFormValues) => data.new_password === data.confirm_password, {
      message: '两次输入的密码不一致',
      path: ['confirm_password'],
    })
    .refine((data: PasswordFormValues) => data.old_password !== data.new_password, {
      message: '新密码不能与当前密码相同',
      path: ['new_password'],
    });
});

const passwordSchema = computed(() => toTypedSchema(passwordFormSchema.value));
type PasswordFormValues = {
  old_password: string;
  new_password: string;
  confirm_password: string;
};

function handleToggle2FA(checked: boolean) {
  if (checked) {
    void startEnable2FA();
  } else {
    showDisable2FADialog.value = true;
  }
}

onMounted(async () => {
  await Promise.all([
    getPasswordPolicyStatus()
      .then((res) => {
        passwordStatus.value = res;
      })
      .catch(() => {
        passwordStatus.value = null;
      }),
    loadOAuthBindings(),
    loadPasskeys(),
    loadSessions(),
    loadTrustedDevices(),
  ]);
});

async function loadOAuthBindings() {
  try {
    const res = await listOAuthBindings();
    oauthProviders.value = res.providers || [];
    oauthBindings.value = res.bindings || {};
  } catch {
    oauthProviders.value = [];
    oauthBindings.value = {};
  }
}

async function handleBindOAuth(provider: OAuthProvider) {
  try {
    const redirectUri = `${window.location.origin}/auth/callback?provider=${encodeURIComponent(provider.name)}&action=bind`;
    const res = await getOAuthAuthUrl(provider.name, redirectUri);
    if (res.auth_url) {
      window.location.href = res.auth_url;
    }
  } catch (error: any) {
    toast.error(error?.message || '获取授权链接失败');
  }
}

async function handleUnbindOAuth(provider: OAuthProvider) {
  const confirmed = await confirm.show({
    title: '解绑第三方账号',
    content: `确定要解绑「${provider.display_name || provider.name}」吗？`,
    confirmText: '确认解绑',
    cancelText: '取消',
  });
  if (!confirmed) return;

  unbindingProvider.value = provider.name;
  try {
    await unbindOAuthProvider(provider.name);
    toast.success('已解绑第三方账号');
    await loadOAuthBindings();
  } catch (error: any) {
    toast.error(error?.message || '解绑失败');
  } finally {
    unbindingProvider.value = null;
  }
}

function formatDateTime(value?: string) {
  if (!value) return '-';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function formatSessionStatus(status: number) {
  if (status === 1) return '活跃';
  if (status === 2) return '已登出';
  if (status === 3) return '已过期';
  return '未知';
}

async function loadSessions() {
  sessionsLoading.value = true;
  try {
    const res = await listSessions();
    sessions.value = res.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载活跃会话失败');
  } finally {
    sessionsLoading.value = false;
  }
}

async function handleRevokeSession(session: LoginSession) {
  const confirmed = await confirm.show({
    title: '撤销会话',
    content: `确定要将设备 "${session.device_info || session.ip_address || session.id}" 强制下线吗？`,
    confirmText: '确认下线',
    cancelText: '取消',
  });
  if (!confirmed) return;

  revokingSessionId.value = session.id;
  try {
    await revokeSession(session.id);
    toast.success('会话已撤销');
    await loadSessions();
  } catch (error: any) {
    toast.error(error?.message || '撤销会话失败');
  } finally {
    revokingSessionId.value = null;
  }
}

async function handleLogoutAll() {
  const confirmed = await confirm.show({
    title: '登出所有设备',
    content: '该操作将撤销当前账号在所有设备上的登录会话，包括当前浏览器，您需要重新登录。',
    confirmText: '全部下线',
    cancelText: '取消',
  });
  if (!confirmed) return;

  loggingOutAll.value = true;
  try {
    await logoutAll();
    toast.success('已登出所有设备，请重新登录');
    await userStore.logout();
    localStorage.removeItem(TABS_ROUTES);
    window.location.replace(PageEnum.BASE_LOGIN);
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    loggingOutAll.value = false;
  }
}

async function loadPasskeys() {
  try {
    const res = await listWebAuthnCredentials();
    passkeys.value = res.credentials || [];
  } catch {
    passkeys.value = [];
  }
}

async function handleRegisterPasskey() {
  if (!webAuthnSupported || addingPasskey.value) return;
  addingPasskey.value = true;
  try {
    const startResp = await startWebAuthnRegistration();
    const publicKey = parseCreationOptions(startResp.creation_options);
    const credential = await navigator.credentials.create({ publicKey });
    if (!(credential instanceof PublicKeyCredential)) {
      toast.error('未获取到有效的通行密钥凭据');
      return;
    }
    await finishWebAuthnRegistration({
      challenge_id: startResp.challenge_id,
      credential_json: serializeRegistrationCredential(credential),
    });
    toast.success('通行密钥添加成功');
    await loadPasskeys();
  } catch (error: any) {
    toast.error(formatWebAuthnError(error));
  } finally {
    addingPasskey.value = false;
  }
}

function startEditPasskeyName(item: WebAuthnCredential) {
  editingPasskeyId.value = item.id;
  editingPasskeyName.value = item.display_name || '';
}

async function savePasskeyName(item: WebAuthnCredential) {
  const nextName = editingPasskeyName.value.trim();
  if (!nextName) return;
  savingPasskeyId.value = item.id;
  try {
    await updateWebAuthnCredential({ id: item.id, display_name: nextName });
    toast.success('名称已更新');
    editingPasskeyId.value = null;
    await loadPasskeys();
  } catch (error: any) {
    toast.error(error?.message || '重命名失败');
  } finally {
    savingPasskeyId.value = null;
  }
}

async function handleDeletePasskey(item: WebAuthnCredential) {
  const confirmed = await confirm.show({
    title: '删除通行密钥',
    content: `确定要删除通行密钥「${item.display_name || '通行密钥'}」吗？删除后将无法再使用它登录或验证。`,
    confirmText: '确认删除',
    cancelText: '取消',
  });
  if (!confirmed) return;

  deletingPasskeyId.value = item.id;
  try {
    await deleteWebAuthnCredential(item.id);
    toast.success('已删除通行密钥');
    await loadPasskeys();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  } finally {
    deletingPasskeyId.value = null;
  }
}

async function loadTrustedDevices() {
  devicesLoading.value = true;
  try {
    const res = await listTrustedDevices();
    trustedDevices.value = res.devices || [];
  } catch (error: any) {
    toast.error(error?.message || '加载可信设备失败');
  } finally {
    devicesLoading.value = false;
  }
}

async function handleRemoveTrustedDevice(device: TrustedDevice) {
  const confirmed = await confirm.show({
    title: '移除可信设备',
    content: `确定要移除可信设备 "${device.device_name || device.ip_address || device.id}" 吗？下次在该设备登录时需重新验证 MFA。`,
    confirmText: '移除',
    cancelText: '取消',
  });
  if (!confirmed) return;

  removingDeviceId.value = device.id;
  try {
    await removeTrustedDevice(device.id);
    toast.success('已移除可信设备');
    await loadTrustedDevices();
  } catch (error: any) {
    toast.error(error?.message || '移除可信设备失败');
  } finally {
    removingDeviceId.value = null;
  }
}

async function onPasswordSubmit(values: PasswordFormValues) {
  passwordSubmitting.value = true;
  try {
    await changePassword({
      old_password: values.old_password,
      new_password: values.new_password,
    });
    toast.success('密码修改成功，请重新登录');
    showPasswordModal.value = false;
    await userStore.logout();
    localStorage.removeItem(TABS_ROUTES);
    window.location.replace(PageEnum.BASE_LOGIN);
  } catch (error: any) {
    toast.error(error?.message || '密码修改失败');
  } finally {
    passwordSubmitting.value = false;
  }
}

// 手机号与邮箱验证绑定
async function onMobileSubmit() {
  const target = mobileForm.target.trim();
  const code = mobileForm.code.trim();
  mobileError.value = '';
  if (!/^\+?[1-9]\d{6,14}$/.test(target)) {
    mobileError.value = '请输入有效的手机号';
    return;
  }
  if (!/^\d{6}$/.test(code)) {
    mobileError.value = '请输入 6 位数字验证码';
    return;
  }
  mobileSubmitting.value = true;
  try {
    await verifyContact({ channel: 'sms', target, code });
    toast.success(mobileModalMode.value === 'verify' ? '手机号验证成功' : '手机号绑定成功');
    showMobileModal.value = false;
    emit('refresh');
  } catch (error: any) {
    mobileError.value = error?.message || '操作失败，请重试';
  } finally {
    mobileSubmitting.value = false;
  }
}

async function onEmailSubmit() {
  const target = emailForm.target.trim().toLowerCase();
  const code = emailForm.code.trim();
  emailError.value = '';
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(target)) {
    emailError.value = '请输入有效的邮箱地址';
    return;
  }
  if (!/^\d{6}$/.test(code)) {
    emailError.value = '请输入 6 位数字验证码';
    return;
  }
  emailSubmitting.value = true;
  try {
    await verifyContact({ channel: 'email', target, code });
    toast.success(emailModalMode.value === 'verify' ? '邮箱验证成功' : '邮箱绑定成功');
    showEmailModal.value = false;
    emit('refresh');
  } catch (error: any) {
    emailError.value = error?.message || '操作失败，请重试';
  } finally {
    emailSubmitting.value = false;
  }
}

async function sendMobileCode() {
  const target = mobileForm.target.trim();
  mobileError.value = '';
  if (!/^\+?[1-9]\d{6,14}$/.test(target)) {
    mobileError.value = '请先输入有效的手机号';
    return;
  }
  mobileSending.value = true;
  try {
    await sendContactCode({ channel: 'sms', target });
    toast.success('验证码已发送，请注意查收短信');
    startCountdown('sms');
  } catch (error: any) {
    mobileError.value = error?.message || '验证码发送失败';
  } finally {
    mobileSending.value = false;
  }
}

async function sendEmailCode() {
  const target = emailForm.target.trim().toLowerCase();
  emailError.value = '';
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(target)) {
    emailError.value = '请先输入有效的邮箱地址';
    return;
  }
  emailSending.value = true;
  try {
    await sendContactCode({ channel: 'email', target });
    toast.success('验证码已发送，请查收邮件');
    startCountdown('email');
  } catch (error: any) {
    emailError.value = error?.message || '验证码发送失败';
  } finally {
    emailSending.value = false;
  }
}

async function startEnable2FA() {
  verifyError.value = '';
  verifyCode.value = [];
  setupStep.value = 1;
  showEnable2FADialog.value = true;
  try {
    const response = await enable2FA({ method: 'totp' });
    setupSecret.value = response.secret;
    qrCodeUrl.value = `data:image/png;base64,${response.qr_code_png}`;
    backupCodes.value = [];
  } catch (error: any) {
    verifyError.value = error.message || '初始化 2FA 失败';
  }
}

async function verifyAndEnable() {
  verifyError.value = '';
  try {
    const response = await verifyAndEnable2FA({
      totp_code: verifyCode.value.join(''),
      temp_secret: setupSecret.value,
    });
    setupStep.value = 3;
    is2FAEnabled.value = true;
    backupCodes.value = response.backup_codes;
    emit('refresh');
  } catch (error: any) {
    verifyError.value = error.message || '验证失败';
  }
}

async function disable2FAHandler() {
  disableError.value = '';
  try {
    await disable2FA({ code: disableCode.value.join('') });
    is2FAEnabled.value = false;
    showDisable2FADialog.value = false;
    disableCode.value = [];
    emit('refresh');
  } catch (error: any) {
    disableError.value = error.message || '禁用失败';
  }
}

function copySecret() {
  void navigator.clipboard.writeText(setupSecret.value);
  toast.success('密钥已复制');
}

async function handleRegenerateBackupCodes() {
  const confirmed = await confirm.show({
    title: '重新生成备用码',
    content: '重新生成后，之前保存的所有 2FA 备用码将立即失效，是否继续？',
    confirmText: '重新生成',
    cancelText: '取消',
  });
  if (!confirmed) return;

  regeneratingBackupCodes.value = true;
  try {
    const response = await generateBackupCodes();
    backupCodes.value = response.backup_codes || [];
    showBackupCodesDialog.value = true;
  } catch (error: any) {
    toast.error(error?.message || '重新生成备用码失败');
  } finally {
    regeneratingBackupCodes.value = false;
  }
}

async function copyBackupCodes() {
  if (backupCodes.value.length === 0) return;
  await navigator.clipboard.writeText(backupCodes.value.join('\n'));
  toast.success('备用码已复制');
}

function downloadBackupCodes() {
  const content = backupCodes.value.join('\n');
  const blob = new Blob([content], { type: 'text/plain' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = '2fa-backup-codes.txt';
  a.click();
  URL.revokeObjectURL(url);
}
</script>
