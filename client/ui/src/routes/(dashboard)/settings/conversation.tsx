import { createFileRoute } from "@tanstack/react-router";
import { Loader2Icon, SaveIcon } from "lucide-react";

import { SettingsHeader } from "@/components/settings-header";
import { Button } from "@/components/ui/button";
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
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import {
  USE_CONVERSATION_MODEL,
  useConversationSettings,
} from "@/hooks/use-conversation-settings";

export const Route = createFileRoute("/(dashboard)/settings/conversation")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Conversation settings",
  },
});

function SelectLoading() {
  return (
    <Loader2Icon className="absolute top-2 right-8 z-10 size-4 animate-spin text-muted-foreground" />
  );
}

function RouteComponent() {
  const {
    form,
    providers,
    conversationModels,
    summaryModels,
    isLoading,
    isSaving,
    isLoadingConversationModels,
    isLoadingSummaryModels,
    handleConversationProviderChange,
    handleConversationModelChange,
    handleSummaryProviderChange,
    handleSummaryModelChange,
    handleMaxOutputTokenChange,
    handleSave,
  } = useConversationSettings();

  const providerItems = providers.map((provider) => ({
    label: provider.name,
    value: provider.id,
  }));
  const conversationModelItems = conversationModels.map((model) => ({
    label: model,
    value: model,
  }));
  const summaryProviderItems = [
    { label: "Use conversation model", value: USE_CONVERSATION_MODEL },
    ...providerItems,
  ];
  const summaryModelItems = summaryModels.map((model) => ({
    label: model,
    value: model,
  }));
  const summaryProviderValue =
    form.summary_model_provider || USE_CONVERSATION_MODEL;

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-2xl flex-col gap-6">
        <SettingsHeader
          title="Conversation settings"
          description="Manage the default models used in conversations."
        />

        {isLoading ? (
          <div className="flex flex-col gap-5">
            <Skeleton className="h-16 rounded-xl" />
            <Skeleton className="h-16 rounded-xl" />
            <Skeleton className="h-16 rounded-xl" />
          </div>
        ) : (
          <div className="flex flex-col gap-5">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="conversation-provider">
                Default conversation provider
              </Label>
              <p className="text-xs text-muted-foreground">
                Select the provider used for new conversations.
              </p>
              <Select
                items={providerItems}
                value={form.default_chat_model_provider || null}
                onValueChange={handleConversationProviderChange}
              >
                <SelectTrigger
                  id="conversation-provider"
                  className="mt-1.5 w-full"
                >
                  <SelectValue placeholder="Select a provider" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {providerItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="conversation-model">
                Default conversation model
              </Label>
              <p className="text-xs text-muted-foreground">
                Select the default model for the chosen provider.
              </p>
              <div className="relative mt-1.5">
                {isLoadingConversationModels && <SelectLoading />}
                <Select
                  items={conversationModelItems}
                  value={form.default_chat_model || null}
                  disabled={
                    isLoadingConversationModels ||
                    !form.default_chat_model_provider ||
                    conversationModelItems.length === 0
                  }
                  onValueChange={handleConversationModelChange}
                >
                  <SelectTrigger id="conversation-model" className="w-full">
                    <SelectValue placeholder="Select a model" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      {conversationModelItems.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                          {item.label}
                        </SelectItem>
                      ))}
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="max-output-token">Max output tokens</Label>
              <Input
                id="max-output-token"
                type="number"
                min={1}
                value={form.max_output_token ?? ""}
                placeholder="16384"
                className="mt-1.5"
                onChange={(event) =>
                  handleMaxOutputTokenChange(event.target.value)
                }
              />
            </div>

            <Separator />

            <div className="flex flex-col gap-1.5">
              <Label className="text-sm font-medium">
                Conversation summarization
              </Label>
              <p className="text-xs text-muted-foreground">
                Choose the model used to summarize conversations when
                compacting. Leave it on the conversation model to reuse the
                model of the current session.
              </p>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="summary-provider">Summary provider</Label>
              <p className="text-xs text-muted-foreground">
                Select the provider for the summarization model.
              </p>
              <Select
                items={summaryProviderItems}
                value={summaryProviderValue}
                onValueChange={handleSummaryProviderChange}
              >
                <SelectTrigger id="summary-provider" className="mt-1.5 w-full">
                  <SelectValue placeholder="Use conversation model" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {summaryProviderItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </div>

            {form.summary_model_provider && (
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="summary-model">Summary model</Label>
                <p className="text-xs text-muted-foreground">
                  Select the model used to summarize the conversation.
                </p>
                <div className="relative mt-1.5">
                  {isLoadingSummaryModels && <SelectLoading />}
                  <Select
                    items={summaryModelItems}
                    value={form.summary_model || null}
                    disabled={
                      isLoadingSummaryModels || summaryModelItems.length === 0
                    }
                    onValueChange={handleSummaryModelChange}
                  >
                    <SelectTrigger id="summary-model" className="w-full">
                      <SelectValue placeholder="Select a model" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {summaryModelItems.map((item) => (
                          <SelectItem key={item.value} value={item.value}>
                            {item.label}
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>
              </div>
            )}

            <div className="flex justify-end pt-5">
              <Button onClick={handleSave} disabled={isSaving}>
                {isSaving ? (
                  <Loader2Icon className="size-4 animate-spin" />
                ) : (
                  <SaveIcon className="size-4" />
                )}
                Save changes
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
