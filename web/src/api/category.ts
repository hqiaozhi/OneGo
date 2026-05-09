import request, { BASE_API } from "./request";
import type {
  Category,
  CategoryListResult,
  CreateCategoryParams,
  UpdateCategoryParams,
} from "@/types/category";

export const getCategoriesAPI = () => {
  return request<CategoryListResult>({
    url: `${BASE_API}/categories`,
    method: "get",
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
