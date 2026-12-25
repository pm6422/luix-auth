# Luix Passport（Go 重写）架构设计文档

本文档基于已敲定的功能范围与工程选型（详见 [feature-checklist.md](./feature-checklist.md)），给出 **Luix Passport Go 版本** 的完整架构设计、PostgreSQL 终态 Schema、`github.com/zitadel/oidc/v3` 协议适配、双端口路由、安全体系、Logto PG 一次性迁移工具以及部署与验收标准。

---

## 1. 架构总览与设计原则

### 1.1 系统定位

Luix Passport 是一个**轻量级、高完成度、兼容 Logto 核心协议与交互规范**的开源风格 IAM / OIDC 授权服务器，使用 **Go** 单二进制 + **React (`@luixtech/ui`)** 构建，目标是：
- **无缝平替现网 Logto `v1.47.0`**：保留原 `/oidc/*` 路径、双端口双域名架构（默认 **`3011` / `3012`**，可与原 Logto `3001`/`3002` 并行灰度验证，切换时仅需改反代/Cloudflare Tunnel 上游端口）、`ES384` 默认签名、RFC 9068 `at+jwt` M2M 令牌、`roles` scope，以及原 `oidc_sub` / `client_id` / `client_secret`。
- **极致资源效率**：常驻内存目标 **15 ~ 50 MB RSS**（`GOMEMLIMIT=64MiB`，容器限额 `96m`），相比现网 Node.js 版 Logto（限额 `384m`）下降约 85%+。
- **清晰可维护**：严格遵循 GoDoc 规范编写中文注释，并在 OIDC 状态机、PKCE、令牌轮换、加密、防爆破等关键逻辑处补充行内安全注释。

### 1.2 双端口单进程拓扑

```mermaid
flowchart LR
    subgraph Clients["客户端与运维入口"]
        Apps["Luix 业务应用 (Web / SPA / M2M)"]
        Browser["终端用户浏览器"]
        Admin["管理员浏览器"]
        CF["Cloudflare Tunnel / 反向代理"]
    end

    subgraph Passport["luix-passport (单 Go 进程 / GOMEMLIMIT=64MiB)"]
        P3011["HTTP Server :3011 (ENDPOINT)"]
        P3012["HTTP Server :3012 (ADMIN_ENDPOINT)"]
        OIDC["zitadel/oidc/v3 (/oidc/*)"]
        ExpAPI["Experience & Social API"]
        ExpUI["Experience SPA (go:embed)"]
        MgmtAPI["Management API (/api/v1/*)"]
        AdminAuth["Console Admin Session"]
        ConsoleUI["Console SPA (go:embed)"]
        Core["核心服务层 (User / App / RBAC / Crypto / Mail)"]
    end

    subgraph DB["PostgreSQL 18 (luix-infra)"]
        PGNew[("luix_passport 库 (读写)")]
        PGLogto[("logto 库 (仅迁移期只读)")]
    end

    Apps --> CF
    Browser --> CF
    Admin --> CF
    CF -->|"passport.luixtech.com"| P3011
    CF -->|"passport-admin.luixtech.com"| P3012

    P3011 --> OIDC
    P3011 --> ExpAPI
    P3011 --> ExpUI
    P3012 --> MgmtAPI
    P3012 --> AdminAuth
    P3012 --> ConsoleUI

    OIDC --> Core
    ExpAPI --> Core
    MgmtAPI --> Core
    AdminAuth --> Core
    Core --> PGNew
    CLI["migrate-logto CLI"] -.->|"SET TRANSACTION READ ONLY"| PGLogto
    CLI -.->|"幂等 UPSERT"| PGNew
```

### 1.3 核心工程原则

1. **终态 Schema 向前兼容**：数据库表按 Phase 1 ~ Phase 5 终态规划，Phase 1 先建核心表，后续阶段只做增量 `goose` 迁移，不推翻已有字段。
2. **协议与业务解耦**：OIDC 协议状态机与 JWT/JWKS 签发校验全部委托给 `github.com/zitadel/oidc/v3`（Apache-2.0），我们通过 `op.Storage` 适配 PostgreSQL，并将用户认证、社交连接器、应用访问控制规则收敛在 `internal/service`。
3. **默认安全**：所有落库敏感凭据（OIDC 私钥、Cookie 密钥、连接器配置、可查看的应用密钥、MFA 密钥）统一经 `APP_SECRET_KEY` 进行 **AES-256-GCM** 加密存储；管理控制台与终端用户 SSO 会话完全隔离。
4. **优雅启停**：`cmd/passport` 使用统一 `signal.NotifyContext` 管理 `:3011` 与 `:3012` 两个 `http.Server`，收到 `SIGTERM` / `SIGINT` 后并发 Drain 连接并关闭数据库连接池。
5. **与 Luix Go 栈一致**：项目布局、`sqlc.yaml`、Dockerfile、前端技术栈与 `luix-scheduler` 保持高度一致，降低跨项目心智负担。

---

## 2. 技术栈与核心依赖

