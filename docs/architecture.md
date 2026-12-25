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
2. **协议与业务解耦**：OIDC 协议状态机与 JWT/JWKS 签发校验委托给 `github.com/zitadel/oidc/v3`（Apache-2.0），我们通过 `op.Storage` 适配 PostgreSQL；库未覆盖的少数能力（RFC 8707 `resource`、RFC 9068 `at+jwt`、SSO 会话与 `prompt=none`）通过 `op.Server` 覆写与外围处理器补齐（见 4.2、4.3）；并将用户认证、社交连接器、应用访问控制规则收敛在 `internal/service`。
3. **默认安全**：所有落库敏感凭据（OIDC 私钥、Cookie 密钥、连接器配置、可查看的应用密钥、MFA 密钥）统一经 `APP_SECRET_KEY` 进行 **AES-256-GCM** 加密存储；管理控制台与终端用户 SSO 会话完全隔离。
4. **优雅启停**：`cmd/passport` 使用统一 `signal.NotifyContext` 管理 `:3011` 与 `:3012` 两个 `http.Server`，收到 `SIGTERM` / `SIGINT` 后并发 Drain 连接并关闭数据库连接池。
5. **与 Luix Go 栈一致**：项目布局、`sqlc.yaml`、Dockerfile、前端技术栈与 `luix-scheduler` 保持高度一致，降低跨项目心智负担。

---

## 2. 技术栈与核心依赖

### 2.1 后端（Go `1.27+`）

| 类别 | 选型 | 阶段 | 用途 |
| --- | --- | --- | --- |
| OIDC / OAuth 2.1 协议 | `github.com/zitadel/oidc/v3` | Phase 1 | OpenID Certified Provider 实现，含 Discovery、JWKS、PKCE、Refresh Token、Client Credentials、RP-Logout、Revocation、Introspection。**不含** `resource` 参数、`at+jwt` 与登录会话，需自行实现（见 4.2、4.3；以下接口均按 `v3.56.0` 核对） |
| JWT / JWK 加密底层 | `github.com/go-jose/go-jose/v4` | Phase 1 | `ES384` / `RS256` 密钥生成、JWK 序列化与轮换 |
| HTTP 路由 | `github.com/go-chi/chi/v5` | Phase 1 | 双端口路由、中间件链、CORS 与代理头处理 |
| 数据库驱动与连接池 | `github.com/jackc/pgx/v5` | Phase 1 | PostgreSQL 18 高性能连接池与事务控制 |
| 数据库迁移 | `github.com/pressly/goose/v3` | Phase 1 | `go:embed` 内嵌 SQL 迁移，启动自动执行 |
| SQL 代码生成 | `sqlc` | Phase 1 | 类型安全查询代码生成（配置对齐 `luix-scheduler/sqlc.yaml`） |
| 会话管理 | `github.com/alexedwards/scs/v2` + `pgxstore` | Phase 1 | SSO 与 Console Admin 的 Cookie 会话持久化（各用一张表，开启 `HashTokenInStore`）；设备 UA、IP、踢下线由业务表 `user_sessions` 承担 |
| 密码哈希 | `golang.org/x/crypto`（Argon2 / bcrypt） | Phase 1 | 新密码采用低内存 Argon2id，同时兼容校验 Logto 迁移来的 Argon2i / Argon2id / bcrypt（该库只提供底层算法，PHC 编码串的解析需自行实现） |
| 社交登录客户端 | `golang.org/x/oauth2` + `github.com/coreos/go-oidc/v3` | Phase 1 | Google、GitHub 及通用 OAuth 2.0 / OIDC 社交连接器；亦用于协议 E2E 测试 |
| 公共基础库 | `github.com/pm6422/luix-go` | Phase 1 | 复用 `crypto`、`id`、`tz`、`banner`、`web` 等通用工具。`id` 生成的是按时间递增的 TSID，**只能做主键，不能用于任何密钥、令牌或授权码** |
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
│   ├── oidcprovider/                  # zitadel/oidc/v3 Provider 装配、op.Server 覆写、op.Storage 实现、Claim 构造、CORS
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
│   ├── vite.config.ts                 # 按 --mode 分两次构建，输出 dist/experience 与 dist/console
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
├── static.go                          # //go:embed all:web/dist（web/dist/.gitkeep 需入库）
├── sqlc.yaml
├── Dockerfile                         # 多阶段：Node 构建双前端 -> Go 静态编译 -> Alpine 极简镜像
├── docker-compose.yml                 # 本地开发与独立部署参考
├── package.json                       # 前后端开发、构建、sqlc 快捷脚本
├── .env.example
└── .gitignore                         # 忽略 .env、bin/、node_modules/、web/dist/*（保留 .gitkeep；公开仓库加 docs/screenshots/）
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
| 令牌内省 | `POST /oidc/token/introspection` | `op.WithCustomIntrospectionEndpoint(op.NewEndpoint("token/introspection"))`（路径在 Phase 1 就要配置，因为库总会注册并在 Discovery 中公布该端点；完整能力在 Phase 5） |

> 关键说明：
> - `op.NewEndpoint(...)` 内部路径为相对 `/oidc` 的子路径，用 `r.Mount("/oidc", handler)` 挂载即可。
> - 库自带 CORS，且默认**允许所有来源并携带凭据**。必须用 `op.WithServerCORSOptions` 传入自定义 `AllowOriginFunc`（只放行已登记应用的 `cors_allowed_origins`），不要在外层再叠一个 `chi` CORS 中间件，否则响应头会重复。
> - 登录成功后不是直接回调应用，而是先跳到库的 `/oidc/auth/callback?id=<authRequestID>`，由它签发授权码再 302 回应用。
> - `id_token_hint` 与 Access Token 的校验器默认只接受 `RS256` / `ES256` / `PS256`，必须用 `op.WithIDTokenHintVerifierOpts`、`op.WithAccessTokenVerifierOpts` 显式加入 `ES384`，否则所有应用的 RP-Logout 都会报 `id_token_hint invalid`。
> - `op.Config.CryptoKey` 用于加密不透明 Access Token，需由 `APP_SECRET_KEY` 经 HKDF 固定派生；若每次启动随机生成，重启后已签发的 Access Token 会全部失效。

