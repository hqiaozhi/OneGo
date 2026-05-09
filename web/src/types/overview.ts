export interface OverviewStats {
  totalUsers: number;
  totalBookmarks: number;
  totalCategories: number;
  publicBookmarks: number;
  totalVisitCount: number;
}

export interface GitStatus {
  synced: boolean;
  status: string;
  lastSync: string;
}

export interface RecentBookmark {
  id: number;
  name: string;
  url: string;
  icon: string;
  visitCount: number;
  createdAt: string;
}

export interface OverviewResult {
  stats: OverviewStats;
  gitStatus: GitStatus;
  recentBookmarks: RecentBookmark[];
  popularBookmarks: RecentBookmark[];
}
