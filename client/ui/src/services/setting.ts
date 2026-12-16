import { get, put } from "@/lib/axios";
import {
  ConversationSetting,
  ConversationSettingUpdate,
  GetConversationSettingsEndpoint,
  GetConversationSettingsResponse,
  UpdateConversationSettingsEndpoint,
  UpdateConversationSettingsRequest,
  UpdateConversationSettingsResponse,
} from "@nagare-app/dtos";

const emptyConversationSetting: ConversationSetting = {
  default_chat_model: "",
  default_chat_model_provider: "",
  max_output_token: null,
  summary_model: "",
  summary_model_provider: "",
};

export class SettingService {
  static async getConversationSettings(): Promise<ConversationSetting> {
    const resp = await get<GetConversationSettingsResponse>(
      GetConversationSettingsEndpoint,
    );

    return resp.data.conversation_setting ?? emptyConversationSetting;
  }

  static async updateConversationSettings(
    patch: ConversationSettingUpdate,
  ): Promise<ConversationSetting> {
    const resp = await put<
      UpdateConversationSettingsRequest,
      UpdateConversationSettingsResponse
    >(UpdateConversationSettingsEndpoint, { conversation_setting: patch });

    return resp.data.conversation_setting ?? emptyConversationSetting;
  }
}
