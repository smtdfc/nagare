import { getAuthToken } from "@/lib/auth";
import { post } from "@/lib/axios";
import {
  VerifyAuthEndpoint,
  VerifyAuthRequest,
  VerifyAuthResponse,
} from "@nagare-app/dtos";

export class AuthService {
  static async isAuthenticated() {
    const token = await getAuthToken();
    try {
      const resp = await post<VerifyAuthRequest, VerifyAuthResponse>(
        VerifyAuthEndpoint,
        { token: token! },
      );

      return resp.data.valid;
    } catch (err) {
      return false;
    }
  }
}
