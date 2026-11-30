/**
 * Filter composable for list filtering
 */
import { ref, reactive } from 'vue';

export interface FilterParams {
  name?: string;
  type?: string;
  status?: string;
}

export function useFilter<T extends FilterParams>(initialFilters?: Partial<T>) {
  const filters = reactive<T>((initialFilters || {}) as T);

  const hasActiveFilters = ref(false);

  function updateFilter<K extends keyof T>(key: K, value: T[K]) {
    (filters as Record<string, unknown>)[key as string] = value;
    checkActiveFilters();
  }

  function checkActiveFilters() {
    hasActiveFilters.value = Object.values(filters).some(
      (v) => v !== undefined && v !== '' && v !== null
    );
  }

  function clearFilters() {
    Object.keys(filters).forEach((key) => {
      (filters as Record<string, unknown>)[key] = undefined;
    });
    hasActiveFilters.value = false;
  }

  function getFilterString(): string {
    const conditions: string[] = [];

    if (filters.name) {
      conditions.push(`name~"${filters.name}"`);
    }
    if (filters.type) {
      conditions.push(`type="${filters.type}"`);
    }
    if (filters.status) {
      conditions.push(`status=${filters.status}`);
    }

    return conditions.join(' AND ');
  }

  checkActiveFilters();

  return {
    filters,
    hasActiveFilters,
    updateFilter,
    clearFilters,
    getFilterString,
  };
}
