import { useEffect, useState } from "react";
import type {
  PluginConfigField,
  PluginConfigSchema,
  PluginSecretStatus,
  UpdatePluginSettingsRequest,
} from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import PluginSettingsField from "@/components/plugin-settings-field";
import {
  type FormValues,
  initialArrayValue,
  initialBoolValue,
  initialTextValue,
  validateStringConstraints,
} from "@/components/plugin-settings-values";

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
    const secretInput = secretInputs[field.key] ?? "";
    const cleared = clearedSecrets[field.key] ?? false;

    return (
      <PluginSettingsField
        key={field.key}
        field={field}
        error={errors[field.key]}
        isSaving={isSaving}
        secret={{
          isSet: secretStatus[field.key]?.is_set ?? false,
          cleared,
          value: secretInput,
          onValueChange: (value) =>
            setSecretInputs((current) => ({
              ...current,
              [field.key]: value,
            })),
          onClear: () => {
            setClearedSecrets((current) => ({
              ...current,
              [field.key]: true,
            }));
            setSecretInputs((current) => ({ ...current, [field.key]: "" }));
          },
          onUndoClear: () =>
            setClearedSecrets((current) => ({
              ...current,
              [field.key]: false,
            })),
        }}
        textValue={textValues[field.key] ?? ""}
        onTextChange={(value) =>
          setTextValues((current) => ({ ...current, [field.key]: value }))
        }
        boolValue={boolValues[field.key] ?? false}
        onBoolChange={(checked) =>
          setBoolValues((current) => ({ ...current, [field.key]: checked }))
        }
        arrayValues={arrayValues[field.key] ?? []}
        arrayDraft={arrayDrafts[field.key] ?? ""}
        onArrayDraftChange={(value) =>
          setArrayDrafts((current) => ({ ...current, [field.key]: value }))
        }
        onAddArrayItem={() => addArrayItem(field)}
        onRemoveArrayItem={(index) =>
          setArrayValues((current) => ({
            ...current,
            [field.key]: (current[field.key] ?? []).filter(
              (_, i) => i !== index,
            ),
          }))
        }
      />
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
