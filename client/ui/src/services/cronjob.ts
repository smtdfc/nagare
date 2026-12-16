import { del, get, patch } from "@/lib/axios";
import {
  CronJob,
  DeleteCronJobEndpoint,
  ListCronJobsEndpoint,
  ListCronJobsResponse,
  UpdateCronJobStatusEndpoint,
  UpdateCronJobStatusRequest,
  UpdateCronJobStatusResponse,
} from "@nagare-app/dtos";

export class CronJobService {
  static async list(sessionID?: string) {
    const resp = await get<ListCronJobsResponse>(
      ListCronJobsEndpoint,
      sessionID ? { params: { sessionId: sessionID } } : undefined,
    );

    return resp.data.cronjobs.filter(
      (cronjob): cronjob is CronJob => cronjob !== null,
    );
  }

  static async updateStatus(id: string, isActive: boolean) {
    const resp = await patch<
      UpdateCronJobStatusRequest,
      UpdateCronJobStatusResponse
    >(UpdateCronJobStatusEndpoint.replace(":id", id), {
      is_active: isActive,
    });

    return resp.data.cronjob as CronJob;
  }

  static async delete(id: string) {
    await del<unknown>(DeleteCronJobEndpoint.replace(":id", id));
  }
}
