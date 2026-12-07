<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Copy, FileCode2, Pencil, ShieldCheck, Trash2 } from 'lucide-vue-next';
import {
  createSamlApp,
  deleteSamlApp,
  getSamlIdpMetadata,
  listSamlApps,
  updateSamlApp,
} from '@cool/api/polaris/v1/saml';
import type { SamlApplication, SamlIdpMetadataResponse } from '@cool/api/types/polaris/v1/saml';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { Switch } from '@cool/ui/components/ui/switch';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';

const props = defineProps<{
  keyword?: string;
}>();

const confirm = useConfirm();
const loading = ref(false);
const items = ref<SamlApplication[]>([]);
const metadata = ref<SamlIdpMetadataResponse | null>(null);
const open = ref(false);
const submitting = ref(false);
const editingId = ref<string | null>(null);
const spMetadataXml = ref('');

const form = reactive({
  name: '',
  entity_id: '',
  acs_url: '',
  slo_url: '',
  sign_assertion: true,
  sign_response: true,
});

const filteredItems = computed(() => {
  const kw = (props.keyword || '').trim().toLowerCase();
  if (!kw) return items.value;
  return items.value.filter(
    (item) =>
      item.name.toLowerCase().includes(kw) ||
      item.entity_id.toLowerCase().includes(kw) ||
      item.acs_url.toLowerCase().includes(kw)
  );
});

async function loadData() {
  loading.value = true;
  try {
    const [appsResp, metaResp] = await Promise.all([listSamlApps(), getSamlIdpMetadata()]);
    items.value = appsResp.items || [];
    metadata.value = metaResp;
  } catch (err: any) {
    toast.error(err?.message || '加载 SAML 配置失败');
  } finally {
    loading.value = false;
  }
}

function openCreateModal() {
  editingId.value = null;
  spMetadataXml.value = '';
  form.name = '';
  form.entity_id = '';
  form.acs_url = '';
  form.slo_url = '';
  form.sign_assertion = true;
  form.sign_response = true;
  open.value = true;
}

function openEditModal(item: SamlApplication) {
  editingId.value = item.id;
  spMetadataXml.value = '';
  form.name = item.name;
  form.entity_id = item.entity_id;
  form.acs_url = item.acs_url;
  form.slo_url = item.slo_url || '';
  form.sign_assertion = item.sign_assertion;
  form.sign_response = item.sign_response;
  open.value = true;
}

function parseSpMetadataXml() {
  const raw = spMetadataXml.value.trim();
  if (!raw) {
    toast.error('请先粘贴 SP Metadata XML');
    return;
  }
  try {
    const parser = new DOMParser();
    const doc = parser.parseFromString(raw, 'application/xml');
    if (doc.querySelector('parsererror')) {
      toast.error('XML 格式无效，请检查内容');
      return;
    }
    const entityDescriptor =
      doc.querySelector('EntityDescriptor') || doc.getElementsByTagName('*')[0];
    const entityID = entityDescriptor?.getAttribute('entityID') || '';

    const acsNodes = Array.from(doc.getElementsByTagName('*')).filter(
      (el) => el.localName === 'AssertionConsumerService'
    );
    const acsUrl = acsNodes[0]?.getAttribute('Location') || '';

    const sloNodes = Array.from(doc.getElementsByTagName('*')).filter(
      (el) => el.localName === 'SingleLogoutService'
    );
    const sloUrl = sloNodes[0]?.getAttribute('Location') || '';

    if (!entityID && !acsUrl) {
      toast.error('未能在 XML 中解析到 entityID 或 AssertionConsumerService');
      return;
    }
    if (entityID) form.entity_id = entityID;
    if (acsUrl) form.acs_url = acsUrl;
    if (sloUrl) form.slo_url = sloUrl;
    toast.success('已从 SP Metadata XML 自动填充配置');
  } catch {
    toast.error('解析 XML 失败');
  }
}

