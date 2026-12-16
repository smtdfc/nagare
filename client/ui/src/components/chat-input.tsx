"use client";

import * as React from "react";
import { ArrowUpIcon, Loader2Icon, PlusIcon, SquareIcon } from "lucide-react";

import { ModelSelect } from "@/components/model-select";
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
  modelData: ModelData;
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

  const canSend = !disabled && value.trim().length > 0;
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

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canSend) {
      return;
    }

    onSubmit?.({ text: value, modelData: currentModelData });
    onValueChange("");
  }

  return (
    <div className={cn("w-full", className)}>
      <form ref={formRef} onSubmit={handleSubmit}>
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
          <InputGroupAddon align="block-end" className="px-3 pb-3">
            <InputGroupButton
              type="button"
              size="icon-sm"
              variant="outline"
              className="rounded-full"
              aria-label="Attach"
            >
              <PlusIcon />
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
