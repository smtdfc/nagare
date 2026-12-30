import { useState } from "react";

import {
  ChatInput,
  type ChatInputSubmission,
} from "@/components/chat-input";
import type { ModelData } from "@/types/model";

export default function ChatComposer({
  disabled,
  isStreaming,
  isCancelling,
  modelData,
  onSubmit,
  onCancel,
  onModelChange,
}: {
  disabled: boolean;
  isStreaming: boolean;
  isCancelling: boolean;
  modelData: ModelData;
  onSubmit: (data: ChatInputSubmission) => void;
  onCancel: () => void;
  onModelChange: (modelData: ModelData) => void;
}) {
  const [prompt, setPrompt] = useState("");

  return (
    <ChatInput
      value={prompt}
      onValueChange={setPrompt}
      onSubmit={onSubmit}
      onCancel={onCancel}
      onModelChange={onModelChange}
      disabled={disabled}
      isStreaming={isStreaming}
      isCancelling={isCancelling}
      modelData={modelData}
    />
  );
}