async function handleSubmit() {
  if (!form.name.trim() || !form.entity_id.trim() || !form.acs_url.trim()) {
    toast.error('请填写名称、EntityID 与 ACS URL');
    return;
  }
  submitting.value = true;
  try {
    if (editingId.value) {
      await updateSamlApp(editingId.value, {
        name: form.name.trim(),
        entity_id: form.entity_id.trim(),
        acs_url: form.acs_url.trim(),
        slo_url: form.slo_url.trim(),
        sign_assertion: form.sign_assertion,
        sign_response: form.sign_response,
      });
      toast.success('SAML 应用已更新');
    } else {
      await createSamlApp({
        name: form.name.trim(),
        entity_id: form.entity_id.trim(),
        acs_url: form.acs_url.trim(),
        slo_url: form.slo_url.trim(),
        sign_assertion: form.sign_assertion,
        sign_response: form.sign_response,
      });
      toast.success('SAML 应用已创建');
    }
    open.value = false;
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || (editingId.value ? '更新失败' : '创建失败'));
  } finally {
    submitting.value = false;
  }
}

async function handleToggleStatus(item: SamlApplication, enabled: boolean) {
  try {
    await updateSamlApp(item.id, {
      name: item.name,
      entity_id: item.entity_id,
      acs_url: item.acs_url,
      status: enabled ? 1 : 0,
    });
    item.status = enabled ? 1 : 0;
    toast.success(enabled ? `已启用 ${item.name}` : `已停用 ${item.name}`);
  } catch (err: any) {
    toast.error(err?.message || '状态更新失败');
  }
}

async function handleDelete(item: SamlApplication) {
  const ok = await confirm.show({
    title: '删除 SAML 应用',
    content: `确定要删除「${item.name}」吗？删除后该企业应用将无法通过 Polaris 进行 SAML 2.0 单点登录。`,
    confirmText: '确认删除',
    confirmVariant: 'destructive',
  });
  if (!ok) return;
  try {
    await deleteSamlApp(item.id);
    toast.success(`已删除 ${item.name}`);
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success(`已复制${label}`);
  } catch {
    toast.error('复制失败');
  }
}

defineExpose({ openCreateModal });

onMounted(loadData);
</script>

