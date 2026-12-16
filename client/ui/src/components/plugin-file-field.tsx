import { useRef } from "react";
import { Label } from "./ui/label";
import { Button } from "./ui/button";
import { UploadIcon } from "lucide-react";

export default function PluginFileField({
  label,
  accept,
  file,
  onChange,
}: {
  label: string;
  accept: string;
  file: File | null;
  onChange: (file: File | null) => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);

  return (
    <div className="flex flex-col gap-1.5">
      <Label>{label}</Label>
      <div className="flex items-center gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => inputRef.current?.click()}
        >
          <UploadIcon />
          Choose file
        </Button>
        <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
          {file ? file.name : "No file selected"}
        </span>
        <input
          ref={inputRef}
          type="file"
          accept={accept}
          className="hidden"
          onChange={(event) => onChange(event.target.files?.[0] ?? null)}
        />
      </div>
    </div>
  );
}
