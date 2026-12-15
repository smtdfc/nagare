import { useEffect, useState } from "react";
import { Loader2Icon } from "lucide-react";
import type { McpServer } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";

export interface McpServerFormValues {
  name: string;
  transport: string;
  command: string;
  argsText: string;
  cwd: string;
  url: string;
  envText: string;
  headersText: string;
  categoriesText: string;
  approvalPolicy: string;
  enabled: boolean;
  clearSecrets: boolean;
}

export function parseCommaList(text: string): string[] {
  return text
    .split(",")
    .map((part) => part.trim())
    .filter((part) => part.length > 0);
}

export function parseKeyValueText(text: string): Record<string, string> {
  const result: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const separator = trimmed.indexOf("=");
    if (separator <= 0) continue;
    result[trimmed.slice(0, separator).trim()] = trimmed
      .slice(separator + 1)
      .trim();
  }
  return result;
}

export function parseHeaderText(text: string): Record<string, string> {
  const result: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const separator = trimmed.indexOf(":");
    if (separator <= 0) continue;
    result[trimmed.slice(0, separator).trim()] = trimmed
      .slice(separator + 1)
      .trim();
  }
  return result;
}

const transportItems = [
  { label: "Stdio", value: "stdio" },
  { label: "Streamable HTTP", value: "http" },
];

const policyItems = [
  { label: "Ask every time", value: "ask" },
  { label: "Auto (trusted servers only)", value: "auto" },
  { label: "Deny all calls", value: "deny" },
];