### 4.2 `op.Storage` 适配拆解

将庞大的 `op.Storage` 接口拆分为 3 个文件，并用 1 个 `op.Server` 覆写文件补齐库的缺口（均在 `internal/oidcprovider/`）：

1. **`auth_storage.go`（`op.AuthStorage`）**：
   - `CreateAuthRequest` / `AuthRequestByID` / `AuthRequestByCode` / `SaveAuthCode` / `DeleteAuthRequest`
   - 授权码单次消费 + 短有效期（默认 60s）：`AuthRequestByCode` 中用一条 `UPDATE ... SET consumed_at = now() WHERE consumed_at IS NULL RETURNING` 原子消费，避免并发重放
   - PKCE：Public Client（SPA / Native）**必须**使用 `S256`；机密客户端可不带，但一旦带了 `code_challenge`，换取令牌时就必须校验 `code_verifier`。与 Logto 一致，若对所有应用强制，未启用 PKCE 的现有应用会无法登录
   - `Redirect URIs` 精确匹配（Native 的本机回环地址忽略端口，RFC 8252）；库默认拒绝 SPA 使用 `http://`，本地调试地址（如 `http://localhost:5173/callback`）需让该客户端的 `DevMode()` 返回 `true`
   - `CreateAccessToken` / `CreateAccessAndRefreshTokens`：支持按应用配置决定是否签发 Refresh Token。库只在授权请求含 `offline_access` 时才签发，所以 `always_issue_refresh_token` 需在 `CreateAuthRequest` 中为该应用补上此 scope
   - `TokenRequestByRefreshToken` / `CreateAccessAndRefreshTokens`（刷新时）：实现 **70% 窗口轮换策略**（旧 Refresh Token 已用去 70% 及以上有效期时生成新令牌并标记旧令牌已轮换，否则原样返回旧令牌；Public Client 每次都轮换，且新令牌沿用原到期时间，不无限续期；旧令牌被重放时吊销整条令牌族 `token_family_id`，并留约 10 秒宽限期，避免多标签页并发刷新被误判）
   - `RevokeToken`：按 Token 撤销；按会话撤销由业务层通过 `oidc_tokens.session_id` 完成（库接口不提供）

2. **`op_storage.go`（`op.OPStorage`）**：
   - `GetClientByClientID`：从 `applications` 表加载客户端配置，返回自定义 `op.Client` 实现；机密客户端校验 `application_secrets` 表中的**多密钥集合**（使用 `subtle.ConstantTimeCompare` 并跳过已过期密钥）
   - `SigningKey` / `SignatureAlgorithms` / `KeySet`：以 **`ES384`** 签名，`RS256` 公钥仅用于校验旧令牌；`SignatureAlgorithms` 只返回实际用于签名的算法；`/oidc/jwks` 同时暴露 `active` 和 `previous` 公钥实现零中断轮换
   - `SetUserinfoFromRequest`（ID Token）/ `SetUserinfoFromToken`（UserInfo）/ `GetPrivateClaimsFromRequest`（JWT Access Token）。`SetUserinfoFromScopes` 已弃用，留空实现：
     - `op.Client.IDTokenUserinfoClaimsAssertion()` 必须返回 `true`，否则库会把 `email` / `profile` 声明从 ID Token 中去掉，只留在 UserInfo 里
     - `op.Client.IsScopeAllowed()` 需放行 `roles` 等非标准 scope，否则库会静默丢弃
     - `email` scope 输出布尔型 `email_verified`（与 `luix-spring-boot` 和 `luix-go` 的校验逻辑一致）；库的该字段带 `omitempty`，值为 `false` 时会被省略，两端都按未验证处理
     - `profile` scope 除标准声明外，还需输出 Logto 的 `username`、`created_at`，且 `preferred_username` 缺省时回退为 `username`
     - `roles` scope 注入用户的 `roles: string[]` 数组（满足 Dozzle `dozzle_all`）
     - 读取 `system_settings.custom_jwt_config` 中启用的 ID Token 额外声明开关（`roles`、`custom_data`、`identities`、Phase 4 `organizations` / `organization_roles`）
   - `TerminateSessionFromRequest`（可选接口，优先于 `TerminateSession`）：销毁 SSO 会话；`post_logout_redirect_uri` 由库精确校验。存储层拿不到 `http.ResponseWriter`，**SSO Cookie 由包在 `/session/end` 外层的中间件读取和清除**，该中间件同时把当前会话 ID 放入 `context` 供存储层使用

3. **`client_credentials_storage.go`（`op.ClientCredentialsStorage`）**：
   - 支撑 **`M2M` 应用**（`luix-scheduler` → `sky-trading` 以及内置 `Management API`）
   - 接受 `Authorization: Basic`（兼容 `url.QueryEscape` 编码）与 `client_secret_post`
   - 只负责校验客户端密钥（`ClientCredentials`）。`ClientCredentialsTokenRequest` 的参数里没有 `resource`，因此令牌签发放在下面的 `server.go`

