<script setup lang="ts">
import {
  Attachment,
  AttachmentInfo,
  AttachmentPreview,
  AttachmentRemove,
  Attachments,
} from "@/components/ai-elements/attachments";
import { PromptInputHeader, usePromptInput } from "@/components/ai-elements/prompt-input";

const { files, removeFile } = usePromptInput();
</script>

<template>
  <PromptInputHeader v-if="files.length">
    <Attachments variant="inline">
      <Attachment v-for="file in files" :key="file.id" :data="file" @remove="removeFile(file.id)">
        <AttachmentPreview />
        <AttachmentInfo />
        <AttachmentRemove label="移除附件" />
      </Attachment>
    </Attachments>
  </PromptInputHeader>
</template>
