export interface GitConfig {
  repoUrl: string;
  publicKey: string;
  branch: string;
  path: string;
  authorName: string;
  authorEmail: string;
}

export interface GitConfigResult {
  config: GitConfig;
}

export interface GitStatus {
  synced: boolean;
  status: string;
  lastSync: string;
}

export interface CommitInfo {
  hash: string;
  message: string;
  author: string;
  time: string;
}

export interface GitHistoryResult {
  list: CommitInfo[];
}

export interface GitSyncParams {
  message?: string;
}

export interface GitSyncResult {
  success: boolean;
  message: string;
}

export interface GitRollbackParams {
  hash: string;
}

export interface UpdateGitConfigParams {
  repoUrl?: string;
  branch?: string;
  path?: string;
  authorName?: string;
  authorEmail?: string;
}

export interface GenerateSSHKeyResult {
  publicKey: string;
}

export interface GenerateSSHKeyParams {
  authorName?: string;
  authorEmail?: string;
}

export interface TestGitConnectionParams {
  repoUrl: string;
}

export interface TestGitConnectionResult {
  success: boolean;
  message: string;
}