### 2.1 后端（Go `1.27+`）

| 类别 | 选型 | 阶段 | 用途 |
| --- | --- | --- | --- |
| OIDC / OAuth 2.1 协议 | `github.com/zitadel/oidc/v3` | Phase 1 | OpenID Certified Provider 实现，含 Discovery、JWKS、PKCE、Refresh Rotation、Client Credentials、RP-Logout、Revocation、Introspection |
| JWT / JWK 加密底层 | `github.com/go-jose/go-jose/v4` | Phase 1 | `ES384` / `RS256` 密钥生成、JWK 序列化与轮换 |
| HTTP 路由 | `github.com/go-chi/chi/v5` | Phase 1 | 双端口路由、中间件链、CORS 与代理头处理 |
| 数据库驱动与连接池 | `github.com/jackc/pgx/v5` | Phase 1 | PostgreSQL 18 高性能连接池与事务控制 |
| 数据库迁移 | `github.com/pressly/goose/v3` | Phase 1 | `go:embed` 内嵌 SQL 迁移，启动自动执行 |
| SQL 代码生成 | `sqlc` | Phase 1 | 类型安全查询代码生成（配置对齐 `luix-scheduler/sqlc.yaml`） |
| 会话管理 | `github.com/alexedwards/scs/v2` + `pgxstore` | Phase 1 | SSO 会话与 Console Admin 会话持久化（支持设备 UA、IP、踢下线） |
| 密码哈希 | `golang.org/x/crypto`（Argon2 / bcrypt） | Phase 1 | 新密码采用低内存 Argon2id，同时兼容校验 Logto 迁移来的 Argon2i / bcrypt |
| 社交登录客户端 | `golang.org/x/oauth2` + `github.com/coreos/go-oidc/v3` | Phase 1 | Google、GitHub 及通用 OAuth 2.0 / OIDC 社交连接器；亦用于协议 E2E 测试 |
| 公共基础库 | `github.com/pm6422/luix-go` | Phase 1 | 复用 `crypto`、`id`、`tz`、`banner`、`web` 等通用工具 |
| MFA / Passkey | `github.com/pquerna/otp`、`github.com/go-webauthn/webauthn` | Phase 2 | TOTP 认证器与 WebAuthn / Passkey |
| 安全表达式 | `github.com/google/cel-go` | Phase 3 | 自定义 JWT Claims 安全沙箱规则（替代无沙箱 JS） |
| 集成测试 | `github.com/testcontainers/testcontainers-go/modules/postgres` | Phase 1 | PostgreSQL 18 真实库集成测试与 Logto 迁移回归测试 |

### 2.2 前端（`web/`）

沿用 Luix 前端统一规范（`luix-scheduler-ui` 同源栈）：
- **框架与构建**：React 19 + TypeScript + Vite（双入口：`experience` 与 `console`）
- **样式与组件**：TailwindCSS v4 + `@luixtech/ui`（Monochrome-First 双主题）+ `solar-icon-set`（`BoldDuotone` / `Bold` / `Linear`）
- **数据与表单**：`@tanstack/react-query` + `@tanstack/react-table` + `react-hook-form` + `zod` + `axios` + `sonner`
- **图表**（Phase 2 仪表盘）：`recharts`

---

## 3. 仓库目录结构设计

