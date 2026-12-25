# Luix Passport（Go 重写）功能清单与需求追踪

本文档用于记录参考 **Logto 开源版（管理控制台 18 个菜单项）** 的完整功能清单、现网 Luix 生态硬依赖、技术决策状态与分期草案。需求讨论过程中每拍板一项，同步更新此文档，避免遗漏。

---

## 1. 项目定位与当前决策状态

### 1.1 已定决策

| 决策项 | 当前结论 | 说明 |
| --- | --- | --- |
| **目标仓库** | `/home/pm6422/workspace/luix-passport` | 旧 Java / Spring Boot 代码已清空并本地提交（`60a1640b`），保留 `.git` 历史 |
| **后端语言与 OIDC 协议底座** | **Go + `github.com/zitadel/oidc/v3`** | Apache-2.0 协议、OpenID Certified；协议状态机交给成熟库，业务层专注模型、管理后台与登录体验 |
| **资源占用目标** | **常驻内存 15 ~ 50 MB RSS** | 替代现网 Logto（Node.js，约 180 ~ 300 MB，容器限额 `384m`）；密码哈希注意控制内存参数（如 Argon2id 16 ~ 32 MB 或 bcrypt），签名优先 `ES384` / `ES256` |
| **代码与注释要求** | 清晰完整的注释 | 严格编写 GoDoc 注释（包、结构体、接口、方法职责）以及关键 OIDC 协议细节与安全校验的行内注释 |

### 1.2 待定决策（待逐项讨论确认）

- [ ] **功能范围与分期**：下文 18 项菜单各自「保留 / 简化 / 砍掉」及所属期数
- [ ] **数据库选型**：PostgreSQL 18（复用 `luix-infra` 共享实例，`pgx/v5 + goose + sqlc`） vs SQLite（`modernc.org/sqlite`） vs 双驱动
- [ ] **端口与域名形态**：兼容 Logto 双端口/双域名（`3001` 对外 `/oidc` + 登录页、`3002` 管理后台） vs 单端口按路径分流（如 `/console`）
- [ ] **前端架构与打包方式**：React + Vite + `@luixtech/ui`（`go:embed` 嵌入单二进制发布） vs 登录页与控制台分离
- [ ] **现网 Logto 数据迁移**：切换时直接新建配置 vs 编写一次性数据迁移脚本

---

## 2. 现网 Luix 生态硬依赖（无缝平替基线）

已核对工作区内各项目配置及现网 **Logto `v1.47.0`** 控制台截图（当前约 **2 名用户**、**12 个可见应用**），以下客户端与特性依赖 `https://passport.luixtech.com/oidc`，作为 MVP 零业务代码改动切换的兼容性基线：

### 2.1 现网应用清单（按截图记录，不含任何密钥或生产 ID）

| 应用类型 | 应用名称 | 关键协议与业务依赖（已核对部分） |
| --- | --- | --- |
| 传统网页应用（Traditional Web） | `skytrading` | Spring Boot 4（`luix-spring-boot`）：`/oidc`、`/oidc/jwks`、JWT `ES384`/`RS256`、`openid profile email`、`email_verified: true`、RP-Logout；**已开启应用级品牌化与访问控制规则** |
| 传统网页应用（Traditional Web） | `luix-scheduler`、`luix-video`、`luix-read` | Go（`luix-go/auth`）：Authorization Code + **PKCE (`S256`)**、`openid profile email`、`/oidc/me`、`email_verified: true`、RP-Logout（`id_token_hint` + `post_logout_redirect_uri`） |
| 传统网页应用（Traditional Web） | `oauth2-proxy`（Adminer） | Traditional Web 机密客户端 + **PKCE (`S256`)**、`openid email profile` |
| 传统网页应用（Traditional Web） | `dozzle` | Logto 特色 **`roles` scope** → 在 Token / UserInfo 返回 `roles` 数组声明（例如 `dozzle_all`） |
| 传统网页应用（Traditional Web） | `cloudflare-access`、`arcane`、`openlist`、`alist`、`passport-client` | 标准 OIDC Traditional Web 接入（切换时需核对各自回调地址与 scope） |
| 机器对机器（M2M） | `M2M` | `client_credentials` 模式；已绑定内置 `Logto Management API access` 角色（权限 scope `all`，用于调用 Management API） |
| 前端 SPA 测试客户端 | `@logto/react` / 标准 OIDC SPA | Public Client（无 `client_secret`）+ PKCE + CORS 跨域白名单 |

### 2.2 现网实际已启用的关键特性（截图实测）

