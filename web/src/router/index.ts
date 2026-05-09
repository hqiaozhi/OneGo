import {
  type RouteRecordRaw,
  createRouter,
  createWebHistory,
} from "vue-router";
import { setupRouterGuards } from "./guards";

const routes: Array<RouteRecordRaw> = [
  {
    path: "/",
    name: "Index",
    component: () => import("@/views/Index/Index.vue"),
    meta: { title: "首页", hidden: true },
  },
  {
    path: "/login",
    name: "Login",
    component: () => import("@/views/Login/LoginPage.vue"),
    meta: { title: "登录", hidden: true },
  },
  {
    path: "/register",
    name: "Register",
    component: () => import("@/views/Login/RegisterPage.vue"),
    meta: { title: "注册", hidden: true },
  },
  {
    path: "/logout",
    name: "Logout",
    redirect: "/",
    meta: { title: "退出登录", hidden: true },
  },
  {
    path: "/admin",
    name: "Admin",
    component: () => import("@/layouts/MainLayout.vue"),
    meta: { title: "控制台" },
    children: [
      {
        path: "",
        name: "Dashboard",
        component: () => import("@/views/admin/Dashboard/Dashboard.vue"),
        meta: { title: "概览", hideFooter: false },
      },
      {
        path: "settings",
        name: "Settings",
        component: () => import("@/views/admin/settings/index.vue"),
        meta: { title: "系统设置" },
        children: [
          {
            path: "",
            name: "SettingsIndex",
            redirect: "user",
          },
          {
            path: "user",
            name: "SettingsUser",
            component: () => import("@/views/admin/settings/pages/User.vue"),
            meta: { title: "用户管理" },
          },
          {
            path: "totp",
            name: "SettingsTotp",
            component: () => import("@/views/admin/settings/pages/Totp.vue"),
            meta: { title: "两步验证" },
          },
        ],
      },
    ],
  },

  {
    path: "/403",
    name: "Forbidden",
    component: () => import("@/views/Error/403Page.vue"),
    meta: { title: "无权限", hidden: true },
  },
  {
    path: "/:pathMatch(.*)*",
    name: "NotFound",
    component: () => import("@/views/Error/404Page.vue"),
    meta: { title: "页面不存在", hidden: true },
  },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
});

setupRouterGuards(router);

export default router;