```text
luix-passport/
├── cmd/
│   └── passport/
│       └── main.go                    # 统一入口：serve（默认）| migrate | migrate-logto | init-admin
├── db/
│   ├── migrations/
│   │   ├── 00001_initial_schema.sql   # Phase 1 全部核心表
│   │   └── ...                        # 后续 Phase 增量迁移
│   └── queries/
│       ├── system.sql                 # 系统配置、签名密钥、Cookie 密钥、管理员
│       ├── applications.sql           # 应用、密钥、访问控制规则
│       ├── users.sql                  # 用户、社交身份、会话、登录锁定
│       ├── rbac.sql                   # API 资源、权限点、角色与关联
│       ├── oidc.sql                   # AuthRequest、AuthCode、Token、OIDC Session
│       └── connectors.sql             # 邮件与社交连接器
├── internal/
│   ├── config/                        # 环境变量解析、校验与默认值
│   ├── crypto/                        # AES-256-GCM 加解密、Argon2id/bcrypt/Logto 哈希兼容校验、密钥生成
│   ├── db/                            # sqlc 生成代码 + migrate 执行器 + 事务辅助
│   ├── oidcprovider/                  # zitadel/oidc/v3 Provider 装配、op.Storage 实现、Claim 构造、CORS
│   ├── auth/                          # 终端用户 SSO 会话、Console Admin 会话、CSRF、限流与锁定
│   ├── service/                       # 业务领域服务（App/User/Role/Resource/Setting/Rule/KeyRotation）
│   ├── connector/                     # 连接器抽象与实现（Google、GitHub、Generic OAuth2、Generic OIDC）
│   ├── mailer/                        # SMTP 客户端、8 类模板渲染与测试发送
│   ├── security/                      # 密码策略校验、阻止列表（Phase 2）、Captcha（Phase 2）
│   ├── api/
│   │   ├── experience/                # :3011 登录体验与社交回调 API
│   │   ├── admin/                     # :3012 管理控制台登录与会话 API
│   │   └── management/                # :3012 /api/v1/* Management API（Admin 会话 + M2M at+jwt 双鉴权）
│   ├── migrate/
│   │   └── logto/                     # 一次性只读 Logto PG 迁移器（含 --dry-run 与校验报告）
│   └── server/                        # 双 HTTP Server 装配、SPA 回退、健康检查、优雅启停
├── web/
│   ├── index-experience.html          # :3011 入口 HTML（登录/注册/登出/错误页）
│   ├── index-console.html             # :3012 入口 HTML（管理控制台）
│   ├── vite.config.ts                 # 双入口构建输出 dist/experience 与 dist/console
│   ├── package.json
│   └── src/
│       ├── shared/                    # API client、主题与通用工具
│       ├── experience/                # 登录体验页、品牌动态注入、社交登录按钮、授权页
│       └── console/                   # 18 菜单布局、Apps、Sign-in、Connectors、Security、API Resources、Roles、Users、Settings
├── docs/
│   ├── feature-checklist.md           # 功能清单、截图索引、分期与决策日志
│   ├── architecture.md                # 本文档
│   └── screenshots/                   # 参考截图（公开仓库时加入 .gitignore）
├── migrations.go                      # //go:embed db/migrations/*.sql
├── static.go                          # //go:embed web/dist/**
├── sqlc.yaml
├── Dockerfile                         # 多阶段：Node 构建双前端 -> Go 静态编译 -> Alpine 极简镜像
├── docker-compose.yml                 # 本地开发与独立部署参考
├── package.json                       # 前后端开发、构建、sqlc 快捷脚本
├── .env.example
└── .gitignore                         # 忽略 .env、bin/、node_modules/、web/dist/（公开仓库加 docs/screenshots/）
```

---

## 4. OIDC / OAuth 2.1 协议层设计（`zitadel/oidc/v3`）

### 4.1 兼容 Logto 的 `/oidc/*` 端点路径

在 `:3011` 端口使用 `chi` 挂载 `op.Provider` 到 `/oidc`，通过 `op.Option` 精确对齐 Logto 的端点路径，保证 `sky-trading`、`luix-scheduler`、`luix-video`、`luix-read`、`oauth2-proxy`、`dozzle` **零配置改动**：

| 标准能力 | 端点路径 | `zitadel/oidc/v3` 配置项 |
| --- | --- | --- |
| Discovery 元数据 | `GET /oidc/.well-known/openid-configuration` | 默认挂载路径（Issuer 为 `https://passport.luixtech.com/oidc`） |
| JWKS 公钥集合 | `GET /oidc/jwks` | `op.WithCustomKeysEndpoint(op.NewEndpoint("jwks"))` |
| 授权端点 | `GET /oidc/auth` | `op.WithCustomAuthEndpoint(op.NewEndpoint("auth"))` |
| 令牌端点 | `POST /oidc/token` | `op.WithCustomTokenEndpoint(op.NewEndpoint("token"))` |
| UserInfo 端点 | `GET/POST /oidc/me` | `op.WithCustomUserinfoEndpoint(op.NewEndpoint("me"))` |
| RP-Initiated Logout | `GET/POST /oidc/session/end` | `op.WithCustomEndSessionEndpoint(op.NewEndpoint("session/end"))` |
| 令牌吊销 | `POST /oidc/token/revocation` | `op.WithCustomRevocationEndpoint(op.NewEndpoint("token/revocation"))` |
| 令牌内省 | `POST /oidc/token/introspection` | `op.WithCustomIntrospectionEndpoint(op.NewEndpoint("token/introspection"))`（Phase 5） |

> 关键说明：`op.NewEndpoint(...)` 内部路径为相对 `/oidc` 的子路径；同时挂载 `chi` 中间件动态校验请求来源 `Origin` 是否属于任一已登记 SPA 应用的 `cors_allowed_origins`，避免通配符 `*`。

### 4.2 `op.Storage` 适配拆解

将庞大的 `op.Storage` 接口拆分为职责清晰的 3 个文件（均在 `internal/oidcprovider/`）：

1. **`auth_storage.go`（`op.AuthStorage`）**：
   - `CreateAuthRequest` / `AuthRequestByID` / `AuthRequestByCode` / `SaveAuthCode` / `DeleteAuthRequest`
   - 授权码单次消费 + 短有效期（默认 60s）
   - 强制校验 PKCE（`S256`）与客户端允许的 `Redirect URIs`（精确匹配）
   - `CreateAccessToken` / `CreateAccessAndRefreshTokens`：支持按应用配置决定是否签发 Refresh Token
   - `TokenRequestByRefreshToken` / `RenewRefreshToken`：实现 **70% 窗口轮换策略**（当旧 Refresh Token 剩余生命 < 30% 或策略要求每次轮换时生成新令牌并标记旧令牌已轮换；检测旧令牌被重放时吊销整条令牌族 `token_family_id`）
   - `RevokeToken`：支持按 Token 或按 `session_id` 撤销

