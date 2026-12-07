<script setup lang="ts">
import { onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { useMindcoreSessions } from "@/composables/useMindcoreSessions";

const route = useRoute();
const router = useRouter();
const { resolveDefaultAgentId } = useMindcoreSessions();

onMounted(async () => {
  const targetId = await resolveDefaultAgentId(true);
  if (targetId) {
    await router.replace({
      name: "WorkspaceAgentChat",
      params: { agentId: targetId },
      query: route.query,
    });
    return;
  }
  await router.replace({ name: "WorkspaceApps" });
});
</script>

<template>
  <div class="flex h-full items-center justify-center">
    <Spinner class="size-6 text-muted-foreground" />
  </div>
</template>
