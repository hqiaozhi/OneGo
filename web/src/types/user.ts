export interface UserLoginData {
  username: string;
  password: string;
  rememberMe?: boolean;
}

export interface UserInfo {
  id: number;
  username: string;
  nickname?: string;
  email?: string;
  is_admin: boolean;
  two_factor_enabled?: boolean;
  created_at?: string;
}

export interface UserState {
  token: string | null;
  tokenExpire: number | null;
  userInfo: UserInfo | null;
}
