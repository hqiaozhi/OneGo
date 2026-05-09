export interface UserSettings {
  id: number;
  userId: number;
  theme: string;
  viewMode: string;
  createdAt: string;
  updatedAt: string;
}

export interface UpdateUserSettingsParams {
  theme?: string;
  viewMode?: string;
}
