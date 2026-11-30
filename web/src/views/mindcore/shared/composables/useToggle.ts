/**
 * Toggle composable for boolean state
 */
import { ref, computed } from 'vue';

export function useToggle(initialValue = false) {
  const value = ref(initialValue);

  const isActive = computed(() => value.value);

  function toggle() {
    value.value = !value.value;
  }

  function setValue(newValue: boolean) {
    value.value = newValue;
  }

  function on() {
    value.value = true;
  }

  function off() {
    value.value = false;
  }

  return {
    value,
    isActive,
    toggle,
    setValue,
    on,
    off,
  };
}
