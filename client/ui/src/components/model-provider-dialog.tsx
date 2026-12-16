import { useEffect, useState } from "react";
import { Loader2Icon } from "lucide-react";
import type {
  ModelProvider,
  ModelProviderCompatible,
} from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import McpSelectField from "@/components/mcp-select-field";
import McpTextField from "@/components/mcp-text-field";

export interface ModelProviderFormValues {
  name: string;
  baseUrl: string;
  apiKey: string;
  compatible: ModelProviderCompatible;
}

const compatibleItems = [{ label: "OpenAI", value: "openai" }];

function ModelProviderForm({
  editing,
  isSaving,
  name,
  setName,
  baseUrl,
  setBaseUrl,
  apiKey,
  setApiKey,
  compatible,
  setCompatible,
  onCancel,
  onConfirm,
}: {
  editing: boolean;
  isSaving: boolean;
  name: string;
  setName: (value: string) => void;
  baseUrl: string;
  setBaseUrl: (value: string) => void;
  apiKey: string;
  setApiKey: (value: string) => void;
  compatible: ModelProviderCompatible;
  setCompatible: (value: ModelProviderCompatible) => void;
  onCancel: () => void;
  onConfirm: (values: ModelProviderFormValues) => void;
}) {
  const canSubmit = name.trim() !== "" && baseUrl.trim() !== "" && !isSaving;

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canSubmit) return;
    onConfirm({
      name: name.trim(),
      baseUrl: baseUrl.trim(),
      apiKey: apiKey.trim(),
      compatible,
    });
  };

  return (
    <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
      <div className="flex flex-col gap-4">
        <McpTextField
          id="model-provider-name"
          label="Name"
          value={name}
          placeholder="OpenRouter"
          disabled={isSaving}
          onChange={setName}
        />
        <McpTextField
          id="model-provider-base-url"
          label="Base URL"
          value={baseUrl}
          placeholder="https://api.openai.com/v1"
          mono
          disabled={isSaving}
          onChange={setBaseUrl}
        />
        <McpTextField
          id="model-provider-api-key"
          label={
            editing
              ? "API key (blank keeps current key)"
              : "API key (optional)"
          }
          value={apiKey}
          placeholder="sk-..."
          type="password"
          mono
          disabled={isSaving}
          onChange={setApiKey}
        />
        <McpSelectField
          label="Compatible API"
          value={compatible}
          items={compatibleItems}
          disabled={isSaving}
          onChange={(value) =>
            setCompatible(value as ModelProviderCompatible)
          }
        />
      </div>

      <div className="flex justify-end gap-2 pt-2">
        <Button
          type="button"
          variant="outline"
          disabled={isSaving}
          onClick={onCancel}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={!canSubmit}>
          {isSaving ? <Loader2Icon className="animate-spin" /> : null}
          {editing ? "Save" : "Add provider"}
        </Button>
      </div>
    </form>
  );
}

export default function ModelProviderDialog({
  open,
  provider,
  isSaving,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  provider: ModelProvider | null;
  isSaving: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: (values: ModelProviderFormValues) => void;
}) {
  const [name, setName] = useState("");
  const [baseUrl, setBaseUrl] = useState("");
  const [apiKey, setApiKey] = useState("");
  const [compatible, setCompatible] =
    useState<ModelProviderCompatible>("openai");

  useEffect(() => {
    if (!open) return;
    setName(provider?.name ?? "");
    setBaseUrl(provider?.base_url ?? "");
    setApiKey("");
    setCompatible(provider?.compatible ?? "openai");
  }, [open, provider]);

  const handleOpenChange = (next: boolean) => {
    if (!next && !isSaving) onOpenChange(false);
  };

  const form = (
    <ModelProviderForm
      editing={provider !== null}
      isSaving={isSaving}
      name={name}
      setName={setName}
      baseUrl={baseUrl}
      setBaseUrl={setBaseUrl}
      apiKey={apiKey}
      setApiKey={setApiKey}
      compatible={compatible}
      setCompatible={setCompatible}
      onCancel={() => handleOpenChange(false)}
      onConfirm={onConfirm}
    />
  );

  if (provider) {
    return (
      <Sheet open={open} onOpenChange={handleOpenChange}>
        <SheetContent side="right" className="w-full sm:max-w-md">
          <SheetHeader>
            <SheetTitle>Edit model provider</SheetTitle>
            <SheetDescription>
              Update the provider endpoint. Leave the API key blank to keep
              the current one.
            </SheetDescription>
          </SheetHeader>
          <div className="overflow-y-auto px-6 pb-6">{form}</div>
        </SheetContent>
      </Sheet>
    );
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent>
        <div className="flex flex-col gap-4">
          <DialogHeader>
            <DialogTitle>Add model provider</DialogTitle>
            <DialogDescription>
              Connect an OpenAI-compatible API provider to Nagare.
            </DialogDescription>
          </DialogHeader>
          {form}
        </div>
      </DialogContent>
    </Dialog>
  );
}
