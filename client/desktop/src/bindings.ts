import { NagareUIBindings } from "@nagare-app/ui";
import { invoke } from "@tauri-apps/api/core";
import { open } from "@tauri-apps/plugin-dialog";

const GATEWAY_KEY = "nagare:gateway";
const PORT_KEY = "nagare:port";
const HEALTH_TIMEOUT_MS = 1_500;
const POLL_INTERVAL_MS = 500;
const HARD_LIMIT_MS = 45_000;

function buildGateway(): { gateway: string; port: string } {
  const port = import.meta.env.NAGARE_PORT ?? "9832";
  const gateway = `http://127.0.0.1:${port}`;
  return { gateway, port };
}

async function waitForGatewayReady(): Promise<void> {
  const { gateway, port } = buildGateway();
  // Persist the same values the preload step writes so a later
  // browser refresh of the main window sees a stable gateway.
  await invoke("kv_set", { name: GATEWAY_KEY, value: gateway });
  await invoke("kv_set", { name: PORT_KEY, value: port });

  const deadline = Date.now() + HARD_LIMIT_MS;
  for (;;) {
    if (await pingGateway(`${gateway}/health`)) {
      // The gateway is accepting requests; make sure the UI's token
      // key is also in place before we hand control back.
      const token = await invoke<string | null>("kv_get", { name: "nagare:token" });
      if (typeof token === "string" && token.trim().length > 0) {
        return;
      }
    }
    if (Date.now() >= deadline) {
      // Do not reject: the UI falls through and surfaces a real error
      // on the first request, which is more useful than a blank page.
      return;
    }
    await new Promise((r) => setTimeout(r, POLL_INTERVAL_MS));
  }
}

async function pingGateway(url: string): Promise<boolean> {
  try {
    const ctrl = new AbortController();
    const timer = setTimeout(() => ctrl.abort(), HEALTH_TIMEOUT_MS);
    const resp = await fetch(url, { method: "GET", signal: ctrl.signal });
    clearTimeout(timer);
    return resp.ok;
  } catch {
    return false;
  }
}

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
  async waitForGateway() {
    await waitForGatewayReady();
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
