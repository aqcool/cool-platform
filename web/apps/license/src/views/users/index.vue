<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { Plus, Search } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  listUserLicenseStats,
  type UserLicenseStat,
} from '@cool/api/license/v1';
import { createAccount, listAccounts, updateAccount } from '@cool/api/polaris/v1/account';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card } from '@cool/ui/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableEmpty,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';
import PaginationBar from '@/components/PaginationBar.vue';

const router = useRouter();

const TABS = [
  { key: 'all', label: '全部客户' },
  { key: 'licensed', label: '已购许可' },
] as const;

const loading = ref(false);
const activeTab = ref<'all' | 'licensed'>('all');
const keyword = ref('');
const page = ref(1);
const pageSize = ref(20);
const accounts = ref<Account[]>([]);
const statMap = ref<Record<string, UserLicenseStat>>({});

const createOpen = ref(false);
const creating = ref(false);
const createForm = reactive({
  username: '',
  real_name: '',
  email: '',
  mobile: '',
  password: '',
});

async function fetchData() {
  loading.value = true;
  try {
    const [accRes, statRes] = await Promise.all([
      listAccounts({ page: 1, page_size: 200 }),
      listUserLicenseStats(),
    ]);
    accounts.value = accRes.items || [];
    const map: Record<string, UserLicenseStat> = {};
    for (const st of statRes.items || []) {
      map[String(st.owner_user_id)] = st;
    }
    statMap.value = map;
  } catch (err: any) {
    toast.error(err?.message || '加载客户列表失败');
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void fetchData();
});

const filteredAccounts = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return accounts.value.filter((u) => {
    if (activeTab.value === 'licensed') {
      const st = statMap.value[u.id];
      if (!st || Number(st.total_licenses) <= 0) return false;
    }
    if (!kw) return true;
    return (
      (u.real_name || '').toLowerCase().includes(kw) ||
      (u.username || '').toLowerCase().includes(kw) ||
      (u.email || '').toLowerCase().includes(kw) ||
      (u.mobile || '').toLowerCase().includes(kw)
    );
  });
});

const paginatedAccounts = computed(() => {
  const start = (page.value - 1) * pageSize.value;
  return filteredAccounts.value.slice(start, start + pageSize.value);
});

watch([activeTab, keyword], () => {
  page.value = 1;
});

function getInitial(u: Account) {
  const raw = (u.real_name || u.username || '?').trim();
  return raw.slice(0, 1).toUpperCase();
}

function totalLicenses(uid: string) {
  return statMap.value[uid]?.total_licenses ?? '0';
}

function activeLicenses(uid: string) {
  return statMap.value[uid]?.active_licenses ?? '0';
}

function viewUserLicenses(u: Account) {
  void router.push({
    path: '/center/licenses',
    query: { owner_user_id: u.id, owner_name: u.real_name || u.username },
  });
}

async function toggleStatus(u: Account) {
  const nextStatus = u.status === 1 ? 0 : 1;
  try {
    await updateAccount(u.id, { status: nextStatus });
    toast.success(nextStatus === 1 ? '已启用' : '已禁用');
    await fetchData();
  } catch (err: any) {
    toast.error(err?.message || '状态更新失败');
  }
}