4. **`server.go`（嵌入 `*op.LegacyServer`，经 `op.RegisterLegacyServer` 注册）**：
   - **为什么需要**：实测 `v3.56.0` 会忽略 `resource` 参数，JWT 头固定为 `typ: JWT`，且 Access Token 中没有 `scope` 声明，三点都不满足现网 M2M 的格式
   - **覆写 `ClientCredentialsExchange`**：从 `r.Form["resource"]` 读取 `resource`（RFC 8707），匹配 `api_resources.indicator`；未登记或传入多个时返回 `invalid_target`
   - 请求 `scope` 与该 M2M 应用经 `application_roles -> role_scopes` 获得的权限点取交集，未授权的 scope 直接去掉；交集为空时**仍签发不带 `scope` 的令牌**（与 Logto 行为一致，报错会让现有任务失败）
   - 用 `go-jose` 自行签发 **RFC 9068 `typ: at+jwt`**、`ES384` 的 JWT（含 `iss`、`aud: <resource>`、`scope`、`client_id`、`sub: <app_id>`、`iat`、`exp`、`jti`），有效期取 `api_resources.access_token_ttl_sec`
   - **覆写 `CodeExchange`**：授权请求带有 `code_challenge` 而换取令牌时没有 `code_verifier`，返回 `invalid_grant`。`LegacyServer` 对机密客户端会跳过这项检查，等于 PKCE 可被降级绕过
   - 用户 Access Token：不带 `resource` 时为不透明令牌（供 `/oidc/me` 使用）；授权码与刷新流程带 `resource` 时，同样在 `CodeExchange` / `RefreshToken` 覆写中签发 `at+jwt`

### 4.3 跨应用 SSO、`prompt=none` 与应用访问控制流程

库不管理登录会话，也不处理 `prompt=none`：`/oidc/auth` 校验参数后一律跳转到 `op.Client.LoginURL()`。因此 `LoginURL` 指向我们自己的服务端入口 **`GET /interaction/{authRequestID}`**，由它决定下一步：

1. SSO 会话有效、满足 `max_age` 且不是 `prompt=login`，并通过账号状态与应用访问规则检查 → 标记请求完成，302 到 `/oidc/auth/callback?id=...`。
2. `prompt=none` 但未登录 → 用 `op.AuthRequestError` 把 `login_required` 返回给应用；规则拒绝时返回 `access_denied`。
3. 其他情况 → 302 到登录页 `/sign-in`。`prompt=login` 要求本次重新认证，完成时间必须晚于请求创建时间。

> **安全要求（必须实现）**：`/oidc/auth` 时下发一个随机的 HttpOnly 交互 Cookie，其哈希存入 `oidc_auth_requests.browser_binding_hash`；交互入口、登录 API 和 `/oidc/auth/callback` 都要校验。否则攻击者可把自己发起的登录链接发给受害者，等受害者登录后，用同一个请求 ID 访问 callback 取走受害者身份的授权码。

```mermaid
sequenceDiagram
    participant U as 浏览器
    participant V as luix-video
    participant R as luix-read
    participant P as luix-passport (:3011)

    U->>V: 点击登录
    V->>P: GET /oidc/auth (PKCE S256)
    P-->>U: 下发交互 Cookie，302 至 /interaction/{id}
    U->>P: GET /interaction/{id}
    P-->>U: 无 SSO 会话，302 至 /sign-in
    U->>P: 完成 Google 或密码登录
    P->>P: 校验应用访问控制规则 (用户/角色)
    P->>P: 创建 user_sessions (SSO Cookie, 14 天 TTL)
    P-->>U: 302 至 /oidc/auth/callback?id=...，再 302 回调 luix-video?code=...
    V->>P: POST /oidc/token (code + code_verifier)
    P-->>V: id_token (ES384) + access_token

    U->>R: 点击登录 (不带 prompt=login) 或静默 prompt=none
    R-->>U: 302 至 passport /oidc/auth
    U->>P: GET /oidc/auth，再到 /interaction/{id} (浏览器携带 SSO Cookie)
    P->>P: 命中有效 SSO 会话 + 账号未禁用 + 校验 luix-read 访问规则
    alt 通过校验
        P-->>U: 跳过登录页，直接 302 回调 luix-read?code=...
    else prompt=none 且未登录/需交互
        P-->>U: 302 回调 luix-read?error=login_required
    else 应用访问规则拒绝
        P-->>U: 重定向 /access-denied (prompt=none 时返回 access_denied)
    end
```

---

## 5. PostgreSQL 终态数据库 Schema 设计

除关联表与会话表外，全部表使用 `TEXT` 主键（保留 Logto 迁移 ID，新记录由 `luix-go/id` 生成 TSID）。TSID 可预测，`client_secret`、授权码、Refresh Token、会话令牌一律用 `crypto/rand` 生成至少 32 字节。加密字段（`*_enc`）统一为 `TEXT`，存 `luix-go/crypto` 输出的 Base64 密文，时间字段统一 `TIMESTAMPTZ`（UTC），JSON 字段统一 `JSONB`。

### 5.1 Phase 1 核心表（`00001_initial_schema.sql`）

