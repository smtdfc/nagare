import { del, get, post, put } from "@/lib/axios";
import {
  ConnectMcpServerEndpoint,
  CreateMcpServerEndpoint,
  CreateMcpServerResponse,
  DeleteMcpServerEndpoint,
  DisconnectMcpServerEndpoint,
  GetMcpServerEndpoint,
  GetMcpServerResponse,
  GetMcpServerStatusEndpoint,
  ListMcpServersEndpoint,
  ListMcpServersResponse,
  ListMcpToolsEndpoint,
  ListMcpToolsResponse,
  McpServer,
  McpServerCreate,
  McpServerStatus,
  McpServerUpdate,
  McpTool,
  RefreshMcpToolsEndpoint,
  UpdateMcpServerEndpoint,
  UpdateMcpServerResponse,
} from "@nagare-app/dtos";

export class McpService {
  static async list(): Promise<McpServer[]> {
    const resp = await get<ListMcpServersResponse>(ListMcpServersEndpoint);

    return resp.data.servers.filter(
      (server): server is McpServer => server !== null,
    );
  }

  static async create(request: McpServerCreate) {
    const resp = await post<McpServerCreate, CreateMcpServerResponse>(
      CreateMcpServerEndpoint,
      request,
    );

    return resp.data.server as McpServer;
  }

  static async get(id: string) {
    const resp = await get<GetMcpServerResponse>(
      GetMcpServerEndpoint.replace(":id", id),
    );

    return resp.data.server as McpServer;
  }

  static async update(id: string, request: McpServerUpdate) {
    const resp = await put<McpServerUpdate, UpdateMcpServerResponse>(
      UpdateMcpServerEndpoint.replace(":id", id),
      request,
    );

    return resp.data.server as McpServer;
  }

  static async delete(id: string) {
    await del(DeleteMcpServerEndpoint.replace(":id", id));
  }

  static async connect(id: string) {
    const resp = await post<undefined, McpServerStatus>(
      ConnectMcpServerEndpoint.replace(":id", id),
      undefined,
    );

    return resp.data;
  }

  static async disconnect(id: string) {
    const resp = await post<undefined, McpServerStatus>(
      DisconnectMcpServerEndpoint.replace(":id", id),
      undefined,
    );

    return resp.data;
  }

  static async status(id: string) {
    const resp = await get<McpServerStatus>(
      GetMcpServerStatusEndpoint.replace(":id", id),
    );

    return resp.data;
  }

  static async listTools(id: string): Promise<McpTool[]> {
    const resp = await get<ListMcpToolsResponse>(
      ListMcpToolsEndpoint.replace(":id", id),
    );

    return resp.data.tools.filter((tool): tool is McpTool => tool !== null);
  }

  static async refreshTools(id: string): Promise<McpTool[]> {
    const resp = await post<undefined, ListMcpToolsResponse>(
      RefreshMcpToolsEndpoint.replace(":id", id),
      undefined,
    );

    return resp.data.tools.filter((tool): tool is McpTool => tool !== null);
  }
}
