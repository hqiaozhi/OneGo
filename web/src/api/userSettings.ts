import request, { BASE_API } from "./request";
import type {
  UserSettings,
  UpdateUserSettingsParams,
} from "@/types/userSettings";

export const getUserSettingsAPI = () => {
  return request<{ settings: UserSettings }>({
    url: `${BASE_API}/user/settings`,
    method: "get",
  }) as unknown as Promise<{ settings: UserSettings }>;
};

export const updateUserSettingsAPI = (data: UpdateUserSettingsParams) => {
  return request({
    url: `${BASE_API}/user/settings`,
    method: "put",
    data,
  });
};
