<script setup lang="ts" generic="TData, TValue">
import type {
  ColumnDef,
  ColumnFiltersState,
  SortingState,
  VisibilityState,
} from '@tanstack/vue-table';
import {
  FlexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useVueTable,
} from '@tanstack/vue-table';
import { valueUpdater } from '@cool/ui/lib/utils';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableEmpty,
} from '@cool/ui/components/ui/table';
import { Button } from '@cool/ui/components/ui/button';
import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-vue-next';
import { ref } from 'vue';

interface DataTableProps {
  columns: ColumnDef<TData, TValue>[];
  data: TData[];
  loading?: boolean;
  pageCount?: number;
  pageIndex?: number;
  pageSize?: number;
  showPagination?: boolean;
  enableSorting?: boolean;
}

const props = withDefaults(defineProps<DataTableProps>(), {
  loading: false,
  pageCount: 1,
  pageIndex: 0,
  pageSize: 10,
  showPagination: true,
  enableSorting: true,
});

const emit = defineEmits<{
  (e: 'update:pageIndex', value: number): void;
  (e: 'update:pageSize', value: number): void;
}>();

const sorting = ref<SortingState>([]);
const columnFilters = ref<ColumnFiltersState>([]);
const columnVisibility = ref<VisibilityState>({});
const rowSelection = ref({});

const table = useVueTable({
  get data() {
    return props.data;
  },
  get columns() {
    return props.columns;
  },
  getCoreRowModel: getCoreRowModel(),
  getFilteredRowModel: getFilteredRowModel(),
  getPaginationRowModel: getPaginationRowModel(),
  getSortedRowModel: getSortedRowModel(),
  onSortingChange: (updaterOrValue) => valueUpdater(updaterOrValue, sorting),
  onColumnFiltersChange: (updaterOrValue) => valueUpdater(updaterOrValue, columnFilters),
  onColumnVisibilityChange: (updaterOrValue) => valueUpdater(updaterOrValue, columnVisibility),
  onRowSelectionChange: (updaterOrValue) => valueUpdater(updaterOrValue, rowSelection),
  manualPagination: true,
  get pageCount() {
    return props.pageCount;
  },
  state: {
    get sorting() {
      return sorting.value;
    },
    get columnFilters() {
      return columnFilters.value;
    },
    get columnVisibility() {
      return columnVisibility.value;
    },
    get rowSelection() {
      return rowSelection.value;
    },
    get pagination() {
      return {
        pageIndex: props.pageIndex,
        pageSize: props.pageSize,
      };
    },
  },
});

function previousPage() {
  if (props.pageIndex > 0) {
    emit('update:pageIndex', props.pageIndex - 1);
  }
}

function nextPage() {
  if (props.pageIndex < props.pageCount - 1) {
    emit('update:pageIndex', props.pageIndex + 1);
  }
}

function firstPage() {
  emit('update:pageIndex', 0);
}

function lastPage() {
  emit('update:pageIndex', props.pageCount - 1);
}
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-col">
    <!-- 表格区域 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <Table>
        <TableHeader class="sticky top-0 z-10 bg-surface">
          <TableRow v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id" class="hover:bg-transparent">
            <TableHead v-for="header in headerGroup.headers" :key="header.id">
              <slot v-if="!header.isPlaceholder" :name="`header-${header.id}`" :header="header">
                <FlexRender :render="header.column.columnDef.header" :props="header.getContext()" />
              </slot>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading">
            <TableRow>
              <TableCell :colspan="columns.length" class="h-24 text-center">
                <div class="flex items-center justify-center">
                  <svg
                    class="animate-spin h-5 w-5 text-primary"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                  >
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    />
                    <path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    />
                  </svg>
                  <span class="ml-2">加载中...</span>
                </div>
              </TableCell>
            </TableRow>
          </template>
          <template v-else-if="table.getRowModel().rows?.length">
            <TableRow
              v-for="row in table.getRowModel().rows"
              :key="row.id"
              :data-state="row.getIsSelected() ? 'selected' : undefined"
            >
              <TableCell v-for="cell in row.getVisibleCells()" :key="cell.id">
                <slot :name="`cell-${cell.column.id}`" :cell="cell" :row="row">
                  <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
                </slot>
              </TableCell>
            </TableRow>
          </template>
          <template v-else>
            <TableEmpty :colspan="columns.length" />
          </template>
        </TableBody>
      </Table>
    </div>

    <!-- 分页区域 -->
    <div v-if="showPagination" class="flex shrink-0 items-center justify-between border-t border-[var(--hairline)] bg-surface px-4 py-2.5">
      <div class="text-sm text-muted-foreground">共 {{ pageCount }} 页</div>
      <div class="flex items-center space-x-2">
        <Button variant="outline" size="sm" @click="firstPage" :disabled="pageIndex === 0">
          <ChevronsLeft class="h-4 w-4" />
        </Button>
        <Button variant="outline" size="sm" @click="previousPage" :disabled="pageIndex === 0">
          <ChevronLeft class="h-4 w-4" />
        </Button>
        <span class="text-sm"> 第 {{ pageIndex + 1 }} 页 </span>
        <Button
          variant="outline"
          size="sm"
          @click="nextPage"
          :disabled="pageIndex >= pageCount - 1"
        >
          <ChevronRight class="h-4 w-4" />
        </Button>
        <Button
          variant="outline"
          size="sm"
          @click="lastPage"
          :disabled="pageIndex >= pageCount - 1"
        >
          <ChevronsRight class="h-4 w-4" />
        </Button>
      </div>
    </div>
  </div>
</template>
