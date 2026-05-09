import request, { BASE_API } from "./request";
import type {
  GitConfigResult,
  GitStatus,
  GitHistoryResult,
  GitSyncParams,
  GitSyncResult,
  GitRollbackParams,
  UpdateGitConfigParams,
  GenerateSSHKeyResult,
  GenerateSSHKeyParams,
  TestGitConnectionParams,
  TestGitConnectionResult,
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

export const generateSSHKeyAPI = (data?: GenerateSSHKeyParams) => {
  return request<GenerateSSHKeyResult>({
    url: `${BASE_API}/git/ssh-key`,
    method: "post",
    data,
  }) as unknown as Promise<GenerateSSHKeyResult>;
};

export const testGitConnectionAPI = (data: TestGitConnectionParams) => {
  return request<TestGitConnectionResult>({
    url: `${BASE_API}/git/test-connection`,
    method: "post",
    data,
  }) as unknown as Promise<TestGitConnectionResult>;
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