- **Google 社交登录**：现网登录页主要使用 Google 社交登录（已启用自动关联相同标识符账户）
- **SMTP 邮件连接器**：已配置 SMTP（短信连接器未配置）
- **应用级品牌化**：`skytrading` 已开启应用级登录体验（独立浅/深色 Logo、Favicon、品牌色、CSS 覆盖）
- **应用级访问控制（规则）**：`skytrading` 已开启应用级访问控制开关（限制仅符合自定义允许规则的用户访问该应用）
- **全局刷新令牌默认值参考**：`skytrading` 已开启「轮换刷新令牌」（时效超过 70% 或满足条件时轮换），有效期默认 **14 天**
- **ID Token 额外声明开关**：现网在「自定义 JWT → 用户 ID 令牌」中已勾选 `roles`（以及 `organizations`、`organization_roles`）
- **OIDC 会话与密钥配置**：全局 SSO 会话最大 TTL 默认 **14 天**；OIDC 私钥算法为 **EC**

### 需兼容的 Logto OIDC 端点路径（挂载于 `/oidc`）

- [ ] `/oidc/.well-known/openid-configuration`（Discovery 元数据）
- [ ] `/oidc/jwks`（公钥集合，支持 `ES384` / `RS256` 与轮换期多 Key 并存）
- [ ] `/oidc/auth`（Authorization Code + PKCE `S256`、`prompt=login|none`、`state`、`nonce`）
- [ ] `/oidc/token`（`authorization_code`、`refresh_token` 轮换、`client_credentials`）
- [ ] `/oidc/me`（UserInfo，支持 `openid` / `profile` / `email` / `roles` 等 scopes）
- [ ] `/oidc/session/end`（RP-Initiated Logout，校验 `post_logout_redirect_uri`）
- [ ] `/oidc/token/revocation`（令牌吊销）
- [ ] `/oidc/token/introspection`（令牌内省，按需）

---

## 3. Logto 管理控制台 18 项完整功能清单（1:1 对齐菜单）

### 3.1 总览状态表

参考截图：[侧边栏完整菜单](./screenshots/00-sidebar-menu.png)

| 编号 | 分组 | 功能模块 | 决策（保留/简化/砍掉） | 计划分期 | 备注 |
| --- | --- | --- | --- | --- | --- |
| 1 | 顶部总览 | 开始上手（Get started） | 待确认 | 待定 | 待补充截图或讨论 |
| 2 | 顶部总览 | 仪表盘（Dashboard） | 待确认 | 待定 | （已按截图录入详情）总用户、新增、DAU 折线图、WAU/MAU |
| 3 | 身份验证 | 全部应用（Applications） | 待确认 | 待定 | （已按截图录入详情）现网硬依赖：12 个应用 + 应用级品牌化/访问控制规则 |
| 4 | 身份验证 | 登录与账户（Sign-in & account） | 待确认 | 待定 | （已按截图录入详情，收集用户资料 Tab 待补）原生白标无 Powered by Logto |
| 5 | 身份验证 | 多因素认证（MFA） | 待确认 | 待定 | （已按截图录入详情）含 5 类因素、备份码、可信设备 |
| 6 | 身份验证 | 连接器（Connectors） | 待确认 | 待定 | （已按截图录入详情）现网已用：SMTP + Google |
| 7 | 身份验证 | 企业SSO（Enterprise SSO） | 待确认 | 待定 | （已按截图录入详情）Entra ID / Google Workspace / Okta / 自定义 OIDC & SAML |
| 8 | 身份验证 | 安全（Security） | 待确认 | 待定 | （已按截图录入全部 4 个 Tab 详情）密码策略、验证码、阻止列表、常规锁定 |
| 9 | 授权 | API 资源（API resources） | 待确认 | 待定 | （已按截图录入详情）现网仅使用内置 Management API |
| 10 | 授权 | 角色（Roles） | 待确认 | 待定 | （已按截图录入详情）现网共 2 个角色：`Management API access`（M2M）、`dozzle_all`（用户） |
| 11 | 授权 | 组织模板（Organization templates） | 待确认 | 待定 | （已按截图录入详情）现网为空（未使用） |
| 12 | 用户 | 组织（Organizations） | 待确认 | 待定 | （已按截图录入详情）现网为空（未使用） |
| 13 | 用户 | 用户管理（User management） | 待确认 | 待定 | （已按截图录入列表、创建弹窗与详情 4 个 Tab 全部详情）现网硬依赖 CRUD/禁用/`email_verified`/角色/会话 |
| 14 | 开发者 | Actions | 待确认 | 待定 | （已按截图录入详情）3 个事件点，现网均未配置 |
| 15 | 开发者 | 自定义 JWT（Custom JWT） | 待确认 | 待定 | （已按截图录入详情）ID 令牌已勾选 `roles`、`organizations`、`organization_roles` |
| 16 | 开发者 | Webhooks | 待确认 | 待定 | （已按截图录入详情）8 组完整事件清单已录入 |
| 17 | 开发者 | 审计日志（Audit logs） | 待确认 | 待定 | （已按截图录入详情）支持按事件/应用/时间筛选 |
| 18 | 租户 | 租户设置（Tenant settings） | 待确认 | 待定 | （已按截图录入详情）OIDC 会话 TTL 14 天、EC 私钥/Cookie 密钥轮换、成员管理 |

