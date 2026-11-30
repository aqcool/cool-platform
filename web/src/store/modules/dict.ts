import { computed, ComputedRef } from 'vue';
import { defineStore } from 'pinia';
import { createStorage, storage } from '@/utils/storage';
import { CURRENT_DICT } from '@/store/mutation-types';
import { listDictDataByType, type DictData } from '@/api/core/v1/dict';
import { localDict } from '@/enums/localDictEnum';

// 本地 SelectOption 类型定义，替代 naive-ui 的 SelectMixedOption
interface SelectOption {
  label: string;
  value: string | number;
  disabled?: boolean;
}

const Storage = createStorage({ storage: localStorage });

// 默认字典类型，通过后台字典管理添加的
export type DefaultDictType = 'sys_normal_disable' | 'sys_switch' | 'sys_user_sex';

// 枚举字典类型
export type EnumsDictType = 'creditType' | 'creditGroup';

// 方法字典类型
export type FuncDictType = 'testCategoryOption';

// 可以把常用的字典类型加入进来，这样会有IDE提示
export type DictType = DefaultDictType | EnumsDictType | FuncDictType | string;

export type DictListClass = 'default' | 'error' | 'primary' | 'info' | 'success' | 'warning';

export interface Option {
  label: string;
  value: string | number;
  key: string | number;
  listClass: DictListClass;
  extra: any;
}

export class DictOptions {
  [name: DictType]: Option[];
}

export type IDictState = {
  options: DictOptions;
};

export const useDictStore = defineStore('app-dict', {
  state: (): IDictState => ({
    options: Storage.get(CURRENT_DICT, new DictOptions()),
  }),
  getters: {},
  actions: {
    // 加载字典数据选项
    async loadOptions(types: DictType[]) {
      const promises = types.map((type) => listDictDataByType(type));
      const results = await Promise.all(promises);

      results.forEach((res, index) => {
        const type = types[index];
        if (res?.items) {
          // 转换 DictData 到 Option
          this.options[type] = res.items.map((item: DictData) => ({
            label: item.label,
            value: item.value,
            key: item.value,
            listClass: (item.list_class as DictListClass) || 'default',
            extra: null,
          }));
        }
      });

      storage.set(CURRENT_DICT, this.options);
    },

    // 清除本地字典缓存
    clearCache() {
      this.options = new DictOptions();
      storage.remove(CURRENT_DICT);
    },

    // 设置指定类型的字典选项
    setOption(type: DictType, opts: Option[]) {
      this.options[type] = opts;
      storage.set(CURRENT_DICT, this.options);
    },

    // 获取指定类型的字典选项
    getOption(type: DictType): ComputedRef<SelectOption[]> {
      return computed(() => {
        const opts = this.checkOptionValue(type) ?? [];
        return opts as unknown as SelectOption[];
      });
    },

    // 获取指定类型的字典选项
    getOptionUnRef(type: DictType): any[] {
      return this.checkOptionValue(type) ?? [];
    },

    // 是否存在选项，不存在返回null，存在就返回选项
    checkOptionValue(type: DictType): null | Option[] {
      // 本地字典
      const local = localDict[type] ?? [];
      if (local && local.length > 0) {
        return local;
      }
      const opts = this.options[type] ?? [];
      if (!opts || opts?.length === 0) {
        return null;
      }
      return opts;
    },

    // 获取选项名称
    getLabel(type: DictType, value: any) {
      if (value === null || value === undefined) {
        return ``;
      }
      const opts = this.checkOptionValue(type);
      if (!opts) {
        return ``;
      }
      for (const item of opts) {
        if (item.value.toString() === value.toString()) {
          return item.label;
        }
      }
      return ``;
    },

    // 获取选项标签类型
    getType(type: DictType, value: any): DictListClass {
      if (value === null || value === undefined) {
        return `default`;
      }
      const opts = this.checkOptionValue(type);
      if (!opts) {
        return `default`;
      }
      for (const item of opts) {
        if (item.value.toString() === value.toString()) {
          return item.listClass;
        }
      }
      return `default`;
    },

    // 获取选项额外的数据配置
    getExtra(type: DictType, value: any): any {
      if (value === null || value === undefined) {
        return null;
      }
      const opts = this.checkOptionValue(type);
      if (!opts) {
        return null;
      }
      for (const item of opts) {
        if (item.value.toString() === value.toString()) {
          return item?.extra;
        }
      }
      return null;
    },

    // 是否存在指定选项值
    hasValue(type: DictType, value: any): boolean {
      if (value === null || value === undefined) {
        return false;
      }
      const opts = this.checkOptionValue(type);
      if (!opts) {
        return false;
      }
      for (const item of opts) {
        if (item.value.toString() === value.toString()) {
          return true;
        }
      }
      return false;
    },

    // 获取指定类型的可选项数量
    getOptionLength(type: DictType): number {
      const opts = this.checkOptionValue(type);
      if (!opts) {
        return 0;
      }
      return opts?.length;
    },

    // 生成单个选项
    genOption(key: any, label: string, type = 'default', extra: any = null): Option {
      return <Option>{
        label: label,
        value: key,
        key: key,
        listClass: type,
        extra: extra,
      };
    },
  },
});

// Need to be used outside the setup
export function useDictStoreWidthOut() {
  return useDictStore();
}
