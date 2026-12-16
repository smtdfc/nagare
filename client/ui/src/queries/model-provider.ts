import { ModelProviderService } from "@/services/model-provider";
import { ModelProvider } from "@nagare-app/dtos";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const modelProvidersQuery = queryOptions({
  queryKey: ["model-providers"],
  queryFn: async (): Promise<ModelProvider[]> => {
    const r = await ModelProviderService.listModelProviders();
    return r;
  },
  staleTime: Infinity,
});

export const useModelProviders = () => useQuery(modelProvidersQuery);

export const providerModelsQuery = (providerId: string) =>
  queryOptions({
    queryKey: ["model-providers", providerId, "models"],
    queryFn: () => ModelProviderService.getModels(providerId),
    staleTime: 5 * 60 * 1000,
  });

export function useProviderModels(providerId?: string) {
  return useQuery({
    ...providerModelsQuery(providerId ?? ""),
    enabled: !!providerId,
  });
}
