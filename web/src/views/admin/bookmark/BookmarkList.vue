<template>
  <div class="bookmark-list">
    <div class="header">
      <h2>书签管理</h2>
      <div class="actions">
        <el-button type="primary" @click="handleCreate">新建书签</el-button>
        <el-button @click="handleImport">导入书签</el-button>
        <el-button @click="handleExport">导出书签</el-button>
        <el-button @click="handleScanAllFavicons">扫描全部图标</el-button>
        <el-button
          type="danger"
          :disabled="selectedIds.length === 0"
          @click="handleBatchDelete"
          >批量删除</el-button
        >
        <el-button type="danger" @click="handleDeleteAll">全部删除</el-button>
      </div>
    </div>

    <div class="filter-bar">
      <el-select
        v-model="filterCategory"
        placeholder="选择分类"
        clearable
        filterable
        @change="handleCategoryChange"
        style="width: 150px"
      >
        <el-option label="全部" value="" />
        <el-option
          v-for="cat in categories"
          :key="cat.id"
          :label="cat.name"
          :value="cat.id"
        />
      </el-select>
      <el-input
        v-model="keyword"
        placeholder="搜索书签名称..."
        clearable
        @input="handleInput"
        @keyup="handleKeyUp"
        @clear="handleClear"
        class="search-input"
      />
      <el-button type="primary" @click="doSearch">搜索</el-button>
      <el-button @click="loadBookmarks">刷新</el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="bookmarks"
      @selection-change="handleSelectionChange"
      style="width: 100%"
      class="bookmark-table"
    >
      <el-table-column type="selection" width="55" />
      <el-table-column prop="name" label="名称" min-width="150">
        <template #default="{ row }">
          <div class="cell-text">{{ row.name }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="categoryName" label="分类" width="120">
        <template #default="{ row }">
          <el-tag v-if="row.categoryName" size="small" type="info">{{
            row.categoryName
          }}</el-tag>
          <span v-else style="color: #999">-</span>
        </template>
      </el-table-column>
      <el-table-column prop="url" label="链接" min-width="250">
        <template #default="{ row }">
          <a
            :href="row.url"
            target="_blank"
            @click="handleVisit(row)"
            class="cell-text link-text"
            >{{ row.url }}</a
          >
        </template>
      </el-table-column>
      <el-table-column prop="description" label="描述" min-width="180">
        <template #default="{ row }">
          <div class="cell-text">{{ row.description || "-" }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="tags" label="标签" min-width="150">
        <template #default="{ row }">
          <div class="cell-text">{{ row.tags || "-" }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="visitCount" label="访问次数" width="100" />
      <el-table-column label="是否公开" width="100">
        <template #default="{ row }">
          <el-switch
            :model-value="row.isPublic"
            @change="handleTogglePublic(row)"
            size="small"
          />
        </template>
      </el-table-column>
      <el-table-column label="操作" width="260">
        <template #default="{ row }">
          <el-button size="small" @click="handleView(row)">查看</el-button>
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
        @current-change="loadBookmarks"
        @size-change="loadBookmarks"
      />
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑书签' : '新建书签'"
      width="500px"
    >
      <el-form :model="form" label-width="80px">
        <el-form-item label="分类">
          <el-select
            v-model="form.categoryId"
            placeholder="选择分类"
            filterable
            clearable
          >
            <el-option
              v-for="cat in categories"
              :key="cat.id"
              :label="cat.name"
              :value="cat.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="请输入名称" />
        </el-form-item>
        <el-form-item label="链接">
          <el-input v-model="form.url" placeholder="请输入链接" />
          <el-button @click="handleFetchFavicon" style="margin-top: 10px"
            >获取Favicon</el-button
          >
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="form.description"
            type="textarea"
            placeholder="请输入描述"
          />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="请输入图标URL" />
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="多个标签用逗号分隔" />
        </el-form-item>
        <el-form-item label="是否公开">
          <el-switch v-model="form.isPublic" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importDialogVisible" title="导入书签" width="650px">
      <el-form label-width="80px">
        <el-form-item label="目标分类">
          <el-select
            v-model="importCategoryId"
            placeholder="选择分类（可选）"
            style="width: 100%"
            filterable
            clearable
          >
            <el-option label="自动分类" :value="0" />
            <el-option
              v-for="cat in categories"
              :key="cat.id"
              :label="cat.name"
              :value="cat.id"
            />
          </el-select>
          <div class="form-tip">
            <el-icon style="margin-right: 4px"><InfoFilled /></el-icon>
            <span style="font-size: 12px; color: #909399">
              选择"自动分类"时：将根据书签文件中的分类信息自动创建和分配分类；没有分类的书签将自动归类到"未分类"
            </span>
          </div>
        </el-form-item>
        <el-form-item label="导入方式">
          <el-radio-group v-model="importMode">
            <el-radio value="paste">粘贴内容</el-radio>
            <el-radio value="file">选择文件</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="格式" v-if="importMode === 'paste'">
          <el-select v-model="importFormat">
            <el-option label="HTML" value="html" />
            <el-option label="JSON" value="json" />
            <el-option label="YAML" value="yaml" />
          </el-select>
        </el-form-item>
        <el-form-item label="内容" v-if="importMode === 'paste'">
          <el-input
            v-model="importData"
            type="textarea"
            :rows="10"
            placeholder="粘贴书签内容"
          />
        </el-form-item>
        <el-form-item label="文件" v-if="importMode === 'file'">
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :show-file-list="false"
            :on-change="handleFileChange"
            :limit="1"
            accept=".html,.json,.yaml,.yml"
          >
            <el-button type="primary">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                支持 HTML、JSON、YAML 格式，文件大小不超过 10MB
              </div>
            </template>
          </el-upload>
          <div v-if="selectedFileName" class="selected-file">
            <el-tag
              closable
              @close="clearSelectedFile"
              style="margin-top: 10px"
            >
              {{ selectedFileName }}
            </el-tag>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="importDialogVisible = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleImportSubmit"
          :disabled="!canImport"
          >导入</el-button
        >
      </template>
    </el-dialog>

    <el-dialog v-model="viewDialogVisible" title="查看书签详情" width="600px">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="名称">
          {{ viewBookmark.name }}
        </el-descriptions-item>
        <el-descriptions-item label="分类">
          <el-tag v-if="viewBookmark.categoryName" size="small" type="info">{{
            viewBookmark.categoryName
          }}</el-tag>
          <span v-else style="color: #999">-</span>
        </el-descriptions-item>
        <el-descriptions-item label="链接">
          <el-link :href="viewBookmark.url" target="_blank" type="primary">{{
            viewBookmark.url
          }}</el-link>
        </el-descriptions-item>
        <el-descriptions-item label="描述">
          {{ viewBookmark.description || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="图标" v-if="viewBookmark.icon">
          <img :src="viewBookmark.icon" alt="图标" class="detail-icon" />
        </el-descriptions-item>
        <el-descriptions-item label="标签">
          {{ viewBookmark.tags || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="访问次数">
          {{ viewBookmark.visitCount }}
        </el-descriptions-item>
        <el-descriptions-item label="是否公开">
          <el-tag :type="viewBookmark.isPublic ? 'success' : 'info'">
            {{ viewBookmark.isPublic ? "是" : "否" }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">
          {{ viewBookmark.createdAt || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="更新时间">
          {{ viewBookmark.updatedAt || "-" }}
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="viewDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="handleEditFromView">编辑</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="exportDialogVisible" title="导出书签" width="500px">
      <el-form label-width="100px">
        <el-form-item label="导出范围">
          <el-radio-group v-model="exportScope">
            <el-radio value="selected">导出选中的书签</el-radio>
            <el-radio value="all">导出全部书签</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="导出格式">
          <el-radio-group v-model="exportFormat">
            <el-radio value="json">JSON</el-radio>
            <el-radio value="html">HTML</el-radio>
            <el-radio value="yaml">YAML</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="exportDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleExportSubmit">导出</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="scanModeDialogVisible"
      title="选择扫描模式"
      width="500px"
    >
      <div style="padding: 20px 0">
        <p style="margin-bottom: 20px">请选择扫描模式：</p>
        <div style="margin-bottom: 16px">
          <el-radio-group v-model="scanMode">
            <el-radio value="incremental">
              <div style="font-weight: 600">增量扫描</div>
              <div style="font-size: 12px; color: #909399; margin-top: 4px">
                只扫描没有图标的书签
              </div>
            </el-radio>
            <el-radio value="full">
              <div style="font-weight: 600">全量扫描</div>
              <div style="font-size: 12px; color: #909399; margin-top: 4px">
                重新扫描所有书签的图标
              </div>
            </el-radio>
          </el-radio-group>
        </div>
      </div>
      <template #footer>
        <el-button @click="scanModeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmScan">开始扫描</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="scanProgressDialogVisible"
      title="扫描书签图标"
      width="500px"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <div v-if="scanProgress">
        <div class="scan-status">
          <el-tag
            :type="
              scanProgress.status === 'completed'
                ? 'success'
                : scanProgress.status === 'failed'
                  ? 'danger'
                  : scanProgress.status === 'cancelled'
                    ? 'info'
                    : 'primary'
            "
          >
            {{
              scanProgress.status === "pending"
                ? "等待中"
                : scanProgress.status === "running"
                  ? "扫描中"
                  : scanProgress.status === "completed"
                    ? "已完成"
                    : scanProgress.status === "cancelled"
                      ? "已取消"
                      : "失败"
            }}
          </el-tag>
        </div>

        <el-progress
          :percentage="
            scanProgress.totalCount > 0
              ? Math.round(
                  (scanProgress.currentIndex / scanProgress.totalCount) * 100,
                )
              : 0
          "
          :status="
            scanProgress.status === 'completed'
              ? 'success'
              : scanProgress.status === 'failed'
                ? 'exception'
                : undefined
          "
        />

        <div class="scan-details">
          <div class="scan-detail-item">
            <span>总数：</span>
            <span>{{ scanProgress.totalCount }}</span>
          </div>
          <div class="scan-detail-item">
            <span>成功：</span>
            <span style="color: #67c23a">{{ scanProgress.scannedCount }}</span>
          </div>
          <div class="scan-detail-item">
            <span>失败：</span>
            <span style="color: #f56c6c">{{ scanProgress.failedCount }}</span>
          </div>
        </div>

        <div v-if="scanProgress.currentUrl" class="scan-current-url">
          <span>当前：</span>
          <span>{{ scanProgress.currentUrl }}</span>
        </div>

        <div v-if="scanProgress.error" class="scan-error">
          <el-alert type="error" :title="scanProgress.error" show-icon />
        </div>
      </div>

      <template #footer>
        <el-button
          v-if="
            scanProgress &&
            (scanProgress.status === 'pending' ||
              scanProgress.status === 'running')
          "
          type="danger"
          @click="handleCancelScan"
        >
          取消扫描
        </el-button>
        <el-button
          v-if="
            scanProgress &&
            (scanProgress.status === 'completed' ||
              scanProgress.status === 'cancelled' ||
              scanProgress.status === 'failed')
          "
          @click="scanProgressDialogVisible = false"
        >
          关闭
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, onUnmounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { InfoFilled } from "@element-plus/icons-vue";
import {
  getBookmarksAPI,
  createBookmarkAPI,
  updateBookmarkAPI,
  deleteBookmarkAPI,
  visitBookmarkAPI,
  fetchFaviconAPI,
  exportBookmarksAPI,
  importBookmarksAPI,
  batchDeleteBookmarksAPI,
  deleteAllBookmarksAPI,
  scanAllFaviconsAPI,
  getScanProgressAPI,
  cancelScanAPI,
} from "@/api/bookmark";
import { getCategoriesAPI } from "@/api/category";
import type { Bookmark, Category, FetchFaviconResult } from "@/types";
import type { GetScanProgressResult } from "@/types/bookmark";

const keyword = ref("");
const filterCategory = ref<string | number | null>("");
const page = ref(1);
const pageSize = ref(10);
const total = ref(0);
const bookmarks = ref<Bookmark[]>([]);
const categories = ref<Category[]>([]);
const selectedIds = ref<number[]>([]);
const loading = ref(false);

// 防抖定时器
let debounceTimer: number | null = null;

const canImport = computed(() => {
  if (importMode.value === "paste") {
    return importData.value.trim() !== "";
  } else {
    return selectedFileData.value.trim() !== "";
  }
});

const dialogVisible = ref(false);
const isEdit = ref(false);
const form = ref({
  id: 0,
  categoryId: 0,
  name: "",
  url: "",
  description: "",
  icon: "",
  tags: "",
  isPublic: false,
});

const importDialogVisible = ref(false);
const importMode = ref<"paste" | "file">("paste");
const importFormat = ref<"html" | "json" | "yaml">("html");
const importData = ref("");
const importCategoryId = ref(0);
const selectedFileName = ref("");
const selectedFileData = ref("");
const uploadRef = ref<InstanceType<typeof import("element-plus").ElUpload>>();

const viewDialogVisible = ref(false);
const viewBookmark = ref<Bookmark>({
  id: 0,
  userId: 0,
  categoryId: 0,
  categoryName: "",
  name: "",
  url: "",
  description: "",
  icon: "",
  tags: "",
  visitCount: 0,
  isPublic: false,
  sort: 0,
  createdAt: "",
  updatedAt: "",
});

const exportDialogVisible = ref(false);
const exportScope = ref<"selected" | "all">("all");
const exportFormat = ref<"html" | "json" | "yaml">("json");

const scanModeDialogVisible = ref(false);
const scanMode = ref<"incremental" | "full">("incremental");

const scanProgressDialogVisible = ref(false);
const scanProgress = ref<GetScanProgressResult | null>(null);
let scanPollingTimer: number | null = null;

const loadBookmarks = async () => {
  loading.value = true;
  try {
    const res = await getBookmarksAPI({
      keyword: keyword.value,
      categoryId: filterCategory.value
        ? Number(filterCategory.value)
        : undefined,
      page: page.value,
      pageSize: pageSize.value,
    });
    bookmarks.value = res.list;
    total.value = res.total;
  } catch {
    ElMessage.error("加载书签失败");
  } finally {
    loading.value = false;
  }
};

// 立即执行搜索（不防抖）
const doSearch = () => {
  page.value = 1;
  loadBookmarks();
};

// 防抖搜索（用于输入时）
const debouncedSearch = () => {
  if (debounceTimer) {
    clearTimeout(debounceTimer);
  }
  debounceTimer = window.setTimeout(() => {
    doSearch();
  }, 300);
};

// 处理输入事件
const handleInput = () => {
  debouncedSearch();
};

// 处理回车搜索
const handleKeyUp = (e: KeyboardEvent) => {
  if (e.key === "Enter") {
    doSearch();
  }
};

// 处理分类变化
const handleCategoryChange = () => {
  page.value = 1;
  loadBookmarks();
};

const loadCategories = async () => {
  try {
    const res = await getCategoriesAPI({ pageSize: 10000 });
    categories.value = res.list;
  } catch {
    ElMessage.error("加载分类失败");
  }
};

const handleCreate = () => {
  isEdit.value = false;
  form.value = {
    id: 0,
    categoryId:
      categories.value.length > 0 && categories.value[0]
        ? categories.value[0].id
        : 0,
    name: "",
    url: "",
    description: "",
    icon: "",
    tags: "",
    isPublic: false,
  };
  dialogVisible.value = true;
};

const handleView = (row: Bookmark) => {
  viewBookmark.value = { ...row };
  viewDialogVisible.value = true;
};

const handleEditFromView = () => {
  viewDialogVisible.value = false;
  isEdit.value = true;
  form.value = {
    ...viewBookmark.value,
    isPublic: !!viewBookmark.value.isPublic,
  };
  dialogVisible.value = true;
};

const handleEdit = (row: Bookmark) => {
  isEdit.value = true;
  form.value = {
    ...row,
    isPublic: !!row.isPublic,
  };
  dialogVisible.value = true;
};

const handleSubmit = async () => {
  try {
    if (isEdit.value) {
      await updateBookmarkAPI(form.value);
      ElMessage.success("更新成功");
    } else {
      await createBookmarkAPI(form.value);
      ElMessage.success("创建成功");
    }
    dialogVisible.value = false;
    loadBookmarks();
  } catch {
    ElMessage.error("操作失败");
  }
};

const handleDelete = async (row: Bookmark) => {
  try {
    await ElMessageBox.confirm("确定要删除这个书签吗？", "提示", {
      confirmButtonText: "确定",
      cancelButtonText: "取消",
      type: "warning",
    });
    await deleteBookmarkAPI(row.id);
    ElMessage.success("删除成功");
    loadBookmarks();
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("删除失败");
    }
  }
};

const handleBatchDelete = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedIds.value.length} 个书签吗？`,
      "提示",
      {
        confirmButtonText: "确定",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
    const res = await batchDeleteBookmarksAPI({ ids: selectedIds.value });
    ElMessage.success(`批量删除成功，删除了 ${res.deletedCount} 个书签`);
    loadBookmarks();
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("批量删除失败");
    }
  }
};

const handleDeleteAll = async () => {
  try {
    await ElMessageBox.confirm(
      "确定要删除所有书签吗？此操作不可恢复！",
      "警告",
      {
        confirmButtonText: "确定删除",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
    const res = await deleteAllBookmarksAPI();
    ElMessage.success(`成功删除 ${res.deletedCount} 个书签`);
    loadBookmarks();
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("删除失败");
    }
  }
};

const handleVisit = (row: Bookmark) => {
  visitBookmarkAPI(row.id).catch(() => {});
};

const handleTogglePublic = async (row: Bookmark) => {
  try {
    // 切换状态
    const newIsPublic = !row.isPublic;
    await updateBookmarkAPI({
      ...row,
      isPublic: newIsPublic,
    });
    // 更新本地数据
    row.isPublic = newIsPublic;
    ElMessage.success("更新成功");
  } catch {
    ElMessage.error("更新失败");
  }
};

const handleFetchFavicon = async () => {
  if (!form.value.url) {
    ElMessage.warning("请先输入链接");
    return;
  }
  try {
    const result: FetchFaviconResult = await fetchFaviconAPI(form.value.url);
    if (result && result.icon) {
      form.value.icon = result.icon;
      ElMessage.success("获取Favicon成功");
    }
  } catch {
    ElMessage.error("获取Favicon失败");
  }
};

const startScanPolling = async () => {
  if (scanPollingTimer) {
    clearInterval(scanPollingTimer);
  }

  const poll = async () => {
    try {
      const res = await getScanProgressAPI();
      scanProgress.value = res;

      if (
        res.status === "completed" ||
        res.status === "cancelled" ||
        res.status === "failed"
      ) {
        stopScanPolling();
        if (res.status === "completed") {
          ElMessage.success(
            `扫描完成：总共 ${res.totalCount} 个，成功 ${res.scannedCount} 个，失败 ${res.failedCount} 个`,
          );
        } else if (res.status === "cancelled") {
          ElMessage.warning("扫描已取消");
        } else if (res.status === "failed") {
          ElMessage.error(`扫描失败：${res.error}`);
        }
        loadBookmarks();
      }
    } catch (err) {
      stopScanPolling();
      console.error("轮询失败:", err);
    }
  };

  await poll();
  scanPollingTimer = window.setInterval(poll, 1000);
};

const stopScanPolling = () => {
  if (scanPollingTimer) {
    clearInterval(scanPollingTimer);
    scanPollingTimer = null;
  }
};

const handleScanAllFavicons = async () => {
  try {
    // 先检查是否已经有扫描任务在运行
    let existingProgress = null;
    try {
      existingProgress = await getScanProgressAPI();
    } catch {
      // 没有进行中的任务，继续
    }

    // 如果有进行中的任务，直接打开进度界面
    if (
      existingProgress &&
      (existingProgress.status === "pending" ||
        existingProgress.status === "running")
    ) {
      scanProgress.value = existingProgress;
      scanProgressDialogVisible.value = true;
      startScanPolling();
      return;
    }

    // 没有进行中的任务，显示模式选择对话框
    scanMode.value = "incremental";
    scanModeDialogVisible.value = true;
  } catch {
    ElMessage.error("扫描失败");
  }
};

const confirmScan = async () => {
  try {
    scanModeDialogVisible.value = false;
    const res = await scanAllFaviconsAPI(scanMode.value);
    scanProgress.value = {
      ...res,
      status: res.isNewTask ? "pending" : "running",
      scannedCount: 0,
      failedCount: 0,
      currentIndex: 0,
      currentUrl: "",
    };
    scanProgressDialogVisible.value = true;
    startScanPolling();
  } catch {
    ElMessage.error("扫描失败");
  }
};

const handleCancelScan = async () => {
  try {
    await cancelScanAPI();
  } catch (err) {
    console.error("取消扫描失败:", err);
  }
};

const handleSelectionChange = (selection: Bookmark[]) => {
  selectedIds.value = selection.map((b) => b.id);
};

const handleImport = () => {
  importMode.value = "paste";
  importFormat.value = "html";
  importData.value = "";
  importCategoryId.value = 0;
  selectedFileName.value = "";
  selectedFileData.value = "";
  importDialogVisible.value = true;
};

const handleFileChange = (uploadFile: {
  raw?: File;
  name?: string;
  size?: number;
}) => {
  const file = uploadFile.raw;
  if (!file) return;

  // 检查文件大小 (10MB)
  const maxSize = 10 * 1024 * 1024;
  if (file.size > maxSize) {
    ElMessage.error("文件大小不能超过10MB");
    return false;
  }

  selectedFileName.value = file.name;

  // 根据文件扩展名自动选择格式
  const fileName = file.name.toLowerCase();
  if (fileName.endsWith(".html") || fileName.endsWith(".htm")) {
    importFormat.value = "html";
  } else if (fileName.endsWith(".json")) {
    importFormat.value = "json";
  } else if (fileName.endsWith(".yaml") || fileName.endsWith(".yml")) {
    importFormat.value = "yaml";
  }

  // 读取文件内容
  const reader = new FileReader();
  reader.onload = (e) => {
    if (e.target?.result) {
      selectedFileData.value = e.target.result as string;
    }
  };
  reader.onerror = () => {
    ElMessage.error("读取文件失败");
    selectedFileName.value = "";
    selectedFileData.value = "";
  };
  reader.readAsText(file);
  return false; // 阻止默认上传行为
};

const clearSelectedFile = () => {
  selectedFileName.value = "";
  selectedFileData.value = "";
  if (uploadRef.value) {
    uploadRef.value.clearFiles();
  }
};

const handleImportSubmit = async () => {
  try {
    let dataToImport: string;
    if (importMode.value === "paste") {
      dataToImport = importData.value;
    } else {
      dataToImport = selectedFileData.value;
    }

    const res = await importBookmarksAPI({
      format: importFormat.value,
      data: dataToImport,
      categoryId: importCategoryId.value,
    });

    let message = `导入完成：成功 ${res.importedCount} 个`;
    if (res.skippedCount > 0) {
      message += `，跳过 ${res.skippedCount} 个`;
    }

    if (res.errors && res.errors.length > 0) {
      ElMessageBox.alert(
        `${message}\n\n错误详情：\n${res.errors.join("\n")}`,
        "导入结果",
        { confirmButtonText: "确定" },
      );
    } else {
      ElMessage.success(message);
    }

    importDialogVisible.value = false;
    loadBookmarks();
  } catch (error) {
    ElMessage.error(`导入失败：${error}`);
  }
};

const handleExport = () => {
  // 如果选择了书签，默认选择"导出选中"
  if (selectedIds.value.length > 0) {
    exportScope.value = "selected";
  }
  exportDialogVisible.value = true;
};

const handleExportSubmit = async () => {
  // 如果选择"导出选中"但没有选中任何书签，提示用户
  if (exportScope.value === "selected" && selectedIds.value.length === 0) {
    ElMessage.warning("请先选择要导出的书签");
    return;
  }

  try {
    const res = await exportBookmarksAPI({
      format: exportFormat.value,
      ids: exportScope.value === "selected" ? selectedIds.value : undefined,
    });

    // 正确处理响应数据，防止[object Object]问题
    const blob = new Blob([res.data], { type: getBlobType(res.format) });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = res.filename;
    a.click();
    URL.revokeObjectURL(url);

    ElMessage.success("导出成功");
    exportDialogVisible.value = false;
  } catch {
    ElMessage.error("导出失败");
  }
};

const getBlobType = (format: string) => {
  switch (format) {
    case "json":
      return "application/json";
    case "yaml":
      return "text/yaml";
    default:
      return "text/html";
  }
};

// 处理清空搜索
const handleClear = () => {
  keyword.value = "";
  page.value = 1;
  loadBookmarks();
};

// 监听关键词变化
watch(keyword, (newVal) => {
  if (newVal === "") {
    page.value = 1;
    loadBookmarks();
  }
});

onMounted(() => {
  loadCategories();
  loadBookmarks();
});

onUnmounted(() => {
  stopScanPolling();
});
</script>

<style scoped>
.bookmark-list {
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.filter-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
}

.search-input {
  width: 400px;
}

.bookmark-table :deep(.el-table__row) {
  white-space: nowrap;
}

.cell-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}

.link-text {
  color: #409eff;
  text-decoration: none;
}

.link-text:hover {
  text-decoration: underline;
}

.detail-icon {
  width: 48px;
  height: 48px;
  object-fit: contain;
  border-radius: 4px;
  background: #f5f7fa;
  padding: 4px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.form-tip {
  display: flex;
  align-items: flex-start;
  margin-top: 8px;
  padding: 8px 12px;
  background-color: #ecf5ff;
  border-radius: 4px;
}

.form-tip .el-icon {
  color: #409eff;
  margin-top: 2px;
}

.scan-status {
  margin-bottom: 20px;
}

.scan-details {
  display: flex;
  gap: 20px;
  margin: 20px 0;
}

.scan-detail-item {
  font-size: 14px;
}

.scan-current-url {
  margin: 10px 0;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
  font-size: 13px;
  word-break: break-all;
}

.scan-error {
  margin-top: 15px;
}
</style>
