import { NagareUIBindings } from "@nagare-app/ui";
import { invoke } from "@tauri-apps/api/core";
import { open } from "@tauri-apps/plugin-dialog";

window.__nagareUIBindings = {
  environment: "desktop",
  async pickFile(options) {
    const selected = await open({
      title: options?.title,
      multiple: false,
      filters: options?.filters,
    });
    return typeof selected === "string" ? selected : null;
  },
  async openLogsDir() {
    return await invoke<string>("open_logs_dir");
  },
  kv: {
    async set(name, value) {
      await invoke("kv_set", { name, value });
    },
    async get(name) {
      return await invoke<string | null>("kv_get", { name });
    },
  },
};

declare global {
  interface Window {
    __nagareUIBindings?: NagareUIBindings;
  }
}

export {};
