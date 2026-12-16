import { ChannelService } from "@/services/channel";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const channelsQuery = queryOptions({
  queryKey: ["channels"],
  queryFn: () => ChannelService.list(),
});

export const useChannels = () => useQuery(channelsQuery);
