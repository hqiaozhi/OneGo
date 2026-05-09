export interface Category {
  id: number;
  userId: number;
  parentId: number;
  name: string;
  icon: string;
  sort: number;
  createdAt: string;
  updatedAt: string;
}

export interface CategoryListParams {
  page?: number;
  pageSize?: number;
}

export interface CategoryListResult {
  list: Category[];
  total: number;
  page: number;
  pageSize: number;
}

export interface CreateCategoryParams {
  parentId?: number;
  name: string;
  icon?: string;
  sort?: number;
}

export interface UpdateCategoryParams extends Partial<CreateCategoryParams> {
  id: number;
}
