<script setup lang="ts">
import { computed, reactive, shallowRef } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import { Archive, Boxes, Database, Rows3, TableProperties } from "lucide-vue-next";
import {
  Dialog,
  DialogFooter,
  DialogHeader,
  DialogScrollContent,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import { Button } from "@cool/ui/components/ui/button";
import LoadingButton from "@cool/ui/components/ui/button/LoadingButton.vue";
import { Field, FieldError, FieldGroup, FieldLabel } from "@cool/ui/components/ui/field";
import { Input } from "@cool/ui/components/ui/input";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Textarea } from "@cool/ui/components/ui/textarea";
import {
  CreateDatabase,
  GetDatabase,
  UpdateDatabase,
  type CreateDatabaseRequest,
} from "@cool/api/mindcore/v1/database";
import { useMindcoreRequest } from "@/views/mindcore/shared/composables";

const emit = defineEmits<{ reloadTable: [] }>();
const router = useRouter();

const showModal = shallowRef(false);
const editDatabaseId = shallowRef<string | null>(null);
const formBtnLoading = shallowRef(false);

const {
  loading,
  data: databaseData,
  send: fetchDatabase,
} = useMindcoreRequest(() => GetDatabase(editDatabaseId.value!), { immediate: false });

interface FormState {
  id?: string;
  name: string;
  table_desc: string;
  icon_uri: string;
}

const formValue = reactive<FormState>({
  name: "",
  table_desc: "",
  icon_uri: "database",
});

const errors = reactive<Record<string, string>>({});
const title = computed(() => (formValue.id ? "编辑数据资产" : "新建数据资产"));
const nameCount = computed(() => formValue.name.length);
const descCount = computed(() => formValue.table_desc.length);

const iconOptions = [
  { value: "database", label: "数据库", icon: Database },
  { value: "table", label: "数据表", icon: TableProperties },
  { value: "rows", label: "记录集", icon: Rows3 },
  { value: "boxes", label: "数据集", icon: Boxes },
  { value: "archive", label: "归档", icon: Archive },
] as const;

function resetForm() {
  formValue.id = undefined;
  formValue.name = "";
  formValue.table_desc = "";
  formValue.icon_uri = "database";
  Object.keys(errors).forEach((key) => delete errors[key]);
}

function validateForm() {
  Object.keys(errors).forEach((key) => delete errors[key]);
  if (!formValue.name.trim()) {
    errors.name = "请输入名称";
  } else if (formValue.name.length > 50) {
    errors.name = "名称不能超过 50 个字符";
  }
  if (formValue.table_desc.length > 100) {
    errors.table_desc = "描述不能超过 100 个字符";
  }
  return Object.keys(errors).length === 0;
}

function buildPayload(): CreateDatabaseRequest {
  return {
    name: formValue.name.trim(),
    type: "table",
    table_desc: formValue.table_desc.trim(),
    icon_uri: formValue.icon_uri,
  };
}