---

### 3.2 分模块详细子功能清单

#### 1. 开始上手（Get started）
- [ ] 初始化新手引导清单（创建应用、配置登录方式、配置邮件/社交连接器、创建角色等）
- [ ] 各框架/工具接入指南与配置示例（Go `luix-go`、Spring Boot `luix-spring-boot`、React SPA、`oauth2-proxy`、Dozzle）

#### 2. 仪表盘（Dashboard）*(已按截图录入详情)*
参考截图：[仪表盘](./screenshots/01-dashboard.jpg)
- [ ] 核心统计卡片：总用户、今日新增、7 日新增（均带增量指示）
- [ ] 日活用户（DAU）折线图：含日期选择器，展示近 30 天日活趋势与当日数值
- [ ] 周活用户（WAU）、月活用户（MAU）统计卡片（带增量指示）

#### 3. 全部应用（Applications）*(已按截图录入详情)*
参考截图：[应用列表](./screenshots/02-applications-list.jpg) · [应用设置](./screenshots/03-app-detail-settings.jpg) · [应用品牌化](./screenshots/04-app-detail-branding.jpg) · [应用规则](./screenshots/05-app-detail-rules.jpg) · [规则下拉](./screenshots/40-app-rules-dropdown.jpg) · [规则-用户](./screenshots/41-app-rule-users.png) · [规则-用户角色](./screenshots/42-app-rule-user-roles.png) · [规则-组织](./screenshots/43-app-rule-orgs.png) · [规则-组织角色](./screenshots/44-app-rule-org-roles.png)
- [ ] 列表 Tabs：`我的应用`、`第三方应用`
- [ ] 应用类型：Traditional Web（传统网页应用）、Single Page App（单页应用）、Native（移动/原生应用）、Machine-to-Machine（M2M 机器对机器）
- [ ] 应用详情 3 个 Tabs：`设置`、`品牌化`、`规则`（右上含「查看指南」与更多操作菜单）
- [ ] `设置` Tab：
  - [ ] 基础信息：应用名称、描述、重定向 URIs、退出登录后重定向 URIs、CORS 允许的来源、自定义数据（JSON）
  - [ ] 端点与凭据：服务端点、发行者端点（Issuer）、JWKS URI、展开详细端点信息、App ID（可复制）
  - [ ] **多应用密钥管理**：密钥列表（名称、值可显隐/复制、到期时间）、`+ 创建新密钥`（支持多密钥平滑轮换）
  - [ ] 刷新令牌设置：总是颁发刷新令牌开关、轮换刷新令牌开关（原刷新令牌时效过 70% 或满足条件时发放新令牌）、刷新令牌有效期（天，默认 14）
  - [ ] **后端通道注销（Back-Channel Logout）**：URI 配置 + 是否需要会话开关（包含 `sid` 声明标识 RP/OP 会话）
  - [ ] **令牌交换（Token Exchange）**：允许令牌交换开关（供用户冒充和个人访问令牌 PAT 使用）
- [ ] `品牌化` Tab（*现网 `skytrading` 已启用*）：
  - [ ] 启用应用级登录体验开关（关闭时回退使用全局登录体验）
  - [ ] 应用 Logo URL（浅色 / 深色）、Favicon URL（浅色 / 深色）
  - [ ] 品牌颜色（浅色 / 深色）、CSS 覆盖
- [ ] `规则` Tab（访问控制，*现网 `skytrading` 已启用*）：
  - [ ] 启用应用级访问控制开关（关闭时所有已注册用户均可访问）
  - [ ] 自定义允许规则列表（`+ 添加规则`，启用时至少需一条规则），共 **4 类规则**（均为双栏穿梭搜索选择器）：
    - [ ] `用户`：指定具体用户可访问此应用
    - [ ] `用户角色`：拥有所选用户角色的用户可访问此应用
    - [ ] `组织`：所选组织中的当前和未来成员可访问此应用
    - [ ] `组织角色`：在所选组织中拥有所选组织角色的成员可访问此应用
- [ ] M2M 应用关联 API 资源权限 / M2M 角色

