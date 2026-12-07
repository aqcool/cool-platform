<script setup lang="ts">
import { CardContent } from '@cool/ui/components/ui/card'
import { CollapsibleContent } from '@cool/ui/components/ui/collapsible'
</script>

<template>
  <CollapsibleContent as-child>
    <CardContent data-slot="plan-content">
      <slot />
    </CardContent>
  </CollapsibleContent>
</template>
