import { SessionService } from "@/services/session";
import { Session } from "@nagare-app/dtos";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const sessionsQuery = queryOptions({
  queryKey: ["sessions"],
  queryFn: async (): Promise<Session[]> => {
    const r = await SessionService.listSessions();
    return r;
  },
  staleTime: Infinity,
});

export const useSessions = () => useQuery(sessionsQuery);

export const sessionQuery = (id: string) =>
  queryOptions({
    queryKey: ["session", id],
    queryFn: async (): Promise<Session> => SessionService.getSession(id),
    enabled: Boolean(id),
  });

export const useSession = (id: string) => useQuery(sessionQuery(id));
