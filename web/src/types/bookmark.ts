export interface Bookmark {
  id: number;
  userId: number;
  categoryId: number;
  categoryName?: string;
  name: string;
  url: string;
  description: string;
  icon: string;
  tags: string;
  visitCount: number;
  isPublic: boolean | number;
  sort: number;
  createdAt: string;
  updatedAt: string;
}

export interface BookmarkListParams {
  categoryId?: number;
  keyword?: string;
  tags?: string;
  isPublic?: number;
  sortBy?: string;
  sortOrder?: string;
  page?: number;
  pageSize?: number;
}

export interface BookmarkListResult {
  list: Bookmark[];
  total: number;
  page: number;
  pageSize: number;
}

export interface CreateBookmarkParams {
  categoryId: number;
  name: string;
  url: string;
  description?: string;
  icon?: string;
  tags?: string;
  isPublic?: boolean | number;
  sort?: number;
}

export interface UpdateBookmarkParams extends Partial<CreateBookmarkParams> {
  id: number;
}

export interface BatchDeleteParams {
  ids: number[];
}

export interface DeleteResult {
  deletedCount: number;
}

export interface BatchMoveParams {
  ids: number[];
  newCategoryId: number;
}

export interface BatchUpdateTagsParams {
  ids: number[];
  tags: string;
}

export interface ExportBookmarksParams {
  format: "html" | "json" | "yaml";
  ids?: number[];
  categoryId?: number;
}

export interface ExportBookmarksResult {
  data: string;
  filename: string;
  format: string;
}

export interface ImportBookmarksParams {
  format: "html" | "json" | "yaml";
  data: string;
  categoryId?: number;
}

export interface ImportResult {
  importedCount: number;
  skippedCount: number;
  errors: string[];
}

export interface FetchFaviconResult {
  icon: string;
}

export interface PublicBookmarksParams {
  keyword?: string;
  tags?: string;
  sortBy?: string;
  sortOrder?: string;
  page?: number;
  pageSize?: number;
}

export interface PublicBookmarksResult {
  list: Bookmark[];
  total: number;
  page: number;
  pageSize: number;
}

export interface ScanAllFaviconsResult {
  taskId: string;
  isNewTask: boolean;
  totalCount: number;
}

export interface GetScanProgressResult {
  taskId: string;
  status: "pending" | "running" | "completed" | "cancelled" | "failed";
  totalCount: number;
  scannedCount: number;
  failedCount: number;
  currentIndex: number;
  currentUrl: string;
  error?: string;
}

export interface CancelScanResult {
  success: boolean;
}
