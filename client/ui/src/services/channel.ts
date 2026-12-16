import { get, patch } from "@/lib/axios";
import {
  Channel,
  ListChannelsEndpoint,
  ListChannelsResponse,
  UpdateChannelEndpoint,
  UpdateChannelRequest,
  UpdateChannelResponse,
} from "@nagare-app/dtos";

export interface UpdateChannelSettings {
  isActive?: boolean;
  allowMessages?: boolean;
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

    const resp = await patch<UpdateChannelRequest, UpdateChannelResponse>(
      UpdateChannelEndpoint.replace(":id", id),
      body,
    );

    return resp.data.channel as Channel;
  }
}
