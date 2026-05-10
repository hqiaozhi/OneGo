<template>
  <div class="category-list">
    <div class="header">
      <h2>分类管理</h2>
      <el-button type="primary" @click="handleCreate">新建分类</el-button>
    </div>

    <el-table :data="categories" style="width: 100%">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="sort" label="排序" />
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="handleEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)"
            >删除</el-button
          >
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination-container">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @current-change="loadCategories"
        @size-change="handleSizeChange"
      />
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑分类' : '新建分类'"
      width="500px"
    >
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="请输入名称" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="请输入图标URL" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  getCategoriesAPI,
  createCategoryAPI,
  updateCategoryAPI,
  deleteCategoryAPI,
} from "@/api/category";
import type { Category } from "@/types/category";

const categories = ref<Category[]>([]);
const dialogVisible = ref(false);
const isEdit = ref(false);
const page = ref(1);
const pageSize = ref(10);
const total = ref(0);
const form = ref({
  id: 0,
  name: "",
  icon: "",
  sort: 0,
});

const loadCategories = async () => {
  try {
    const res = await getCategoriesAPI({
      page: page.value,
      pageSize: pageSize.value,
    });
    categories.value = res.list;
    total.value = res.total;
  } catch {
    ElMessage.error("加载分类失败");
  }
};

const handleSizeChange = () => {
  page.value = 1;
  loadCategories();
};

const handleCreate = () => {
  isEdit.value = false;
  form.value = {
    id: 0,
    name: "",
    icon: "",
    sort: 0,
  };
  dialogVisible.value = true;
};

const handleEdit = (row: Category) => {
  isEdit.value = true;
  form.value = { ...row };
  dialogVisible.value = true;
};

const handleSubmit = async () => {
  try {
    if (isEdit.value) {
      await updateCategoryAPI(form.value);
      ElMessage.success("更新成功");
    } else {
      await createCategoryAPI(form.value);
      ElMessage.success("创建成功");
    }
    dialogVisible.value = false;
    loadCategories();
  } catch {
    ElMessage.error("操作失败");
  }
};

const handleDelete = async (row: Category) => {
  try {
    await ElMessageBox.confirm("确定要删除这个分类吗？", "提示", {
      confirmButtonText: "确定",
      cancelButtonText: "取消",
      type: "warning",
    });
    await deleteCategoryAPI(row.id);
    ElMessage.success("删除成功");
    loadCategories();
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("删除失败");
    }
  }
};

onMounted(() => {
  loadCategories();
});
</script>

<style scoped>
.category-list {
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