#### 4. 登录与账户（Sign-in & account）*(已按截图录入详情，收集用户资料 Tab 待补)*
参考截图：[品牌](./screenshots/06-signin-branding.jpg) · [注册与登录](./screenshots/07-signin-register-login.jpg) · [账户中心](./screenshots/08-signin-account-center.jpg) · [内容](./screenshots/09-signin-content.jpg)
- [ ] 5 个 Tabs：`品牌`、`注册与登录`、`收集用户资料`（待补截图）、`账户中心`、`内容`
- [ ] 右侧**实时登录预览**：桌面网页 / 移动设备切换、浅色 / 深色切换、语言切换、新窗口实时预览
- [ ] `品牌` Tab：
  - [ ] 品牌颜色（浅色 / 深色）、公司 Logo URL（浅色 / 深色）、Favicon URL（浅色 / 深色）
  - [ ] 开启深色模式开关
  - [ ] 隐藏品牌水印（Logto 为 Cloud 专属付费项；自研版原生无 `Powered by Logto`）
- [ ] `注册与登录` Tab：
  - [ ] 注册标识（`+ 添加注册方式`）、收集用户资料入口
  - [ ] 登录标识和身份认证设置（`+ 添加登录方式`）
  - [ ] 社交登录：连接器列表与拖拽排序（现网已启用 `Google`）；社交登录体验开关（要求提供缺失的注册标识符、自动关联具有相同标识符的账户）
  - [ ] 通行密钥登录（Passkey / WebAuthn）开关
  - [ ] 高级选项：启用企业单点登录（SSO）开关、邮箱域名匹配前显示 SSO 连接器名称和标识开关、启用用户注册开关（关闭后仅限管理员创建）、用户名策略管理（长度、允许字符、是否区分大小写）、未知会话重定向 URL
- [ ] `收集用户资料` Tab：*待补充截图*
- [ ] `账户中心` Tab：
  - [ ] 启用账户中心和 Account API 总开关
  - [ ] 预构建 UI 路由：综合页（`/account/security`、`/account/profile`、`/account/sessions`）；单一任务流程（`/account/email`、`/account/phone`、`/account/username`、`/account/password`、`/account/passkey/add`、`/account/passkey/manage`、`/account/authenticator-app`、`/account/backup-codes/*`、`/account/social/:connectorId` 等，支持 `redirect`、`show_success=true`、`ui_locales`、`login_hint`、`identifier` 参数）
  - [ ] Account API 细粒度字段权限（关闭 / 只读 / 可编辑）：
    - [ ] 身份标识：用户名、电子邮件地址、手机号码、社交身份
    - [ ] 认证要素：密码、多因素认证、Passkey
    - [ ] 会话管理：会话、可信设备
    - [ ] 开发者设置：个人访问令牌（PAT）
    - [ ] 用户资料：姓名、头像、资料、自定义数据
  - [ ] WebAuthn 关联来源、删除账号端点 URL
  - [ ] 最近一次身份验证：最大身份验证时长（分钟，默认 10，用于敏感操作 Step-up 二次校验）
  - [ ] **密钥保险库（Secret Vault）**：安全存储社交与企业连接器的第三方访问令牌
  - [ ] 自定义 CSS 覆盖
- [ ] `内容` Tab：
  - [ ] 条款（Terms）：使用条款 URL、隐私政策 URL、同意条款模式（如继续自动同意条款）
  - [ ] 支持信息：支持电子邮箱、支持网站（错误页展示）
  - [ ] 语言设置：启用自动检测开关、管理语言、默认语言
- [ ] 忘记密码 / 邮箱验证 / 重置密码流程、Consent 授权确认页、单点登录会话（SSO Session）

#### 5. 多因素认证（MFA）*(已按截图录入详情)*
参考截图：[多因素认证](./screenshots/10-mfa.jpg)
- [ ] 多因素类型：
  - [ ] Passkeys（WebAuthn 生物识别、手机扫描或安全密钥）
  - [ ] 身份验证器应用（TOTP，如 Google Authenticator）
  - [ ] 短信验证码
  - [ ] 邮件验证码
  - [ ] 备份代码（启用任一 MFA 方法后生成 10 个一次性备份码）
- [ ] MFA 策略：
  - [ ] 需要 MFA（如可选 MFA / 强制 MFA）
  - [ ] MFA 设置提示策略
  - [ ] 组织启用 MFA 后提示用户设置 MFA
  - [ ] 建议添加其他 MFA 因素开关（当唯一因素为登录邮箱/手机/Passkey 时提示补充，可跳过）
- [ ] **可信设备（Trusted Devices）**：
  - [ ] 启用可信设备开关（信任浏览器在当前 MFA 流程自动跳过验证）
  - [ ] 信任时长（天，默认 30）

