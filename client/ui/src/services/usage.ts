import { get } from "@/lib/axios";
import {
  GetSessionUsageEndpoint,
  GetUsageSummaryEndpoint,
  SessionUsageResponse,
  UsageAggregate,
  UsageSummaryResponse,
} from "@nagare-app/dtos";

export interface UsageSummaryParams {
  from?: string;
  to?: string;
  groupBy?: string;
  providerId?: string;
  model?: string;
  sessionId?: string;
  kind?: string;
}

export class UsageService {
  static async summary(
    params: UsageSummaryParams,
  ): Promise<UsageAggregate[]> {
    const resp = await get<UsageSummaryResponse>(GetUsageSummaryEndpoint, {
      params: {
        from: params.from,
        to: params.to,
        group_by: params.groupBy,
        provider_id: params.providerId,
        model: params.model,
        session_id: params.sessionId,
        kind: params.kind,
      },
    });

    return resp.data.rows.filter(
      (row): row is UsageAggregate => row !== null,
    );
  }

  static async sessionUsage(id: string) {
    const resp = await get<SessionUsageResponse>(
      GetSessionUsageEndpoint.replace(":id", id),
    );

    return resp.data;
  }
}
