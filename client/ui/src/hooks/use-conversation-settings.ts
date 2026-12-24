import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ConversationSetting } from "@nagare-app/dtos";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { useModelProviders, useProviderModels } from "@/queries/model-provider";
import {
  conversationSettingQuery,
  useConversationSetting,
} from "@/queries/setting";
import { SettingService } from "@/services/setting";

export const USE_CONVERSATION_MODEL = "__conversation_model__";

const emptyConversationSetting: ConversationSetting = {
  default_chat_model: "",
  default_chat_model_provider: "",
  max_output_token: null,
  summary_model: "",
  summary_model_provider: "",
};

export function useConversationSettings() {
  const queryClient = useQueryClient();
  const { data, isLoading } = useConversationSetting();
  const [form, setForm] = useState<ConversationSetting>(
    emptyConversationSetting,
  );
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    if (data) {
      setForm(data);
    }
  }, [data]);

  const conversationModels = useProviderModels(
    form.default_chat_model_provider,
  );
  const summaryModels = useProviderModels(form.summary_model_provider);
  const { data: providers = [], isLoading: isLoadingProviders } =
    useModelProviders();

  const handleConversationProviderChange = (providerId: string | null) => {
    setForm((prev) => ({
      ...prev,
      default_chat_model_provider: providerId ?? "",
      default_chat_model: "",
    }));
  };

  const handleConversationModelChange = (model: string | null) => {
    setForm((prev) => ({ ...prev, default_chat_model: model ?? "" }));
  };

  const handleSummaryProviderChange = (providerId: string | null) => {
    if (!providerId || providerId === USE_CONVERSATION_MODEL) {
      setForm((prev) => ({
        ...prev,
        summary_model_provider: "",
        summary_model: "",
      }));
      return;
    }

    setForm((prev) => ({
      ...prev,
      summary_model_provider: providerId,
      summary_model: "",
    }));
  };

  const handleSummaryModelChange = (model: string | null) => {
    setForm((prev) => ({ ...prev, summary_model: model ?? "" }));
  };

  const handleMaxOutputTokenChange = (value: string) => {
    const parsed = Number.parseInt(value, 10);
    setForm((prev) => ({
      ...prev,
      max_output_token: value.trim() === "" || Number.isNaN(parsed) ? null : parsed,
    }));
  };

  const handleSave = async () => {
    setIsSaving(true);
    try {
      const updated = await SettingService.updateConversationSettings(form);
      setForm(updated);
      queryClient.setQueryData(conversationSettingQuery.queryKey, updated);
      toast.add({
        type: "success",
        title: "Saved",
        description: "Conversation settings updated successfully.",
        priority: "high",
      });
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsSaving(false);
    }
  };

  return {
    form,
    providers,
    conversationModels: conversationModels.data ?? [],
    summaryModels: summaryModels.data ?? [],
    isLoading: isLoading || isLoadingProviders,
    isSaving,
    isLoadingConversationModels: conversationModels.isLoading,
    isLoadingSummaryModels: summaryModels.isLoading,
    handleConversationProviderChange,
    handleConversationModelChange,
    handleSummaryProviderChange,
    handleSummaryModelChange,
    handleMaxOutputTokenChange,
    handleSave,
  };
}
