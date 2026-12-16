import { del, get, post, put } from "@/lib/axios";
import {
  ApproveHILEndpoint,
  ApproveHILRequest,
  ApproveHILResponse,
  CancelInvocationEndpoint,
  CancelInvocationResponse,
  CompactSessionEndpoint,
  CompactSessionResponse,
  CreateSessionEndpoint,
  CreateSessionRequest,
  CreateSessionResponse,
  DeleteSessionEndpoint,
  DeleteSessionResponse,
  GetHistoryEndpoint,
  GetHistoryResponse,
  GetSessionEndpoint,
  GetSessionResponse,
  InputMessage,
  ListSessionsEndpoint,
  ListSessionsResponse,
  SendMessageEndpoint,
  SendMessageRequest,
  SendMessageResponse,
  Session,
  SessionCreate,
  RenameSessionEndpoint,
  RenameSessionRequest,
  RenameSessionResponse,
  SwitchModelEndpoint,
  SwitchModelRequest,
  SwitchModelResponse,
  GetConversationSnapshotRequest,
  GetConversationSnapshotResponse,
  GetConversationSnapshotEndpoint,
} from "@nagare-app/dtos";
import { ConversationMessage } from "@/types/conversation-message";

export class SessionService {
  static async listSessions() {
    try {
      const resp = await get<ListSessionsResponse>(ListSessionsEndpoint);

      return resp.data.sessions as Session[];
    } catch (err) {
      throw err;
    }
  }

  static async getSession(id: string) {
    try {
      const resp = await get<GetSessionResponse>(
        GetSessionEndpoint.replace(":id", id),
      );

      return resp.data.session as Session;
    } catch (err) {
      throw err;
    }
  }

  static async createSession(props: SessionCreate) {
    try {
      const resp = await post<CreateSessionRequest, CreateSessionResponse>(
        CreateSessionEndpoint,
        {
          session: props,
        },
      );

      return resp.data.session as Session;
    } catch (err) {
      throw err;
    }
  }

  static async deleteSession(id: string) {
    try {
      const resp = await del<DeleteSessionResponse>(
        DeleteSessionEndpoint.replace(":id", id),
      );

      return resp.data;
    } catch (err) {
      throw err;
    }
  }

  static async getHistory(id: string, cursor?: string | null) {
    try {
      const resp = await get<GetHistoryResponse>(
        GetHistoryEndpoint.replace(":id", id),
        cursor ? { params: { cursor } } : undefined,
      );

      return resp.data.messages as ConversationMessage[];
    } catch (err) {
      throw err;
    }
  }

  static async getSnapshot(id: string, afterSeq?: number) {
    const resp = await get<GetConversationSnapshotResponse>(
      GetConversationSnapshotEndpoint.replace(":id", id),
      afterSeq !== undefined ? { params: { after_seq: afterSeq } } : undefined,
    );

    return resp.data;
  }

  static async sendMessage(id: string, props: InputMessage) {
    try {
      const resp = await post<SendMessageRequest, SendMessageResponse>(
        SendMessageEndpoint.replace(":id", id),
        {
          message: props,
        },
      );

      return resp.data;
    } catch (err) {
      throw err;
    }
  }

  static async renameSession(id: string, title: string) {
    try {
      const resp = await put<RenameSessionRequest, RenameSessionResponse>(
        RenameSessionEndpoint.replace(":id", id),
        { title },
      );

      return resp.data.session as Session;
    } catch (err) {
      throw err;
    }
  }

  static async switchModel(id: string, modelProvider: string, model: string) {
    try {
      const resp = await put<SwitchModelRequest, SwitchModelResponse>(
        SwitchModelEndpoint.replace(":id", id),
        { model, model_provider: modelProvider },
      );

      return resp.data.session as Session;
    } catch (err) {
      throw err;
    }
  }

  static async compactSession(id: string) {
    try {
      const resp = await post<undefined, CompactSessionResponse>(
        CompactSessionEndpoint.replace(":id", id),
        undefined,
      );

      return resp.data;
    } catch (err) {
      throw err;
    }
  }

  static async cancelInvocation(id: string, invokeID: string) {
    try {
      const resp = await post<undefined, CancelInvocationResponse>(
        CancelInvocationEndpoint.replace(":id", id).replace(
          ":invoke_id",
          invokeID,
        ),
        undefined,
      );

      return resp.data;
    } catch (err) {
      throw err;
    }
  }

  static async approveHIL(
    sessionID: string,
    requestID: string,
    approved: boolean,
    reason?: string,
  ) {
    try {
      const resp = await post<ApproveHILRequest, ApproveHILResponse>(
        ApproveHILEndpoint.replace(":id", sessionID).replace(
          ":request_id",
          requestID,
        ),
        { approved, reason },
      );

      return resp.data;
    } catch (err) {
      throw err;
    }
  }
}
