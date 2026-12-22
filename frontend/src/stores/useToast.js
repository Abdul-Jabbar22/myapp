// Global toast notifications (singleton state shared by every module).
import { ref } from 'vue';

const toast = ref('');
let timer = null;

export function useToast() {
  function notify(message) {
    toast.value = message;
    clearTimeout(timer);
    timer = setTimeout(() => (toast.value = ''), 3200);
  }
  return { toast, notify };
}
