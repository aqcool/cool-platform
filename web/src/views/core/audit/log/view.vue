<template>
  <div class="h-full flex flex-col">
    <div v-if="loading" class="flex items-center justify-center py-12">
      <Spinner class="h-8 w-8" />
      <span class="ml-2 text-muted-foreground">请稍候...</span>
    </div>

    <template v-else>
      <!-- 日志详情卡片 -->
      <Card class="border-0 shadow-none">
        <CardHeader>
          <div class="flex items-center justify-between">
            <CardTitle class="text-lg">
              {{ data.id ? '日志详情 ID：' + data.id : '日志详情' }}
            </CardTitle>
            <Button variant="outline" @click="goBackOrToPage({ name: 'log' })">
              <ArrowLeft class="h-4 w-4 mr-2" />
              返回
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <Descriptions label-placement="left" class="py-2" :column="settingStore.isMobile ? 1 : 3">
            <DescriptionsItem label="请求方式">{{ data.method }}</DescriptionsItem>
            <DescriptionsItem label="请求地址">{{ data.url }}</DescriptionsItem>
            <DescriptionsItem label="接口名称"
              >{{ data.tags }} / {{ data.summary }}</DescriptionsItem
            >
            <DescriptionsItem label="访问IP">{{ data.ip }}</DescriptionsItem>
            <DescriptionsItem label="IP归属地">{{ data.cityLabel }}</DescriptionsItem>
            <DescriptionsItem label="链路ID">{{ data.reqId }}</DescriptionsItem>
            <DescriptionsItem label="请求耗时">{{ data.takeUpTime }} ms</DescriptionsItem>
            <DescriptionsItem label="响应时间">{{
              data.timestamp > 0 ? timestampToTime(data.timestamp) : '--'
            }}</DescriptionsItem>
            <DescriptionsItem label="访问时间">{{ data.createdAt }}</DescriptionsItem>
          </Descriptions>
        </CardContent>
      </Card>

      <!-- 访问代理卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">访问代理</CardTitle>
        </CardHeader>
        <CardContent>
          <p class="text-sm text-muted-foreground">{{ data.userAgent }}</p>
        </CardContent>
      </Card>

      <!-- 报错信息卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">报错信息</CardTitle>
        </CardHeader>
        <CardContent>
          <Descriptions label-placement="left" class="py-2">
            <DescriptionsItem label="错误状态码">{{ data.errorCode }}</DescriptionsItem>
            <DescriptionsItem label="错误提示">
              <Badge variant="destructive">{{ data.errorMsg }}</Badge>
            </DescriptionsItem>
          </Descriptions>
        </CardContent>
      </Card>

      <!-- 堆栈打印卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">堆栈打印</CardTitle>
        </CardHeader>
        <CardContent>
          <JsonViewer
            :value="data.errorData"
            :expand-depth="5"
            copyable
            boxed
            sort
            class="json-width"
          />
        </CardContent>
      </Card>

      <!-- Header请求头卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">Header请求头</CardTitle>
        </CardHeader>
        <CardContent>
          <JsonViewer
            :value="data.headerData"
            :expand-depth="5"
            copyable
            boxed
            sort
            class="json-width"
          />
        </CardContent>
      </Card>

      <!-- GET参数卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">GET参数</CardTitle>
        </CardHeader>
        <CardContent>
          <JsonViewer
            :value="data.getData"
            :expand-depth="5"
            copyable
            boxed
            sort
            class="json-width"
          />
        </CardContent>
      </Card>

      <!-- POST参数卡片 -->
      <Card class="mt-4 border-0 shadow-none">
        <CardHeader>
          <CardTitle class="text-base">POST参数</CardTitle>
        </CardHeader>
        <CardContent>
          <JsonViewer
            :value="data.postData"
            :expand-depth="5"
            copyable
            boxed
            sort
            class="json-width"
          />
        </CardContent>
      </Card>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { JsonViewer } from 'vue3-json-viewer';
import 'vue3-json-viewer/dist/vue3-json-viewer.css';
import { useRouter } from 'vue-router';
import { View } from '@/api/core/v1/log';
import { timestampToTime } from '@/utils/date';
import { ArrowLeft } from 'lucide-vue-next';
import { goBackOrToPage } from '@/utils/urlUtils';
import { State } from './model';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Descriptions, DescriptionsItem } from '@/components/ui/descriptions';
import { Spinner } from '@/components/ui/spinner';

const router = useRouter();
const settingStore = useProjectSettingStore();
const params = router.currentRoute.value.params;
const loading = ref(false);
const data = ref<State>(new State());

const getInfo = () => {
  loading.value = true;
  View({ id: String(params.id) })
    .then((res) => {
      data.value = res as unknown as State;
    })
    .finally(() => {
      loading.value = false;
    });
};

onMounted(() => {
  if (!params.id) {
    toast.error('日志ID不正确，请检查！');
    return;
  }
  getInfo();
});
</script>

<style lang="less" scoped>
.json-width {
  width: 100%;
  min-width: 3.125rem;
}
</style>
