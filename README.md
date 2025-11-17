# X-Clone-RN

一个使用 React Native 和 Go 构建的类 Twitter/X 社交应用。

## 项目概述

X-Clone-RN 是一个全栈社交应用，模仿 Twitter/X 的核心功能，包括发布帖子、点赞、评论、关注用户和通知系统。

### 技术栈

#### 前端 (Mobile)

- **React Native** - 跨平台移动应用开发框架
- **Expo** - React Native 开发平台
- **TypeScript** - 类型安全的 JavaScript
- **NativeWind** - Tailwind CSS for React Native
- **Clerk** - 用户认证和授权
- **React Query** - 数据获取和状态管理
- **React Navigation** - 路由和导航

#### 后端 (Backend)

- **Go** - 高性能后端语言
- **Gin** - Go Web 框架
- **MongoDB** - NoSQL 数据库
- **Clerk SDK** - 用户认证集成
- **阿里云 OSS** - 对象存储服务

## 项目结构

```
X-Clone-RN/
├── backend/                 # Go 后端服务
│   ├── cmd/main.go         # 应用入口点
│   ├── config/             # 配置管理
│   ├── database/           # 数据库连接
│   ├── handler/            # HTTP 请求处理器
│   ├── middleware/         # 中间件
│   ├── models/             # 数据模型
│   ├── storage/            # 数据存储层
│   └── utils/              # 工具函数
├── mobile/                 # React Native 移动应用
│   ├── app/                # Expo Router 应用结构
│   ├── components/         # 可复用组件
│   ├── hooks/              # 自定义 React Hooks
│   ├── types/              # TypeScript 类型定义
│   └── utils/              # 工具函数
└── README.md               # 项目说明文档
```

## 功能特性

### 用户认证

- Clerk 集成的安全认证系统
- 社交登录支持
- 安全的会话管理

### 核心功能

- 📝 发布和浏览帖子
- ❤️ 点赞和取消点赞
- 💬 评论和回复
- 👥 关注和取消关注用户
- 🔔 实时通知系统
- 📱 图片上传和显示
- 🔍 用户和内容搜索

### 用户体验

- 响应式移动界面
- 流畅的导航体验
- 现代化的 UI 设计
- 离线功能支持

## 快速开始

### 环境要求

- Node.js 18+
- Go 1.25+
- MongoDB 8.0+
- Expo CLI
- Docker 和 Docker Compose（可选，用于容器化部署）

### 安装和运行

#### 方式一：使用 Docker Compose（推荐）

1. 确保已安装 Docker 和 Docker Compose

2. 配置环境变量：

```bash
# 复制后端环境变量文件
cp backend/.env.example backend/.env
# 编辑 backend/.env 文件，填入必要的配置
```

3. 启动所有服务：

```bash
docker-compose up -d
```

4. 查看服务状态：

```bash
docker-compose ps
```

5. 停止服务：

```bash
docker-compose down
```

#### 方式二：手动安装

##### 后端服务

1. 进入后端目录：

```bash
cd backend
```

2. 安装依赖：

```bash
go mod download
```

3. 配置环境变量：

```bash
cp .env.example .env
# 编辑 .env 文件，填入必要的配置
```

4. 启动服务：

```bash
go run cmd/main.go
```

##### 移动应用

1. 进入移动应用目录：

```bash
cd mobile
```

2. 安装依赖：

```bash
npm install
```

3. 配置环境变量：

```bash
cp .env.example .env
# 编辑 .env 文件，填入必要的配置
```

4. 启动开发服务器：

```bash
npm start
```

5. 在 Expo Go 应用中扫描二维码运行应用

## 配置说明

### 后端配置

- `MONGODB_URI`: MongoDB 连接字符串
- `CLERK_SECRET_KEY`: Clerk 密钥
- `OSS_ENDPOINT`: 阿里云 OSS 端点
- `OSS_ACCESS_KEY_ID`: OSS 访问密钥 ID
- `OSS_ACCESS_KEY_SECRET`: OSS 访问密钥

### 移动应用配置

- `EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY`: Clerk 发布密钥
- `EXPO_PUBLIC_API_URL`: 后端 API 地址

## API 文档

### 用户相关

- `POST /api/users/sync` - 同步用户信息
- `GET /api/users/:id` - 获取用户详情
- `POST /api/users/:id/follow` - 关注用户
- `DELETE /api/users/:id/follow` - 取消关注

### 帖子相关

- `GET /api/posts` - 获取帖子列表
- `POST /api/posts` - 创建新帖子
- `GET /api/posts/:id` - 获取帖子详情
- `POST /api/posts/:id/like` - 点赞帖子
- `DELETE /api/posts/:id/like` - 取消点赞

### 评论相关

- `GET /api/posts/:id/comments` - 获取帖子评论
- `POST /api/posts/:id/comments` - 添加评论

### 通知相关

- `GET /api/notifications` - 获取用户通知
- `DELETE /api/notifications/:id` - 删除通知

## 开发指南

### 代码规范

- 后端使用 Go 标准代码规范
- 前端使用 ESLint 和 Prettier
- 提交信息遵循 Conventional Commits

### 数据库设计

项目使用 MongoDB 存储数据，主要集合包括：

- `users` - 用户信息
- `posts` - 帖子内容
- `comments` - 评论信息
- `notification` - 通知信息

### 贡献指南

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 许可证

本项目基于 MIT 许可证开源 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 作者

**JoeyWong**

- GitHub: [@joey17520](https://github.com/joey17520)

## 致谢

- [Expo](https://expo.dev/) - 优秀的 React Native 开发平台
- [Clerk](https://clerk.dev/) - 强大的用户认证服务
- [Gin](https://gin-gonic.com/) - 高性能 Go Web 框架
- [MongoDB](https://www.mongodb.com/) - 灵活的 NoSQL 数据库

---

如有问题或建议，请开启 [Issue](https://github.com/joey17520/x-clone-rn/issues) 或联系作者。
