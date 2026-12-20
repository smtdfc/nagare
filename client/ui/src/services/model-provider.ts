import { del, get, post, put } from "@/lib/axios";
import {
  AddModelProviderEndpoint,
  AddModelProviderResponse,
  DeleteModelProviderEndpoint,
  GetModelsEndpoint,
  GetModelsResponse,
  ListModelProvidersEndpoint,
  ListModelProvidersResponse,
  ModelProvider,
  ModelProviderCompatible,
  ModelProviderCreate,
  ModelProviderUpdate,
  UpdateModelProviderEndpoint,
  UpdateModelProviderResponse,
} from "@nagare-app/dtos";

export class ModelProviderService {
  static async listModelProviders() {
    try {
      const resp = await get<ListModelProvidersResponse>(
        ListModelProvidersEndpoint,
      );

      return resp.data.model_providers as ModelProvider[];
    } catch (err) {
      throw err;
    }
  }

  static async createModelProvider(request: {
    name: string;
    baseUrl: string;
    apiKey: string;
    compatible: ModelProviderCompatible;
    models?: string[];
  }) {
    const resp = await post<
      { model_provider: ModelProviderCreate },
      AddModelProviderResponse
    >(AddModelProviderEndpoint, {
      model_provider: {
        name: request.name,
        base_url: request.baseUrl,
        api_key: request.apiKey,
        compatible: request.compatible,
        models: request.models,
      } satisfies ModelProviderCreate,
    });

    return resp.data.model_provider as ModelProvider;
  }

  static async updateModelProvider(
    id: string,
    request: {
      name: string;
      baseUrl: string;
      apiKey: string;
      compatible: ModelProviderCompatible;
      models?: string[];
    },
  ) {
    const resp = await put<
      { model_provider: ModelProviderUpdate },
      UpdateModelProviderResponse
    >(UpdateModelProviderEndpoint.replace(":id", id), {
      model_provider: {
        name: request.name,
        base_url: request.baseUrl,
        api_key: request.apiKey,
        compatible: request.compatible,
        models: request.models,
      } satisfies ModelProviderUpdate,
    });

    return resp.data.model_provider as ModelProvider;
  }

  static async deleteModelProvider(id: string) {
    await del(DeleteModelProviderEndpoint.replace(":id", id));
  }

  static async getModels(provider: string) {
    try {
      const resp = await get<GetModelsResponse>(
        GetModelsEndpoint.replace(":id", provider),
      );

      return resp.data.models;
    } catch (err) {
      throw err;
    }
  }
}