2. **`op_storage.go`（`op.OPStorage`）**：
   - `GetClientByClientID`：从 `applications` 表加载客户端配置，返回自定义 `op.Client` 实现；机密客户端校验 `application_secrets` 表中的**多密钥集合**（使用 `subtle.ConstantTimeCompare` 并跳过已过期密钥）
   - `SigningKey` / `SignatureAlgorithms` / `KeySet`：默认以 **`ES384`** 签名，同时兼容已存在 `RS256` 密钥；`/oidc/jwks` 同时暴露 `active` 和 `previous` 公钥实现零中断轮换
   - `SetUserinfoFromScopes` / `SetUserinfoFromToken` / `GetPrivateClaimsFromScopes`：
     - `email` scope 严格输出布尔型 `email_verified`（与 `luix-spring-boot` 和 `luix-go` 的校验逻辑一致）
     - `roles` scope 注入用户的 `roles: string[]` 数组（满足 Dozzle `dozzle_all`）
     - 读取 `system_settings.custom_jwt_config` 中启用的 ID Token 额外声明开关（`roles`、`custom_data`、`identities`、Phase 4 `organizations` / `organization_roles`）
   - `TerminateSession`：销毁全局 SSO 会话并清除 SSO Cookie，严格校验 `post_logout_redirect_uri`

3. **`client_credentials_storage.go`（`op.ClientCredentialsStorage`）**：
   - 支撑 **`M2M` 应用**（`luix-scheduler` → `sky-trading` 以及内置 `Management API`）
   - 接受 `Authorization: Basic`（兼容 `url.QueryEscape` 编码）与 `client_secret_post`
   - 严格校验 `resource` 参数（RFC 8707）是否匹配 `api_resources.indicator`
   - 将请求 `scope` 与该 M2M 应用通过 `application_roles -> role_scopes` 获得的允许权限点取交集；交集为空时拒绝或按默认授权规则返回明确错误
   - 签发 **RFC 9068 `typ: at+jwt`** 格式、`ES384` 签名的 JWT Access Token（含 `aud: <resource>`、`scope`、`client_id`、`sub: <app_id>`）

### 4.3 跨应用 SSO、`prompt=none` 与应用访问控制流程

```mermaid
sequenceDiagram
    participant U as 浏览器
    participant V as luix-video
    participant R as luix-read
    participant P as luix-passport (:3011)

    U->>V: 点击登录
    V->>P: GET /oidc/auth (PKCE S256)
    P-->>U: 无 SSO 会话，重定向至 /sign-in?authRequestID=...
    U->>P: 完成 Google 或密码登录
    P->>P: 校验应用访问控制规则 (用户/角色)
    P->>P: 创建 user_sessions (SSO Cookie, 14 天 TTL)
    P-->>U: 302 回调 luix-video?code=...
    V->>P: POST /oidc/token (code + code_verifier)
    P-->>V: id_token (ES384) + access_token

    U->>R: 点击登录 (不带 prompt=login) 或静默 prompt=none
    R->>P: GET /oidc/auth (携带 passport SSO Cookie)
    P->>P: 命中有效 SSO 会话 + 账号未禁用 + 校验 luix-read 访问规则
    alt 通过校验
        P-->>U: 跳过登录页，直接 302 回调 luix-read?code=...
    else prompt=none 且未登录/需交互
        P-->>U: 302 回调 luix-read?error=login_required
    else 应用访问规则拒绝
        P-->>U: 重定向 /access-denied (或返回 access_denied)
    end
```

---

## 5. PostgreSQL 终态数据库 Schema 设计

全部表使用 `TEXT` 主键（保留 Logto 迁移 ID 或由 `luix-go/id` 生成高熵随机 ID），时间字段统一 `TIMESTAMPTZ`（UTC），JSON 字段统一 `JSONB`。

### 5.1 Phase 1 核心表（`00001_initial_schema.sql`）

