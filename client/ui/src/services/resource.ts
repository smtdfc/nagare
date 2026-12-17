import { getAxiosInstance, post } from "@/lib/axios";
import {
  GetResourceContentEndpoint,
  Resource,
  UploadResourceEndpoint,
  UploadResourceResponse,
} from "@nagare-app/dtos";

export class ResourceService {
  static async uploadImage(file: File): Promise<Resource> {
    const formData = new FormData();
    formData.append("file", file);

    const resp = await post<FormData, UploadResourceResponse>(
      UploadResourceEndpoint,
      formData,
      {
        headers: { "Content-Type": "multipart/form-data" },
      },
    );

    return resp.data.resource as Resource;
  }

  static async fetchContentObjectURL(resourceId: string): Promise<string> {
    const instance = await getAxiosInstance();
    const resp = await instance.get(
      GetResourceContentEndpoint.replace(":id", resourceId),
      { responseType: "blob" },
    );
    return URL.createObjectURL(resp.data as Blob);
  }

  static contentURL(resourceId: string): string {
    return GetResourceContentEndpoint.replace(":id", resourceId);
  }
}
