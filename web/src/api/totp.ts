import request, { BASE_API } from "./request";

interface StatusResponse {
  enabled: boolean;
  message: string;
}

interface SetupResponse {
  totpSecret: string;
  qrCodeURL: string;
}

interface EnableResponse {
  enabled: boolean;
}

interface DisableResponse {
  success: boolean;
  message: string;
}

interface VerifyResponse {
  verified: boolean;
  accessToken?: string;
}

export const getTotpStatusAPI = () => {
  return request<StatusResponse>({
    url: `${BASE_API}/auth/totp/status`,
    method: "get",
  }) as unknown as Promise<StatusResponse>;
};

export const setupTotpAPI = () => {
  return request<SetupResponse>({
    url: `${BASE_API}/auth/totp/setup`,
    method: "post",
  }) as unknown as Promise<SetupResponse>;
};

export const enableTotpAPI = (data: { code: string }) => {
  return request<EnableResponse>({
    url: `${BASE_API}/auth/totp/enable`,
    method: "post",
    data,
  }) as unknown as Promise<EnableResponse>;
};

export const disableTotpAPI = (data: { code: string; password: string }) => {
  return request<DisableResponse>({
    url: `${BASE_API}/auth/totp/disable`,
    method: "post",
    data,
  }) as unknown as Promise<DisableResponse>;
};

export const verifyTotpCodeAPI = (data: { code: string }) => {
  return request<VerifyResponse>({
    url: `${BASE_API}/auth/totp/verify`,
    method: "post",
    data,
  }) as unknown as Promise<VerifyResponse>;
};