#### 6. 连接器（Connectors）*(已按截图录入详情)*
参考截图：[短信和邮件连接器](./screenshots/11-connectors-email-sms.png) · [社交连接器列表](./screenshots/12-connectors-social.png) · [添加社交连接器模板](./screenshots/13-connectors-social-catalog.jpg)
- [ ] 2 个 Tabs：`短信和邮件连接器`、`社交连接器`
- [ ] 短信和邮件连接器：
  - [ ] 邮件连接器（*现网已配置 `SMTP`*；原始截图含明文密钥未归档，仅记录字段结构）：
    - [ ] 基础参数：`Host`、`Port`、`Auth`（`type` / `user` / `pass` JSON）、`From Email`、`Reply To`
    - [ ] 邮件模板（`Templates` 数组）：支持 HTML 内容与 `{{code}}` 占位符，共 8 种 `usageType`：`SignIn`、`Register`、`ForgotPassword`、`OrganizationInvitation`、`Generic`、`BindNewIdentifier`、`MfaVerification`、`BindMfa`
    - [ ] 高级连接与安全项：`Logger`、`Debug`、`Disable File Access`、`Disable URL Access`、`Name`、`Local Address`、超时参数（`Connection`/`Greeting`/`Socket`/`DNS` Timeout）、`Secure`、`TLS`、`Servername`、`Ignore TLS`、`Require TLS`、`Custom Headers`
    - [ ] 在线测试发送：使用 `Generic` 模板向指定测试邮箱发送验证邮件
  - [ ] 短信连接器（*现网未配置*，通常个人/内部生态可砍掉）
- [ ] 社交连接器（*现网已配置 `Google`*）：
  - [ ] 国际/通用平台模板：Apple、Facebook、GitHub、Discord、Microsoft、Amazon、GitLab、Hugging Face、Line、LinkedIn、Patreon、Slack、X、Google 等
  - [ ] 国内/地区平台模板：微信、企业微信、支付宝、钉钉、飞书、QQ、KOOK、小米、Kakao、Naver、以太坊钱包（EIP-4361）
  - [ ] **自定义标准协议连接器**：通用 `OAuth 2.0`、通用 `OIDC`
  - [ ] 支持自动关联 / 手动绑定与解绑

#### 7. 企业SSO（Enterprise SSO）*(已按截图录入详情)*
参考截图：[企业 SSO](./screenshots/14-enterprise-sso.jpg)
- [ ] 列表字段：连接器名称、类型、电子邮件域（Home Realm Discovery）
- [ ] 内置企业连接器模板：Microsoft Entra ID (SAML)、Microsoft Entra ID (OIDC)、Google Workspace、Okta
- [ ] 自定义标准协议：通用 `OIDC`、通用 `SAML`
- [ ] 支持按企业邮箱域名自动路由与 JIT 用户创建

#### 8. 安全（Security）*(已按截图录入全部 4 个 Tab 详情)*
参考截图：[密码策略](./screenshots/15-security-password-policy.jpg) · [验证码](./screenshots/16-security-captcha.jpg) · [阻止列表](./screenshots/17-security-blocklist.jpg) · [常规](./screenshots/18-security-general.jpg)
- [ ] 4 个 Tabs：`密码策略`、`验证码`、`阻止列表`、`常规`
- [ ] `密码策略` Tab：
  - [ ] 密码要求：最小长度（默认 8）、最小要求字符类型（1 / 2 / 3 / 4 类：大写、小写、数字、特殊字符）
  - [ ] 密码拒绝：拒绝已泄露的密码；限制低安全性短语（重复或连续字符如 `AAAA`/`1234`/`abcd`、用户信息如邮箱/手机/用户名、自定义不区分大小写词汇表）
  - [ ] 密码过期：启用密码过期开关（要求定期重置密码，SSO / Passkey 用户不受影响）
- [ ] `验证码` Tab（机器人保护）：
  - [ ] 启用验证码开关（用于阻止注册、登录和密码恢复中的自动化攻击）
  - [ ] 支持 5 种提供商：`reCAPTCHA Enterprise`、`Cloudflare Turnstile`、`Cap`（开源自托管 PoW）、`GeeTest`（极验）、`Friendly Captcha`
- [ ] `阻止列表` Tab（电子邮件阻止列表）：
  - [ ] 阻止电子邮件子地址开关（拒绝 `user+alias@foo.com` 形式）
  - [ ] 阻止自定义电子邮件地址（支持精确邮箱、域名 `@example.com`、通配符 `foo*@example.com` / `*@example.com`；将 `gmail.com` 与 `googlemail.com` 视为等效并忽略本地部分点号）
  - [ ] 允许自定义电子邮件地址（白名单，规则与黑名单一致，用于新注册和新绑定邮箱）
- [ ] `常规` Tab：
  - [ ] 标识符锁定（防暴力破解）：连续密码/验证码错误后临时锁定，支持「自定义锁定体验」开关（最大失败登录尝试次数、锁定持续时间、立即手动解锁）
  - [ ] 验证码设置：支持「自定义验证码设置」开关（登录/注册/密码重置验证码的过期时长与最大重试次数）

