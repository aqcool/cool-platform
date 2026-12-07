<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { Check, Globe, Search, Shield, Users } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listAccounts } from '@cool/api/polaris/v1/account';
import { listGroups, type UserGroup } from '@cool/api/polaris/v1/group';
import {
  listClientAuthorizations,
  revokeClientAuthorization,
  updateOAuthClient,
  type OAuthAuthorization,
  type OAuthClient,
} from '@cool/api/polaris/v1/oauth-client';
import { listRoles } from '@cool/api/polaris/v1/role';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { Role } from '@cool/api/types/polaris/v1/role';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import { createDefaultAppAccessPolicy, parseAppAccessPolicy, type AppAccessPolicy } from './app-config';

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatDateTime(raw?: string): string {
  if (!raw) return '—';
  const date = new Date(raw);
  if (Number.isNaN(date.getTime())) return raw;
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
}

const props = defineProps<{
  client: OAuthClient;
  isBuiltin: boolean;
}>();

const emit = defineEmits<{
  (e: 'updated', client: OAuthClient): void;
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const confirm = useConfirm();

const saving = ref(false);
const pendingSave = ref(false);
const initialSnapshot = ref('');
const policy = reactive<AppAccessPolicy>(createDefaultAppAccessPolicy());

const directoryLoaded = ref(false);
const directoryLoading = ref(false);
const roles = ref<Role[]>([]);
const groups = ref<UserGroup[]>([]);
const accounts = ref<Account[]>([]);
const memberKeyword = ref('');

const authorizationsLoading = ref(true);
const authorizations = ref<OAuthAuthorization[]>([]);

const roleIdSet = computed(() => new Set(policy.role_ids));
const groupIdSet = computed(() => new Set(policy.group_ids));
const userIdSet = computed(() => new Set(policy.user_ids));

const filteredAccounts = computed(() => {
  const kw = memberKeyword.value.trim().toLowerCase();
  if (!kw) return accounts.value;
  return accounts.value.filter((item) =>
    [item.real_name, item.username, item.email, item.mobile].some((field) =>
      (field || '').toLowerCase().includes(kw)
    )
  );
});

function snapshotPolicy() {
  return JSON.stringify(policy);
}

function hydratePolicy() {
  Object.assign(policy, parseAppAccessPolicy(props.client.access_policy));
  initialSnapshot.value = snapshotPolicy();
}

async function ensureDirectoryLoaded() {
  if (directoryLoaded.value || directoryLoading.value) return;
  directoryLoading.value = true;
  try {
    const [roleRes, groupRes, accountRes] = await Promise.all([
      listRoles({ page: 1, page_size: 200 }).catch(() => ({ items: [] as Role[], total: 0 })),
      listGroups({ page: 1, page_size: 200 }).catch(() => ({ items: [] as UserGroup[], total: 0 })),
      listAccounts({ page: 1, page_size: 200 }).catch(() => ({ items: [] as Account[], total: 0 })),
    ]);
    roles.value = roleRes.items || [];
    groups.value = groupRes.items || [];
    accounts.value = accountRes.items || [];
    directoryLoaded.value = true;
  } finally {
    directoryLoading.value = false;
  }
}

async function loadAuthorizations() {
  authorizationsLoading.value = true;
  try {
    const res = await listClientAuthorizations(props.client.client_id);
    authorizations.value = res.items || [];
  } catch {
    authorizations.value = [];
  } finally {
    authorizationsLoading.value = false;
  }
}

async function savePolicy() {
  if (props.isBuiltin) return;
  const currentSnapshot = snapshotPolicy();
  if (currentSnapshot === initialSnapshot.value) return;

  if (saving.value) {
    pendingSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    const res = await updateOAuthClient(props.client.id, {
      access_policy: currentSnapshot,
    });
    initialSnapshot.value = currentSnapshot;
    if (res.client) {
      emit('updated', res.client);
    }
    emit('save-state', 'saved');
  } catch (error: any) {
    emit('save-state', 'idle');
    toast.error(error?.message || '保存访问授权策略失败');
  } finally {
    saving.value = false;
    if (pendingSave.value) {
      pendingSave.value = false;
      if (snapshotPolicy() !== initialSnapshot.value) {
        void savePolicy();
      }
    }
  }
}

function setAccessMode(mode: AppAccessPolicy['mode']) {
  if (props.isBuiltin || policy.mode === mode) return;
  policy.mode = mode;
  if (mode === 'restricted') {
    void ensureDirectoryLoaded();
  }
  void savePolicy();
}

function toggleId(target: 'role_ids' | 'group_ids' | 'user_ids', id: string) {
  if (props.isBuiltin) return;
  const next = new Set(policy[target]);
  if (next.has(id)) {
    next.delete(id);
  } else {
    next.add(id);
  }
  policy[target] = Array.from(next);
  void savePolicy();
}

async function handleRevoke(item: OAuthAuthorization) {
  const result = await confirm.show({
    title: '撤销用户授权',
    content: `确定撤销用户「${item.username || item.user_id}」对本应用的 OAuth 授权记录吗？`,
    confirmText: '确认撤销',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await revokeClientAuthorization(props.client.client_id, item.user_id);
    toast.success('已撤销授权');
    await loadAuthorizations();
  } catch (error: any) {
    toast.error(error?.message || '撤销授权失败');
  }
}

watch(
  () => props.client.id,
  () => {
    hydratePolicy();
    if (policy.mode === 'restricted') {
      void ensureDirectoryLoaded();
    }
    void loadAuthorizations();
  }
);

onMounted(() => {
  hydratePolicy();
  if (policy.mode === 'restricted') {
    void ensureDirectoryLoaded();
  }
  void loadAuthorizations();
});
</script>

<template>
  <div class="max-w-4xl space-y-5">
    <section class="rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-6 py-4">
        <h2 class="text-sm font-semibold text-foreground">访问控制策略</h2>
      </div>

      <div class="p-6">
        <div
          v-if="isBuiltin"
          class="flex items-start gap-3 rounded-lg border border-[var(--hairline)] bg-muted/30 p-4"
        >
          <Globe class="mt-0.5 size-4 shrink-0 text-muted-foreground" />
          <div class="space-y-1">
            <div class="text-sm font-medium text-foreground">由角色权限（RBAC）统一控制</div>
            <p class="text-xs leading-relaxed text-muted-foreground">
              平台内置第一方应用面向各租户成员开放 OIDC 认证，以确保成员可正常登录与访问账户中心；具体功能与数据访问权限请在「角色权限」中按角色分配。
            </p>
          </div>
        </div>

        <template v-else>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <button
              type="button"
              class="flex cursor-pointer items-start justify-between gap-3 rounded-lg border p-4 text-left transition-colors"
              :class="
                policy.mode === 'allow_all'
                  ? 'border-foreground/35 bg-muted/40'
                  : 'border-[var(--hairline)] bg-background hover:border-foreground/20'
              "
              @click="setAccessMode('allow_all')"
            >
              <div class="flex items-start gap-3">
                <Globe class="mt-0.5 size-4 shrink-0 text-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">允许全员访问</div>
                  <p class="mt-0.5 text-xs text-muted-foreground">租户内所有成员均可访问</p>
                </div>
              </div>
              <Check v-if="policy.mode === 'allow_all'" class="size-4 shrink-0 text-foreground" />
            </button>

            <button
              type="button"
              class="flex cursor-pointer items-start justify-between gap-3 rounded-lg border p-4 text-left transition-colors"
              :class="
                policy.mode === 'restricted'
                  ? 'border-foreground/35 bg-muted/40'
                  : 'border-[var(--hairline)] bg-background hover:border-foreground/20'
              "
              @click="setAccessMode('restricted')"
            >
              <div class="flex items-start gap-3">
                <Shield class="mt-0.5 size-4 shrink-0 text-foreground" />
                <div>
                  <div class="text-sm font-medium text-foreground">仅允许指定主体访问</div>
                  <p class="mt-0.5 text-xs text-muted-foreground">仅允许下方指定的角色、用户组或成员</p>
                </div>
              </div>
              <Check v-if="policy.mode === 'restricted'" class="size-4 shrink-0 text-foreground" />
            </button>
          </div>

          <div v-if="policy.mode === 'restricted'" class="mt-5 space-y-5 border-t border-[var(--hairline)] pt-5">
          <div v-if="directoryLoading" class="space-y-3">
            <Skeleton class="h-16 w-full rounded-lg" />
            <Skeleton class="h-16 w-full rounded-lg" />
          </div>

          <template v-else>
            <div class="space-y-2.5">
              <span class="flex items-center gap-1.5 text-xs font-medium text-foreground">
                <Shield class="size-3.5 text-muted-foreground" />
                允许的角色
              </span>
              <div v-if="roles.length > 0" class="flex flex-wrap gap-2">
                <button
                  v-for="role in roles"
                  :key="role.id"
                  type="button"
                  :disabled="isBuiltin"
                  class="inline-flex h-8 items-center gap-2 rounded-lg border px-2.5 text-xs transition-colors"
                  :class="
                    roleIdSet.has(String(role.id))
                      ? 'border-foreground/30 bg-muted/60 font-medium text-foreground'
                      : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground'
                  "
                  @click="toggleId('role_ids', String(role.id))"
                >
                  <Checkbox :model-value="roleIdSet.has(String(role.id))" :disabled="isBuiltin" />
                  <span>{{ role.name }}</span>
                </button>
              </div>
              <p v-else class="text-xs text-muted-foreground">暂无可选角色。</p>
            </div>

            <div class="space-y-2.5 border-t border-[var(--hairline)] pt-4">
              <span class="flex items-center gap-1.5 text-xs font-medium text-foreground">
                <Users class="size-3.5 text-muted-foreground" />
                允许的用户组
              </span>
              <div v-if="groups.length > 0" class="flex flex-wrap gap-2">
                <button
                  v-for="group in groups"
                  :key="group.id"
                  type="button"
                  :disabled="isBuiltin"
                  class="inline-flex h-8 items-center gap-2 rounded-lg border px-2.5 text-xs transition-colors"
                  :class="
                    groupIdSet.has(String(group.id))
                      ? 'border-foreground/30 bg-muted/60 font-medium text-foreground'
                      : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground'
                  "
                  @click="toggleId('group_ids', String(group.id))"
                >
                  <Checkbox :model-value="groupIdSet.has(String(group.id))" :disabled="isBuiltin" />
                  <span>{{ group.name }}</span>
                </button>
              </div>
              <p v-else class="text-xs text-muted-foreground">暂无可选用户组。</p>
            </div>

            <div class="space-y-2.5 border-t border-[var(--hairline)] pt-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="flex items-center gap-1.5 text-xs font-medium text-foreground">
                  <Users class="size-3.5 text-muted-foreground" />
                  允许的成员
                </span>
                <div class="relative w-full sm:w-64">
                  <Search
                    class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
                  />
                  <Input
                    v-model="memberKeyword"
                    placeholder="搜索姓名、用户名或邮箱"
                    class="h-8 pl-8 text-xs"
                  />
                </div>
              </div>

              <div
                v-if="filteredAccounts.length > 0"
                class="grid max-h-60 grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2 lg:grid-cols-3"
              >
                <label
                  v-for="acc in filteredAccounts"
                  :key="acc.id"
                  class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2 text-xs transition-colors select-none"
                  :class="
                    userIdSet.has(String(acc.id))
                      ? 'border-foreground/30 bg-muted/60 text-foreground'
                      : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground'
                  "
                >
                  <Checkbox
                    :model-value="userIdSet.has(String(acc.id))"
                    :disabled="isBuiltin"
                    @update:model-value="() => toggleId('user_ids', String(acc.id))"
                  />
                  <span class="min-w-0">
                    <span class="block truncate font-medium text-foreground">
                      {{ acc.real_name || acc.username }}
                    </span>
                    <span class="block truncate font-mono text-[11px] text-muted-foreground">
                      @{{ acc.username }}
                    </span>
                  </span>
                </label>
              </div>
              <p v-else class="text-xs text-muted-foreground">没有匹配的成员。</p>
            </div>
          </template>
        </div>
        </template>
      </div>
    </section>

    <section class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <div class="border-b border-[var(--hairline)] px-6 py-4">
        <h2 class="text-sm font-semibold text-foreground">已授权用户</h2>
      </div>

      <Table>
        <TableHeader class="bg-surface">
          <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
            <TableHead class="pl-6 font-medium">用户</TableHead>
            <TableHead class="font-medium">授权范围</TableHead>
            <TableHead class="font-medium">授权时间</TableHead>
            <TableHead class="pr-6 text-right font-medium">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="authorizationsLoading" class="hover:bg-transparent">
            <TableCell colspan="4" class="p-4">
              <Skeleton class="h-16 w-full" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="authorizations.length === 0" class="hover:bg-transparent">
            <TableCell colspan="4" class="h-24 text-center text-sm text-muted-foreground">
              暂无用户授权同意记录
            </TableCell>
          </TableRow>
          <TableRow
            v-for="item in authorizations"
            v-else
            :key="`${item.user_id}-${item.client_id}`"
            class="h-12 border-b border-border/50 last:border-b-0 hover:bg-muted/30"
          >
            <TableCell class="pl-6 text-sm font-medium text-foreground">
              {{ item.username || `用户 #${item.user_id}` }}
            </TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge
                  v-for="scope in item.scopes"
                  :key="scope"
                  variant="secondary"
                  class="font-mono text-[11px] font-normal"
                >
                  {{ scope }}
                </Badge>
              </div>
            </TableCell>
            <TableCell class="whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground">
              {{ formatDateTime(item.created_at) }}
            </TableCell>
            <TableCell class="pr-6 text-right">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                @click="handleRevoke(item)"
              >
                撤销
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </section>
  </div>
</template>