| 分组 | 表名 | 核心字段 | 关键约束 / 索引 |
| --- | --- | --- | --- |
| **系统与密钥** | `system_settings` | `key` (PK)、`value` (`JSONB`)、`updated_at` | 存储 `oidc_config`（会话 TTL 等）、`sign_in_experience`、`custom_jwt_config`、`security_policy` |
| | `signing_keys` | `id` (PK)、`alg` (`ES384`/`RS256`)、`private_key_enc`、`public_jwk` (`JSONB`)、`status` (`active`/`previous`/`revoked`)、`created_at`、`rotated_at` | 同一 `alg` 最多一个 `active` 唯一部分索引 |
| | `cookie_keys` | `id` (PK)、`key_enc`、`status` (`active`/`previous`)、`created_at` | 用于会话与临时交互 Cookie 签名轮换 |
| | `admin_users` | `id` (PK)、`username` (UNIQUE)、`email`、`password_hash`、`role`、`enabled`、`last_login_at`、`created_at` | 与终端用户表 `users` 物理隔离，专供 `:3012` 管理后台登录 |
| | `login_lockouts` | `identifier` (PK)、`failed_attempts`、`locked_until`、`updated_at` | 防爆破锁定（按标准化标识/IP 计数） |
| **应用** | `applications` | `id` (PK)、`name`、`description`、`type` (`traditional_web`/`spa`/`native`/`m2m`)、`redirect_uris` (`TEXT[]`)、`post_logout_redirect_uris` (`TEXT[]`)、`cors_allowed_origins` (`TEXT[]`)、`custom_data` (`JSONB`)、`refresh_token_ttl_sec`、`rotate_refresh_token`、`always_issue_refresh_token`、`backchannel_logout_uri`、`backchannel_logout_session_required`、`branding_enabled`、`branding_config` (`JSONB`)、`access_control_enabled`、`created_at`、`updated_at` | `id` 直接沿用 Logto `app_id`（`client_id`） |
| | `application_secrets` | `id` (PK)、`application_id` (FK)、`name`、`secret_enc`、`secret_hash`、`expires_at`、`created_at` | 支持多密钥平滑轮换；校验优先用 `secret_hash`（常量时间比较），后台展示解密 `secret_enc` |
| | `application_access_rules` | `id` (PK)、`application_id` (FK)、`rule_type` (`user`/`user_role`/`organization`/`organization_role`)、`target_id`、`created_at` | 唯一索引 `(application_id, rule_type, target_id)` |
| **用户与会话** | `users` | `id` (PK)、`username`、`email`、`email_verified`、`phone`、`phone_verified`、`name`、`avatar_url`、`password_hash`、`password_algo` (`argon2id`/`logto_argon2i`/`bcrypt`)、`suspended`、`mfa_required`、`profile` (`JSONB`)、`custom_data` (`JSONB`)、`registered_app_id`、`last_sign_in_at`、`created_at`、`updated_at` | `id` 直接沿用 Logto `user.id`（OIDC `sub`）；大小写不敏感邮箱/用户名唯一部分索引 |
| | `user_identities` | `id` (PK)、`user_id` (FK)、`connector_id` (FK)、`provider_user_id`、`details` (`JSONB`)、`created_at` | 唯一索引 `(connector_id, provider_user_id)` |
| | `user_sessions` | `token` (PK)、`data` (`BYTEA`)、`expiry` (`TIMESTAMPTZ`)、`user_id`、`user_agent`、`ip_address`、`created_at`、`last_active_at` | 兼容 `scs/pgxstore`；索引 `(user_id, expiry)` 支持 Phase 2 在线会话列表与踢下线 |
| **RBAC** | `api_resources` | `id` (PK)、`name`、`indicator` (UNIQUE)、`access_token_ttl_sec`、`is_builtin`、`created_at`、`updated_at` | 内置一条 `Management API`（`indicator = https://passport.luixtech.com/api` 或兼容 `https://default.logto.app/api`） |
| | `api_scopes` | `id` (PK)、`resource_id` (FK)、`name`、`description`、`created_at` | 唯一索引 `(resource_id, name)` |
| | `roles` | `id` (PK)、`name` (UNIQUE)、`description`、`type` (`user`/`m2m`)、`created_at`、`updated_at` | `name` 如 `dozzle_all`、`Logto Management API access` |
| | `role_scopes` | `role_id` (FK)、`scope_id` (FK) | 复合主键 `(role_id, scope_id)` |
| | `user_roles` | `user_id` (FK)、`role_id` (FK) | 复合主键 `(user_id, role_id)` |
| | `application_roles` | `application_id` (FK)、`role_id` (FK) | 复合主键 `(application_id, role_id)` |
| **连接器** | `connectors` | `id` (PK)、`connector_key`、`category` (`email`/`social`/`enterprise_oidc`)、`name`、`config_enc` (`BYTEA`)、`enabled`、`sort_order`、`metadata` (`JSONB`)、`created_at`、`updated_at` | 含 SMTP、Google、GitHub、通用 OAuth2 / OIDC；`config_enc` 存 AES-256-GCM 密文 |
| **OIDC 运行态** | `oidc_auth_requests` | `id` (PK)、`application_id`、`redirect_uri`、`state`、`nonce`、`scopes` (`TEXT[]`)、`response_type`、`code_challenge`、`code_challenge_method`、`prompt` (`TEXT[]`)、`resources` (`TEXT[]`)、`user_id`、`authenticated_at`、`auth_time`、`expires_at`、`created_at` | 索引 `expires_at` 供后台定期清理 |
| | `oidc_auth_codes` | `code_hash` (PK)、`auth_request_id` (FK)、`expires_at`、`consumed_at` | 只存 SHA-256 哈希，防库泄露伪造授权码 |
| | `oidc_tokens` | `id` (PK)、`token_hash` (UNIQUE)、`token_type` (`access`/`refresh`)、`token_family_id`、`application_id`、`user_id`、`scopes` (`TEXT[]`)、`resources` (`TEXT[]`)、`expires_at`、`rotated_at`、`revoked_at`、`created_at` | 索引 `(token_family_id)`、`expires_at`、`(user_id, application_id)` |

