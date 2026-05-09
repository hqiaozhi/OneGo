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

export interface CategoryListResult {
  list: Category[];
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