export default function McpServerDialog({
  open,
  server,
  isSaving,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  server: McpServer | null;
  isSaving: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: (values: McpServerFormValues) => void;
}) {
  const [name, setName] = useState("");
  const [transport, setTransport] = useState("stdio");
  const [command, setCommand] = useState("");
  const [argsText, setArgsText] = useState("");
  const [cwd, setCwd] = useState("");
  const [url, setUrl] = useState("");
  const [envText, setEnvText] = useState("");
  const [headersText, setHeadersText] = useState("");
  const [categoriesText, setCategoriesText] = useState("");
  const [approvalPolicy, setApprovalPolicy] = useState("ask");
  const [enabled, setEnabled] = useState(true);
  const [clearSecrets, setClearSecrets] = useState(false);

  useEffect(() => {
    if (!open) return;
    setName(server?.name ?? "");
    setTransport(server?.transport ?? "stdio");
    setCommand(server?.command ?? "");
    setArgsText((server?.args ?? []).join(", "));
    setCwd(server?.cwd ?? "");
    setUrl(server?.url ?? "");
    setEnvText("");
    setHeadersText("");
    setCategoriesText((server?.categories ?? []).join(", "));
    setApprovalPolicy(server?.approval_policy ?? "ask");
    setEnabled(server?.enabled ?? true);
    setClearSecrets(false);
  }, [open, server]);

  const canSubmit =
    name.trim() !== "" &&
    (transport === "http" ? url.trim() !== "" : command.trim() !== "") &&
    !isSaving;

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canSubmit) return;
    onConfirm({
      name: name.trim(),
      transport,
      command: command.trim(),
      argsText,
      cwd: cwd.trim(),
      url: url.trim(),
      envText,
      headersText,
      categoriesText,
      approvalPolicy,
      enabled,
      clearSecrets,
    });
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !isSaving) onOpenChange(false);
      }}
    >
      <DialogContent>
        <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>
              {server ? "Edit MCP server" : "Add MCP server"}
            </DialogTitle>
            <DialogDescription>
              {server
                ? "Update the server configuration. Changing transport settings reconnects the server."
                : "Connect an external MCP server and expose its tools to the agent."}
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="mcp-server-name">Name</Label>
              <Input
                id="mcp-server-name"
                value={name}
                disabled={isSaving}
                onChange={(event) => setName(event.target.value)}
                placeholder="filesystem"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <Label>Transport</Label>
              <Select
                items={transportItems}
                value={transport}
                disabled={isSaving}
                onValueChange={(value) => {
                  if (value) setTransport(value);
                }}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {transportItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </div>

            {transport === "http" ? (
              <>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-url">URL</Label>
                  <Input
                    id="mcp-server-url"
                    value={url}
                    disabled={isSaving}
                    onChange={(event) => setUrl(event.target.value)}
                    placeholder="https://host.example/mcp"
                    className="font-mono text-xs"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-headers">
                    Headers{server ? " (blank keeps saved headers)" : ""}
                  </Label>
                  <Textarea
                    id="mcp-server-headers"
                    value={headersText}
                    disabled={isSaving}
                    onChange={(event) => setHeadersText(event.target.value)}
                    placeholder="Authorization: Bearer ..."
                    rows={2}
                    className="font-mono text-xs"
                  />
                </div>
              </>
            ) : (
              <>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-command">Command</Label>
                  <Input
                    id="mcp-server-command"
                    value={command}
                    disabled={isSaving}
                    onChange={(event) => setCommand(event.target.value)}
                    placeholder="npx"
                    className="font-mono text-xs"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-args">
                    Arguments (comma separated)
                  </Label>
                  <Input
                    id="mcp-server-args"
                    value={argsText}
                    disabled={isSaving}
                    onChange={(event) => setArgsText(event.target.value)}
                    placeholder="-y, @modelcontextprotocol/server-filesystem, /srv/data"
                    className="font-mono text-xs"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-cwd">
                    Working directory (optional)
                  </Label>
                  <Input
                    id="mcp-server-cwd"
                    value={cwd}
                    disabled={isSaving}
                    onChange={(event) => setCwd(event.target.value)}
                    placeholder="Defaults to the Nagare data directory"
                    className="font-mono text-xs"
                  />
                </div>
                <div className="flex flex-col gap-1.5">
                  <Label htmlFor="mcp-server-env">
                    Environment variables{server ? " (blank keeps saved values)" : ""}
                  </Label>
                  <Textarea
                    id="mcp-server-env"
                    value={envText}
                    disabled={isSaving}
                    onChange={(event) => setEnvText(event.target.value)}
                    placeholder="API_KEY=..."
                    rows={2}
                    className="font-mono text-xs"
                  />
                </div>
              </>
            )}

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="mcp-server-categories">
                Categories (comma separated)
              </Label>
              <Input
                id="mcp-server-categories"
                value={categoriesText}
                disabled={isSaving}
                onChange={(event) => setCategoriesText(event.target.value)}
                placeholder="Empty uses the default tool:mcp:<server name>"
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <Label>Approval policy</Label>
              <Select
                items={policyItems}
                value={approvalPolicy}
                disabled={isSaving}
                onValueChange={(value) => {
                  if (value) setApprovalPolicy(value);
                }}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {policyItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
              <p className="text-xs text-muted-foreground">
                Auto skips approval prompts — only use it for servers you
                fully trust.
              </p>
            </div>

            <div className="flex items-center justify-between gap-4">
              <Label>Enabled</Label>
              <Switch
                checked={enabled}
                disabled={isSaving}
                aria-label="Enabled"
                onCheckedChange={setEnabled}
              />
            </div>

            {server ? (
              <div className="flex items-center justify-between gap-4">
                <div>
                  <p className="text-sm">Clear saved secrets</p>
                  <p className="text-xs text-muted-foreground">
                    Remove stored environment variables and headers.
                  </p>
                </div>
                <Switch
                  checked={clearSecrets}
                  disabled={isSaving}
                  aria-label="Clear saved secrets"
                  onCheckedChange={setClearSecrets}
                />
              </div>
            ) : null}
          </div>

          <DialogFooter>
            <DialogClose
              render={
                <Button
                  type="button"
                  variant="outline"
                  disabled={isSaving}
                />
              }
            >
              Cancel
            </DialogClose>
            <Button type="submit" disabled={!canSubmit}>
              {isSaving ? <Loader2Icon className="animate-spin" /> : null}
              {server ? "Save" : "Add server"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