> 后台定期清理任务（轻量 Go ticker，每 15 分钟执行一次）负责清理过期的 `oidc_auth_requests`、`oidc_auth_codes`、`oidc_tokens`、`user_sessions` 和 `login_lockouts`，零外部队列依赖。

### 5.2 Phase 2 ~ Phase 4 预留增量表

| 阶段 | 表名 | 用途 |
| --- | --- | --- |
| **Phase 2** | `verification_codes` | 邮箱验证码（登录/注册/重置密码/绑定/MFA）哈希、用途、重试次数、过期时间 |
| | `user_mfa_factors` | TOTP（加密密钥）与 WebAuthn Passkey 凭证（Credential ID、Public Key、Sign Count） |
| | `user_backup_codes` | 一次性备用恢复码哈希（每人 10 个） |
| | `trusted_devices` | 可信浏览器令牌哈希、UA、过期时间（默认 30 天） |
| | `audit_logs` | 事件类型、状态、用户 ID、应用 ID、IP、UA、JSONB Payload、发生时间（含保留期清理索引） |
| **Phase 3** | `personal_access_tokens` | 用户 PAT 哈希、名称、过期时间、最后使用时间、吊销状态 |
| | `webhooks`、`webhook_deliveries` | Webhook 端点、HMAC 签名密钥（加密）、订阅事件数组、投递状态/响应/重试计划 |
| **Phase 4** | `organizations`、`organization_scopes`、`organization_roles`、`organization_role_scopes`、`organization_members`、`organization_member_roles`、`organization_invitations` | 完整 B2B 多租户组织模型（与 `application_access_rules` 的 `organization` / `organization_role` 直接打通） |

---

## 6. 安全架构与密钥治理

1. **主密钥与信封加密（`APP_SECRET_KEY`）**：
   - 必填 32 字节（Base64/Hex）环境变量，缺失时服务拒绝启动（防止开发弱密钥误上生产）。
   - 使用 AES-256-GCM 加密 `signing_keys.private_key_enc`、`cookie_keys.key_enc`、`connectors.config_enc`、`application_secrets.secret_enc` 及后续 MFA TOTP 密钥。
2. **密码哈希与平滑升级**：
   - 新设/重置密码统一使用 **Argon2id**（内存 `16 MiB`、时间 `2`、并发 `1`），并通过带容量的信号量限制并发哈希次数，防止突发登录拉爆容器内存。
   - 对 Logto 迁入的历史哈希保留 `password_algo` 标记，验证通过后自动透明重哈希为 Argon2id。
3. **OIDC 签名密钥轮换（零中断）**：
   - `active` 私钥负责签发所有新 Token；点击「轮换私钥」时原子事务将旧 `active` 降级为 `previous` 并生成新 `active` `ES384` 密钥（同时标记此前 `previous` 为 `revoked`）。
   - `/oidc/jwks` 同时暴露 `active` + `previous` 的公钥，确保正在流通的 JWT 在轮换期间无缝验签通过。
4. **双端口与会话隔离**：
   - `:3011`（Terminal User SSO Cookie）与 `:3012`（Console Admin Cookie）使用**不同 Cookie 名、不同 `scs.SessionManager`、不同域**，避免权限混淆。
   - 管理后台所有写操作强制 CSRF 防护与 `SameSite=Lax` + `HttpOnly` + `Secure`（生产环境）。
   - Management API（`/api/v1/*`）支持双鉴权：1) 有效的 Console Admin 会话；2) 带有效 `ES384` `at+jwt` 且包含 `Management API` `all` scope 的 M2M Bearer Token。
5. **代理与限流**：
   - 支持 `TRUST_PROXY_HEADER=true` 时可信解析 `CF-Connecting-IP` / `X-Forwarded-For` 获取真实客户端 IP 用于防爆破限流、锁定与审计日志。
   - 全程拒绝开放重定向（精确匹配 `Redirect URIs` 与 `Post Sign-out URIs`）。

---

## 7. 一次性 Logto PostgreSQL 迁移工具设计（`luix-passport migrate-logto`）

### 7.1 调用方式

```bash
# 1. 先预演统计，不写入任何数据
luix-passport migrate-logto \
  --source "postgres://user:pass@postgres:5432/logto?sslmode=disable" \
  --target "postgres://user:pass@postgres:5432/luix_passport?sslmode=disable" \
  --dry-run

# 2. 确认无误后执行正式迁移（幂等 UPSERT，可安全重复运行）
luix-passport migrate-logto \
  --source "postgres://user:pass@postgres:5432/logto?sslmode=disable" \
  --target "postgres://user:pass@postgres:5432/luix_passport?sslmode=disable"
```

### 7.2 源表 → 目标表映射

