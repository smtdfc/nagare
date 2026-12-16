import { get } from "@/lib/axios";
import {
  GetSystemStatusEndpoint,
  SystemStatusResponse,
} from "@nagare-app/dtos";

export class SystemStatusService {
  static async getStatus() {
    const resp = await get<SystemStatusResponse>(GetSystemStatusEndpoint);

    return resp.data;
  }
}
