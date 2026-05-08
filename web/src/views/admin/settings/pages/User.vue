<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="user-management">
    <el-card class="user-list-card">
      <template #header>
        <div class="card-header">
          <span>{{ isAdmin ? "用户列表" : "个人信息" }}</span>
        </div>
      </template>

      <el-table
        v-if="isAdmin"
        :data="sortedUserList"
        v-loading="loading"
        stripe
      >
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="is_admin" label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_admin ? 'danger' : 'info'">
              {{ row.is_admin ? "管理员" : "普通用户" }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="handleEditUser(row)">
              编辑
            </el-button>
            <el-button
              type="danger"
              size="small"
              :disabled="row.id === currentUserId"
              @click="handleDeleteUser(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-form
        v-else
        :model="userForm"
        :rules="userFormRules"
        ref="userFormRef"
        label-width="100px"
      >
        <el-form-item label="用户名">
          <el-input v-model="userForm.username" disabled />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="userForm.nickname" placeholder="请输入昵称" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="userForm.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="两步验证">
          <el-tag :type="userForm.two_factor_enabled ? 'success' : 'info'">
            {{ userForm.two_factor_enabled ? "已启用" : "未启用" }}
          </el-tag>
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            @click="handleUpdateProfile"
            :loading="saving"
          >
            保存修改
          </el-button>
          <el-button @click="openPasswordDialog()">修改密码</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-dialog v-model="showEditDialog" title="编辑用户" width="450px">
      <el-form
        :model="editForm"
        :rules="editFormRules"
        ref="editFormRef"
        label-width="80px"
      >
        <el-form-item label="用户名">
          <el-input v-model="editForm.username" disabled />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="editForm.nickname" placeholder="请输入昵称" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="editForm.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="角色">
          <el-switch
            v-model="editForm.is_admin"
            active-text="管理员"
            inactive-text="普通用户"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSaveUser" :loading="saving"
            >保存</el-button
          >
        </el-form-item>
      </el-form>
    </el-dialog>

    <el-dialog v-model="showPasswordDialog" title="修改密码" width="400px">
      <el-form
        :model="passwordForm"
        :rules="passwordRules"
        ref="passwordFormRef"
      >
        <el-form-item label="旧密码" prop="old_password" v-if="isSelfPassword">
          <el-input
            v-model="passwordForm.old_password"
            type="password"
            show-password
          />
        </el-form-item>
        <el-form-item label="新密码" prop="new_password">
          <el-input
            v-model="passwordForm.new_password"
            type="password"
            show-password
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirm_password">
          <el-input
            v-model="passwordForm.confirm_password"
            type="password"
            show-password
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPasswordDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleChangePassword"
          :loading="changingPassword"
        >
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from "vue";
import {
  ElMessage,
  ElMessageBox,
  type FormInstance,
  type FormRules,
  type FormValidateCallback,
} from "element-plus";
import {
  getMyInfoAPI,
  updateMyInfoAPI,
  changePasswordAPI,
  getUsersAPI,
  updateUserAPI,
  updateUserRoleAPI,
  deleteUserAPI,
  type UserItem,
} from "@/api/user";

const loading = ref(false);
const saving = ref(false);
const changingPassword = ref(false);
const showEditDialog = ref(false);
const showPasswordDialog = ref(false);
const userList = ref<UserItem[]>([]);
const currentUserId = ref(0);
const isAdmin = ref(false);
const isSelfPassword = ref(true);

const sortedUserList = computed(() => {
  return [...userList.value].sort((a, b) => {
    if (a.is_admin && !b.is_admin) return -1;
    if (!a.is_admin && b.is_admin) return 1;
    return 0;
  });
});

const userForm = reactive({
  username: "",
  nickname: "",
  email: "",
  two_factor_enabled: false,
});

const editForm = reactive({
  id: 0,
  username: "",
  nickname: "",
  email: "",
  is_admin: false,
});

const passwordForm = reactive({
  old_password: "",
  new_password: "",
  confirm_password: "",
});

const passwordFormRef = ref<FormInstance>();
const userFormRef = ref<FormInstance>();
const editFormRef = ref<FormInstance>();

const validateEmail = (
  _rule: unknown,
  value: string,
  callback: (error?: Error) => void,
) => {
  if (value && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) {
    callback(new Error("请输入正确的邮箱格式"));
  } else {
    callback();
  }
};

const userFormRules: FormRules = {
  email: [{ validator: validateEmail, trigger: "blur" }],
};

const editFormRules: FormRules = {
  email: [{ validator: validateEmail, trigger: "blur" }],
};

const validateConfirmPassword = (
  _rule: unknown,
  value: string,
  callback: FormValidateCallback,
) => {
  if (value !== passwordForm.new_password) {
    callback(false);
  } else {
    callback(true);
  }
};

const passwordRules: FormRules = {
  old_password: [{ required: true, message: "请输入旧密码", trigger: "blur" }],
  new_password: [
    { required: true, message: "请输入新密码", trigger: "blur" },
    {
      min: 6,
      max: 255,
      message: "密码长度在 6 到 255 个字符",
      trigger: "blur",
    },
  ],
  confirm_password: [
    { required: true, message: "请再次输入新密码", trigger: "blur" },
    { validator: validateConfirmPassword, trigger: "blur" },
  ],
};

onMounted(() => {
  loadCurrentUserInfo();
});

const loadCurrentUserInfo = async () => {
  try {
    const res = await getMyInfoAPI();
    currentUserId.value = res.id;
    isAdmin.value = res.is_admin;

    userForm.username = res.username;
    userForm.nickname = res.nickname || "";
    userForm.email = res.email || "";
    userForm.two_factor_enabled = res.two_factor_enabled;

    if (isAdmin.value) {
      loadUserList();
    }
  } catch {
    ElMessage.error("获取用户信息失败");
  }
};

const loadUserList = async () => {
  loading.value = true;
  try {
    const res = await getUsersAPI();
    userList.value = res.list || [];
  } catch {
    ElMessage.error("获取用户列表失败");
  } finally {
    loading.value = false;
  }
};

const handleEditUser = (user: UserItem) => {
  editForm.id = user.id;
  editForm.username = user.username;
  editForm.nickname = user.nickname || "";
  editForm.email = user.email || "";
  editForm.is_admin = user.is_admin;
  showEditDialog.value = true;
};

const handleSaveUser = async () => {
  if (!editFormRef.value) return;

  await editFormRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true;
      try {
        if (editForm.id === currentUserId.value) {
          await updateMyInfoAPI({
            nickname: editForm.nickname,
            email: editForm.email,
          });
          userForm.nickname = editForm.nickname;
          userForm.email = editForm.email;
        } else {
          await updateUserAPI({
            id: editForm.id,
            nickname: editForm.nickname,
            email: editForm.email,
          });
          if (
            editForm.is_admin !==
            userList.value.find((u) => u.id === editForm.id)?.is_admin
          ) {
            await updateUserRoleAPI({
              id: editForm.id,
              is_admin: editForm.is_admin,
            });
          }
          loadUserList();
        }
        ElMessage.success("保存成功");
        showEditDialog.value = false;
      } catch {
        ElMessage.error("保存失败");
      } finally {
        saving.value = false;
      }
    }
  });
};