迁移器在源库开启 **`BEGIN TRANSACTION READ ONLY`**，严禁写入源库；目标库单事务写入，任意一步失败自动全量回滚。

| Logto 源表 | Luix Passport 目标表 | 关键迁移策略 |
| --- | --- | --- |
| `users` | `users`、`user_identities` | 保留原 `id` 作为 OIDC `sub`；保留 `password_encrypted` 与算法标识；将 `identities` JSONB 拆分写入 `user_identities`（关联对应社交连接器） |
| `applications` | `applications` | 保留原 `id`（`client_id`）、`name`、`type`、`oidc_client_metadata`（Redirect/Post-Logout/CORS）、`custom_client_metadata`（刷新令牌轮换/TTL）、`custom_data` |
| `application_secrets` | `application_secrets` | 保留原密钥值（用 `APP_SECRET_KEY` 加密写入 `secret_enc` 并写入 `secret_hash`）与过期时间；若旧库将密钥存在 `applications.secret`，自动兼容补迁为一条 `Default secret` |
| `application_sign_in_experiences` | `applications.branding_config` | 迁移应用级品牌化配置（浅/深色 Logo、Favicon、品牌色、CSS 覆盖） |
| 应用访问控制关联表 | `application_access_rules` | 迁移用户/角色规则（如 `skytrading` 规则）；按源库实际存在的表名探测读取（兼容不同小版本 Logto Schema） |
| `resources` / `scopes` | `api_resources` / `api_scopes` | 迁移内置 `Management API` 与自定义资源/权限点 |
| `roles` / `roles_scopes` / `users_roles` / `applications_roles` | `roles` / `role_scopes` / `user_roles` / `application_roles` | 完整迁移 `dozzle_all`、`Logto Management API access` 及全部绑定关系 |
| `connectors` | `connectors` | 迁移 SMTP 与 Google 连接器配置，经 `APP_SECRET_KEY` 加密后落库 |
| `sign_in_experiences` | `system_settings` (`sign_in_experience`) | 迁移全局品牌、注册/登录开关、社交登录排序、自动关联配置 |
| `systems`（OIDC 会话 TTL 等） | `system_settings` (`oidc_config` / `custom_jwt_config`) | 迁移会话 TTL 与 ID Token 声明开关；**OIDC 签名私钥默认新生成 `ES384`**（不强搬 Logto 私钥格式，客户端会通过 `/oidc/jwks` 自动拉取新公钥） |

> 迁移结束后工具自动输出汇总报表（用户数、应用数、密钥数、角色数、连接器数、规则数、警告项）以便人工核对。

### 7.3 平滑切换与回滚方案

1. 在 `luix-infra` 中先保留原 `logto` 容器不删数据，新建 `luix_passport` 数据库并运行 `migrate-logto --dry-run` → 正式迁移。
2. 先用临时端口启动 `luix-passport` 验证 Discovery、`/oidc/jwks`、管理员登录和关键应用配置。
3. 确认验证通过后，将 Cloudflare Tunnel / 反代上游从 `3001`/`3002` 切到 `3011`/`3012`，并停止 `logto` 容器（全部 12 个应用无需改 `.env`）。
4. 若遇任何异常：停 `luix-passport` 并拉起原 `logto` 容器即可秒级回滚（源 `logto` 库未被修改）。

---

## 8. 前端工程与双入口 UI 设计（`web/`）

### 8.1 双入口构建与内嵌

- Vite 配置两个 HTML 入口：
  - `web/index-experience.html` → `web/dist/experience/`（由 `:3011` 提供）
  - `web/index-console.html` → `web/dist/console/`（由 `:3012` 提供）
- Go 端通过 `static.go`（`//go:embed web/dist/**`）内嵌单二进制发布；本地开发时支持设置 `STATIC_DIR` 或 Vite Dev Proxy 热更新。

### 8.2 页面路由规划

- **Experience SPA（`:3011`）**：
  - `/sign-in`：统一登录/注册页（动态拉取全局或应用级品牌色、Logo、深浅模式、CSS 覆盖与可用登录方式；支持密码登录、注册、Google/GitHub 社交登录按钮）
  - `/social-callback`：社交登录异常/缺失邮箱补全页（Phase 2）
  - `/consent`：授权确认页（按需启用）
  - `/access-denied`：应用级访问控制拒绝提示页
  - `/error`：统一协议错误展示页
  - `/account/*`：用户自助账户中心（Phase 3）
- **Console SPA（`:3012`）**：
  - 遵循 `@luixtech/ui` Monochrome-First + Solar Icons 设计规范，侧边栏 1:1 对齐 Logto 分组结构（按 Phase 逐步解锁菜单项）：
    - Phase 1：`全部应用`、`登录与账户`、`连接器`、`安全`、`API 资源`、`角色`、`用户管理`、`自定义 JWT`、`租户设置`
    - Phase 2：补齐 `开始上手`、`仪表盘`、`多因素认证`、`审计日志`
    - Phase 3：补齐 `Webhooks`、账户中心配置、PAT 与表达式调试
    - Phase 4：补齐 `组织模板`、`组织`
    - Phase 5：补齐 `企业 SSO`、同步 HTTP 钩子

