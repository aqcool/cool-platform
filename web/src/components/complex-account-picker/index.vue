<template>
  <div class="flex">
    <Select
      v-bind="$props"
      :style="{ width: '68%' }"
      v-model="memberId"
      :options="memberOption"
      @update:model-value="handleChangeMemberId"
    />
    <Select
      :style="{ width: '32%', 'min-width': '90px' }"
      :options="selectOptions"
      v-model="optVal"
      @update:model-value="handleUpdateOptions"
    />
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref, watch } from 'vue';
// TODO: 后端未实现member服务
// import { GetMemberOption } from '@/api/core/v1/member';
import { useUserStore } from '@/store/modules/user';
import { Select } from '@/components/ui/select';
import { basicProps } from './props';

const props = defineProps({
  ...basicProps,
});
const emit = defineEmits(['update:value']);
const userStore = useUserStore();
const memberId = ref(null);
const optVal = ref('-1');
const memberOption = ref([]);
const selectOptions = [
  {
    label: '查全部',
    value: '-1',
  },
  {
    label: '查本人',
    value: '1',
  },
  {
    label: '查下级',
    value: '2',
  },
];

function handleChangeMemberId(v: string) {
  memberId.value = v;
  handleUpdateValue();
}

function handleUpdateOptions(value: string) {
  optVal.value = value;
  handleUpdateValue();
}

function handleUpdateValue() {
  if (memberId.value) {
    emit('update:value', [memberId.value, optVal.value]);
  } else {
    emit('update:value', null);
  }
}

function resetFields() {
  memberId.value = null;
  optVal.value = '-1';
}

watch(
  () => props.value,
  (v) => {
    if (!v) {
      resetFields();
    }
  },
  { deep: true }
);

onMounted(() => {
  // TODO: GetMemberOption已删除
  // GetMemberOption().then((res) => {
  //   if (res) {
  //     memberOption.value = res;
  //   }
  // });
});
</script>

<style scoped lang="less"></style>
