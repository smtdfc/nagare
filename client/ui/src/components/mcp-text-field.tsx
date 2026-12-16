import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

export default function McpTextField({
  id,
  label,
  value,
  placeholder,
  mono = false,
  disabled = false,
  type = "text",
  onChange,
}: {
  id: string;
  label: string;
  value: string;
  placeholder?: string;
  mono?: boolean;
  disabled?: boolean;
  type?: string;
  onChange: (value: string) => void;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        type={type}
        value={value}
        placeholder={placeholder}
        disabled={disabled}
        className={cn(mono && "font-mono text-xs")}
        onChange={(event) => onChange(event.target.value)}
      />
    </div>
  );
}
