import request, { BASE_API } from "./request";
import type {
  CategoryListParams,
  CategoryListResult,
  CreateCategoryParams,
  UpdateCategoryParams,
} from "@/types/category";

export const getCategoriesAPI = (params?: CategoryListParams) => {
  return request<CategoryListResult>({
    url: `${BASE_API}/categories`,
    method: "get",
    params,
  }) as unknown as Promise<CategoryListResult>;
};

export const createCategoryAPI = (data: CreateCategoryParams) => {
  return request({
    url: `${BASE_API}/categories`,
    method: "post",
    data,
  });
};

export const updateCategoryAPI = (data: UpdateCategoryParams) => {
  return request({
    url: `${BASE_API}/categories/${data.id}`,
    method: "put",
    data,
  });
};

export const deleteCategoryAPI = (id: number) => {
  return request({
    url: `${BASE_API}/categories/${id}`,
    method: "delete",
  });
};
