<script setup lang="ts">
import { ref } from 'vue';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';

interface LogEntry {
  id: number;
  timestamp: string;
  level: 'INFO' | 'WARN' | 'ERROR' | 'DEBUG';
  message: string;
  source: string;
}

const selectedLevel = ref<string>('ALL');
const searchQuery = ref('');

const logs: LogEntry[] = [
  {
    id: 1,
    timestamp: '2026-05-08 09:25:30',
    level: 'INFO',
    message: '用户 admin 登录成功',
    source: 'auth-service',
  },
  {
    id: 2,
    timestamp: '2026-05-08 09:25:28',
    level: 'WARN',
    message: 'API 请求响应时间过长: /api/v1/chat/completions (2.3s)',
    source: 'api-gateway',
  },
  {
    id: 3,
    timestamp: '2026-05-08 09:25:25',
    level: 'ERROR',
    message: '数据库连接池已满，等待释放连接',
    source: 'db-pool',
  },
  {
    id: 4,
    timestamp: '2026-05-08 09:25:20',
    level: 'INFO',
    message: '工作流执行完成: workflow-12345',
    source: 'workflow-engine',
  },
  {
    id: 5,
    timestamp: '2026-05-08 09:25:15',
    level: 'DEBUG',
    message: '缓存命中: user:session:abc123',
    source: 'cache-service',
  },
  {
    id: 6,
    timestamp: '2026-05-08 09:25:10',
    level: 'INFO',
    message: '知识库检索完成: kb-001, 耗时 890ms',
    source: 'knowledge-service',
  },
  {
    id: 7,
    timestamp: '2026-05-08 09:25:05',
    level: 'WARN',
    message: '内存使用率超过 80%',
    source: 'system-monitor',
  },
  {
    id: 8,
    timestamp: '2026-05-08 09:25:00',
    level: 'INFO',
    message: '定时任务执行: 清理过期会话',
    source: 'scheduler',
  },
];

const levels = ['ALL', 'INFO', 'WARN', 'ERROR', 'DEBUG'];

function getLevelVariant(
  level: LogEntry['level']
): 'default' | 'secondary' | 'destructive' | 'outline' {
  const variants = {
    INFO: 'default' as const,
    WARN: 'outline' as const,
    ERROR: 'destructive' as const,
    DEBUG: 'secondary' as const,
  };
  return variants[level];
}

const filteredLogs = computed(() => {
  let result = logs;
  if (selectedLevel.value !== 'ALL') {
    result = result.filter((log) => log.level === selectedLevel.value);
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase();
    result = result.filter(
      (log) => log.message.toLowerCase().includes(query) || log.source.toLowerCase().includes(query)
    );
  }
  return result;
});
</script>

<template>
  <div class="flex flex-col gap-4 h-full">
    <!-- 筛选器 -->
    <Card>
      <CardContent class="py-4">
        <div class="flex items-center gap-4">
          <div class="flex items-center gap-2">
            <span class="text-sm text-muted-foreground">日志级别:</span>
            <div class="flex gap-1">
              <Button
                v-for="level in levels"
                :key="level"
                :variant="selectedLevel === level ? 'default' : 'outline'"
                size="sm"
                @click="selectedLevel = level"
              >
                {{ level }}
              </Button>
            </div>
          </div>
          <div class="flex-1">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="搜索日志内容或来源..."
              class="w-full px-3 py-1.5 text-sm border rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
            />
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 日志列表 -->
    <Card class="flex-1 min-h-0">
      <CardHeader>
        <div class="flex items-center justify-between">
          <CardTitle>实时日志</CardTitle>
          <Badge variant="secondary">{{ filteredLogs.length }} 条记录</Badge>
        </div>
      </CardHeader>
      <CardContent class="h-[calc(100%-80px)] overflow-auto">
        <div class="space-y-2 font-mono text-sm">
          <div
            v-for="log in filteredLogs"
            :key="log.id"
            class="flex items-start gap-3 p-2 rounded hover:bg-muted/50"
          >
            <span class="text-muted-foreground whitespace-nowrap">{{ log.timestamp }}</span>
            <Badge :variant="getLevelVariant(log.level)" class="shrink-0">
              {{ log.level }}
            </Badge>
            <span class="text-muted-foreground whitespace-nowrap">[{{ log.source }}]</span>
            <span class="flex-1">{{ log.message }}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
