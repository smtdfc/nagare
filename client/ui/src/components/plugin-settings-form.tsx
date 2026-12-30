import { useEffect, useState } from "react";
import { PlusIcon, XIcon } from "lucide-react";
import type {
  PluginConfigField,
  PluginConfigSchema,
  PluginSecretStatus,
  UpdatePluginSettingsRequest,
} from "@nagare-app/dtos";

import McpSelectField from "@/components/mcp-select-field";
import McpSwitchRow from "@/components/mcp-switch-row";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

type FormValues = Record<string, unknown>;

function initialTextValue(
  field: PluginConfigField,
  values: FormValues,
): string {
  const raw = field.key in values ? values[field.key] : field.default;
  if (typeof raw === "string") return raw;
  if (typeof raw === "number") return String(raw);
  return "";
}

function initialBoolValue(
  field: PluginConfigField,
  values: FormValues,
): boolean {
  const raw = field.key in values ? values[field.key] : field.default;
  return raw === true;
}

function initialArrayValue(
  field: PluginConfigField,
  values: FormValues,
): string[] {
  const raw = field.key in values ? values[field.key] : field.default;
  if (!Array.isArray(raw)) return [];
  return raw.map((item) => String(item));
}

function runeLength(value: string): number {
  return [...value].length;
}

function validateStringConstraints(
  field: PluginConfigField,
  value: string,
): string | undefined {
  const length = runeLength(value);
  if (field.min_length != null && length < field.min_length) {
    return `Must be at least ${field.min_length} characters.`;
  }
  if (field.max_length != null && length > field.max_length) {
    return `Must be at most ${field.max_length} characters.`;
  }
  if (field.pattern) {
    try {
      if (!new RegExp(field.pattern).test(value)) {
        return "Does not match the required pattern.";
      }
    } catch {
      return "Invalid pattern in plugin config schema.";
    }
  }
  return undefined;
}