<template>
  <div class="flex h-full flex-col gap-5 overflow-y-auto pr-1">
    <div v-if="metadata" class="rounded-xl border border-border bg-muted/30 p-4 space-y-2.5 text-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <ShieldCheck class="h-4 w-4 text-primary" />
          <span class="font-medium text-foreground">Polaris IdP 元数据端点</span>
        </div>
        <div class="flex flex-wrap gap-2">
          <Button size="sm" variant="outline" class="h-8 text-xs" @click="copyText(metadata.sso_url, 'SSO URL')">
            <Copy class="mr-1 h-3.5 w-3.5" />
            复制 SSO URL
          </Button>
          <Button size="sm" variant="outline" class="h-8 text-xs" @click="copyText(metadata.metadata_xml, 'IdP Metadata XML')">
            <Copy class="mr-1 h-3.5 w-3.5" />
            复制 Metadata XML
          </Button>
          <Button size="sm" variant="outline" class="h-8 text-xs" @click="copyText(metadata.certificate_pem, 'X.509 证书')">
            <Copy class="mr-1 h-3.5 w-3.5" />
            复制 X.509 证书
          </Button>
        </div>
      </div>
      <div class="grid gap-1 font-mono text-muted-foreground">
        <div class="truncate">EntityID: {{ metadata.entity_id }}</div>
        <div class="truncate">SSO URL: {{ metadata.sso_url }}</div>
      </div>
    </div>

    <div v-if="loading" class="space-y-3">
      <Skeleton v-for="i in 3" :key="i" class="h-24 w-full rounded-xl" />
    </div>

    <div v-else-if="filteredItems.length > 0" class="space-y-2.5">
      <div
        v-for="item in filteredItems"
        :key="item.id"
        class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-border bg-card px-4 py-3.5 transition-colors hover:border-border/80"
      >
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium text-foreground">{{ item.name }}</span>
            <Badge variant="outline">SAML 2.0</Badge>
            <Badge :variant="item.status === 1 ? 'default' : 'secondary'">
              {{ item.status === 1 ? '已启用' : '已停用' }}
            </Badge>
          </div>
          <div class="truncate font-mono text-xs text-muted-foreground">EntityID: {{ item.entity_id }}</div>
          <div class="truncate font-mono text-xs text-muted-foreground">ACS: {{ item.acs_url }}</div>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Switch
            :model-value="item.status === 1"
            @update:model-value="(v) => handleToggleStatus(item, Boolean(v))"
          />
          <Button size="sm" variant="ghost" @click="openEditModal(item)">
            <Pencil class="h-4 w-4" />
          </Button>
          <Button size="sm" variant="ghost" class="text-destructive" @click="handleDelete(item)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>

    <Empty v-else class="rounded-xl border border-dashed border-border py-12">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <ShieldCheck class="h-5 w-5" />
        </EmptyMedia>
        <EmptyTitle>{{ keyword ? '未找到匹配的 SAML 应用' : '暂未接入 SAML 2.0 应用' }}</EmptyTitle>
        <EmptyDescription>
          {{ keyword ? '尝试更换搜索关键词' : '点击右上角「新建 SAML 应用」，可将 Polaris 作为 IdP 接入 AWS、Jira、企业 OA 等标准 SP。' }}
        </EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Dialog :open="open" @update:open="open = $event">
      <DialogContent class="sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>{{ editingId ? '编辑 SAML 2.0 应用' : '新建 SAML 2.0 应用' }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4 py-2">
          <div class="rounded-lg border border-border bg-muted/30 p-3 space-y-2">
            <div class="flex items-center justify-between">
              <Label class="flex items-center gap-1.5 text-xs">
                <FileCode2 class="h-3.5 w-3.5" />
                快速导入 SP Metadata XML（可选）
              </Label>
              <Button size="sm" variant="secondary" class="h-7 text-xs" @click="parseSpMetadataXml">
                解析填充
              </Button>
            </div>
            <textarea
              v-model="spMetadataXml"
              rows="2"
              placeholder="粘贴服务提供方（SP）导出的 <EntityDescriptor> XML..."
              class="w-full rounded-md border border-input bg-background px-2.5 py-1.5 font-mono text-[11px] focus:outline-none focus:ring-1 focus:ring-ring"
            />
          </div>

          <div class="space-y-1.5">
            <Label>应用名称</Label>
            <Input v-model="form.name" placeholder="企业 Jira" />
          </div>
          <div class="space-y-1.5">
            <Label>SP EntityID</Label>
            <Input v-model="form.entity_id" placeholder="https://jira.corp.com/saml" class="font-mono text-xs" />
          </div>
          <div class="space-y-1.5">
            <Label>ACS URL</Label>
            <Input v-model="form.acs_url" placeholder="https://jira.corp.com/saml/acs" class="font-mono text-xs" />
          </div>
          <div class="space-y-1.5">
            <Label>SLO URL（可选）</Label>
            <Input v-model="form.slo_url" placeholder="https://jira.corp.com/saml/slo" class="font-mono text-xs" />
          </div>
          <div class="grid grid-cols-2 gap-4 pt-1">
            <div class="flex items-center justify-between rounded-lg border border-border px-3 py-2">
              <Label class="text-xs">签名 Assertion</Label>
              <Switch
                :model-value="form.sign_assertion"
                @update:model-value="(v) => (form.sign_assertion = Boolean(v))"
              />
            </div>
            <div class="flex items-center justify-between rounded-lg border border-border px-3 py-2">
              <Label class="text-xs">签名 Response</Label>
              <Switch
                :model-value="form.sign_response"
                @update:model-value="(v) => (form.sign_response = Boolean(v))"
              />
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="open = false">取消</Button>
          <Button :disabled="submitting" @click="handleSubmit">
            {{ editingId ? '保存修改' : '创建' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
