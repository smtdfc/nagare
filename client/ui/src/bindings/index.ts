type KVStorage = {
  set(name: string, value: string): void;
  get(name: string): Promise<string | null>;
};

export type UIEnvironment = "desktop" | "web";

export interface FilePickerOptions {
  title?: string;
  filters?: { name: string; extensions: string[] }[];
}

export interface NagareUIBindings {
  environment: UIEnvironment;
  kv: KVStorage;
  waitForGateway?(): Promise<void>;
  pickFile?(options?: FilePickerOptions): Promise<string | null>;
  openLogsDir?(): Promise<string>;
}

export {};

declare global {
  interface Window {
    __nagareUIBindings?: NagareUIBindings;
  }
}
