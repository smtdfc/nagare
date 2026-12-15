import {
  canPickFile,
  isDesktopEnvironment,
  pickFilePath,
} from "@/lib/environment";
import { getErrorMessage } from "@/lib/error";
import { pluginsQuery } from "@/queries/plugin";
import { PluginService, PluginUploadResponse } from "@/services/plugin";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { FolderOpenIcon, Loader2Icon } from "lucide-react";
import { useEffect, useState } from "react";
import PluginFileField from "./plugin-file-field";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

import { Label } from "./ui/label";
import { toast } from "./ui/toast";
import { Plugin } from "@nagare-app/dtos";
import { Input } from "./ui/input";
import { Button } from "./ui/button";

export default function InstallPluginDialog({
  open,
  target,
  onOpenChange,
}: {
  open: boolean;
  target: Plugin | null;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const [signature, setSignature] = useState<File | null>(null);
  const [localPath, setLocalPath] = useState("");

  useEffect(() => {
    if (open) {
      setFile(null);
      setSignature(null);
      setLocalPath("");
    }
  }, [open]);

  const handleSaved = (data: PluginUploadResponse) => {
    void queryClient.invalidateQueries({ queryKey: pluginsQuery.queryKey });
    onOpenChange(false);
    if (data.warning) {
      toast.add({
        type: "warning",
        description: data.warning,
        priority: "high",
      });
    } else {
      toast.add({
        type: "success",
        description: target ? "Plugin updated." : "Plugin installed.",
        priority: "high",
      });
    }
  };

  const handleError = (error: unknown) => {
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });
  };

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (!file) throw new Error("Choose a plugin package file first.");
      if (!/\.nagare_plugin$/i.test(file.name)) {
        throw new Error("Plugin package must end with .nagare_plugin.");
      }
      if (signature && !/\.sig$/i.test(signature.name)) {
        throw new Error("Signature file must end with .sig.");
      }
      return target
        ? PluginService.update(file, signature ?? undefined)
        : PluginService.install(file, signature ?? undefined);
    },
    onSuccess: handleSaved,
    onError: handleError,
  });

  const localMutation = useMutation({
    mutationFn: () => {
      const path = localPath.trim();
      return target
        ? PluginService.updateLocal(path)
        : PluginService.installLocal(path);
    },
    onSuccess: handleSaved,
    onError: handleError,
  });

  const isPending = saveMutation.isPending || localMutation.isPending;
  const isDesktop = isDesktopEnvironment();
  const pluginName = target?.name || target?.packageName || "this plugin";

  const handleBrowse = async () => {
    const picked = await pickFilePath({
      title: "Select plugin package",
      filters: [{ name: "Nagare plugin", extensions: ["nagare_plugin"] }],
    });
    if (picked) setLocalPath(picked);
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!isPending) onOpenChange(next);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {target ? "Update plugin" : "Install plugin"}
          </DialogTitle>
          <DialogDescription>
            {target
              ? isDesktop
                ? `Enter the path to the new package file for ${pluginName}.`
                : `Replace ${pluginName} with a new package file.`
              : isDesktop
                ? "Enter the path to a .nagare_plugin package on this machine."
                : "Upload a .nagare_plugin package. An optional detached signature (.sig) can be provided."}
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-4">
          {isDesktop ? (
            <div className="flex flex-col gap-1.5">
              <Label>Package path</Label>
              <div className="flex items-center gap-2">
                <Input
                  value={localPath}
                  onChange={(event) => setLocalPath(event.target.value)}
                  placeholder="/path/to/plugin.nagare_plugin"
                  className="font-mono text-xs"
                  disabled={isPending}
                />
                {canPickFile() ? (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={isPending}
                    onClick={() => void handleBrowse()}
                  >
                    <FolderOpenIcon />
                    Browse
                  </Button>
                ) : null}
              </div>
            </div>
          ) : (
            <>
              <PluginFileField
                key={`package-${open}`}
                label="Plugin package"
                accept=".nagare_plugin"
                file={file}
                onChange={setFile}
              />
              <PluginFileField
                key={`signature-${open}`}
                label="Signature (optional)"
                accept=".sig"
                file={signature}
                onChange={setSignature}
              />
            </>
          )}
        </div>

        <DialogFooter>
          <DialogClose
            render={<Button variant="outline" disabled={isPending} />}
          >
            Cancel
          </DialogClose>
          <Button
            disabled={(isDesktop ? !localPath.trim() : !file) || isPending}
            onClick={() =>
              isDesktop ? localMutation.mutate() : saveMutation.mutate()
            }
          >
            {isPending ? <Loader2Icon className="animate-spin" /> : null}
            {target ? "Update" : "Install"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