async function handleCreateUser() {
  if (!createForm.username.trim() || !createForm.password.trim()) {
    toast.error('请填写用户名和初始密码');
    return;
  }
  creating.value = true;
  try {
    await createAccount({
      username: createForm.username.trim(),
      real_name: createForm.real_name.trim() || createForm.username.trim(),
      email: createForm.email.trim(),
      mobile: createForm.mobile.trim(),
      password: createForm.password,
      status: 1,
    });
    toast.success('客户已创建');
    createOpen.value = false;
    Object.assign(createForm, { username: '', real_name: '', email: '', mobile: '', password: '' });
    await fetchData();
  } catch (err: any) {
    toast.error(err?.message || '创建客户失败');
  } finally {
    creating.value = false;
  }
}
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <!-- 画布页头 -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">客户管理</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">管理客户账号与名下授权</p>
      </div>
      <Button size="sm" class="h-9 rounded-xl px-3.5 text-xs font-medium" @click="createOpen = true">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        新建
      </Button>
    </div>

    <!-- 筛选与搜索 -->
    <div class="mt-4 flex shrink-0 flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-1.5">
        <button
          v-for="tab in TABS"
          :key="tab.key"
          type="button"
          class="h-8 rounded-xl px-3 text-xs font-medium transition-colors cursor-pointer"
          :class="
            activeTab === tab.key
              ? 'bg-foreground text-background shadow-xs'
              : 'bg-surface text-muted-foreground border border-[var(--hairline)] hover:text-foreground'
          "
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>

      <div class="relative">
        <Search class="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="keyword"
          placeholder="搜索姓名、账号、邮箱或手机号"
          class="h-9 w-56 rounded-xl bg-surface pl-9 text-xs sm:w-64"
        />
      </div>
    </div>

    <!-- 标准表格 -->
    <div class="mt-4 min-h-0 flex-1 overflow-y-auto pr-0.5 pb-4">
      <Card
        v-if="loading && !accounts.length"
        class="overflow-hidden rounded-2xl border-0 bg-surface p-4 shadow-[var(--card-shadow)] space-y-2.5"
      >
        <Skeleton v-for="i in 5" :key="i" class="h-10 rounded-xl" />
      </Card>

      <Card v-else class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <Table>
          <TableHeader>
            <TableRow class="border-[var(--hairline)] hover:bg-transparent">
              <TableHead class="px-5 text-xs font-medium text-muted-foreground">客户</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">联系方式</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">名下许可</TableHead>
              <TableHead class="text-xs font-medium text-muted-foreground">状态</TableHead>
              <TableHead class="px-5 text-right text-xs font-medium text-muted-foreground">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="!paginatedAccounts.length" :colspan="5">暂无客户</TableEmpty>
            <TableRow
              v-for="u in paginatedAccounts"
              :key="u.id"
              class="border-[var(--hairline)]"
            >
              <TableCell class="px-5 py-3">
                <div class="flex items-center gap-3">
                  <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-muted text-xs font-semibold text-foreground">
                    {{ getInitial(u) }}
                  </div>
                  <div class="min-w-0">
                    <div class="truncate text-sm font-medium text-foreground">
                      {{ u.real_name || u.username }}
                    </div>
                    <div class="truncate text-xs text-muted-foreground">@{{ u.username }}</div>
                  </div>
                </div>
              </TableCell>
              <TableCell class="text-xs text-muted-foreground">
                {{ [u.email, u.mobile].filter(Boolean).join(' · ') || '-' }}
              </TableCell>
              <TableCell class="text-xs tabular-nums">
                <span class="font-medium text-foreground">{{ totalLicenses(u.id) }}</span>
                <span class="mx-1 text-muted-foreground/60">/</span>
                <span class="text-emerald-600 dark:text-emerald-400">{{ activeLicenses(u.id) }} 有效</span>
              </TableCell>
              <TableCell>
                <Badge
                  v-if="u.status === 1"
                  variant="secondary"
                  class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />正常
                </Badge>
                <Badge v-else variant="secondary" class="text-muted-foreground">
                  <span class="h-1.5 w-1.5 rounded-full bg-muted-foreground/50" />禁用
                </Badge>
              </TableCell>
              <TableCell class="px-5 text-right whitespace-nowrap">
                <Button
                  variant="link"
                  size="sm"
                  class="h-7 px-2 text-xs"
                  @click="viewUserLicenses(u)"
                >
                  许可
                </Button>
                <Button
                  v-if="!u.is_super"
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs text-muted-foreground"
                  @click="toggleStatus(u)"
                >
                  {{ u.status === 1 ? '禁用' : '启用' }}
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </Card>

      <PaginationBar
        v-model:page="page"
        v-model:page-size="pageSize"
        :total="filteredAccounts.length"
        :page-size-options="[10, 20, 50]"
      />
    </div>

    <!-- 新建用户弹窗 -->
    <Dialog v-model:open="createOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>新建客户</DialogTitle>
        </DialogHeader>
        <form class="space-y-3.5 py-1" @submit.prevent="handleCreateUser">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">用户名</Label>
              <Input v-model="createForm.username" class="h-9 rounded-xl" placeholder="登录账号" required />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">姓名 / 企业简称</Label>
              <Input v-model="createForm.real_name" class="h-9 rounded-xl" placeholder="显示名称" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">邮箱（可选）</Label>
              <Input v-model="createForm.email" class="h-9 rounded-xl" type="email" placeholder="user@example.com" />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">手机号（可选）</Label>
              <Input v-model="createForm.mobile" class="h-9 rounded-xl" />
            </div>
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">初始密码</Label>
            <Input v-model="createForm.password" class="h-9 rounded-xl" type="password" placeholder="至少 6 位" required />
          </div>
          <DialogFooter class="pt-2">
            <Button type="button" variant="outline" class="rounded-xl" @click="createOpen = false">取消</Button>
            <Button type="submit" class="rounded-xl" :disabled="creating">
              {{ creating ? '提交中...' : '确定' }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>