const handleDeleteUser = async (user: UserItem) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除用户 "${user.username}" 吗？`,
      "提示",
      {
        confirmButtonText: "确定",
        cancelButtonText: "取消",
        type: "warning",
      },
    );

    await deleteUserAPI({ id: user.id });
    ElMessage.success("删除成功");
    loadUserList();
  } catch (e) {
    if (e !== "cancel") {
      ElMessage.error("删除失败");
    }
  }
};

const handleUpdateProfile = async () => {
  if (!userFormRef.value) return;

  await userFormRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true;
      try {
        await updateMyInfoAPI({
          nickname: userForm.nickname,
          email: userForm.email,
        });
        ElMessage.success("保存成功");
      } catch {
        ElMessage.error("保存失败");
      } finally {
        saving.value = false;
      }
    }
  });
};

const openPasswordDialog = () => {
  passwordForm.old_password = "";
  passwordForm.new_password = "";
  passwordForm.confirm_password = "";
  isSelfPassword.value = true;
  showPasswordDialog.value = true;
};

const handleChangePassword = async () => {
  if (!passwordFormRef.value) return;

  await passwordFormRef.value.validate(async (valid) => {
    if (valid) {
      changingPassword.value = true;
      try {
        await changePasswordAPI({
          old_password: passwordForm.old_password,
          new_password: passwordForm.new_password,
          confirm_password: passwordForm.confirm_password,
        });
        ElMessage.success("密码修改成功");
        showPasswordDialog.value = false;
        passwordForm.old_password = "";
        passwordForm.new_password = "";
        passwordForm.confirm_password = "";
      } catch {
        ElMessage.error("密码修改失败");
      } finally {
        changingPassword.value = false;
      }
    }
  });
};
</script>

<style scoped>
.user-management {
  padding: 20px;
  height: 100%;
  box-sizing: border-box;
  overflow-y: auto;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header span {
  font-weight: bold;
  font-size: 16px;
}

.user-info-card {
  max-width: 600px;
}
</style>
