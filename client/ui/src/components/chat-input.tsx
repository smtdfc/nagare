"use client";

import * as React from "react";
import { ArrowUpIcon, Loader2Icon, PlusIcon, SquareIcon, XIcon } from "lucide-react";

import { ModelSelect } from "@/components/model-select";
import { toast } from "@/components/ui/toast";
import { ResourceService } from "@/services/resource";
import { getErrorMessage } from "@/lib/error";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupTextarea,
} from "@/components/ui/input-group";
import { cn } from "@/lib/utils";
import { ModelData } from "@/types/model";

export type ChatInputSubmission = {
  text: string;
  resourceIds: string[];
  modelData: ModelData;
};

type PendingAttachment = {
  resourceId: string;
  name: string;
  previewUrl: string;
};

export type ChatInputProps = {
  value: string;
  onValueChange: (value: string) => void;
  onSubmit?: (submission: ChatInputSubmission) => void;
  onCancel?: () => void;
  onModelChange?: (modelData: ModelData) => void;
  modelData: ModelData;
  placeholder?: string;
  disabled?: boolean;
  isStreaming?: boolean;
  isCancelling?: boolean;
  autoFocus?: boolean;
  className?: string;
  ref?: React.Ref<HTMLTextAreaElement>;
};

export function ChatInput({
  value,
  onValueChange,
  onSubmit,
  onCancel,
  onModelChange,
  placeholder = "Ask me anything about your computer...",
  disabled = false,
  isStreaming = false,
  isCancelling = false,
  autoFocus = false,
  className,
  modelData,
  ref,
}: ChatInputProps) {
  const formRef = React.useRef<HTMLFormElement>(null);
  const fileInputRef = React.useRef<HTMLInputElement>(null);
  const [attachments, setAttachments] = React.useState<PendingAttachment[]>([]);
  const [isUploading, setIsUploading] = React.useState(false);

  const canSend =
    !disabled &&
    !isUploading &&
    (value.trim().length > 0 || attachments.length > 0);
  const [currentModelData, setCurrentModelData] = React.useState<ModelData>({
    model: modelData.model,
    provider: modelData.provider,
  });

  React.useEffect(() => {
    setCurrentModelData({
      model: modelData.model,
      provider: modelData.provider,
    });
  }, [modelData.model, modelData.provider]);

  async function handleFilesSelected(files: FileList | null) {
    if (!files || files.length === 0) return;

    const images = Array.from(files).filter((file) =>
      file.type.startsWith("image/"),
    );
    if (images.length === 0) {
      toast.add({
        type: "error",
        description: "Only image files are supported right now.",
        priority: "high",
      });
      return;
    }

    setIsUploading(true);
    try {
      const uploaded: PendingAttachment[] = [];
      for (const file of images) {
        const resource = await ResourceService.uploadImage(file);
        uploaded.push({
          resourceId: resource.id,
          name: resource.original_name || file.name,
          previewUrl: URL.createObjectURL(file),
        });
      }
      setAttachments((current) => [...current, ...uploaded].slice(0, 4));
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsUploading(false);
      if (fileInputRef.current) fileInputRef.current.value = "";
    }
  }

  function removeAttachment(resourceId: string) {
    setAttachments((current) => {
      const removed = current.find((item) => item.resourceId === resourceId);
      if (removed) URL.revokeObjectURL(removed.previewUrl);
      return current.filter((item) => item.resourceId !== resourceId);
    });
  }

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canSend) {
      return;
    }

    onSubmit?.({
      text: value,
      resourceIds: attachments.map((item) => item.resourceId),
      modelData: currentModelData,
    });
    attachments.forEach((item) => URL.revokeObjectURL(item.previewUrl));
    setAttachments([]);
    onValueChange("");
  }

  return (
    <div className={cn("w-full", className)}>
      <form ref={formRef} onSubmit={handleSubmit}>
        <input
          ref={fileInputRef}
          type="file"
          accept="image/*"
          multiple
          className="hidden"
          onChange={(event) => void handleFilesSelected(event.target.files)}
        />
        <InputGroup className="rounded-2xl shadow-sm">
          <InputGroupTextarea
            ref={ref}
            value={value}
            onChange={(event) => onValueChange(event.target.value)}
            placeholder={placeholder}
            autoFocus={autoFocus}
            onKeyDown={(event) => {
              if (
                event.key === "Enter" &&
                !event.shiftKey &&
                !event.nativeEvent.isComposing
              ) {
                event.preventDefault();
                formRef.current?.requestSubmit();
              }
            }}
            className="min-h-28 overflow-x-hidden p-4 text-base md:text-base"
          />
          {attachments.length > 0 ? (
            <div className="flex w-full flex-wrap gap-2 px-4 pb-2">
              {attachments.map((attachment) => (
                <div
                  key={attachment.resourceId}
                  className="group relative overflow-hidden rounded-lg border"
                >
                  <img
                    src={attachment.previewUrl}
                    alt={attachment.name}
                    className="h-20 w-20 object-cover"
                  />
                  <button
                    type="button"
                    aria-label={`Remove ${attachment.name}`}
                    className="absolute top-1 right-1 rounded-full bg-black/60 p-0.5 text-white"
                    onClick={() => removeAttachment(attachment.resourceId)}
                  >
                    <XIcon className="size-3" />
                  </button>
                </div>
              ))}
            </div>
          ) : null}
          <InputGroupAddon align="block-end" className="px-3 pb-3">
            <InputGroupButton
              type="button"
              size="icon-sm"
              variant="outline"
              className="rounded-full"
              aria-label="Attach image"
              disabled={disabled || isUploading}
              onClick={() => fileInputRef.current?.click()}
            >
              {isUploading ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                <PlusIcon />
              )}
            </InputGroupButton>
            <ModelSelect
              value={currentModelData}
              disabled={disabled}
              onValueChange={(v) => {
                setCurrentModelData(v);
                onModelChange?.(v);
              }}
            />

            {isStreaming && onCancel ? (
              <InputGroupButton
                type="button"
                size="icon-sm"
                variant="destructive"
                className="rounded-full"
                disabled={isCancelling}
                aria-label="Stop"
                onClick={onCancel}
              >
                {isCancelling ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <SquareIcon />
                )}
              </InputGroupButton>
            ) : (
              <InputGroupButton
                type="submit"
                size="icon-sm"
                variant="default"
                className="rounded-full"
                disabled={!canSend}
                aria-label="Send"
              >
                <ArrowUpIcon />
              </InputGroupButton>
            )}
          </InputGroupAddon>
        </InputGroup>
      </form>
    </div>
  );
}