#### 9. API 资源（API resources）*(已按截图录入详情)*
参考截图：[API 资源列表与创建弹窗](./screenshots/19-api-resources.jpg)
- [ ] 列表字段：API 名称、API 标识符（可复制）
- [ ] 内置资源：`Management API`（现网仅使用该内置资源，未创建自定义业务 API 资源）
- [ ] 创建 API 资源弹窗：API 名称（必填）、API 标识符（必填 URI 格式，如 `https://your-api-identifier`）
- [ ] API 权限点（Permissions / Scopes）CRUD、自定义 Access Token 过期时间与签名策略
- [ ] 支持 RFC 8707 `resource` 参数签发带 `aud` 和 `scope` 的 JWT Access Token

#### 10. 角色（Roles）*(已按截图录入详情)*
参考截图：[角色列表](./screenshots/20-roles-list.jpg) · [角色详情-权限](./screenshots/21-role-detail-permissions.jpg) · [角色详情-M2M 应用](./screenshots/22-role-detail-m2m-apps.jpg) · [角色详情-常规](./screenshots/23-role-detail-general.jpg)
- [ ] 列表功能：按角色名称 / 描述 / ID 搜索、`+ 创建角色`；表格字段：角色、类型、描述、已分配（应用数 / 用户数）
- [ ] 角色类型：用户角色（User Roles）、机器对机器角色（M2M Roles）
- [ ] 角色详情 3 个 Tabs：`权限`（搜索与 `+ 分配权限`，展示权限/描述/所属 API）、`机器对机器应用` 或 `用户`（搜索、分配、移除）、`常规`（名称、描述编辑）
- [ ] 现网实际角色（共 2 个）：
  - [ ] `Logto Management API access`（机器对机器角色，关联 `Management API` 的 `all` scope，已分配给 `M2M` 应用）
  - [ ] `dozzle_all`（用户角色，Dozzle 管理员全部权限，已分配 1 位用户）
- [ ] 兼容 Logto `roles` scope：请求包含 `roles` 时将用户角色名数组注入 ID Token / Access Token / UserInfo

#### 11. 组织模板（Organization templates）*(已按截图录入详情)*
参考截图：[组织角色](./screenshots/24-org-templates-roles.jpg) · [组织权限](./screenshots/25-org-templates-permissions.jpg)
- [ ] 2 个 Tabs：`组织角色`、`组织权限`（右上含「查看指南」）
- [ ] `组织角色`：按角色名称搜索、`+ 创建组织角色`；表格字段：组织角色、类型、权限
- [ ] `组织权限`：按权限名称搜索、`+ 创建组织权限`；表格字段：组织权限、描述
- [ ] *现网状态：两个 Tab 均为空（未使用）*

#### 12. 组织（Organizations）*(已按截图录入详情)*
参考截图：[组织列表与创建弹窗](./screenshots/26-organizations.jpg)
- [ ] 搜索：按组织名称或 ID 搜索；表格列：名称、组织 ID、成员
- [ ] 创建组织弹窗：名称（必填）、描述
- [ ] 成员管理、组织级角色分配、组织邀请、按邮箱域名自动加入（JIT Provisioning）、组织级 Token（Organization Token）
- [ ] *现网状态：列表为空（未使用）*

#### 13. 用户管理（User management）*(已按截图录入全部详情)*
参考截图：[用户列表](./screenshots/27-users-list.jpg) · [添加用户弹窗](./screenshots/28-users-create-modal.jpg) · [详情-设置](./screenshots/36-user-detail-settings.jpg) · [详情-用户角色](./screenshots/37-user-detail-roles.png) · [详情-用户日志](./screenshots/38-user-detail-logs.jpg) · [详情-组织](./screenshots/39-user-detail-organizations.jpg)
- [ ] 列表与搜索：按姓名、电子邮件、电话或用户名搜索；表格列：用户（头像+姓名+邮箱）、注册应用、最后登录
- [ ] 添加用户弹窗（至少填写以下一项）：邮箱地址、手机号码、用户名、姓名
- [ ] 用户详情页 4 个 Tabs（顶部展示头像、昵称、邮箱、可复制 User ID 与更多操作菜单，含禁用/删除等）：
  - [ ] `设置` Tab：
    - [ ] **认证**：邮箱地址、手机号码、用户名、密码（支持管理员「生成」/重置）、**要求设置 MFA 开关**（强制该用户下次登录设置 MFA 且不可跳过）、个人访问令牌（`+ 创建新令牌`）
    - [ ] **连接**：社交账号列表（连接器、外部用户 ID、令牌状态、`管理`/解绑）、企业连接列表
    - [ ] **会话**：活跃会话列表（设备/浏览器 UA 名称、可复制会话 ID、位置、`管理`/撤销单会话阻止自动同意，支持强制全部登出）
    - [ ] **可信设备**：该用户完成 MFA 后信任的浏览器列表与移除
    - [ ] **第三方应用**：该用户已授权访问的第三方应用与撤销
    - [ ] **用户资料**：姓名、头像图片链接、自定义数据（JSON）、个人资料（Profile）
  - [ ] `用户角色` Tab：按名称/描述/ID 搜索、`+ 分配角色`、移除角色
  - [ ] `用户日志` Tab：按事件/应用/时间范围（如最近 7 天）筛选该用户专属审计日志
  - [ ] `组织` Tab：按名称/邮箱/电话/用户 ID 搜索所属组织及组织角色

