# OneGo

一站直达所有链接，极简导航，基于 Go 打造的一站式个人导航页。支持将书签数据同步备份到 Git 仓库和从Git 仓库恢复书签数据到本地。

## 技术栈

### 后端
- **语言**: Go 1.26.0
- **框架**: GoFrame v2.10.0
- **数据库**: SQLite
- **认证**: JWT, TOTP 双因素认证
- **Git 集成**: go-git

### 前端
- **框架**: Vue 3
- **语言**: TypeScript
- **构建工具**: Vite (Rolldown)
- **UI 组件库**: Element Plus
- **状态管理**: Pinia
- **路由**: Vue Router

## 功能特性

### 核心功能
- 📌 **书签管理**: 创建、编辑、删除、搜索书签
- 📂 **分类管理**: 自定义书签分类
- 🎨 **主题切换**: 支持深色/浅色模式
- 🔍 **快速搜索**: 实时搜索书签
- 🏷️ **标签管理**: 为书签添加标签
- 📥 **导入导出**: 支持书签导入导出
- 🎯 **favicon 获取**: 自动获取网站图标

### 数据同步
- 🔄 **Git 同步**: 书签数据自动同步到 Git 仓库
- 📜 **历史记录**: 查看 Git 提交历史
- ⏪ **版本回滚**: 支持回滚到历史版本
- 🔑 **SSH 密钥**: 支持生成和管理 SSH 密钥

### 用户管理
- 👤 **用户注册/登录**: 支持多用户
- 🔐 **JWT 认证**: 安全的认证机制
- 🔢 **TOTP 双因素认证**: 增强账户安全
- 👮 **用户角色**: 支持管理员/普通用户角色
- ⚙️ **个人设置**: 用户可自定义设置

### 其他
- 🌅 **每日一句**: 展示每日励志名言
- 📊 **概览统计**: 数据统计展示
- 📱 **响应式设计**: 适配各种屏幕尺寸

## 项目结构

```
OneGo/
├── api/                    # API 接口定义
│   ├── auth/              # 认证相关 API
│   ├── bookmark/          # 书签相关 API
│   ├── category/          # 分类相关 API
│   ├── daily/             # 每日一句 API
│   ├── git/               # Git 相关 API
│   ├── overview/          # 概览 API
│   └── user/              # 用户相关 API
├── internal/              # 内部代码
│   ├── cmd/               # 命令行入口
│   ├── consts/            # 常量定义
│   ├── controller/        # 控制器层
│   ├── dao/               # 数据访问层
│   ├── logic/             # 业务逻辑层
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── packed/            # 打包的静态资源
│   └── service/           # 服务层
├── manifest/              # 部署配置
│   ├── deploy/            # Kubernetes 部署配置
│   ├── docker/            # Docker 配置
│   └── i18n/              # 国际化文件
├── resource/              # 资源文件
│   ├── public/            # 公共资源
│   └── template/          # 模板文件
├── web/                   # 前端项目
│   ├── src/               # 源代码
│   │   ├── api/           # API 调用
│   │   ├── assets/        # 静态资源
│   │   ├── components/    # 组件
│   │   ├── layouts/       # 布局
│   │   ├── router/        # 路由
│   │   ├── stores/        # 状态管理
│   │   ├── types/         # 类型定义
│   │   ├── utils/         # 工具函数
│   │   └── views/         # 页面视图
│   └── package.json
├── hack/                  # 开发工具配置
├── main.go                # 主入口
├── go.mod                 # Go 依赖
├── Makefile               # 构建脚本
└── LICENSE                # 许可证
```

## 快速开始

### 前置要求
- Go >= 1.26.0
- Node.js >= 20.19.0 或 >= 22.12.0
- npm 或 yarn

### 开发模式
默认端口为 8000
默认登录账号为 admin，密码为 admin123

```bash
# 后端
git clone https://xxxxx.com/xxxxx/OneGo.git
cd OneGo
go mod tidy
go run main.go
# 注意：internal/cmd/server.go 中的 SetServerRoot("dist") 配置了静态资源的目录，确保与前端项目中的资源路径一致
# 否则会导致前端资源无法正常加载，开发者模式可以先注释掉

# 前端
# 注意环境变量.env配置，确保与后端配置一致
cd web
npm install
npm run dev

# 启动开发环境
cd ..
make run-dev
```

### 生产构建

```bash
# 交叉编译多平台版本
make build-all
```

### 可用命令

| 命令 | 描述 |
|------|------|
| `make format` | 格式化前端代码 |
| `make dist-pro` | 构建生产版本前端 |
| `make dist-dev` | 启动开发服务器 |
| `make pack` | 打包前端资源到 Go 二进制 |
| `make run-pro` | 运行生产版本 |
| `make run-dev` | 运行开发版本 |
| `make build-all` | 编译多平台版本 |
| `make tidy` | 整理 Go 依赖 |
| `make gotest` | 运行 Go 测试 |
| `make lint` | 运行代码检查 |

## 配置

默认配置路径：`~/.OneGo/OneGo.sqlite3`

主要配置项可通过命令行参数设置：
- `--addr`: 服务监听地址 (默认: :8000)
- `--swagger`: 启用 Swagger UI

## 界面预览
![](./image.png)
![](image-1.png)
![](image-2.png)
![](image-3.png)
![](image-4.png)
![](image-5.png)
![](image-6.png)
![](image-7.png)


## 许可证

本项目采用 [GNU General Public License v3.0](LICENSE) 许可证。

## 贡献

欢迎提交 Issue 和 Pull Request！

---

**OneGo** - 让导航更简单、更安全
