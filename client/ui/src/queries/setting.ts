import { SettingService } from "@/services/setting";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const conversationSettingQuery = queryOptions({
  queryKey: ["settings", "conversation"],
  queryFn: SettingService.getConversationSettings,
  staleTime: Infinity,
});

export const useConversationSetting = () => useQuery(conversationSettingQuery);