| 分组 | 表名 | 核心字段 | 关键约束 / 索引 |
| --- | --- | --- | --- |
| **系统与密钥** | `system_settings` | `key` (PK)、`value` (`JSONB`)、`updated_at` | 存储 `oidc_config`（会话 TTL 等）、`sign_in_experience`、`custom_jwt_config`、`security_policy` |
| | `signing_keys` | `id` (PK)、`alg` (`ES384`/`RS256`)、`private_key_enc`、`public_jwk` (`JSONB`)、`status` (`active`/`previous`/`revoked`)、`created_at`、`rotated_at` | 同一 `alg` 最多一个 `active` 唯一部分索引；`private_key_enc` 可空（仅用于验签的旧公钥）；`id` 即 JWK `kid`（**从 Logto 迁入的密钥保留其原 `kid`**，避免切换期间与 `/oidc/jwks` 不一致；新生成的密钥取 RFC 7638 SHA-256 指纹） |
| | `cookie_keys` | `id` (PK)、`key_enc`、`status` (`active`/`previous`)、`created_at` | 用于会话与临时交互 Cookie 签名轮换 |
| | `admin_users` | `id` (PK)、`username` (UNIQUE)、`email`、`password_hash`、`role`、`enabled`、`last_login_at`、`created_at` | 与终端用户表 `users` 物理隔离，专供 `:3012` 管理后台登录 |
| | `admin_sessions` | `token` (PK)、`data` (`BYTEA`)、`expiry` (`TIMESTAMPTZ`) | `scs/pgxstore` 标准三列；与终端用户会话分表 |
| | `login_lockouts` | `identifier` (PK)、`failed_attempts`、`locked_until`、`updated_at` | 防爆破锁定（按标准化标识/IP 计数） |
| **应用** | `applications` | `id` (PK)、`name`、`description`、`type` (`traditional_web`/`spa`/`native`/`m2m`)、`redirect_uris` (`TEXT[]`)、`post_logout_redirect_uris` (`TEXT[]`)、`cors_allowed_origins` (`TEXT[]`)、`custom_data` (`JSONB`)、`id_token_ttl_sec`、`refresh_token_ttl_sec`、`rotate_refresh_token`、`always_issue_refresh_token`、`backchannel_logout_uri`、`backchannel_logout_session_required`、`branding_enabled`、`branding_config` (`JSONB`)、`access_control_enabled`、`created_at`、`updated_at` | `id` 直接沿用 Logto `app_id`（`client_id`） |
| | `application_secrets` | `id` (PK)、`application_id` (FK)、`name`、`secret_enc`、`secret_hash`、`expires_at`、`created_at` | 支持多密钥平滑轮换；校验优先用 `secret_hash`（常量时间比较），后台展示解密 `secret_enc` |
| | `application_access_rules` | `id` (PK)、`application_id` (FK)、`rule_type` (`user`/`user_role`/`organization`/`organization_role`)、`target_id`、`organization_id`、`created_at` | 唯一索引 `(application_id, rule_type, target_id, organization_id) NULLS NOT DISTINCT`；`organization_id` 仅 `organization_role` 使用，因为该规则由「组织 + 组织角色」共同确定 |
| **用户与会话** | `users` | `id` (PK)、`username`、`email`、`email_verified`、`phone`、`phone_verified`、`name`、`avatar_url`、`password_hash`、`password_algo` (`argon2id`/`argon2i`/`bcrypt`)、`suspended`、`mfa_required`、`profile` (`JSONB`)、`custom_data` (`JSONB`)、`registered_app_id`、`last_sign_in_at`、`created_at`、`updated_at` | `id` 直接沿用 Logto `user.id`（OIDC `sub`）；大小写不敏感邮箱/用户名唯一部分索引；`registered_app_id` 外键设为 `ON DELETE SET NULL`（避免删除应用时阻塞或级联删除用户） |
| | `user_identities` | `id` (PK)、`user_id` (FK)、`connector_id` (FK)、`provider_user_id`、`details` (`JSONB`)、`created_at` | 唯一索引 `(connector_id, provider_user_id)` |
| | `sso_sessions` | `token` (PK)、`data` (`BYTEA`)、`expiry` (`TIMESTAMPTZ`) | `scs/pgxstore` 标准三列（它只读写这三列），`data` 中保存 `user_sessions.id` |
| | `user_sessions` | `id` (PK)、`user_id` (FK)、`auth_time`、`amr` (`TEXT[]`)、`user_agent`、`ip_address`、`created_at`、`last_active_at`、`expires_at`、`revoked_at` | 会话是否有效以本表为准，每次使用 SSO 时检查；`id` 可安全展示，并作为 Phase 5 的 `sid`；索引 `(user_id, expires_at)` 支持 Phase 2 在线会话列表与踢下线 |
| **RBAC** | `api_resources` | `id` (PK)、`name`、`indicator` (UNIQUE)、`access_token_ttl_sec`、`is_builtin`、`created_at`、`updated_at` | 内置一条 `Management API`，`indicator` **固定保留 Logto 的 `https://default.logto.app/api`**：它写在 `luix-scheduler` 已保存的凭据和令牌 `aud` 中，改名会让现有 M2M 任务失败 |
| | `api_scopes` | `id` (PK)、`resource_id` (FK)、`name`、`description`、`created_at` | 唯一索引 `(resource_id, name)` |
| | `roles` | `id` (PK)、`name` (UNIQUE)、`description`、`type` (`user`/`m2m`)、`created_at`、`updated_at` | `name` 如 `dozzle_all`、`Logto Management API access` |
| | `role_scopes` | `role_id` (FK)、`scope_id` (FK) | 复合主键 `(role_id, scope_id)` |
| | `user_roles` | `user_id` (FK)、`role_id` (FK) | 复合主键 `(user_id, role_id)` |
| | `application_roles` | `application_id` (FK)、`role_id` (FK) | 复合主键 `(application_id, role_id)` |
| **连接器** | `connectors` | `id` (PK)、`connector_key`、`category` (`email`/`social`/`enterprise_oidc`)、`name`、`config_enc`、`enabled`、`sort_order`、`metadata` (`JSONB`)、`created_at`、`updated_at` | 含 SMTP、Google、GitHub、通用 OAuth2 / OIDC；`id` 沿用 Logto 连接器 ID，因为它是社交回调地址的一部分（见 8.2）；`config_enc` 存 AES-256-GCM 密文 |
| **OIDC 运行态** | `oidc_auth_requests` | `id` (PK)、`application_id`、`redirect_uri`、`state`、`nonce`、`scopes` (`TEXT[]`)、`response_type`、`code_challenge`、`code_challenge_method`、`response_mode`、`prompt` (`TEXT[]`)、`max_age`、`login_hint`、`ui_locales` (`TEXT[]`)、`resources` (`TEXT[]`)、`browser_binding_hash`、`session_id`、`user_id`、`auth_time`、`amr` (`TEXT[]`)、`done_at`、`expires_at`、`created_at` | 索引 `expires_at` 供后台定期清理 |
| | `oidc_auth_codes` | `code_hash` (PK)、`auth_request_id`、`token_family_id`、`expires_at`、`consumed_at` | 只存 SHA-256 哈希，防库泄露伪造授权码；`auth_request_id` **不设级联外键**：库换取令牌后会删除授权请求，已消费的授权码仍要保留到过期，才能识别重放并吊销对应令牌族 |
| | `oidc_tokens` | `id` (PK)、`token_hash` (UNIQUE，可空)、`token_type` (`access`/`refresh`)、`token_family_id`、`session_id`、`application_id`、`user_id`、`scopes` (`TEXT[]`)、`resources` (`TEXT[]`)、`auth_time`、`amr` (`TEXT[]`)、`expires_at`、`rotated_at`、`revoked_at`、`created_at` | 索引 `(token_family_id)`、`(session_id)`、`expires_at`、`(user_id, application_id)`；`token_hash` 只用于 Refresh Token，不透明 Access Token 由库加密 `id` 生成，凭 `id` 查找 |

