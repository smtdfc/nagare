import {
  post,
  put,
  del,
  get,
} from "@/lib/axios";
import {
  ActivatePluginEndpoint,
  DeactivatePluginEndpoint,
  GetPluginSettingsEndpoint,
  GetPluginSettingsResponse,
  InstallLocalPluginEndpoint,
  InstallLocalPluginRequest,
  InstallLocalPluginResponse,
  InstallPluginEndpoint,
  InstallPluginResponse,
  GetPluginStatusEndpoint,
  GetPluginStatusResponse,
  ListPluginsEndpoint,
  ListPluginsResponse,
  Plugin,
  PluginStatus,
  UpdateLocalPluginEndpoint,
  UpdateLocalPluginRequest,
  UpdateLocalPluginResponse,
  UpdatePluginSettingsEndpoint,
  UpdatePluginSettingsRequest,
  UpdatePluginSettingsResponse,
  UninstallPluginEndpoint,
  UpdatePluginEndpoint,
  UpdatePluginResponse,
} from "@nagare-app/dtos";

export type PluginUploadResponse =
  | InstallPluginResponse
  | UpdatePluginResponse
  | InstallLocalPluginResponse
  | UpdateLocalPluginResponse;

export class PluginService {
  static async list(): Promise<Plugin[]> {
    const resp = await get<ListPluginsResponse>(ListPluginsEndpoint);

    return resp.data.plugins.filter(
      (plugin): plugin is Plugin => plugin !== null,
    );
  }

  static async install(file: File, signature?: File) {
    return PluginService.upload(InstallPluginEndpoint, file, signature);
  }

  static async update(file: File, signature?: File) {
    return PluginService.upload(UpdatePluginEndpoint, file, signature);
  }

  static async installLocal(path: string) {
    const resp = await post<
      InstallLocalPluginRequest,
      InstallLocalPluginResponse
    >(InstallLocalPluginEndpoint, { path });

    return resp.data;
  }

  static async updateLocal(path: string) {
    const resp = await post<
      UpdateLocalPluginRequest,
      UpdateLocalPluginResponse
    >(UpdateLocalPluginEndpoint, { path });

    return resp.data;
  }

  static async activate(id: string) {
    await post(ActivatePluginEndpoint.replace(":id", id), {});
  }

  static async deactivate(id: string) {
    await post(DeactivatePluginEndpoint.replace(":id", id), {});
  }

  static async uninstall(id: string) {
    await del(UninstallPluginEndpoint.replace(":id", id));
  }

  static async getSettings(id: string) {
    const resp = await get<GetPluginSettingsResponse>(
      GetPluginSettingsEndpoint.replace(":id", id),
    );

    return resp.data;
  }

  static async updateSettings(id: string, payload: UpdatePluginSettingsRequest) {
    const resp = await put<
      UpdatePluginSettingsRequest,
      UpdatePluginSettingsResponse
    >(UpdatePluginSettingsEndpoint.replace(":id", id), payload);

    return resp.data;
  }

  static async status(id: string): Promise<PluginStatus | null> {
    const resp = await get<GetPluginStatusResponse>(
      GetPluginStatusEndpoint.replace(":id", id),
    );

    return resp.data.status;
  }

  private static async upload(
    endpoint: string,
    file: File,
    signature?: File,
  ) {
    const form = new FormData();
    form.append("file", file);
    if (signature) {
      form.append("signature", signature);
    }

    const resp = await post<FormData, PluginUploadResponse>(endpoint, form);
    return resp.data;
  }
}
