import { del, get, patch } from "@/lib/axios";
import {
  Channel,
  DeleteChannelEndpoint,
  DeleteChannelResponse,
  ListChannelsEndpoint,
  ListChannelsResponse,
  UpdateChannelEndpoint,
  UpdateChannelRequest,
  UpdateChannelResponse,
} from "@nagare-app/dtos";

export interface UpdateChannelSettings {
  isActive?: boolean;
  allowMessages?: boolean;
  currentProviderId?: string;
  currentModel?: string;
}

export class ChannelService {
  static async list(): Promise<Channel[]> {
    const resp = await get<ListChannelsResponse>(ListChannelsEndpoint);

    return resp.data.channels.filter(
      (channel): channel is Channel => channel !== null,
    );
  }

  static async update(id: string, settings: UpdateChannelSettings) {
    const body: UpdateChannelRequest = {};
    if (settings.isActive !== undefined) {
      body.is_active = settings.isActive;
    }
    if (settings.allowMessages !== undefined) {
      body.allow_messages = settings.allowMessages;
    }
    if (settings.currentProviderId !== undefined) {
      body.current_provider_id = settings.currentProviderId;
    }
    if (settings.currentModel !== undefined) {
      body.current_model = settings.currentModel;
    }

    const resp = await patch<UpdateChannelRequest, UpdateChannelResponse>(
      UpdateChannelEndpoint.replace(":id", id),
      body,
    );

    return resp.data.channel as Channel;
  }

  static async delete(id: string) {
    const resp = await del<DeleteChannelResponse>(
      DeleteChannelEndpoint.replace(":id", id),
    );

    return resp.data;
  }
}
