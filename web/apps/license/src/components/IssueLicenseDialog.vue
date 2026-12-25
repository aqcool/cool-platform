<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  issueLicense,
  listPlans,
  type License,
  type Plan,
  type Product,
} from '@cool/api/license/v1';
import { listAccounts } from '@cool/api/polaris/v1/account';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Textarea } from '@cool/ui/components/ui/textarea';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';

const props = defineProps<{
  open: boolean;
  products: Product[];
  defaultProductId?: string;
  defaultPlanId?: string;
  defaultOwnerUserId?: string;
  defaultOwnerName?: string;
  defaultOwnerEmail?: string;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  issued: [licenses: License[]];
}>();

const submitting = ref(false);
const plans = ref<Plan[]>([]);
const accounts = ref<Account[]>([]);

const form = reactive({
  product_id: '',
  plan_id: '__custom__',
  owner_user_id: '__none__',
  kind: 'subscription',
  name: '',
  customer_email: '',
  duration_days: 365,
  max_machines: 1,
  max_uses: 0,
  fingerprint: '',
  cert_alg: 'base64+ed25519',
  features_text: '',
  metadata_text: '',
  count: 1,
});

const selectedProductPlans = computed(() =>
  plans.value.filter((p) => String(p.product_id) === form.product_id),
);

async function loadMeta() {
  const [planRes, accRes] = await Promise.all([
    listPlans({}),
    listAccounts({ page: 1, page_size: 200 }),
  ]);
  plans.value = planRes.items || [];
  accounts.value = accRes.items || [];
}

watch(
  () => props.open,
  async (val) => {
    if (!val) return;
    await loadMeta();
    form.product_id = props.defaultProductId || props.products[0]?.id || '';
    form.plan_id = props.defaultPlanId || '__custom__';
    form.owner_user_id = props.defaultOwnerUserId || '__none__';
    form.name = props.defaultOwnerName || '';
    form.customer_email = props.defaultOwnerEmail || '';
    form.fingerprint = '';
    form.features_text = '';
    form.metadata_text = '';
    form.count = 1;
    if (form.plan_id !== '__custom__') {
      applyPlanPreset(form.plan_id);
    }
  },
);

function onOwnerChange(val: unknown) {
  const uid = String(val || '__none__');
  form.owner_user_id = uid;
  const user = accounts.value.find((a) => a.id === uid);
  if (user) {
    if (!form.name.trim()) form.name = user.real_name || user.username;
    if (!form.customer_email.trim() && user.email) form.customer_email = user.email;
  }
}

function applyPlanPreset(planId: string) {
  const found = plans.value.find((p) => String(p.id) === planId);
  if (!found) return;
  form.kind = found.kind || 'subscription';
  form.duration_days = found.duration_days ?? 0;
  form.max_machines = found.max_machines ?? 1;
  form.max_uses = found.max_uses ?? 0;
  form.features_text = (found.features || []).join(', ');
}

function onPlanChange(val: unknown) {
  const planId = String(val || '__custom__');
  form.plan_id = planId;
  if (planId !== '__custom__') applyPlanPreset(planId);
}

