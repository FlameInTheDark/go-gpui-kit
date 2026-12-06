import { createApp, computed, ref } from "./framework.js";

const count = ref(0);
const doubled = computed(() => count.value * 2);

export function mount(root) {
  root.innerHTML = `<button>Count: ${count.value}</button>`;
  const button = root.querySelector("button");
  button.addEventListener("click", () => {
    count.value += 1;
    button.textContent = `Count: ${count.value} (${doubled.value})`;
  });
}

createApp({ mount });