> 后台定期清理任务（轻量 Go ticker，每 15 分钟执行一次）负责清理过期的 `oidc_auth_requests`、`oidc_auth_codes`、`oidc_tokens`、`user_sessions` 和 `login_lockouts`，零外部队列依赖。`sso_sessions` 与 `admin_sessions` 由 `pgxstore` 自带的清理协程处理。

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
   - 该密钥丢失后，全部加密数据都无法恢复，数据库备份也会失去作用，必须**与数据库备份分开保存**（如密码管理器）。
   - 使用 AES-256-GCM 加密 `signing_keys.private_key_enc`、`cookie_keys.key_enc`、`connectors.config_enc`、`application_secrets.secret_enc` 及后续 MFA TOTP 密钥。
2. **密码哈希与平滑升级**：
   - 新设/重置密码统一使用 **Argon2id**（内存 `19 MiB`、时间 `2`、并行度 `1`，即 OWASP 最低推荐值），并用容量为 `2` 的信号量限制同时进行的哈希次数，防止突发登录拉爆容器内存。
   - 用户不存在时也执行一次等价哈希，避免通过响应时间枚举账号。
   - 对 Logto 迁入的历史哈希保留 `password_algo` 标记，验证通过后自动透明重哈希为 Argon2id。
3. **OIDC 签名密钥轮换（零中断）**：
   - `active` 私钥负责签发所有新 Token；点击「轮换私钥」时原子事务将旧 `active` 降级为 `previous` 并生成新 `active` `ES384` 密钥。`previous` 可以有多把，只有轮换时间超过最长令牌有效期后才能标记为 `revoked`，否则短时间内连续轮换两次会让仍有效的令牌立即失效。
   - `/oidc/jwks` 同时暴露 `active` + `previous` 的公钥，确保正在流通的 JWT 在轮换期间无缝验签通过。
4. **社交账号自动关联**：
   - 只有当社交平台返回的邮箱**已验证**，且本地账号 `email_verified = true` 时才按邮箱自动关联；任何一方未验证都不关联，否则可借未验证邮箱接管他人账号。GitHub 需调用 `/user/emails` 取已验证的主邮箱。
   - Phase 1 没有邮箱验证码，自助注册只开放社交登录与「用户名 + 密码」，不接受用户自填邮箱；邮箱注册随 Phase 2 验证码一起开放。
5. **双端口与会话隔离**：
   - `:3011`（Terminal User SSO Cookie）与 `:3012`（Console Admin Cookie）使用**不同 Cookie 名、不同 `scs.SessionManager`、不同域**，避免权限混淆。
   - 管理后台所有写操作强制 CSRF 防护与 `SameSite=Lax` + `HttpOnly` + `Secure`（生产环境）。
   - Management API（`/api/v1/*`）支持双鉴权：1) 有效的 Console Admin 会话；2) 带有效 `ES384` `at+jwt` 且包含 `Management API` `all` scope 的 M2M Bearer Token。
6. **代理与限流**：
   - `TRUST_PROXY_HEADER=true` 时解析 `CF-Connecting-IP` / `X-Forwarded-For` 获取真实客户端 IP，用于防爆破限流、锁定与审计日志。这些请求头可被伪造，仅当 `3011` / `3012` 只能经 Cloudflare Tunnel 或反代访问时才能开启。
   - 锁定按「标识 + IP」计数，并对单个标识另设更高的总阈值，避免他人故意输错密码把用户锁在门外。
   - 全程拒绝开放重定向（精确匹配 `Redirect URIs` 与 `Post Sign-out URIs`）。

---

## 7. 一次性 Logto PostgreSQL 迁移工具设计（`luix-passport migrate-logto`）

### 7.1 调用方式

```bash
# 1. 先预演统计，不写入任何数据
luix-passport migrate-logto \
  --source "$LOGTO_DB_URL" \
  --target "$DB_URL" \
  --dry-run

# 2. 确认无误后执行正式迁移（幂等 UPSERT，可安全重复运行）
luix-passport migrate-logto \
  --source "$LOGTO_DB_URL" \
  --target "$DB_URL"
```

