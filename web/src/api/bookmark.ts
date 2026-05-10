import request, { BASE_API } from "./request";
import type {
  BookmarkListParams,
  BookmarkListResult,
  CreateBookmarkParams,
  UpdateBookmarkParams,
  BatchDeleteParams,
  DeleteResult,
  BatchMoveParams,
  BatchUpdateTagsParams,
  ExportBookmarksParams,
  ExportBookmarksResult,
  ImportBookmarksParams,
  ImportResult,
  FetchFaviconResult,
  PublicBookmarksParams,
  PublicBookmarksResult,
  ScanAllFaviconsResult,
  GetScanProgressResult,
  CancelScanResult,
} from "@/types/bookmark";

export const getBookmarksAPI = (params?: BookmarkListParams) => {
  return request<BookmarkListResult>({
    url: `${BASE_API}/bookmarks`,
    method: "get",
    params,
  }) as unknown as Promise<BookmarkListResult>;
};

export const createBookmarkAPI = (data: CreateBookmarkParams) => {
  return request({
    url: `${BASE_API}/bookmarks`,
    method: "post",
    data,
  });
};

export const updateBookmarkAPI = (data: UpdateBookmarkParams) => {
  return request({
    url: `${BASE_API}/bookmarks/${data.id}`,
    method: "put",
    data,
  });
};

export const deleteBookmarkAPI = (id: number) => {
  return request({
    url: `${BASE_API}/bookmarks/${id}`,
    method: "delete",
  });
};

export const visitBookmarkAPI = (id: number) => {
  return request({
    url: `${BASE_API}/bookmarks/${id}/visit`,
    method: "post",
  });
};

export const fetchFaviconAPI = (url: string) => {
  return request<FetchFaviconResult>({
    url: `${BASE_API}/bookmarks/fetch-favicon`,
    method: "post",
    data: { url },
  }) as unknown as Promise<FetchFaviconResult>;
};

export const getPublicBookmarksAPI = (params?: PublicBookmarksParams) => {
  return request<PublicBookmarksResult>({
    url: `${BASE_API}/bookmarks/public`,
    method: "get",
    params,
  }) as unknown as Promise<PublicBookmarksResult>;
};

export const batchDeleteBookmarksAPI = (data: BatchDeleteParams) => {
  return request<DeleteResult>({
    url: `${BASE_API}/bookmarks/batch/delete`,
    method: "delete",
    data,
  }) as unknown as Promise<DeleteResult>;
};

export const deleteAllBookmarksAPI = () => {
  return request<DeleteResult>({
    url: `${BASE_API}/bookmarks/all`,
    method: "delete",
  }) as unknown as Promise<DeleteResult>;
};

export const batchMoveBookmarksAPI = (data: BatchMoveParams) => {
  return request({
    url: `${BASE_API}/bookmarks/batch/move`,
    method: "post",
    data,
  });
};

export const batchUpdateTagsAPI = (data: BatchUpdateTagsParams) => {
  return request({
    url: `${BASE_API}/bookmarks/batch/tags`,
    method: "put",
    data,
  });
};

export const exportBookmarksAPI = (data: ExportBookmarksParams) => {
  return request<ExportBookmarksResult>({
    url: `${BASE_API}/bookmarks/export`,
    method: "post",
    data,
  }) as unknown as Promise<ExportBookmarksResult>;
};

export const importBookmarksAPI = (data: ImportBookmarksParams) => {
  return request<ImportResult>({
    url: `${BASE_API}/bookmarks/import`,
    method: "post",
    data,
  }) as unknown as Promise<ImportResult>;
};

export const scanAllFaviconsAPI = (
  mode: "incremental" | "full" = "incremental",
) => {
  return request<ScanAllFaviconsResult>({
    url: `${BASE_API}/bookmarks/scan-all-favicons`,
    method: "post",
    data: { mode },
  }) as unknown as Promise<ScanAllFaviconsResult>;
};

export const getScanProgressAPI = () => {
  return request<GetScanProgressResult>({
    url: `${BASE_API}/bookmarks/scan-progress`,
    method: "get",
  }) as unknown as Promise<GetScanProgressResult>;
};

export const cancelScanAPI = () => {
  return request<CancelScanResult>({
    url: `${BASE_API}/bookmarks/cancel-scan`,
    method: "post",
  }) as unknown as Promise<CancelScanResult>;
};
