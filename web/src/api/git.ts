import request, { BASE_API } from "./request";
import type {
  GitConfig,
  GitConfigResult,
  GitStatus,
  CommitInfo,
  GitHistoryResult,
  GitSyncParams,
  GitSyncResult,
  GitRollbackParams,
  UpdateGitConfigParams,
  GenerateSSHKeyResult,
} from "@/types/git";

export const getGitConfigAPI = () => {
  return request<GitConfigResult>({
    url: `${BASE_API}/git/config`,
    method: "get",
  }) as unknown as Promise<GitConfigResult>;
};

export const updateGitConfigAPI = (data: UpdateGitConfigParams) => {
  return request({
    url: `${BASE_API}/git/config`,
    method: "put",
    data,
  });
};

export const generateSSHKeyAPI = () => {
  return request<GenerateSSHKeyResult>({
    url: `${BASE_API}/git/ssh-key`,
    method: "post",
  }) as unknown as Promise<GenerateSSHKeyResult>;
};

export const gitSyncAPI = (data?: GitSyncParams) => {
  return request<GitSyncResult>({
    url: `${BASE_API}/git/sync`,
    method: "post",
    data,
  }) as unknown as Promise<GitSyncResult>;
};

export const getGitStatusAPI = () => {
  return request<GitStatus>({
    url: `${BASE_API}/git/status`,
    method: "get",
  }) as unknown as Promise<GitStatus>;
};

export const getGitHistoryAPI = (limit: number = 10) => {
  return request<GitHistoryResult>({
    url: `${BASE_API}/git/history`,
    method: "get",
    params: { limit },
  }) as unknown as Promise<GitHistoryResult>;
};

export const gitRollbackAPI = (data: GitRollbackParams) => {
  return request({
    url: `${BASE_API}/git/rollback`,
    method: "post",
    data,
  });
};