> 迁移时必须使用与正式服务相同的 `APP_SECRET_KEY`，否则服务无法解密迁移来的密钥。省略 `--source` / `--target` 时直接读取 `LOGTO_DB_URL` / `DB_URL`，避免密码出现在进程列表里。

### 7.2 源表 → 目标表映射

迁移器在源库开启 **`BEGIN TRANSACTION READ ONLY`**，严禁写入源库；目标库单事务写入，任意一步失败自动全量回滚。以下映射按 Logto `v1.47.0` 的表结构核对。

读取源库前的两个前提：
- **只迁移 `tenant_id = 'default'`**：Logto 自托管版在同一个库里有 `default`（业务数据）和 `admin`（管理控制台自身的用户、应用、角色）两个租户，所有查询都必须带此条件，否则会把控制台账号和内置应用混入。控制台管理员不迁移，用 `init-admin` 新建。
- **源库账号必须能绕过行级安全（RLS）**：Logto 每张租户表都启用了 RLS，普通账号会查到 0 行且不报错。使用 `postgres` 超级用户；若 `users` 或 `applications` 为 0 行，工具必须报错退出。

| Logto 源表 | Luix Passport 目标表 | 关键迁移策略 |
| --- | --- | --- |
| `users` | `users`、`user_identities` | 保留原 `id` 作为 OIDC `sub`；保留 `password_encrypted` 与算法标识；将 `identities` JSONB 拆分写入 `user_identities`。该 JSON 的键是平台标识（如 `google`）而不是连接器 ID，需先换算成连接器；源表没有 `email_verified` 字段，Logto 只要 `primary_email` 非空就视为已验证，迁移时写 `true`；`Argon2d`、`SHA*`、`MD5`、`Legacy` 哈希不迁移，列入警告并要求重置密码 |
| `applications` | `applications` | 保留原 `id`（`client_id`）、`name`、`type`（枚举换算：`Traditional` → `traditional_web`、`SPA` → `spa`、`Native` → `native`、`MachineToMachine` → `m2m`；`Protected` / `SAML` 列入警告）、`app_level_access_control_enabled`、`oidc_client_metadata`（Redirect/Post-Logout/Back-Channel）、`custom_client_metadata`（CORS 来源 `corsAllowedOrigins`、ID Token TTL、刷新令牌轮换/TTL）、`custom_data` |
| `application_secrets` | `application_secrets` | 保留原密钥值（用 `APP_SECRET_KEY` 加密写入 `secret_enc` 并写入 `secret_hash`）与过期时间；源表主键是 `(tenant_id, application_id, name)`，没有 `id`，需新生成。`applications.secret` 已弃用，以 `#internal:` 开头的值只供 Logto 内部使用，**不能当作有效密钥导入**；仅当某应用在 `application_secrets` 中没有记录且该值不带此前缀时，才补迁为 `Default secret` |
| `application_sign_in_experiences` | `applications.branding_config` | 迁移应用级品牌化配置（浅/深色 Logo、Favicon、品牌色、CSS 覆盖） |
| `application_access_control_user_relations` / `application_access_control_user_role_relations` | `application_access_rules` | 迁移用户/角色规则（如 `skytrading` 规则）；另有 `..._organization_relations`、`..._org_role_relations` 两张组织表，现网未使用，非空时列入警告。应用已开启访问控制但没有迁到任何规则时必须报错，不能默认放行 |
| `resources` / `scopes` | `api_resources` / `api_scopes` | 迁移内置 `Management API` 与自定义资源/权限点，`indicator` 原样保留 |
| `roles` / `roles_scopes` / `users_roles` / `applications_roles` | `roles` / `role_scopes` / `user_roles` / `application_roles` | 完整迁移 `dozzle_all`、`Logto Management API access` 及全部绑定关系 |
| `connectors` | `connectors` | 保留原连接器 `id`，迁移 SMTP 与 Google 连接器配置，经 `APP_SECRET_KEY` 加密后落库；邮件模板还需合并 `email_templates` 表 |
| `sign_in_experiences` | `system_settings` (`sign_in_experience`) | 迁移全局品牌、注册/登录开关、社交登录排序、自动关联配置 |
| `logto_configs` 的 `oidc.session`、`idToken` | `system_settings` (`oidc_config` / `custom_jwt_config`) | 迁移会话 TTL 与 ID Token 声明开关（`systems` 表只存 Logto 自身的全局状态，不需要迁移） |
| `logto_configs` 的 `oidc.privateKeys` | `signing_keys` | **沿用 Logto 当前私钥**（PEM；取 `status = Current`，旧数据没有 `status` 时取第一把），P-384 密钥作为 `active` / `ES384` 导入，其余密钥只导入公钥作为 `previous`；`kid` 算法与 Logto 相同，保持不变。Cookie 密钥不迁移，新生成 |

> **为什么要沿用签名私钥**：各应用会把旧 ID Token 存在会话里（`luix-scheduler` 等），退出时作为 `id_token_hint` 发回。若新服务不认识旧公钥，切换前已登录的用户退出时都会报错；回滚到 Logto 时也有同样问题。沿用后两个方向都不受影响，观察期结束后再点一次「轮换私钥」即可。
>
> 迁移结束后工具自动输出汇总报表（用户数、应用数、密钥数、角色数、连接器数、规则数、警告项）以便人工核对。

### 7.3 平滑切换与回滚方案

