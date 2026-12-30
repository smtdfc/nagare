import type { PluginConfigField } from "@nagare-app/dtos";

export type FormValues = Record<string, unknown>;

export function initialTextValue(
  field: PluginConfigField,
  values: FormValues,
): string {
  const raw = field.key in values ? values[field.key] : field.default;
  if (typeof raw === "string") return raw;
  if (typeof raw === "number") return String(raw);
  return "";
}

export function initialBoolValue(
  field: PluginConfigField,
  values: FormValues,
): boolean {
  const raw = field.key in values ? values[field.key] : field.default;
  return raw === true;
}

export function initialArrayValue(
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

export function validateStringConstraints(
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