async function confirmForm() {
  if (!validateForm()) return;
  formBtnLoading.value = true;
  try {
    if (formValue.id) {
      await UpdateDatabase(formValue.id, buildPayload());
      toast.success("基础信息已更新");
      closeForm();
      emit("reloadTable");
      return;
    }

    const result = await CreateDatabase(buildPayload());
    toast.success("数据资产已创建");
    closeForm();
    emit("reloadTable");
    if (result?.id) {
      await router.push({
        path: "/mindcore/library/database",
        query: { id: String(result.id), tab: "structure" },
      });
    }
  } catch (error: any) {
    toast.error(error?.message || "保存失败");
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  resetForm();
}

function handleModalOpenChange(open: boolean) {
  if (!open) closeForm();
}

async function openModal(state?: { id?: string; refId?: string; ref_id?: string } | null) {
  resetForm();
  showModal.value = true;
  const databaseId = state?.refId || state?.ref_id || state?.id;
  if (!databaseId) return;

  editDatabaseId.value = databaseId;
  try {
    await fetchDatabase();
    const result = databaseData.value;
    if (!result) throw new Error("加载失败");
    formValue.id = result.id;
    formValue.name = result.name;
    formValue.table_desc = result.table_desc || "";
    formValue.icon_uri = result.icon_uri || "database";
  } catch (error: any) {
    toast.error(error?.message || "加载数据资产失败");
    closeForm();
  }
}

defineExpose({ openModal });
</script>

<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent
      class="!w-[560px] !max-w-[calc(100vw-32px)] gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)]"
      @interact-outside.prevent
      @pointer-down-outside.prevent
    >
      <DialogHeader class="border-b border-[var(--hairline)] px-6 py-4 pr-12 text-left">
        <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">{{ title }}</DialogTitle>
      </DialogHeader>

      <div v-if="loading" class="flex min-h-64 items-center justify-center px-6 py-8">
        <Spinner class="size-5" />
      </div>

      <form v-else class="flex flex-col" @submit.prevent="confirmForm">
        <div class="px-6 py-5">
          <FieldGroup class="gap-5">
            <Field :data-invalid="!!errors.name" class="gap-2">
              <FieldLabel for="database-name" class="text-xs font-medium text-foreground">名称</FieldLabel>
              <div class="relative">
                <Input
                  id="database-name"
                  v-model="formValue.name"
                  maxlength="50"
                  class="h-9 rounded-xl border-[var(--hairline)] bg-canvas/55 pr-14 shadow-none focus-visible:bg-surface"
                  placeholder="输入名称"
                  :aria-invalid="!!errors.name"
                />
                <span
                  class="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-xs text-muted-foreground"
                >
                  {{ nameCount }}/50
                </span>
              </div>
              <FieldError v-if="errors.name">{{ errors.name }}</FieldError>
            </Field>

            <Field class="gap-2">
              <FieldLabel class="text-xs font-medium text-foreground">图标</FieldLabel>
              <div class="grid grid-cols-5 gap-2">
                <button
                  v-for="option in iconOptions"
                  :key="option.value"
                  type="button"
                  class="flex h-14 items-center justify-center rounded-xl border text-muted-foreground transition-colors"
                  :class="
                    formValue.icon_uri === option.value
                      ? 'border-pill-active-icon/50 bg-accent-soft text-pill-active-icon'
                      : 'border-[var(--hairline)] bg-canvas/45 hover:bg-surface-hover hover:text-foreground'
                  "
                  :aria-label="option.label"
                  :aria-pressed="formValue.icon_uri === option.value"
                  @click="formValue.icon_uri = option.value"
                >
                  <component :is="option.icon" class="size-5" />
                </button>
              </div>
            </Field>

            <Field :data-invalid="!!errors.table_desc" class="gap-2">
              <FieldLabel for="database-description" class="text-xs font-medium text-foreground">描述</FieldLabel>
              <div class="relative">
                <Textarea
                  id="database-description"
                  v-model="formValue.table_desc"
                  maxlength="100"
                  rows="4"
                  class="min-h-24 resize-none rounded-xl border-[var(--hairline)] bg-canvas/55 pb-7 shadow-none focus-visible:bg-surface"
                  placeholder="描述数据用途"
                  :aria-invalid="!!errors.table_desc"
                />
                <span
                  class="pointer-events-none absolute right-3 bottom-2 text-xs text-muted-foreground"
                >
                  {{ descCount }}/100
                </span>
              </div>
              <FieldError v-if="errors.table_desc">{{ errors.table_desc }}</FieldError>
            </Field>
          </FieldGroup>
        </div>

        <DialogFooter class="gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-4">
          <Button
            type="button"
            variant="outline"
            class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
            @click="closeForm"
          >
            取消
          </Button>
          <LoadingButton type="submit" :loading="formBtnLoading" class="h-9 rounded-xl shadow-sm">
            保存
          </LoadingButton>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
