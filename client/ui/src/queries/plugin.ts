import { PluginService } from "@/services/plugin";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const pluginsQuery = queryOptions({
  queryKey: ["plugins"],
  queryFn: () => PluginService.list(),
});

export const usePlugins = () => useQuery(pluginsQuery);

export const pluginStatusQuery = (id: string) =>
  queryOptions({
    queryKey: ["plugins", id, "status"],
    queryFn: () => PluginService.status(id),
  });

export function usePluginStatus(id: string, enabled: boolean) {
  return useQuery({
    ...pluginStatusQuery(id),
    enabled,
  });
}