#### 14. Actions *(已按截图录入详情)*
参考截图：[Actions 事件点列表](./screenshots/29-actions-list.jpg) · [Actions 脚本编辑器](./screenshots/30-actions-editor.jpg)
- [ ] 3 个认证流程事件点（*现网均未配置*）：
  - [ ] `首个身份验证因素验证后`（登录期间本地密码验证失败后触发）
  - [ ] `登录后`（用户成功登录后触发）
  - [ ] `注册前`（创建新用户之前触发，可按需拒绝注册）
- [ ] 脚本编辑器：在线代码编辑、`运行测试`、右侧 `数据源`（事件载荷 / 操作结果 / 获取外部数据 / 设置环境变量）、`测试上下文`、`设置`
- [ ] 若自研实现需特别注意：**安全隔离**（Logto 自托管默认提示无沙箱隔离，脚本以服务器权限运行）

#### 15. 自定义 JWT（Custom JWT）*(已按截图录入详情)*
参考截图：[自定义 JWT 配置](./screenshots/31-custom-jwt.jpg)
- [ ] 访问令牌自定义声明：
  - [ ] `用户访问令牌`（签发时添加用户特定数据）
  - [ ] `机器间访问令牌`（M2M Token 签发时添加额外数据）
- [ ] `用户 ID 令牌` 额外声明开关（`sub`/`email`/`phone`/`profile`/`address` 始终可用；其余需在此启用且客户端请求匹配 scope 才返回）：
  - [ ] `custom_data`
  - [ ] `identities`、`sso_identities`
  - [ ] `roles`（*现网已勾选*）
  - [ ] `urn:logto:scope:organizations`：`organizations`（*现网已勾选*）、`organization_data`
  - [ ] `urn:logto:scope:organization_roles`：`organization_roles`（*现网已勾选*）

#### 16. Webhooks *(已按截图录入详情)*
参考截图：[创建 Webhook 弹窗](./screenshots/32-webhooks-create.jpg)
- [ ] 列表监控：含最近 24 小时请求数统计、`+ 创建 Webhook`
- [ ] 创建字段：名称（必填）、端点 URL（必填）
- [ ] 8 组完整订阅事件：
  - [ ] 用户：`User.Created`、`User.Deleted`、`User.Data.Updated`、`User.SuspensionStatus.Updated`
  - [ ] 可信设备：`TrustedDevice.Created`、`TrustedDevice.Deleted`
  - [ ] 组织：`Organization.Created`、`Organization.Deleted`、`Organization.Data.Updated`、`Organization.Membership.Updated`
  - [ ] 角色：`Role.Created`、`Role.Deleted`、`Role.Data.Updated`、`Role.Scopes.Updated`
  - [ ] 组织角色：`OrganizationRole.Created`、`OrganizationRole.Deleted`、`OrganizationRole.Data.Updated`、`OrganizationRole.Scopes.Updated`
  - [ ] 权限：`Scope.Created`、`Scope.Deleted`、`Scope.Data.Updated`
  - [ ] 组织权限：`OrganizationsScope.Created`、`OrganizationsScope.Deleted`、`OrganizationsScope.Data.Updated`
  - [ ] 用户交互：`PostRegister`、`PostSignIn`、`PostSignInAdaptiveMfaTriggered`、`PostResetPassword`
- [ ] HMAC-SHA256 请求签名校验、异步投递队列、失败指数退避重试、投递记录查看与手动重放

#### 17. 审计日志（Audit logs）*(已按截图录入详情)*
参考截图：[审计日志列表](./screenshots/33-audit-logs.jpg)
- [ ] 过滤条件：事件类型、应用、时间范围（如最近 7 天）
- [ ] 表格列：状态图标 + 事件名称、用户、应用、时间
- [ ] 典型事件覆盖：`Interaction started` / `ended`、`Create new sign-in interaction`、`Sign-in: Create/Verify social authentication`、`Identify user for sign-in interaction`、`Patch update sign-in interaction profile`、`Submit sign-in interaction`、`Exchange token by Code`、`RevokeToken` 等
- [ ] 日志详情查看（IP、User-Agent、Payload）、保留周期配置与定时清理

