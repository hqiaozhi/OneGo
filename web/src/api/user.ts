import request, { BASE_API } from "./request";

export interface LoginReq {
  username: string;
  password: string;
  totpCode?: string;
  captchaId?: string;
  captcha?: string;
}

export interface LoginRes {
  accessToken: string;
  accessExpire: number;
  username: string;
  is_admin: boolean;
  is_totp_needed: boolean;
}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface LogoutRes {}

export interface RefreshTokenRes {
  accessToken: string;
  accessExpire: number;
}

export interface RegisterReq {
  username: string;
  password: string;
  nickname?: string;
  email?: string;
}

export interface RegisterRes {
  userId: number;
}

export interface GetMyInfoRes {
  id: number;
  username: string;
  nickname: string;
  email: string;
  is_admin: boolean;
  two_factor_enabled: boolean;
  created_at: string;
}

export interface UpdateMyInfoReq {
  nickname?: string;
  email?: string;
}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface UpdateMyInfoRes {}

export interface ChangePasswordReq {
  old_password: string;
  new_password: string;
  confirm_password: string;
}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface ChangePasswordRes {}

export const loginAPI = (data: LoginReq) => {
  return request<LoginRes>({
    url: `${BASE_API}/auth/login`,
    method: "post",
    data,
  }) as unknown as Promise<LoginRes>;
};

export const logoutAPI = () => {
  return request<LogoutRes>({
    url: `${BASE_API}/auth/logout`,
    method: "post",
  }) as unknown as Promise<LogoutRes>;
};

export const refreshTokenAPI = () => {
  return request<RefreshTokenRes>({
    url: `${BASE_API}/auth/refresh-token`,
    method: "post",
  }) as unknown as Promise<RefreshTokenRes>;
};

export const registerAPI = (data: RegisterReq) => {
  return request<RegisterRes>({
    url: `${BASE_API}/auth/register`,
    method: "post",
    data,
  }) as unknown as Promise<RegisterRes>;
};

export const getMyInfoAPI = () => {
  return request<GetMyInfoRes>({
    url: `${BASE_API}/auth/me`,
    method: "get",
  }) as unknown as Promise<GetMyInfoRes>;
};

export const updateMyInfoAPI = (data: UpdateMyInfoReq) => {
  return request<UpdateMyInfoRes>({
    url: `${BASE_API}/auth/me`,
    method: "put",
    data,
  }) as unknown as Promise<UpdateMyInfoRes>;
};

export const changePasswordAPI = (data: ChangePasswordReq) => {
  return request<ChangePasswordRes>({
    url: `${BASE_API}/auth/password`,
    method: "put",
    data,
  }) as unknown as Promise<ChangePasswordRes>;
};

export const setupTOTPAPI = () => {
  return request<{ TOTPSecret: string; QRCodeURL: string }>({
    url: `${BASE_API}/auth/totp/setup`,
    method: "post",
  }) as unknown as Promise<{ TOTPSecret: string; QRCodeURL: string }>;
};

export const enableTOTPAPI = (data: { code: string }) => {
  return request<{ enabled: boolean }>({
    url: `${BASE_API}/auth/totp/enable`,
    method: "post",
    data,
  }) as unknown as Promise<{ enabled: boolean }>;
};

export const verifyTOTPAPI = (data: { code: string }) => {
  return request<{ Verified: boolean }>({
    url: `${BASE_API}/auth/totp/verify`,
    method: "post",
    data,
  }) as unknown as Promise<{ Verified: boolean }>;
};

export interface UserItem {
  id: number;
  username: string;
  nickname: string;
  email: string;
  is_admin: boolean;
  created_at: string;
}

export interface GetUsersRes {
  list: UserItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface GetUserRes {
  id: number;
  username: string;
  nickname: string;
  email: string;
  is_admin: boolean;
  created_at: string;
  updated_at: string;
}

export interface UpdateUserReq {
  id: number;
  nickname?: string;
  email?: string;
}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface UpdateUserRes {}

export interface UpdateUserRoleReq {
  id: number;
  is_admin: boolean;
}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface UpdateUserRoleRes {}

// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface DeleteUserRes {}

export const getUsersAPI = (params?: {
  page?: number;
  page_size?: number;
  keyword?: string;
}) => {
  return request<GetUsersRes>({
    url: `${BASE_API}/users`,
    method: "get",
    params,
  }) as unknown as Promise<GetUsersRes>;
};

export const getUserAPI = (params: { id: number }) => {
  return request<GetUserRes>({
    url: `${BASE_API}/users/:id`,
    method: "get",
    params,
  }) as unknown as Promise<GetUserRes>;
};

export const updateUserAPI = (data: UpdateUserReq) => {
  return request<UpdateUserRes>({
    url: `${BASE_API}/users/${data.id}`,
    method: "put",
    data,
  }) as unknown as Promise<UpdateUserRes>;
};

export const updateUserRoleAPI = (data: UpdateUserRoleReq) => {
  return request<UpdateUserRoleRes>({
    url: `${BASE_API}/users/${data.id}/role`,
    method: "put",
    data,
  }) as unknown as Promise<UpdateUserRoleRes>;
};

export const deleteUserAPI = (params: { id: number }) => {
  return request<DeleteUserRes>({
    url: `${BASE_API}/users/:id`,
    method: "delete",
    params,
  }) as unknown as Promise<DeleteUserRes>;
};
