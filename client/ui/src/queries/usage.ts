import { UsageService, type UsageSummaryParams } from "@/services/usage";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const usageSummaryQuery = (params: UsageSummaryParams) =>
  queryOptions({
    queryKey: ["usage-summary", params],
    queryFn: () => UsageService.summary(params),
  });

export function useUsageSummary(params: UsageSummaryParams) {
  return useQuery(usageSummaryQuery(params));
}

export const sessionUsageQuery = (id: string) =>
  queryOptions({
    queryKey: ["sessions", id, "usage"],
    queryFn: () => UsageService.sessionUsage(id),
  });

export function useSessionUsage(id: string, enabled: boolean) {
  return useQuery({
    ...sessionUsageQuery(id),
    enabled,
  });
}
