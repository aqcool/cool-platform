<template>
  <div class="space-y-4">
    <!-- 安全概览 -->
    <Card class="border-0 shadow-sm bg-linear-to-br from-emerald-500/5 to-background">
      <CardContent class="p-4">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-full bg-emerald-500/10 flex items-center justify-center">
            <ShieldCheck class="w-5 h-5 text-emerald-600" />
          </div>
          <div class="flex-1">
            <h3 class="text-base font-semibold mb-0.5">安全等级: {{ securityLevel }}</h3>
            <p class="text-xs text-muted-foreground">{{ passwordStatusText }}</p>
          </div>
          <div class="text-right">
            <div class="text-xl font-bold text-emerald-600">{{ securityScore }}</div>
            <div class="text-xs text-muted-foreground">安全评分</div>
          </div>
        </div>
      </CardContent>
    </Card>

    <Alert
      v-if="passwordStatus?.expired || passwordStatus?.expiring_soon"
      :variant="passwordStatus.expired ? 'destructive' : 'default'"
    >
      <AlertCircle class="h-4 w-4" />
      <AlertDescription class="flex items-center justify-between gap-4">
        <span>{{ passwordReminderText }}</span>
        <Button size="sm" variant="outline" @click="showPasswordModal = true">立即修改</Button>
      </AlertDescription>
    </Alert>

    <!-- 安全设置项 -->
    <div class="grid grid-cols-2 gap-4">
      <!-- 登录密码 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
                <KeyRound class="w-5 h-5 text-primary" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">登录密码</h4>
                <p class="text-xs text-muted-foreground">{{ passwordCardText }}</p>
              </div>
            </div>
            <Badge
              variant="outline"
              :class="
                passwordStatus?.expired
                  ? 'bg-destructive/10 text-destructive border-destructive/20 text-xs'
                  : passwordStatus?.expiring_soon
                    ? 'bg-amber-500/10 text-amber-600 border-amber-500/20 text-xs'
                    : 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs'
              "
            >
              {{
                passwordStatus?.expired
                  ? '已到期'
                  : passwordStatus?.expiring_soon
                    ? '即将到期'
                    : '正常'
              }}
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showPasswordModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            修改密码
          </Button>
        </CardContent>
      </Card>

      <!-- 绑定手机 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-blue-500/10 flex items-center justify-center">
                <Smartphone class="w-5 h-5 text-blue-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">绑定手机</h4>
                <p class="text-xs text-muted-foreground">{{ profile?.mobile || '未绑定手机号' }}</p>
              </div>
            </div>
            <Badge
              :variant="profile?.mobile ? 'outline' : 'secondary'"
              :class="
                profile?.mobile
                  ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs'
                  : 'text-xs'
              "
            >
              {{ profile?.mobile ? '已绑定' : '未绑定' }}
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showMobileModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            {{ profile?.mobile ? '更换手机' : '绑定手机' }}
          </Button>
        </CardContent>
      </Card>

      <!-- 绑定邮箱 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-purple-500/10 flex items-center justify-center">
                <Mail class="w-5 h-5 text-purple-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">绑定邮箱</h4>
                <p class="text-xs text-muted-foreground">{{ profile?.email || '未绑定邮箱' }}</p>
              </div>
            </div>
            <Badge
              :variant="profile?.email ? 'outline' : 'secondary'"
              :class="
                profile?.email
                  ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs'
                  : 'text-xs'
              "
            >
              {{ profile?.email ? '已绑定' : '未绑定' }}
            </Badge>
          </div>
          <Button variant="outline" class="w-full h-9 text-sm" @click="showEmailModal = true">
            <Edit class="w-3.5 h-3.5 mr-1.5" />
            {{ profile?.email ? '更换邮箱' : '绑定邮箱' }}
          </Button>
        </CardContent>
      </Card>

      <!-- 两步验证 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-shadow">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-orange-500/10 flex items-center justify-center">
                <ScanFace class="w-5 h-5 text-orange-600" />
              </div>
              <div>
                <h4 class="font-semibold text-sm mb-0.5">两步验证</h4>
                <p class="text-xs text-muted-foreground">增强账户安全性</p>
              </div>
            </div>
            <Badge
              :variant="is2FAEnabled ? 'outline' : 'secondary'"
              :class="
                is2FAEnabled
                  ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-xs'
                  : 'text-xs'
              "
            >
              {{ is2FAEnabled ? '已启用' : '未启用' }}
            </Badge>
          </div>
          <div class="flex gap-2">
            <Button
              :variant="is2FAEnabled ? 'destructive' : 'outline'"
              class="flex-1 h-9 text-sm"
              @click="is2FAEnabled ? (showDisable2FADialog = true) : startEnable2FA()"
            >
              <ShieldCheck v-if="!is2FAEnabled" class="w-3.5 h-3.5 mr-1.5" />
              <Edit v-if="is2FAEnabled" class="w-3.5 h-3.5 mr-1.5" />
              {{ is2FAEnabled ? '禁用验证' : '启用验证' }}
            </Button>
            <Button
              v-if="is2FAEnabled"
              variant="outline"
              class="h-9 text-sm"
              :disabled="regeneratingBackupCodes"
              @click="handleRegenerateBackupCodes"
            >
              <Loader2 v-if="regeneratingBackupCodes" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
              <KeyRound v-else class="w-3.5 h-3.5 mr-1.5" />
              备用码
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- 活跃会话管理 -->
    <Card class="border-0 shadow-sm">
      <CardContent class="p-4 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <div class="w-8 h-8 rounded-lg bg-primary/10 flex items-center justify-center">
              <Monitor class="w-4 h-4 text-primary" />
            </div>
            <div>
              <h4 class="font-semibold text-sm">活跃会话</h4>
              <p class="text-xs text-muted-foreground">查看当前账号已登录的设备并可随时下线</p>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              :disabled="sessionsLoading"
              @click="loadSessions"
            >
              <RefreshCw class="w-3.5 h-3.5 mr-1.5" :class="{ 'animate-spin': sessionsLoading }" />
              刷新
            </Button>
            <Button
              variant="destructive"
              size="sm"
              :disabled="loggingOutAll || sessions.length === 0"
              @click="handleLogoutAll"
            >
              <LogOut class="w-3.5 h-3.5 mr-1.5" />
              全部下线
            </Button>
          </div>
        </div>

        <div v-if="sessionsLoading" class="py-6 text-center text-xs text-muted-foreground">
          正在加载活跃会话...
        </div>
        <div v-else-if="sessions.length === 0" class="py-6 text-center text-xs text-muted-foreground">
          暂无活跃会话记录
        </div>
        <div v-else class="divide-y rounded-lg border">
          <div
            v-for="session in sessions"
            :key="session.id"
            class="flex flex-wrap items-center justify-between gap-3 p-3"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex items-center gap-2">
                <span class="text-sm font-medium truncate">
                  {{ session.device_info || '未知设备' }}
                </span>
                <Badge
                  :variant="session.status === 1 ? 'outline' : 'secondary'"
                  :class="
                    session.status === 1
                      ? 'bg-emerald-500/10 text-emerald-600 border-emerald-500/20 text-[11px]'
                      : 'text-[11px]'
                  "
                >
                  {{ formatSessionStatus(session.status) }}
                </Badge>
              </div>
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                <span>IP: {{ session.ip_address || '-' }}</span>
                <span>最近活跃: {{ formatDateTime(session.last_active_at) }}</span>
                <span>过期时间: {{ formatDateTime(session.expires_at) }}</span>
              </div>
              <div v-if="session.user_agent" class="truncate text-[11px] text-muted-foreground/80">
                {{ session.user_agent }}
              </div>
            </div>
            <Button
              v-if="session.status === 1"
              variant="outline"
              size="sm"
              class="shrink-0 text-destructive hover:text-destructive"
              :disabled="revokingSessionId === session.id"
              @click="handleRevokeSession(session)"
            >
              <Trash2 class="w-3.5 h-3.5 mr-1" />
              撤销
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 可信设备管理 -->
    <Card class="border-0 shadow-sm">
      <CardContent class="p-4 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <div class="w-8 h-8 rounded-lg bg-emerald-500/10 flex items-center justify-center">
              <Laptop class="w-4 h-4 text-emerald-600" />
            </div>
            <div>
              <h4 class="font-semibold text-sm">可信设备</h4>
              <p class="text-xs text-muted-foreground">登录时勾选「记住设备」后将免除重复 MFA 验证</p>
            </div>
          </div>
          <Button
            variant="outline"
            size="sm"
            :disabled="devicesLoading"
            @click="loadTrustedDevices"
          >
            <RefreshCw class="w-3.5 h-3.5 mr-1.5" :class="{ 'animate-spin': devicesLoading }" />
            刷新
          </Button>
        </div>

        <div v-if="devicesLoading" class="py-6 text-center text-xs text-muted-foreground">
          正在加载可信设备...
        </div>
        <div
          v-else-if="trustedDevices.length === 0"
          class="py-6 text-center text-xs text-muted-foreground"
        >
          暂无已信任设备
        </div>
        <div v-else class="divide-y rounded-lg border">
          <div
            v-for="device in trustedDevices"
            :key="device.id"
            class="flex flex-wrap items-center justify-between gap-3 p-3"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="text-sm font-medium truncate">
                {{ device.device_name || '未命名设备' }}
              </div>
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                <span>IP: {{ device.ip_address || '-' }}</span>
                <span>最近使用: {{ formatDateTime(device.last_used_at) }}</span>
                <span>信任到期: {{ formatDateTime(device.expires_at) }}</span>
              </div>
              <div v-if="device.user_agent" class="truncate text-[11px] text-muted-foreground/80">
                {{ device.user_agent }}
              </div>
            </div>
            <Button
              variant="outline"
              size="sm"
              class="shrink-0 text-destructive hover:text-destructive"
              :disabled="removingDeviceId === device.id"
              @click="handleRemoveTrustedDevice(device)"
            >
              <Trash2 class="w-3.5 h-3.5 mr-1" />
              移除信任
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 安全提示 -->
    <Card class="border-0 shadow-sm">
      <CardContent class="p-4">
        <div class="flex items-start gap-3">
          <div class="w-8 h-8 rounded-lg bg-blue-500/10 flex items-center justify-center">
            <Info class="w-4 h-4 text-blue-600" />
          </div>
          <div class="flex-1 space-y-2">
            <h4 class="font-semibold text-sm">安全建议</h4>
            <div class="space-y-1.5 text-xs text-muted-foreground">
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>{{ passwordPolicyAdvice }}</span>
              </div>
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>绑定手机和邮箱,方便找回密码</span>
              </div>
              <div class="flex items-center gap-1.5">
                <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
                <span>不要在公共场合保存登录状态</span>
              </div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 修改密码对话框 -->
    <Dialog v-model:open="showPasswordModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <KeyRound class="w-5 h-5 text-primary" />
            修改登录密码
          </DialogTitle>
          <DialogDescription> 为了您的账号安全,修改密码后需要重新登录 </DialogDescription>
        </DialogHeader>
        <Form :validation-schema="passwordSchema" class="space-y-5 mt-4" @submit="onPasswordSubmit">
          <FormField v-slot="{ componentField }" name="old_password">
            <FormItem>
              <FormLabel>当前密码</FormLabel>
              <FormControl>
                <Input
                  type="password"
                  v-bind="componentField"
                  placeholder="请输入当前密码"
                  class="h-11"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_password">
            <FormItem>
              <FormLabel>新密码</FormLabel>
              <FormControl>
                <Input
                  type="password"
                  v-bind="componentField"
                  :placeholder="`请输入新密码 (至少${effectiveMinLength}位)`"
                  class="h-11"
                />
              </FormControl>
              <FormDescription class="text-xs">{{ passwordComplexityDescription }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="confirm_password">
            <FormItem>
              <FormLabel>确认新密码</FormLabel>
              <FormControl>
                <Input
                  type="password"
                  v-bind="componentField"
                  placeholder="请再次输入新密码"
                  class="h-11"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button
              type="button"
              variant="outline"
              @click="showPasswordModal = false"
              class="min-w-24 h-11"
            >
              取消
            </Button>
            <Button type="submit" :disabled="passwordSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="passwordSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认修改
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 修改手机对话框 -->
    <Dialog v-model:open="showMobileModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <Smartphone class="w-5 h-5 text-blue-600" />
            {{ profile?.mobile ? '更换手机号' : '绑定手机号' }}
          </DialogTitle>
          <DialogDescription>
            {{ profile?.mobile ? '验证原手机号后更换新手机号' : '绑定手机号以增强账户安全' }}
          </DialogDescription>
        </DialogHeader>
        <Form class="space-y-5 mt-4" :validation-schema="mobileSchema" @submit="onMobileSubmit">
          <FormField v-if="profile?.mobile" v-slot="{ componentField }" name="verify_code">
            <FormItem>
              <FormLabel>验证码</FormLabel>
              <FormControl>
                <div class="flex gap-3">
                  <Input v-bind="componentField" placeholder="请输入验证码" class="flex-1 h-11" />
                  <Button
                    type="button"
                    variant="outline"
                    :disabled="counting > 0"
                    @click="sendMobileCode"
                    class="min-w-28 h-11"
                  >
                    {{ counting > 0 ? `${counting}s` : '发送验证码' }}
                  </Button>
                </div>
              </FormControl>
              <FormDescription class="text-xs"
                >验证码将发送至 {{ profile?.mobile }}</FormDescription
              >
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_mobile">
            <FormItem>
              <FormLabel>{{ profile?.mobile ? '新手机号' : '手机号' }}</FormLabel>
              <FormControl>
                <Input v-bind="componentField" placeholder="请输入手机号" type="tel" class="h-11" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button
              type="button"
              variant="outline"
              @click="showMobileModal = false"
              class="min-w-24 h-11"
            >
              取消
            </Button>
            <Button type="submit" :disabled="mobileSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="mobileSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认绑定
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 修改邮箱对话框 -->
    <Dialog v-model:open="showEmailModal">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <Mail class="w-5 h-5 text-purple-600" />
            {{ profile?.email ? '更换邮箱' : '绑定邮箱' }}
          </DialogTitle>
          <DialogDescription>
            {{ profile?.email ? '验证原邮箱后更换新邮箱' : '绑定邮箱以增强账户安全' }}
          </DialogDescription>
        </DialogHeader>
        <Form class="space-y-5 mt-4" :validation-schema="emailSchema" @submit="onEmailSubmit">
          <FormField v-if="profile?.email" v-slot="{ componentField }" name="verify_code">
            <FormItem>
              <FormLabel>验证码</FormLabel>
              <FormControl>
                <div class="flex gap-3">
                  <Input v-bind="componentField" placeholder="请输入验证码" class="flex-1 h-11" />
                  <Button
                    type="button"
                    variant="outline"
                    :disabled="counting > 0"
                    @click="sendEmailCode"
                    class="min-w-28 h-11"
                  >
                    {{ counting > 0 ? `${counting}s` : '发送验证码' }}
                  </Button>
                </div>
              </FormControl>
              <FormDescription class="text-xs">验证码将发送至 {{ profile?.email }}</FormDescription>
              <FormMessage />
            </FormItem>
          </FormField>

          <FormField v-slot="{ componentField }" name="new_email">
            <FormItem>
              <FormLabel>{{ profile?.email ? '新邮箱' : '邮箱地址' }}</FormLabel>
              <FormControl>
                <Input
                  v-bind="componentField"
                  placeholder="请输入邮箱地址"
                  type="email"
                  class="h-11"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>

          <DialogFooter class="gap-3 sm:gap-0 mt-6">
            <Button
              type="button"
              variant="outline"
              @click="showEmailModal = false"
              class="min-w-24 h-11"
            >
              取消
            </Button>
            <Button type="submit" :disabled="emailSubmitting" class="min-w-24 h-11">
              <Loader2 v-if="emailSubmitting" class="w-4 h-4 mr-2 animate-spin" />
              确认绑定
            </Button>
          </DialogFooter>
        </Form>
      </DialogContent>
    </Dialog>

    <!-- 启用两步验证对话框 -->
    <Dialog v-model:open="showEnable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="w-5 h-5 text-orange-600" />
            启用两步验证
          </DialogTitle>
          <DialogDescription> 按照以下步骤启用基于 TOTP 的两步验证 </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <!-- 步骤1: 显示二维码 -->
          <div v-if="setupStep === 1" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              1. 在您的手机上安装 Google Authenticator 或类似的验证器应用
            </p>
            <p class="text-sm text-muted-foreground">2. 扫描下方的二维码或手动输入密钥</p>
            <div class="flex justify-center py-4">
              <img v-if="qrCodeUrl" :src="qrCodeUrl" alt="2FA QR Code" class="w-48 h-48" />
              <div v-else class="w-48 h-48 bg-muted flex items-center justify-center rounded-lg">
                <Loader2 class="w-8 h-8 animate-spin text-muted-foreground" />
              </div>
            </div>
            <div class="flex items-center gap-2 p-3 bg-muted rounded-lg">
              <code class="text-sm flex-1 break-all">{{ setupSecret }}</code>
              <Button variant="ghost" size="sm" @click="copySecret">复制</Button>
            </div>
          </div>
          <!-- 步骤2: 验证 -->
          <div v-else-if="setupStep === 2" class="space-y-4">
            <p class="text-sm text-muted-foreground">3. 输入验证器应用中的6位验证码以完成设置</p>
            <div class="flex justify-center">
              <PinInput v-model="verifyCode" type="text" inputmode="numeric" placeholder="○">
                <PinInputSlot
                  v-for="(id, index) in 6"
                  :key="id"
                  :index="index"
                  class="w-10 h-11 text-center text-lg font-semibold"
                />
              </PinInput>
            </div>
            <Alert v-if="verifyError" variant="destructive">
              <AlertCircle class="h-4 w-4" />
              <AlertDescription>{{ verifyError }}</AlertDescription>
            </Alert>
          </div>
          <!-- 步骤3: 显示备用码 -->
          <div v-else-if="setupStep === 3" class="space-y-4">
            <p class="text-sm text-muted-foreground">
              请妥善保存以下备用码。如果您无法使用验证器应用，可以使用备用码登录。
            </p>
            <p class="text-sm text-red-600 font-medium">每个备用码只能使用一次！</p>
            <div class="grid grid-cols-2 gap-2">
              <div
                v-for="(code, index) in backupCodes"
                :key="index"
                class="p-2 bg-muted rounded text-center font-mono text-sm"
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
            >完成</Button
          >
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 禁用两步验证对话框 -->
    <Dialog v-model:open="showDisable2FADialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <ScanFace class="w-5 h-5 text-orange-600" />
            禁用两步验证
          </DialogTitle>
          <DialogDescription> 请输入验证码以确认禁用两步验证 </DialogDescription>
        </DialogHeader>
        <div class="space-y-4 py-4">
          <PinInput v-model="disableCode" type="text" inputmode="numeric" placeholder="○">
            <PinInputSlot
              v-for="(id, index) in 6"
              :key="id"
              :index="index"
              class="w-10 h-11 text-center text-lg font-semibold"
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
            @click="showDisable2FADialog = false"
            class="min-w-24 h-11"
          >
            取消
          </Button>
          <Button
            variant="destructive"
            :disabled="disableCode.length !== 6"
            @click="disable2FAHandler"
            class="min-w-24 h-11"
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
            <KeyRound class="w-5 h-5 text-primary" />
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
            class="p-2 bg-muted rounded text-center font-mono text-sm"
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
import { computed, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { toTypedSchema } from '@vee-validate/zod';

import * as z from 'zod';
import {
  ShieldCheck,
  KeyRound,
  Smartphone,
  Mail,
  ScanFace,
  Info,
  CheckCircle2,
  AlertCircle,
  Edit,
  Loader2,
  Monitor,
  Laptop,
  RefreshCw,
  LogOut,
  Trash2,
} from 'lucide-vue-next';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { PinInput, PinInputSlot } from '@/components/ui/pin-input';
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import type { Account, PasswordPolicyStatus } from '@/api/types/core/v1/account';
import type { LoginSession, TrustedDevice } from '@/api/types/core/v1/auth';
import { PageEnum } from '@/enums/pageEnum';
import { TABS_ROUTES } from '@/store/mutation-types';
import { useUserStore } from '@/store/modules/user';
import { useConfirm } from '@/composables/useConfirm';
import {
  disable2FA,
  enable2FA,
  generateBackupCodes,
  listSessions,
  listTrustedDevices,
  logoutAll,
  removeTrustedDevice,
  revokeSession,
  verifyAndEnable2FA,
  sendSmsCode,
  sendEmailCode as sendEmailVerificationCode,
} from '@/api/core/v1/auth';
import { changePassword, getPasswordPolicyStatus, updateAccount } from '@/api/core/v1/account';

interface Props {
  profile: Account | null;
}

interface Emits {
  (e: 'refresh'): void;
}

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

// 会话与可信设备状态
const sessions = ref<LoginSession[]>([]);
const sessionsLoading = ref(false);
const revokingSessionId = ref<string | null>(null);
const loggingOutAll = ref(false);
const trustedDevices = ref<TrustedDevice[]>([]);
const devicesLoading = ref(false);
const removingDeviceId = ref<string | null>(null);

// 提交状态
const passwordSubmitting = ref(false);
const mobileSubmitting = ref(false);
const emailSubmitting = ref(false);

// 验证码倒计时
const counting = ref(0);

// 密码表单
const effectiveMinLength = computed(() => passwordStatus.value?.min_length || 8);
const passwordComplexityDescription = computed(() => {
  const base = `至少 ${effectiveMinLength.value} 位，并包含大写字母、小写字母和数字`;
  return passwordStatus.value?.require_special ? `${base}及特殊字符` : base;
});
const passwordStatusText = computed(() => {
  if (!passwordStatus.value || passwordStatus.value.max_age_days === 0)
    return '您的账户已启用基础安全保护';
  if (passwordStatus.value.expired) return '密码已超过有效期，建议立即更换';
  if (passwordStatus.value.expiring_soon)
    return `密码将在 ${passwordStatus.value.days_remaining} 天内到期`;
  return `密码状态正常，距到期还有 ${passwordStatus.value.days_remaining} 天`;
});
const passwordReminderText = computed(() =>
  passwordStatus.value?.expired
    ? '当前密码已到期。为降低凭据泄露风险，请尽快更换密码。'
    : `当前密码将在 ${passwordStatus.value?.days_remaining ?? 0} 天后到期，请及时更换。`
);
const passwordCardText = computed(() =>
  passwordStatus.value?.max_age_days === 0 ? '已关闭定期更换提醒' : passwordStatusText.value
);
const passwordPolicyAdvice = computed(() =>
  passwordStatus.value?.max_age_days === 0
    ? '使用唯一且高强度的密码，并避免与其他网站共用'
    : `按策略每 ${passwordStatus.value?.max_age_days ?? 90} 天更换密码`
);
const securityLevel = computed(() =>
  passwordStatus.value?.expired ? '需处理' : passwordStatus.value?.expiring_soon ? '注意' : '良好'
);
const securityScore = computed(() =>
  passwordStatus.value?.expired ? 60 : passwordStatus.value?.expiring_soon ? 75 : 85
);

const passwordFormSchema = computed(() => {
  let newPasswordSchema = z
    .string()
    .min(effectiveMinLength.value, `密码至少 ${effectiveMinLength.value} 位`)
    .regex(/[A-Z]/, '密码需包含大写字母')
    .regex(/[a-z]/, '密码需包含小写字母')
    .regex(/[0-9]/, '密码需包含数字');
  if (passwordStatus.value?.require_special) {
    newPasswordSchema = newPasswordSchema.regex(/[\p{P}\p{S}]/u, '密码需包含特殊字符');
  }
  return z
    .object({
      old_password: z.string().min(1, '请输入当前密码'),
      new_password: newPasswordSchema,
      confirm_password: z.string().min(effectiveMinLength.value, '请确认新密码'),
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

onMounted(async () => {
  await Promise.all([
    getPasswordPolicyStatus()
      .then((res) => {
        passwordStatus.value = res;
      })
      .catch(() => {
        passwordStatus.value = null;
      }),
    loadSessions(),
    loadTrustedDevices(),
  ]);
});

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

// 手机表单
const mobileSchema = toTypedSchema(
  z.object({
    verify_code: z.string().optional(),
    new_mobile: z.string().min(11, '请输入正确的手机号'),
  })
);

const onMobileSubmit = async (values: { new_mobile: string; verify_code?: string }) => {
  mobileSubmitting.value = true;
  try {
    if (!props.profile?.id) throw new Error('账号信息不存在');
    await updateAccount(props.profile.id, {
      ...props.profile,
      mobile: values.new_mobile,
    });
    toast.success('手机号绑定成功');
    showMobileModal.value = false;
    emit('refresh');
  } catch (error: any) {
    toast.error(error?.message || '手机号绑定失败');
  } finally {
    mobileSubmitting.value = false;
  }
};

// 邮箱表单
const emailSchema = toTypedSchema(
  z.object({
    verify_code: z.string().optional(),
    new_email: z.string().email('请输入正确的邮箱格式'),
  })
);

const onEmailSubmit = async (values: { new_email: string; verify_code?: string }) => {
  emailSubmitting.value = true;
  try {
    if (!props.profile?.id) throw new Error('账号信息不存在');
    await updateAccount(props.profile.id, {
      ...props.profile,
      email: values.new_email,
    });
    toast.success('邮箱绑定成功');
    showEmailModal.value = false;
    emit('refresh');
  } catch (error: any) {
    toast.error(error?.message || '邮箱绑定失败');
  } finally {
    emailSubmitting.value = false;
  }
};

// 发送验证码
async function sendMobileCode() {
  try {
    // 发送验证码到当前绑定的手机号
    const mobile = props.profile?.mobile;
    if (!mobile) {
      toast.error('当前未绑定手机号');
      return;
    }
    await sendSmsCode({ mobile, event: 'bind-mobile' });
    toast.success('验证码已发送');
    counting.value = 60;
    const timer = setInterval(() => {
      counting.value--;
      if (counting.value <= 0) {
        clearInterval(timer);
      }
    }, 1000);
  } catch (error: any) {
    toast.error(error?.message || '验证码发送失败');
  }
}

async function sendEmailCode() {
  try {
    // 发送验证码到当前绑定的邮箱
    const email = props.profile?.email;
    if (!email) {
      toast.error('当前未绑定邮箱');
      return;
    }
    await sendEmailVerificationCode({ email, event: 'bind-email' });
    toast.success('验证码已发送');
    counting.value = 60;
    const timer = setInterval(() => {
      counting.value--;
      if (counting.value <= 0) {
        clearInterval(timer);
      }
    }, 1000);
  } catch (error: any) {
    toast.error(error?.message || '验证码发送失败');
  }
}

// 2FA - 两步启用流程
// 第一步：Enable2FA 返回 secret 和 qr_code_png
// 第二步：VerifyAndEnable2FA 返回 backup_codes
async function startEnable2FA() {
  verifyError.value = '';
  verifyCode.value = [];
  setupStep.value = 1;
  showEnable2FADialog.value = true;
  try {
    const response = await enable2FA({ method: 'totp' });
    setupSecret.value = response.secret;
    // QR码是 base64 编码的 PNG 图片，需要加上 data URI 前缀
    qrCodeUrl.value = `data:image/png;base64,${response.qr_code_png}`;
    backupCodes.value = []; // backup_codes 在第二步返回
  } catch (error: any) {
    verifyError.value = error.message || '初始化 2FA 失败';
  }
}

async function verifyAndEnable() {
  verifyError.value = '';
  try {
    // 使用两步流程的第二步 API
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
  navigator.clipboard.writeText(setupSecret.value);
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