async function handleSubmit() {
  if (!form.product_id) {
    toast.error('请先选择应用');
    return;
  }
  if (!form.name.trim()) {
    toast.error('请填写备注或客户名称');
    return;
  }
  let metadata: Record<string, any> | undefined;
  if (form.metadata_text.trim()) {
    try {
      metadata = JSON.parse(form.metadata_text.trim());
    } catch {
      toast.error('自定义属性格式不正确，请输入合法 JSON');
      return;
    }
  }
  const features = form.features_text
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);

  submitting.value = true;
  try {
    const durationDays = Number(form.duration_days) || 0;
    const maxMachines = Number(form.max_machines) || 0;
    const maxUses = Number(form.max_uses) || 0;
    const derivedKind = maxUses > 0 ? 'usage' : durationDays > 0 ? 'subscription' : 'perpetual';
    const res = await issueLicense({
      product_id: form.product_id,
      plan_id: form.plan_id === '__custom__' ? undefined : form.plan_id,
      owner_user_id: form.owner_user_id === '__none__' ? undefined : form.owner_user_id,
      kind: derivedKind,
      name: form.name.trim(),
      customer_email: form.customer_email.trim(),
      duration_days: durationDays,
      max_machines: maxMachines,
      max_uses: maxUses,
      features,
      fingerprint: form.fingerprint.trim(),
      cert_alg: form.cert_alg,
      metadata,
      count: Math.min(50, Math.max(1, Number(form.count) || 1)),
    });
    toast.success(`已签发 ${res.items?.length || 1} 张许可证`);
    emit('update:open', false);
    emit('issued', res.items || []);
  } catch (err: any) {
    toast.error(err?.message || '签发失败');
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>签发</DialogTitle>
      </DialogHeader>

      <form class="space-y-4 py-1" @submit.prevent="handleSubmit">
        <div class="grid grid-cols-2 gap-3">
          <div v-if="!defaultProductId" class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">应用</Label>
            <Select v-model="form.product_id">
              <SelectTrigger class="h-9 w-full rounded-xl text-sm">
                <SelectValue placeholder="选择应用" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="p in products" :key="p.id" :value="p.id">
                  {{ p.name }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">授权方案（可选）</Label>
            <Select :model-value="form.plan_id" @update:model-value="onPlanChange">
              <SelectTrigger class="h-9 w-full rounded-xl text-sm">
                <SelectValue placeholder="自定义" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__custom__">自定义</SelectItem>
                <SelectItem v-for="pl in selectedProductPlans" :key="pl.id" :value="pl.id">
                  {{ pl.name }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div
            v-if="!defaultOwnerUserId"
            class="space-y-1.5"
            :class="!defaultProductId ? 'col-span-2' : ''"
          >
            <Label class="text-xs text-muted-foreground">归属客户（可选）</Label>
            <Select :model-value="form.owner_user_id" @update:model-value="onOwnerChange">
              <SelectTrigger class="h-9 w-full rounded-xl text-sm">
                <SelectValue placeholder="不绑定" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">不绑定</SelectItem>
                <SelectItem v-for="u in accounts" :key="u.id" :value="u.id">
                  {{ u.real_name || u.username }} (@{{ u.username }})
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">客户名称 / 备注</Label>
            <Input v-model="form.name" class="h-9 rounded-xl" placeholder="如：星河科技年度授权" required />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">联系邮箱（可选）</Label>
            <Input v-model="form.customer_email" class="h-9 rounded-xl" type="email" placeholder="customer@example.com" />
          </div>
        </div>

        <div class="grid grid-cols-4 gap-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">有效天数（0永久）</Label>
            <Input
              v-model.number="form.duration_days"
              class="h-9 rounded-xl"
              type="number"
              min="0"
            />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">设备上限</Label>
            <Input v-model.number="form.max_machines" class="h-9 rounded-xl" type="number" min="0" />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">按件配额</Label>
            <Input v-model.number="form.max_uses" class="h-9 rounded-xl" type="number" min="0" />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">签发数量</Label>
            <Input v-model.number="form.count" class="h-9 rounded-xl" type="number" min="1" max="50" />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">证书格式</Label>
            <Select v-model="form.cert_alg">
              <SelectTrigger class="h-9 w-full rounded-xl text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="base64+ed25519">标准离线证书</SelectItem>
                <SelectItem value="aes-256-gcm+ed25519">加密离线证书</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">设备指纹（可选）</Label>
            <Input v-model="form.fingerprint" class="h-9 rounded-xl font-mono" placeholder="留空不绑设备" />
          </div>
        </div>

        <div class="space-y-1.5">
          <Label class="text-xs text-muted-foreground">功能权益（可选）</Label>
          <Input v-model="form.features_text" class="h-9 rounded-xl text-xs" placeholder="多个权益用逗号分隔" />
        </div>

        <div class="space-y-1.5">
          <Label class="text-xs text-muted-foreground">自定义属性（可选）</Label>
          <Textarea
            v-model="form.metadata_text"
            class="min-h-[64px] rounded-xl font-mono text-xs"
            placeholder='{"orderNo":"ORD-2026-001"}'
          />
        </div>

        <DialogFooter class="pt-2">
          <Button type="button" variant="outline" class="rounded-xl" @click="emit('update:open', false)">取消</Button>
          <Button type="submit" class="rounded-xl" :disabled="submitting">
            {{ submitting ? '提交中...' : '确定' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
