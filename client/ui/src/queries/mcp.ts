import { McpService } from "@/services/mcp";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const mcpServersQuery = queryOptions({
  queryKey: ["mcp-servers"],
  queryFn: () => McpService.list(),
});

export const useMcpServers = () => useQuery(mcpServersQuery);

export const mcpToolsQuery = (id: string) =>
  queryOptions({
    queryKey: ["mcp-servers", id, "tools"],
    queryFn: () => McpService.listTools(id),
  });

export function useMcpTools(id: string, enabled: boolean) {
  return useQuery({
    ...mcpToolsQuery(id),
    enabled,
  });
}