1. 在 `luix-infra` 中先保留原 `logto` 容器不删数据，手动新建数据库（`docker exec postgres createdb -U postgres luix_passport`，容器不会自动创建），执行 `migrate` 建表，再运行 `migrate-logto --dry-run` → 正式迁移。
2. 在 `3011` / `3012` 上与 Logto 并行启动 `luix-passport`，验证 Discovery、`/oidc/jwks`、管理员登录和关键应用配置。此时 Issuer 仍指向 Logto 所在域名，完整登录需用一台改了 `hosts` 并走本地反代的机器测试，或另起一个使用测试域名的实例。
3. 切换前重新执行一次正式迁移，补上步骤 1 之后 Logto 中新增或修改的数据；目标库里已手动改过的记录会被源库覆盖，所以切换前不要在新后台修改数据。
4. 确认验证通过后，将 Cloudflare Tunnel / 反代上游从 `3001`/`3002` 切到 `3011`/`3012`，并停止 `logto` 容器（全部 12 个应用无需改 `.env`）。各应用自己的登录状态不受影响；Passport 的 SSO 会话和 Refresh Token 不迁移，用户下次跳转到 Passport 时需重新登录一次。
5. **切换后不要再运行 `migrate-logto`**，否则会用旧数据覆盖新库。工具在正式切换后应拒绝执行（在 `system_settings` 中记录切换标记，需 `--force` 才能覆盖）。
6. 若遇任何异常：反代切回 `3001` / `3002` 并拉起原 `logto` 容器即可快速回滚（源 `logto` 库未被修改）。切换后在新系统里新增的用户、密码和配置修改**不会**回到 Logto，因此观察期内尽量不要改配置。

---

## 8. 前端工程与双入口 UI 设计（`web/`）

### 8.1 双入口构建与内嵌

- 两个 HTML 入口分两次构建（`vite build --mode experience`、`vite build --mode console`），因为一次构建只能有一个输出目录：
  - `web/index-experience.html` → `web/dist/experience/`（由 `:3011` 提供）
  - `web/index-console.html` → `web/dist/console/`（由 `:3012` 提供）
- Go 端通过 `static.go`（`//go:embed all:web/dist`）内嵌单二进制发布。`go:embed` 不支持 `**`，且不加 `all:` 时会漏掉以 `_` 或 `.` 开头的文件；`web/dist/.gitkeep` 需提交到 Git，否则未构建前端时 `go build` / `go test` 会直接编译失败；本地开发时支持设置 `STATIC_DIR` 或 Vite Dev Proxy 热更新。

### 8.2 页面路由规划

- **Experience SPA（`:3011`）**：
  - `/sign-in`：统一登录/注册页（动态拉取全局或应用级品牌色、Logo、深浅模式、CSS 覆盖与可用登录方式；支持密码登录、注册、Google/GitHub 社交登录按钮）
  - `/callback/{connectorId}`：社交登录回调（服务端处理，支持 `GET` 与 `POST`）。**路径与连接器 ID 必须和 Logto 完全一致**，因为该地址已登记在 Google 控制台，不一致会报 `redirect_uri_mismatch`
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
| `ENDPOINT` | 是 | - | 对外端点，如 `https://passport.luixtech.com`（OIDC Issuer 为 `${ENDPOINT}/oidc`，必须与 Logto 完全一致） |
| `ADMIN_ENDPOINT` | 是 | - | 管理控制台外部访问地址，如 `https://passport-admin.luixtech.com` |
| `PORT` | 否 | `3011` | 对外服务监听端口 |
| `ADMIN_PORT` | 否 | `3012` | 管理控制台与 Management API 监听端口 |
| `TRUST_PROXY_HEADER` | 否 | `false` | 是否信任反代/Cloudflare 真实 IP 与 HTTPS 协议头；仅在端口不能被直接访问时设为 `true`（见第 6 节） |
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

同一个仓库里还要一起修改：
- `POSTGRES_DB` 目前默认为 `logto`，保留即可，回滚时仍需要它；新库按 7.3 手动创建。
- Dozzle 告警规则 `Logto Error Logs` 只匹配容器名 `logto`，需改为或新增 `luix-passport`，否则新服务的错误日志不会告警。
- `scripts/backup-postgres.sh` 会自动发现新库，无需修改，但 `PASSPORT_SECRET_KEY` 要另行保存。

---

## 10. 代码质量规范、测试时机与 Phase 1 验收标准

### 10.1 测试编写时机（左移：随模块与垂直切片同步，绝不最后统一补）

认证与授权服务对回归极其敏感（如 PKCE 降级、浏览器绑定绕过、签名算法不匹配、`kid` 不一致），因此采用 **3 层同步测试策略**，不把测试堆到 Phase 结束再补：

| 层级 | 编写时机 | 测试形态 | 退出标准 |
| --- | --- | --- | --- |
| **层 1：安全与核心原语单元测试** | 每个底层包编码完成后**立即编写** | 纯内存 `*_test.go`（表驱动用例），覆盖 `internal/crypto`（AES-GCM、Argon2id/Argon2i/bcrypt）、密码策略、访问控制规则求值、SMTP 模板、Refresh Token 70% 轮换与重放状态机 | 单元测试通过才进入下一个包，不积累未验证代码 |
| **层 2：垂直切片集成与协议测试** | Phase 内**每个垂直切片收尾时同步交付** | Testcontainers PostgreSQL 18 真实库测试 + `httptest` / `coreos/go-oidc/v3` 端到端协议测试 | 每个切片都能独立跑通闭环并自带回归保护 |
| **层 3：Phase 阶段门禁与永久回归** | 每个 Phase 收官及每次修 Bug 时 | 全量 `go test -race -count=1 ./...` + 静态检查 + 前端构建 + Docker RSS 压测；**每个修过的安全/协议 Bug 必须固化为永久回归测试** | 全部绿灯后才允许进入下一 Phase，确保后续迭代不破坏现网兼容性 |

