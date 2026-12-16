"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ChevronDownIcon } from "lucide-react";

import { InputGroupButton } from "@/components/ui/input-group";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { cn } from "@/lib/utils";
import {
  providerModelsQuery,
  useModelProviders,
  useProviderModels,
} from "@/queries/model-provider";
import { ModelData } from "@/types/model";

export type ModelSelectProps = {
  value: ModelData;
  onValueChange: (value: ModelData) => void;
  disabled?: boolean;
  className?: string;
};

export function ModelSelect({
  value,
  onValueChange,
  disabled = false,
  className,
}: ModelSelectProps) {
  const queryClient = useQueryClient();
  const { data: providers = [], isLoading: isLoadingProviders } =
    useModelProviders();

  const currentProvider =
    providers.find((provider) => provider.id === value.provider) ??
    providers[0];

  const { data: models = [], isLoading: isLoadingModels } = useProviderModels(
    currentProvider?.id,
  );

  const currentModel = models.find((model) => model === value.model);

  const providerItems = providers.map((provider) => ({
    label: provider.name,
    value: provider.id,
  }));
  const modelItems = models.map((model) => ({
    label: model,
    value: model,
  }));

  const handleProviderChange = async (providerId: string | null) => {
    if (!providerId) {
      return;
    }

    const providerModels = await queryClient.ensureQueryData(
      providerModelsQuery(providerId),
    );

    onValueChange({
      provider: providerId,
      model: providerModels[0] ?? "",
    });
  };

  const triggerLabel = currentModel ?? "Select model";

  return (
    <Popover>
      <PopoverTrigger
        render={
          <InputGroupButton
            type="button"
            size="sm"
            variant="outline"
            aria-label={`Model: ${triggerLabel}`}
            disabled={disabled}
            className={cn("ml-auto", className)}
          >
            {triggerLabel}
            <ChevronDownIcon />
          </InputGroupButton>
        }
      />
      <PopoverContent align="end" className="w-64 gap-3">
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">
            Provider
          </span>
          <Select
            items={providerItems}
            value={currentProvider?.id ?? null}
            disabled={disabled || isLoadingProviders}
            onValueChange={handleProviderChange}
          >
            <SelectTrigger className="w-full">
              <SelectValue placeholder="Select provider" />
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
          <span className="text-xs font-medium text-muted-foreground">
            Model
          </span>
          <Select
            items={modelItems}
            value={currentModel ?? null}
            disabled={
              disabled ||
              !currentProvider ||
              isLoadingModels ||
              models.length === 0
            }
            onValueChange={(modelId) => {
              if (modelId && currentProvider) {
                onValueChange({ provider: currentProvider.id, model: modelId });
              }
            }}
          >
            <SelectTrigger className="w-full">
              <SelectValue
                placeholder={isLoadingModels ? "Loading..." : "Select model"}
              />
            </SelectTrigger>
            <SelectContent className="w-md">
              <SelectGroup>
                {modelItems.map((item) => (
                  <SelectItem key={item.value} value={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
      </PopoverContent>
    </Popover>
  );
}
