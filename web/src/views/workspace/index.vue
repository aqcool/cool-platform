<script setup lang="ts">
import { onMounted } from "vue";
import { useRouter } from "vue-router";
import { ListAgents } from "@/api/mindcore/v1/agent";
import { Spinner } from "@/components/ui/spinner";

const router = useRouter();

onMounted(async () => {
  try {
    const response = await ListAgents({
      page: 1,
      page_size: 1,
      status: 1,
      published_only: true,
      default_only: true,
    });
    const target = response.items?.[0];
    if (target?.id) {
      await router.replace({
        name: "WorkspaceAgentChat",
        params: { agentId: String(target.id) },
      });
      return;
    }
  } catch {
    // 应用中心会显示实际的加载结果和错误反馈。
  }
  await router.replace({ name: "WorkspaceApps" });
});
</script>

<template>
  <div class="flex h-full items-center justify-center">
    <Spinner class="size-6" />
  </div>
</template>
