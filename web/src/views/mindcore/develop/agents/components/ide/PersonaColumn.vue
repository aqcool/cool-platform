<script setup lang="ts">
import PersonaPromptBlock from './persona/PersonaPromptBlock.vue';

const props = defineProps<{
  form: {
    name: string;
    system_prompt: string;
  };
}>();

const emit = defineEmits<{
  'update:form': [value: { name: string; system_prompt: string }];
}>();
</script>

<template>
  <div class="flex min-h-0 flex-col">
    <PersonaPromptBlock
      :model-value="props.form.system_prompt"
      :agent-name="props.form.name"
      @update:model-value="emit('update:form', { ...props.form, system_prompt: $event })"
    />
  </div>
</template>
