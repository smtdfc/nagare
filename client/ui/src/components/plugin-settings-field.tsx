import { PlusIcon, XIcon } from "lucide-react";
import type { PluginConfigField } from "@nagare-app/dtos";

import McpSelectField from "@/components/mcp-select-field";
import McpSwitchRow from "@/components/mcp-switch-row";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export type PluginSecretFieldState = {
  isSet: boolean;
  cleared: boolean;
  value: string;
  onValueChange: (value: string) => void;
  onClear: () => void;
  onUndoClear: () => void;
};

export default function PluginSettingsField({
  field,
  error,
  isSaving,
  secret,
  textValue,
  onTextChange,
  boolValue,
  onBoolChange,
  arrayValues,
  arrayDraft,
  onArrayDraftChange,
  onAddArrayItem,
  onRemoveArrayItem,
}: {
  field: PluginConfigField;
  error?: string;
  isSaving: boolean;
  secret: PluginSecretFieldState;
  textValue: string;
  onTextChange: (value: string) => void;
  boolValue: boolean;
  onBoolChange: (checked: boolean) => void;
  arrayValues: string[];
  arrayDraft: string;
  onArrayDraftChange: (value: string) => void;
  onAddArrayItem: () => void;
  onRemoveArrayItem: (index: number) => void;
}) {
  const id = `plugin-setting-${field.key}`;
  const errorText = error ? (
    <p className="text-xs text-destructive">{error}</p>
  ) : null;

  if (field.secret) {
    return (
      <div className="flex flex-col gap-1.5">
        <Label htmlFor={id}>{field.label}</Label>
        {field.description ? (
          <p className="text-xs text-muted-foreground">{field.description}</p>
        ) : null}
        <Input
          id={id}
          type="password"
          autoComplete="off"
          value={secret.value}
          placeholder={
            secret.cleared
              ? "Will be removed on save"
              : secret.isSet
                ? "Already configured — type to replace"
                : (field.placeholder ?? "")
          }
          disabled={isSaving || secret.cleared}
          className="font-mono text-xs"
          onChange={(event) => secret.onValueChange(event.target.value)}
        />
        {secret.cleared ? (
          <div className="flex items-center gap-2">
            <p className="text-xs text-muted-foreground">
              Will be removed on save
            </p>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              disabled={isSaving}
              onClick={secret.onUndoClear}
            >
              Undo
            </Button>
          </div>
        ) : secret.isSet ? (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            className="w-fit text-destructive hover:text-destructive"
            disabled={isSaving}
            onClick={secret.onClear}
          >
            Remove saved secret
          </Button>
        ) : null}
        {errorText}
      </div>
    );
  }

  if (field.type === "boolean") {
    return (
      <div className="flex flex-col gap-1.5">
        <McpSwitchRow
          label={field.label}
          hint={field.description}
          checked={boolValue}
          disabled={isSaving}
          onCheckedChange={onBoolChange}
        />
        {errorText}
      </div>
    );
  }

  if (field.type === "enum") {
    return (
      <div className="flex flex-col gap-1.5">
        <McpSelectField
          label={field.label}
          value={textValue}
          items={(field.options ?? []).map((option) => ({
            label: option.label,
            value: option.value,
          }))}
          hint={field.description}
          disabled={isSaving}
          onChange={onTextChange}
        />
        {errorText}
      </div>
    );
  }

  if (field.type === "string_array" || field.type === "number_array") {
    return (
      <div className="flex flex-col gap-1.5">
        <Label htmlFor={id}>{field.label}</Label>
        {field.description ? (
          <p className="text-xs text-muted-foreground">{field.description}</p>
        ) : null}
        {arrayValues.length > 0 ? (
          <div className="flex flex-wrap gap-1">
            {arrayValues.map((item, index) => (
              <span
                key={`${item}-${index}`}
                className="inline-flex items-center gap-1 rounded bg-muted py-0.5 pr-1 pl-2 text-xs"
              >
                <code className="font-mono">{item}</code>
                <Button
                  type="button"
                  size="icon-xs"
                  variant="ghost"
                  aria-label={`Remove ${item}`}
                  disabled={isSaving}
                  onClick={() => onRemoveArrayItem(index)}
                >
                  <XIcon />
                </Button>
              </span>
            ))}
          </div>
        ) : null}
        <div className="flex gap-2">
          <Input
            id={id}
            value={arrayDraft}
            placeholder={field.placeholder ?? ""}
            disabled={isSaving}
            className="flex-1 font-mono text-xs"
            onChange={(event) => onArrayDraftChange(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault();
                onAddArrayItem();
              }
            }}
          />
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={isSaving || !arrayDraft.trim()}
            onClick={onAddArrayItem}
          >
            <PlusIcon />
            Add
          </Button>
        </div>
        {errorText}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{field.label}</Label>
      {field.description ? (
        <p className="text-xs text-muted-foreground">{field.description}</p>
      ) : null}
      <Input
        id={id}
        type={field.type === "number" ? "number" : "text"}
        inputMode={field.type === "number" ? "decimal" : undefined}
        value={textValue}
        placeholder={field.placeholder ?? ""}
        disabled={isSaving}
        className="font-mono text-xs"
        onChange={(event) => onTextChange(event.target.value)}
      />
      {errorText}
    </div>
  );
}