**Phase 1 垂直切片与测试配套节奏**：

1. **Slice A（底座层）**：Schema 迁移 + `sqlc` + `internal/crypto` + 管理员登录 + 系统设置 + 密钥轮换 → 同步交付加密/哈希单元测试与 Testcontainers CRUD / 轮换测试。
2. **Slice B（OIDC 核心协议层）**：`zitadel/oidc/v3` `op.Storage` + `LegacyServer` 覆写 + SSO 交互入口 + 浏览器绑定 + CORS + RP-Logout → 同步交付 `coreos/go-oidc/v3` 互操作测试与安全回归（浏览器绑定、授权码重放、PKCE 降级、CORS、`ES384` `id_token_hint`）。
3. **Slice C（M2M、Management API、连接器）**：`client_credentials` + RFC 8707 `resource` + RFC 9068 `at+jwt` + Management API 双鉴权 + Google/通用社交回调防接管 + SMTP → 同步交付 M2M 端到端、社交自动关联边界（未验证邮箱拒绝关联）与 SMTP 模板渲染测试。
4. **Slice D（Logto 迁移器）**：`migrate-logto` 只读迁移 CLI → 同步交付模拟 Logto `v1.47.0` 源库（含 `admin` 租户、`#internal:` 密钥、已开访问控制但规则为空的异常场景）的 `--dry-run` 与幂等迁移测试。
5. **Slice E（双前端 Experience + Console）**：双入口 Vite 构建与 `go:embed` 静态服务 → 同步交付 `tsc -b` 类型检查、核心表单/校验逻辑测试、以及双产物构建冒烟测试。

### 10.2 代码质量与工程门禁

- **注释规范**：所有导出包、类型、接口与函数必须编写清晰中文 GoDoc 注释；OIDC 协议边界（如 `resource`、`at+jwt`、`prompt=none`、PKCE 降级防护、浏览器绑定）与加密/锁定逻辑必须附行内原因说明。
- **静态分析与竞态检测**：提交或阶段收官前必须通过 `go vet ./...`、`go test -race -count=1 ./...` 与 `golangci-lint`（启用 `errcheck`、`staticcheck`、`gosec`、`unused`）。
- **核心覆盖率目标**：安全与协议核心包（`internal/crypto`、`internal/oidcprovider`、`internal/security`、`internal/migrate/logto`）核心逻辑测试覆盖率目标 **≥ 80%**。
- **敏感信息零泄露**：`slog` 结构化日志严禁输出密码、主密钥、`client_secret`、授权码、Access/Refresh Token 明文及连接器认证凭据。
- **前端质量规范**：`tsc -b` 零错误、遵守 `@luixtech/ui` Monochrome-First 与 `solar-icon-set` 规范、无未使用变量或导入。
- **CI 门禁**：GitHub Actions 在构建并推送 Docker 镜像前，强制跑通后端测试与前端构建。

### 10.3 Phase 1 验收清单

1. **单元测试**：覆盖 `internal/crypto`（AES-GCM、Argon2id/Argon2i/bcrypt）、密码策略校验、应用访问控制规则求值、SMTP 模板渲染、Refresh Token 70% 轮换与重放吊销。
2. **PostgreSQL 18 集成测试（Testcontainers）**：跑通 `goose` 迁移 + 全部 `sqlc` CRUD 查询 + `op.Storage` 完整生命周期。
3. **OIDC 协议端到端互操作测试**：
   - 使用 `github.com/coreos/go-oidc/v3` 模拟 `luix-read` / `luix-video`：验证 Discovery、Authorization Code + PKCE `S256`、UserInfo（`/oidc/me`）、ID Token 中直接包含 `email` 与布尔型 `email_verified`、跨应用 SSO 免登、`prompt=none`、`prompt=login`、RP-Logout（含 `ES384` 签名、已过期以及由 Logto 签发的 `id_token_hint`）。
   - 模拟 **`luix-scheduler` M2M**：`Authorization: Basic` + `grant_type=client_credentials` + `resource` + `scope`，校验返回 `ES384` + `typ: at+jwt` + 正确 `aud`/`scope`；未登记的 `resource` 返回 `invalid_target`；未授权的 `scope` 被去掉但仍返回令牌。
   - **安全回归**：换一个浏览器用同一请求 ID 访问 `/oidc/auth/callback` 被拒绝；授权码重放失败并吊销已签发令牌；带 `code_challenge` 却省略 `code_verifier` 被拒绝；未登记来源的 CORS 请求不返回允许头。
   - 模拟 **`dozzle`**：携带 `roles` scope，校验 ID Token / UserInfo 返回 `roles: ["dozzle_all"]`。
   - 模拟 **应用级访问控制**：非授权用户登录 `skytrading` 被拒绝；授权用户正常放行。
   - 模拟 **密钥轮换**：轮换私钥后 `/oidc/jwks` 含双公钥，旧 Token 与新 Token 均可验签通过。
4. **Logto 迁移工具回归测试**：在 Testcontainers PG 中构造模拟 Logto 核心表与数据，验证 `--dry-run` 零写入、正式迁移幂等可重跑且 `sub`/`client_id`/`client_secret`/规则/角色/连接器 ID/签名 `kid` 100% 保留；测试数据需包含 `admin` 租户和 `#internal:` 密钥，确认两者都不会被导入。
5. **构建与资源验证**：
   - `go test -race ./...` 全绿
   - `web/` 执行 `tsc -b` 与两次 `vite build`（`experience`、`console`）零错误
   - Docker 镜像单容器启动空载 RSS **< 50 MB**，并发登录（Argon2id）时不超过容器限额 `96m`
