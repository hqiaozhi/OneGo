export interface GitConfig {
  repoUrl: string;
  privateKey: string;
  publicKey: string;
  branch: string;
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
  authorName?: string;
  authorEmail?: string;
}

export interface GenerateSSHKeyResult {
  publicKey: string;
}
