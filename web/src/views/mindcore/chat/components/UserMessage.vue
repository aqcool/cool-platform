<script setup lang="ts">
import type { FileUIPart, TextUIPart, UIMessage } from 'ai';
import { Copy, Pencil } from 'lucide-vue-next';
import type { AttachmentData } from '@/components/ai-elements/attachments/types';
import { Attachments, Attachment, AttachmentPreview } from '@/components/ai-elements/attachments';
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue';
import { MessageAction, MessageActions } from '@/components/ai-elements/message';
import userAvatarImg from '@/assets/avatar/avatar.jpg';

const props = defineProps<{
  message: UIMessage;
}>();

const emit = defineEmits<{
  copy: [text: string];
  edit: [message: UIMessage];
}>();

function getText(message: UIMessage): string {
  return (message.parts.filter((part) => part.type === 'text') as TextUIPart[])
    .map((part) => part.text)
    .join('');
}

function getAttachments(message: UIMessage): AttachmentData[] {
  const fileParts = message.parts.filter((part) => part.type === 'file') as (FileUIPart & {
    id?: string;
  })[];

  return fileParts.map((part, index) =>
    Object.assign({}, part, {
      id: part.id || `file-${message.id}-${index}`,
    })
  );
}
</script>

<template>
  <div class="group/umsg flex items-end justify-end gap-3">
    <MessageActions class="mb-1 self-end opacity-0 transition-opacity duration-200 group-hover/umsg:opacity-100">
      <MessageAction tooltip="复制" @click="emit('copy', getText(message))">
        <Copy class="size-4" />
      </MessageAction>
      <MessageAction tooltip="重新编辑" @click="emit('edit', message)">
        <Pencil class="size-4" />
      </MessageAction>
    </MessageActions>

    <div class="max-w-[85%]">
      <div class="rounded-2xl rounded-tr-md bg-gray-50 px-4 py-3 shadow-sm dark:bg-gray-800/50">
        <Attachments v-if="getAttachments(props.message).length > 0" variant="grid" class="mb-3">
          <Attachment
            v-for="attachment in getAttachments(props.message)"
            :key="attachment.id"
            :data="attachment"
          >
            <AttachmentPreview />
          </Attachment>
        </Attachments>
        <div class="leading-relaxed">
          <MessageResponse v-if="getText(props.message)" :content="getText(props.message)" />
        </div>
      </div>
    </div>

    <div class="size-9 shrink-0 overflow-hidden rounded-full ring-2 ring-gray-100 dark:ring-gray-800">
      <img :src="userAvatarImg" alt="User" class="size-full object-cover" />
    </div>
  </div>
</template>
