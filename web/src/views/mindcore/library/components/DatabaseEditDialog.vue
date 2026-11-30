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
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import LoadingButton from "@/components/ui/button/LoadingButton.vue";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import {
  CreateDatabase,
  GetDatabase,
  UpdateDatabase,
  type CreateDatabaseRequest,
} from "@/api/mindcore/v1/database";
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
      class="!w-[560px] !max-w-[calc(100vw-32px)] gap-0 border-border bg-background p-0 shadow-xl"
      @interact-outside.prevent
      @pointer-down-outside.prevent
    >
      <DialogHeader class="px-6 pt-5 pb-4 pr-12 text-left">
        <DialogTitle class="text-xl font-semibold tracking-tight">{{ title }}</DialogTitle>
      </DialogHeader>

      <div v-if="loading" class="flex min-h-64 items-center justify-center">
        <Spinner class="size-5" />
      </div>

      <form v-else class="px-6 pb-5" @submit.prevent="confirmForm">
        <FieldGroup class="gap-5">
          <Field :data-invalid="!!errors.name" class="gap-2">
            <FieldLabel for="database-name">名称</FieldLabel>
            <div class="relative">
              <Input
                id="database-name"
                v-model="formValue.name"
                maxlength="50"
                class="pr-14"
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
            <FieldLabel>图标</FieldLabel>
            <div class="grid grid-cols-5 gap-2">
              <button
                v-for="option in iconOptions"
                :key="option.value"
                type="button"
                class="flex h-14 items-center justify-center rounded-lg border text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                :class="
                  formValue.icon_uri === option.value
                    ? 'border-primary bg-primary/5 text-primary ring-1 ring-primary'
                    : 'border-border bg-background'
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
            <FieldLabel for="database-description">描述</FieldLabel>
            <div class="relative">
              <Textarea
                id="database-description"
                v-model="formValue.table_desc"
                maxlength="100"
                rows="4"
                class="min-h-24 resize-none pb-7"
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

        <DialogFooter class="mt-6 gap-2">
          <Button type="button" variant="outline" @click="closeForm">取消</Button>
          <LoadingButton type="submit" :loading="formBtnLoading">保存</LoadingButton>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