---

## 9. 配置、部署与 `luix-infra` 原位替换

### 9.1 环境变量清单

| 变量名 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `DB_URL` | 是 | - | PostgreSQL 18 连接串（`luix_passport` 库） |
| `APP_SECRET_KEY` | 是 | - | 32 字节主加密密钥（Base64），用于信封加密 |
| `ENDPOINT` | 是 | `https://passport.luixtech.com` | 对外端点（OIDC Issuer 为 `${ENDPOINT}/oidc`） |
| `ADMIN_ENDPOINT` | 是 | `https://passport-admin.luixtech.com` | 管理控制台外部访问地址 |
| `PORT` | 否 | `3011` | 对外服务监听端口 |
| `ADMIN_PORT` | 否 | `3012` | 管理控制台与 Management API 监听端口 |
| `TRUST_PROXY_HEADER` | 否 | `true` | 是否信任反代/Cloudflare 真实 IP 与 HTTPS 协议头 |
| `SECURE_COOKIES` | 否 | `true` | 生产强制 `Secure` Cookie（本地 `http://localhost` 设为 `false`） |
| `INIT_ADMIN_USERNAME` | 首次 | - | 无管理员时自动初始化的首位后台管理员账号 |
| `INIT_ADMIN_PASSWORD` | 首次 | - | 首位后台管理员初始密码（建完后可从环境变量移除） |
| `TZ` | 否 | `UTC` | 容器时区 |
| `GOMEMLIMIT` | 否 | `64MiB` | Go 软内存上限，保持低 RSS |

### 9.2 `luix-infra/docker-compose.yml` 原位替换参考

```yaml
  passport:
    image: ghcr.io/pm6422/luix-passport:latest
    container_name: luix-passport
    restart: unless-stopped
    mem_limit: 96m
    depends_on:
      postgres:
        condition: service_healthy
    ports:
      - "${PASSPORT_PORT:-3011}:3011"
      - "${PASSPORT_ADMIN_PORT:-3012}:3012"
    environment:
      TZ: ${TZ:-UTC}
      GOMEMLIMIT: 64MiB
      DB_URL: postgres://${POSTGRES_USER:-postgres}:${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}@postgres:5432/${PASSPORT_DB:-luix_passport}?sslmode=disable
      APP_SECRET_KEY: ${PASSPORT_SECRET_KEY:?PASSPORT_SECRET_KEY is required}
      ENDPOINT: ${ENDPOINT:-https://passport.luixtech.com}
      ADMIN_ENDPOINT: ${ADMIN_ENDPOINT:-https://passport-admin.luixtech.com}
      TRUST_PROXY_HEADER: "true"
      SECURE_COOKIES: "true"
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:3011/healthz"]
      interval: 15s
      timeout: 5s
      retries: 3
```

---

## 10. 测试与 Phase 1 验收标准

1. **单元测试**：覆盖 `internal/crypto`（AES-GCM、Argon2id/Argon2i/bcrypt）、密码策略校验、应用访问控制规则求值、SMTP 模板渲染、Refresh Token 70% 轮换与重放吊销。
2. **PostgreSQL 18 集成测试（Testcontainers）**：跑通 `goose` 迁移 + 全部 `sqlc` CRUD 查询 + `op.Storage` 完整生命周期。
3. **OIDC 协议端到端互操作测试**：
   - 使用 `github.com/coreos/go-oidc/v3` 模拟 `luix-read` / `luix-video`：验证 Discovery、Authorization Code + PKCE `S256`、UserInfo（`/oidc/me`）、布尔型 `email_verified`、跨应用 SSO 免登、`prompt=none`、`prompt=login`、RP-Logout。
   - 模拟 **`luix-scheduler` M2M**：`Authorization: Basic` + `grant_type=client_credentials` + `resource` + `scope`，校验返回 `ES384` + `typ: at+jwt` + 正确 `aud`/`scope`。
   - 模拟 **`dozzle`**：携带 `roles` scope，校验 ID Token / UserInfo 返回 `roles: ["dozzle_all"]`。
   - 模拟 **应用级访问控制**：非授权用户登录 `skytrading` 被拒绝；授权用户正常放行。
   - 模拟 **密钥轮换**：轮换私钥后 `/oidc/jwks` 含双公钥，旧 Token 与新 Token 均可验签通过。
4. **Logto 迁移工具回归测试**：在 Testcontainers PG 中构造模拟 Logto 核心表与数据，验证 `--dry-run` 零写入、正式迁移幂等可重跑且 `sub`/`client_id`/`client_secret`/规则/角色 100% 保留。
5. **构建与资源验证**：
   - `go test -race ./...` 全绿
   - `web/` 执行 `tsc -b && vite build` 零错误
   - Docker 镜像单容器启动空载 RSS **< 50 MB**
