import { CronJobService } from "@/services/cronjob";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const cronJobsQuery = queryOptions({
  queryKey: ["cronjobs"],
  queryFn: () => CronJobService.list(),
});

export const useCronJobs = () => useQuery(cronJobsQuery);