#### 18. 租户设置（Tenant settings）*(已按截图录入详情)*
参考截图：[OIDC 配置与密钥轮换](./screenshots/34-tenant-settings-oidc.jpg) · [成员管理](./screenshots/35-tenant-settings-members.jpg)
- [ ] 3 个 Tabs：`OIDC 配置`、`成员`、`许可证`（商业版功能，自研无需）
- [ ] `OIDC 配置` Tab：
  - [ ] 全局 SSO 会话最大生存时间（TTL，天；*现网默认 **14***）
  - [ ] 签名密钥管理：两个子 Tab——`OIDC 私钥`（ID、算法如 `EC`、状态、`轮换私钥` 按钮，轮换时保留旧公钥保证已有 JWT 平滑过渡）与 `OIDC Cookie 密钥`（轮换）
- [ ] `成员` Tab：成员与邀请切换列表（管理控制台管理员账号；*现网仅 1 位 `admin`*）
- [ ] 实例基础信息配置（Issuer URL、站点域名、默认时区/语言）、健康检查端点（`/healthz`）

---

## 4. 建议分期规划（草案，待确认调整）

| 阶段 | 目标 | 涵盖菜单项（草案） |
| --- | --- | --- |
| **Phase 1（MVP）** | 现网无缝平替 Logto（`sky-trading`、`luix-scheduler`、`luix-video`、`luix-read`、Adminer、Dozzle 零改动切换） | 3 全部应用、4 登录与账户（基础品牌+账号密码登录注册）、8 安全（密码策略+防爆破限流）、10 角色（全局 `roles` claim）、13 用户管理（CRUD/禁用/`email_verified`/重置密码/角色）、18 租户设置（基础+签名密钥+管理员引导） |
| **Phase 2（常用增强）** | 补齐日常生产体验与安全治理 | 1 开始上手、2 仪表盘、5 MFA（TOTP+恢复码）、6 连接器（SMTP/Resend 邮件 + Google/GitHub 社交登录）、17 审计日志、18 签名密钥轮换与 13 在线会话踢下线 |
| **Phase 3（平台扩展）** | 向完整 IAM 平台演进 | 4 自助账户中心、9 API 资源 & M2M 细粒度权限、13 PAT、16 Webhooks |
| **Phase 4（按需选配）** | 仅在有明确业务场景时启用 | 5 WebAuthn/Passkey、6 SMS 连接器、7 企业 SSO、11 组织模板、12 组织、14 Actions、15 自定义 JWT |

---

## 5. 决策记录（Decision Log）

| 日期 | 变更内容 |
| --- | --- |
| 2026-12-25 | 清空 `/home/pm6422/workspace/luix-passport` 旧 Java/Spring Boot 代码并本地提交（`60a1640b`），保留 `.git` 历史 |
| 2026-12-25 | 确定 Go 重写方案采用 `github.com/zitadel/oidc/v3`（Apache-2.0，OpenID Certified）作为 OIDC 协议底座 |
| 2026-12-25 | 对齐 Logto 管理控制台 18 个菜单项与现网 Luix 生态硬依赖，建立本文档用于后续逐项确认 |
| 2026-12-25 | 录入 15 张现网 Logto `v1.47.0` 控制台截图（仪表盘、全部应用及应用详情、登录与账户、MFA、连接器、企业 SSO、安全），补充 12 个现网应用、SMTP + Google 连接器、`skytrading` 应用级品牌化与访问控制规则等关键细节（不记录任何密钥或生产 ID）；全部 16 张参考截图（含侧边栏完整菜单）已归档至 `docs/screenshots/` 并在对应章节挂链 |
| 2026-12-25 | 追加录入 10 张截图（`16` ~ `25`：安全剩余 3 个 Tab、API 资源、角色及详情 3 个 Tab、组织模板 2 个 Tab），当前共归档 **26 张**截图；确认现网仅使用内置 `Management API`、2 个角色（`Management API access`、`dozzle_all`），组织模板为空 |
| 2026-12-25 | 追加录入 10 张截图（`26` ~ `35`：组织、用户管理列表与创建弹窗、Actions 列表与编辑器、自定义 JWT、创建 Webhook、审计日志、租户设置 OIDC 与成员 Tab），当前共归档 **36 张**截图；18 个菜单模块已基本全部覆盖（不记录任何个人邮箱、真实姓名或密钥 ID） |
| 2026-12-25 | 追加录入用户详情 4 个 Tab 与应用级访问控制 4 类规则弹窗共 9 张截图（`36` ~ `44`，当前共归档 **45 张**安全截图），并录入 SMTP 连接器字段结构（原图因含明文密码未入库）；全部 18 个菜单模块及关键细节页已完整收录 |
