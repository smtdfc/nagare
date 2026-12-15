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
import McpSelectField from "@/components/mcp-select-field";
import McpSwitchRow from "@/components/mcp-switch-row";
import McpTextField from "@/components/mcp-text-field";
import McpTextareaField from "@/components/mcp-textarea-field";
import type { McpServerFormValues } from "@/components/mcp-server-form";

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
            <McpTextField
              id="mcp-server-name"
              label="Name"
              value={name}
              placeholder="filesystem"
              disabled={isSaving}
              onChange={setName}
            />

            <McpSelectField
              label="Transport"
              value={transport}
              items={transportItems}
              disabled={isSaving}
              onChange={setTransport}
            />

            {transport === "http" ? (
              <>
                <McpTextField
                  id="mcp-server-url"
                  label="URL"
                  value={url}
                  placeholder="https://host.example/mcp"
                  mono
                  disabled={isSaving}
                  onChange={setUrl}
                />
                <McpTextareaField
                  id="mcp-server-headers"
                  label={
                    server ? "Headers (blank keeps saved headers)" : "Headers"
                  }
                  value={headersText}
                  placeholder="Authorization: Bearer ..."
                  disabled={isSaving}
                  onChange={setHeadersText}
                />
              </>
            ) : (
              <>
                <McpTextField
                  id="mcp-server-command"
                  label="Command"
                  value={command}
                  placeholder="npx"
                  mono
                  disabled={isSaving}
                  onChange={setCommand}
                />
                <McpTextField
                  id="mcp-server-args"
                  label="Arguments (comma separated)"
                  value={argsText}
                  placeholder="-y, @modelcontextprotocol/server-filesystem, /srv/data"
                  mono
                  disabled={isSaving}
                  onChange={setArgsText}
                />
                <McpTextField
                  id="mcp-server-cwd"
                  label="Working directory (optional)"
                  value={cwd}
                  placeholder="Defaults to the Nagare data directory"
                  mono
                  disabled={isSaving}
                  onChange={setCwd}
                />
                <McpTextareaField
                  id="mcp-server-env"
                  label={
                    server
                      ? "Environment variables (blank keeps saved values)"
                      : "Environment variables"
                  }
                  value={envText}
                  placeholder="API_KEY=..."
                  disabled={isSaving}
                  onChange={setEnvText}
                />
              </>
            )}

            <McpTextField
              id="mcp-server-categories"
              label="Categories (comma separated)"
              value={categoriesText}
              placeholder="Empty uses the default tool:mcp:<server name>"
              disabled={isSaving}
              onChange={setCategoriesText}
            />

            <McpSelectField
              label="Approval policy"
              value={approvalPolicy}
              items={policyItems}
              hint="Auto skips approval prompts — only use it for servers you fully trust."
              disabled={isSaving}
              onChange={setApprovalPolicy}
            />

            <McpSwitchRow
              label="Enabled"
              checked={enabled}
              disabled={isSaving}
              onCheckedChange={setEnabled}
            />

            {server ? (
              <McpSwitchRow
                label="Clear saved secrets"
                hint="Remove stored environment variables and headers."
                checked={clearSecrets}
                disabled={isSaving}
                onCheckedChange={setClearSecrets}
              />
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