export default function PluginSettingsForm({
  schema,
  values,
  secretStatus,
  onSave,
  isSaving,
}: {
  schema: PluginConfigSchema;
  values: FormValues;
  secretStatus: Record<string, PluginSecretStatus>;
  onSave: (payload: UpdatePluginSettingsRequest) => void;
  isSaving: boolean;
}) {
  const fields = schema.sections.flatMap((section) => section.fields);
  const secretFields = fields.filter((field) => field.secret);

  const [textValues, setTextValues] = useState<Record<string, string>>({});
  const [boolValues, setBoolValues] = useState<Record<string, boolean>>({});
  const [arrayValues, setArrayValues] = useState<Record<string, string[]>>({});
  const [arrayDrafts, setArrayDrafts] = useState<Record<string, string>>({});
  const [secretInputs, setSecretInputs] = useState<Record<string, string>>({});
  const [clearedSecrets, setClearedSecrets] = useState<Record<string, boolean>>(
    {},
  );
  const [showRaw, setShowRaw] = useState(false);

  const resetFrom = (source: FormValues) => {
    const texts: Record<string, string> = {};
    const bools: Record<string, boolean> = {};
    const arrays: Record<string, string[]> = {};
    for (const field of fields) {
      if (field.secret) continue;
      if (field.type === "boolean") {
        bools[field.key] = initialBoolValue(field, source);
      } else if (
        field.type === "string_array" ||
        field.type === "number_array"
      ) {
        arrays[field.key] = initialArrayValue(field, source);
      } else {
        texts[field.key] = initialTextValue(field, source);
      }
    }
    setTextValues(texts);
    setBoolValues(bools);
    setArrayValues(arrays);
    setArrayDrafts({});
    setSecretInputs({});
    setClearedSecrets({});
  };

  useEffect(() => {
    resetFrom(values);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [schema, values]);

  const validateField = (field: PluginConfigField): string | undefined => {
    if (field.secret) {
      if (
        field.required &&
        !secretStatus[field.key]?.is_set &&
        !secretInputs[field.key]?.trim()
      ) {
        return "This secret is required.";
      }
      return undefined;
    }

    if (field.type === "boolean") {
      return undefined;
    }

    if (field.type === "string_array" || field.type === "number_array") {
      const items = arrayValues[field.key] ?? [];
      if (field.required && items.length === 0) {
        return "At least one entry is required.";
      }
      for (const item of items) {
        if (field.type === "number_array") {
          if (!/^-?\d+$/.test(item.trim())) {
            return `"${item}" is not a whole number.`;
          }
          const numeric = Number(item);
          if (field.min != null && numeric < field.min)
            return `Must be at least ${field.min}.`;
          if (field.max != null && numeric > field.max)
            return `Must be at most ${field.max}.`;
        } else {
          const error = validateStringConstraints(field, item);
          if (error) return error;
        }
      }
      return undefined;
    }

    const text = textValues[field.key] ?? "";
    if (field.type === "number") {
      if (text.trim() === "") {
        return field.required ? "This field is required." : undefined;
      }
      const numeric = Number(text);
      if (!Number.isFinite(numeric)) return "Must be a number.";
      if (field.min != null && numeric < field.min)
        return `Must be at least ${field.min}.`;
      if (field.max != null && numeric > field.max)
        return `Must be at most ${field.max}.`;
      return undefined;
    }

    if (field.type === "enum") {
      if (text.trim() === "") {
        return field.required ? "This field is required." : undefined;
      }
      if (!(field.options ?? []).some((option) => option.value === text)) {
        return "Select one of the available options.";
      }
      return validateStringConstraints(field, text);
    }

    if (field.required && text.trim() === "") {
      return "This field is required.";
    }
    return validateStringConstraints(field, text);
  };

  const errors: Record<string, string | undefined> = {};
  for (const field of fields) {
    errors[field.key] = validateField(field);
  }
  const formInvalid = Object.values(errors).some(Boolean);

  const buildValues = (): FormValues => {
    const out: FormValues = {};
    for (const field of fields) {
      if (field.secret) continue;
      if (field.type === "boolean") {
        out[field.key] = boolValues[field.key] ?? false;
      } else if (field.type === "number_array") {
        out[field.key] = (arrayValues[field.key] ?? []).map((item) =>
          Number(item.trim()),
        );
      } else if (field.type === "string_array") {
        out[field.key] = [...(arrayValues[field.key] ?? [])];
      } else if (field.type === "number") {
        const text = textValues[field.key] ?? "";
        if (text.trim() !== "") out[field.key] = Number(text);
      } else {
        out[field.key] = textValues[field.key] ?? "";
      }
    }
    return out;
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (isSaving || formInvalid) return;

    const secrets: UpdatePluginSettingsRequest["secrets"] = {};
    for (const field of secretFields) {
      if (clearedSecrets[field.key]) {
        secrets[field.key] = { action: "clear" };
      } else if (secretInputs[field.key]?.trim()) {
        secrets[field.key] = { action: "set", value: secretInputs[field.key] };
      } else {
        secrets[field.key] = { action: "keep" };
      }
    }
    onSave({ values: buildValues(), secrets });
  };

  const handleReset = () => {
    resetFrom({});
  };

  const addArrayItem = (field: PluginConfigField) => {
    const draft = (arrayDrafts[field.key] ?? "").trim();
    if (!draft) return;
    setArrayValues((current) => {
      const items = current[field.key] ?? [];
      return {
        ...current,
        [field.key]: items.includes(draft) ? items : [...items, draft],
      };
    });
    setArrayDrafts((current) => ({ ...current, [field.key]: "" }));
  };

  const renderField = (field: PluginConfigField) => {
    const id = `plugin-setting-${field.key}`;
    const error = errors[field.key];
    const errorText = error ? (
      <p className="text-xs text-destructive">{error}</p>
    ) : null;

    if (field.secret) {
      const isSet = secretStatus[field.key]?.is_set ?? false;
      const cleared = clearedSecrets[field.key] ?? false;
      return (
        <div key={field.key} className="flex flex-col gap-1.5">
          <Label htmlFor={id}>{field.label}</Label>
          {field.description ? (
            <p className="text-xs text-muted-foreground">{field.description}</p>
          ) : null}
          <Input
            id={id}
            type="password"
            autoComplete="off"
            value={secretInputs[field.key] ?? ""}
            placeholder={
              cleared
                ? "Will be removed on save"
                : isSet
                  ? "Already configured — type to replace"
                  : (field.placeholder ?? "")
            }
            disabled={isSaving || cleared}
            className="font-mono text-xs"
            onChange={(event) =>
              setSecretInputs((current) => ({
                ...current,
                [field.key]: event.target.value,
              }))
            }
          />
          {cleared ? (
            <div className="flex items-center gap-2">
              <p className="text-xs text-muted-foreground">
                Will be removed on save
              </p>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                disabled={isSaving}
                onClick={() =>
                  setClearedSecrets((current) => ({
                    ...current,
                    [field.key]: false,
                  }))
                }
              >
                Undo
              </Button>
            </div>
          ) : isSet ? (
            <Button
              type="button"
              size="sm"
              variant="ghost"
              className="w-fit text-destructive hover:text-destructive"
              disabled={isSaving}
              onClick={() => {
                setClearedSecrets((current) => ({
                  ...current,
                  [field.key]: true,
                }));
                setSecretInputs((current) => ({ ...current, [field.key]: "" }));
              }}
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
        <div key={field.key} className="flex flex-col gap-1.5">
          <McpSwitchRow
            label={field.label}
            hint={field.description}
            checked={boolValues[field.key] ?? false}
            disabled={isSaving}
            onCheckedChange={(checked) =>
              setBoolValues((current) => ({ ...current, [field.key]: checked }))
            }
          />
          {errorText}
        </div>
      );
    }

    if (field.type === "enum") {
      return (
        <div key={field.key} className="flex flex-col gap-1.5">
          <McpSelectField
            label={field.label}
            value={textValues[field.key] ?? ""}
            items={(field.options ?? []).map((option) => ({
              label: option.label,
              value: option.value,
            }))}
            hint={field.description}
            disabled={isSaving}
            onChange={(value) =>
              setTextValues((current) => ({ ...current, [field.key]: value }))
            }
          />
          {errorText}
        </div>
      );
    }

    if (field.type === "string_array" || field.type === "number_array") {
      const items = arrayValues[field.key] ?? [];
      return (
        <div key={field.key} className="flex flex-col gap-1.5">
          <Label htmlFor={id}>{field.label}</Label>
          {field.description ? (
            <p className="text-xs text-muted-foreground">{field.description}</p>
          ) : null}
          {items.length > 0 ? (
            <div className="flex flex-wrap gap-1">
              {items.map((item, index) => (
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
                    onClick={() =>
                      setArrayValues((current) => ({
                        ...current,
                        [field.key]: items.filter((_, i) => i !== index),
                      }))
                    }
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
              value={arrayDrafts[field.key] ?? ""}
              placeholder={field.placeholder ?? ""}
              disabled={isSaving}
              className="flex-1 font-mono text-xs"
              onChange={(event) =>
                setArrayDrafts((current) => ({
                  ...current,
                  [field.key]: event.target.value,
                }))
              }
              onKeyDown={(event) => {
                if (event.key === "Enter") {
                  event.preventDefault();
                  addArrayItem(field);
                }
              }}
            />
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={isSaving || !(arrayDrafts[field.key] ?? "").trim()}
              onClick={() => addArrayItem(field)}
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
      <div key={field.key} className="flex flex-col gap-1.5">
        <Label htmlFor={id}>{field.label}</Label>
        {field.description ? (
          <p className="text-xs text-muted-foreground">{field.description}</p>
        ) : null}
        <Input
          id={id}
          type={field.type === "number" ? "number" : "text"}
          inputMode={field.type === "number" ? "decimal" : undefined}
          value={textValues[field.key] ?? ""}
          placeholder={field.placeholder ?? ""}
          disabled={isSaving}
          className="font-mono text-xs"
          onChange={(event) =>
            setTextValues((current) => ({
              ...current,
              [field.key]: event.target.value,
            }))
          }
        />
        {errorText}
      </div>
    );
  };

  return (
    <form className="flex flex-col gap-5" onSubmit={handleSubmit}>
      {schema.sections.map((section) => (
        <div key={section.id ?? section.title} className="flex flex-col gap-4">
          <div className="flex flex-col gap-0.5">
            <h4 className="text-sm font-medium">{section.title}</h4>
            {section.description ? (
              <p className="text-xs text-muted-foreground">
                {section.description}
              </p>
            ) : null}
          </div>
          {section.fields.map(renderField)}
        </div>
      ))}

      {showRaw ? (
        <Textarea
          readOnly
          value={JSON.stringify(buildValues(), null, 2)}
          aria-label="Current non-secret values as JSON"
          className="font-mono text-xs"
          rows={10}
        />
      ) : null}

      <div className="flex items-center justify-between gap-2 pt-2">
        <div className="flex gap-2">
          <Button
            type="button"
            variant="outline"
            disabled={isSaving}
            aria-pressed={showRaw}
            onClick={() => setShowRaw((current) => !current)}
          >
            Raw JSON
          </Button>
          <Button
            type="button"
            variant="ghost"
            disabled={isSaving}
            onClick={handleReset}
          >
            Reset to default
          </Button>
        </div>
        <Button type="submit" disabled={isSaving || formInvalid}>
          {isSaving ? "Saving…" : "Save"}
        </Button>
      </div>
    </form>
  );
}
