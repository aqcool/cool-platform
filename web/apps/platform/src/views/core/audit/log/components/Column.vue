<template>
  <div class="box">
    <template v-if="column === 'visitor'">
      <div class="flex flex-col">
        <div class="mb-1 flex flex-row">
          <div class="text">
            {{ state?.actorName || '系统' }}
          </div>
        </div>
        <div class="flex flex-row">
          <div>来源 IP：</div>
          <div class="text">{{ state?.ip || '—' }}</div>
        </div>
      </div>
    </template>

    <template v-if="column === 'request'">
      <div class="flex flex-col">
        <div class="flex flex-row items-center gap-1.5">
          <Button variant="outline" size="sm">
            {{ getOperationLabel(state?.operationType || '') }}
          </Button>
          <div class="text">{{ state?.summary || state?.eventType || '—' }}</div>
        </div>
        <div v-if="state?.eventType" class="text-xs text-muted-foreground">
          {{ state.eventType }}
        </div>
      </div>
    </template>

    <template v-if="column === 'response'">
      <div class="flex flex-col">
        <div class="mb-1 flex flex-row">
          <Button :variant="state?.outcome === 'failed' ? 'destructive' : 'outline'" size="sm">
            {{ getOutcomeLabel(state?.outcome || 'success') }}
          </Button>
        </div>
        <div class="text-xs text-muted-foreground">
          发生时间：{{ state?.createdAt || '—' }}
        </div>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { Button } from '@cool/ui/components/ui/button';
import { getOperationLabel, getOutcomeLabel } from '../model';
import { basicProps } from './props';

defineProps(basicProps);
</script>

<style lang="less" scoped>
.text {
  display: inline;
}
</style>
