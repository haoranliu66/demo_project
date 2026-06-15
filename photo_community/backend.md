一、后端开发总体顺序

阶段 1：项目初始化与基础设施
阶段 2：数据库建模与 migration
阶段 3：Go 工程分层搭建
阶段 4：用户认证与 JWT
阶段 5：作品内容模块
阶段 6：ABAC 权限引擎
阶段 7：积分经济与 Kafka 异步结算
阶段 8：埋点、限流、缓存、测试与联调

架构设计中已经确定后端技术栈为 Go + Gin + Redis + MySQL + Kafka + Docker Compose，其中 Redis 主要负责缓存和限流，Kafka 负责高频事件异步化，MySQL 作为核心业务数据的 Source of Truth。

二、阶段 1：项目初始化与基础设施
1. 初始化 Go 项目

推荐目录结构：

photo-community-backend/
├── cmd/
│   ├── api/
│   │   └── main.go              # HTTP 服务入口
│   └── worker/
│       └── main.go              # Kafka 消费者入口
├── internal/
│   ├── config/
│   ├── server/
│   ├── middleware/
│   ├── response/
│   ├── domain/
│   │   ├── user/
│   │   ├── post/
│   │   ├── abac/
│   │   ├── economy/
│   │   └── tracking/
│   ├── repository/
│   ├── service/
│   ├── handler/
│   ├── cache/
│   ├── kafka/
│   └── idgen/
├── migrations/
├── docker-compose.yml
├── go.mod
└── .env


handler：处理 HTTP 参数、返回 JSON
service：写业务逻辑
repository：只负责数据库访问
domain：定义业务实体和规则
middleware：JWT、ABAC、限流、trace_id
1. 编写 docker-compose.yml

第一版至少启动：

mysql
redis
zookeeper
kafka

后端可以先本地运行，等功能稳定后再容器化。

.env 建议：

APP_ENV=dev
HTTP_ADDR=:8080

MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=photo
MYSQL_PASSWORD=photo123
MYSQL_DATABASE=photo_community

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

KAFKA_BROKERS=localhost:9092
JWT_SECRET=dev-secret-change-me
三、阶段 2：数据库建模与 migration

先做核心表，不要一开始就把所有社交功能都做完。

1. 第一批必须建的表
用户资产表
user_account

字段建议：

id
username
password_hash
status
points_balance
registered_geo
created_at
updated_at

架构设计中把 user_account 定义为用户核心资产表，既存用户基本信息，也存积分余额。

实际落地时，建议把积分从 DECIMAL(10,2) 调整为：

points_balance BIGINT NOT NULL DEFAULT 0 COMMENT '积分，单位：分'

原因是接口文档已经提醒：Go 的 int64 传给前端时可能超过 JavaScript 安全整数范围，因此后端 JSON 应使用 json:",string" 输出。

作品资源表
posts_resource

字段建议：

id
owner_id
title
description
status              # DRAFT / PUBLISHED / DELETED
content_url
thumbnail_url
req_points          # 解锁所需积分
req_group_id
geo_limit_code
created_at
updated_at

这张表是 ABAC 中的 Resource 客体属性，保存作品所有者、状态、积分门槛、圈子限制和地域限制。

积分流水表
points_ledger

字段建议：

id
user_id
related_resource_id
action_type
points_delta
balance_after
idempotent_key
created_at

这个表是经济系统的核心。不能只更新余额，不记录流水。Kafka 消费者处理扣费或加分时，必须在一个事务里同时更新余额和写入流水。

用户圈子关系表
user_groups
CREATE TABLE user_groups (
  id BIGINT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  group_id BIGINT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_user_group (user_id, group_id)
);

ABAC 规则需要判断 Subject.UserGroups 与 Resource.ReqGroup 是否匹配，所以这张表必须有。需求文档中明确主体属性包含用户所属圈子，资源属性包含允许访问的圈子。

访问授权白名单表
resource_allowlist
CREATE TABLE resource_allowlist (
  id BIGINT PRIMARY KEY,
  resource_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_resource_user (resource_id, user_id)
);

对应需求里的直接授权规则：如果资源白名单包含用户 ID，则允许访问。

埋点事件表，可选

如果 Kafka 已接入，埋点可以先不落 MySQL。但开发早期建议加一张表方便调试：

tracking_events
event_id
user_id
event_type
resource_id
device_id
ip
payload
created_at
四、阶段 3：Go 工程分层搭建
1. config 层

实现：

type Config struct {
    HTTPAddr     string
    MySQLDSN     string
    RedisAddr    string
    KafkaBrokers []string
    JWTSecret    string
}

对应文件：

internal/config/config.go
2. db 初始化
internal/repository/mysql.go

职责：

func NewMySQL(cfg Config) (*sql.DB, error)

启动时做：

db.SetMaxOpenConns(50)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(...)
db.PingContext(ctx)
3. Redis 初始化
internal/cache/redis.go

职责：

func NewRedis(cfg Config) *redis.Client

Redis 第一阶段先服务两个场景：

1. JWT 用户属性缓存
2. 作品权限配置缓存

后面再加限流。

4. Kafka 初始化
internal/kafka/producer.go
internal/kafka/consumer.go

先定义 topic：

economy_events
tracking_events

经济事件和埋点事件分开，避免后续结算逻辑和普通行为日志混在一起。

五、阶段 4：用户认证与 JWT
目标接口
POST /api/v1/auth/register
POST /api/v1/auth/login
GET  /api/v1/users/me
后端实现顺序
user_account 插入用户。
密码使用 bcrypt 哈希。
登录成功生成 JWT。
JWT claims 至少包含：
user_id
username
exp
写 AuthMiddleware：
func AuthMiddleware(jwtSecret string) gin.HandlerFunc

解析 JWT 后，把用户信息放进 Gin Context：

c.Set("user_id", userID)

注意：不要把积分余额长期写死在 JWT 里。积分会频繁变化，应该从 Redis/MySQL 获取。

六、阶段 5：作品内容模块
目标接口
POST   /api/v1/posts
GET    /api/v1/posts/:post_id
PUT    /api/v1/posts/:post_id
POST   /api/v1/posts/:post_id/publish
DELETE /api/v1/posts/:post_id
GET    /api/v1/posts/public
1. 创建草稿
POST /api/v1/posts

初始状态：

DRAFT

创作者可以设置：

title
description
content_url
thumbnail_url
req_points
req_group_id
geo_limit_code

需求中明确创作者拥有对自己作品的状态切换、定价和权限配置能力。

2. 发布作品
POST /api/v1/posts/:post_id/publish

发布时要做两件事：

1. 校验当前用户是否是 owner
2. 生成 PUBLISH_DEDUCT 积分扣费事件

这里有两种实现方式：

简单 MVP 做法

发布时同步扣积分：

开启事务
检查余额
扣除发布费
写 points_ledger
更新 posts_resource.status = PUBLISHED
提交事务
更贴合架构的做法

发布动作通过 Kafka 异步结算：

先检查余额
发布作品
投递 PUBLISH_DEDUCT 事件
消费者异步扣费

如果你现在是学习和面试项目，我建议第一版先用同步事务，等作品主流程稳定后，再把发布扣费改成 Kafka。

七、阶段 6：ABAC 权限引擎

这是项目最核心的部分。

1. 定义 ABAC domain
internal/domain/abac/model.go
type Subject struct {
    UserID     int64
    Points     int64
    GroupIDs   []int64
    CurrentGeo string
}

type Resource struct {
    ResourceID   int64
    OwnerID      int64
    Status       string
    ReqPoints    int64
    ReqGroupID   int64
    GeoLimitCode string
}

type Environment struct {
    ReqIP    string
    ReqTime  time.Time
    DeviceID string
}

type Action string

const (
    ActionView     Action = "VIEW"
    ActionEdit     Action = "EDIT"
    ActionShare    Action = "SHARE"
    ActionDownload Action = "DOWNLOAD"
)

注意：这里我建议积分使用 int64，不要使用 float64。接口返回时使用：

Points int64 `json:"points,string"`

接口文档已经明确建议后端把 int64 ID 和积分字段转为 string 输出，避免前端精度丢失。

2. 定义业务错误码
internal/domain/apperror/abac.go
var (
    ErrGeoBlocked       = New(40310, "ERR_403_GEO_BLOCKED", "位置受限访问")
    ErrTimeLocked       = New(40311, "ERR_403_TIME_LOCKED", "时段受限访问")
    ErrInsufficientFund = New(40210, "ERR_402_INSUFFICIENT_FUNDS", "积分不足")
    ErrGroupDenied      = New(40312, "ERR_403_GROUP_DENIED", "圈子权限不足")
    ErrDraftMode        = New(40313, "ERR_403_DRAFT_MODE", "资源未发布")
)

需求文档要求 ABAC 拒绝时不能只返回普通 403，而要返回具体业务错误码，方便前端做充值、加入圈子、地域提示等 UI。

3. 实现 PolicyEngine
internal/domain/abac/engine.go

核心规则顺序建议：

1. 资源不存在：返回 404
2. 当前用户是 owner：允许 EDIT / VIEW
3. 草稿资源非 owner：拒绝
4. 显式白名单：允许
5. 地域限制：检查 CurrentGeo
6. 圈子限制：检查 GroupIDs
7. 积分门槛：检查 Points
8. 默认放行或拒绝，取决于资源策略

伪代码：

func (e *Engine) Check(sub Subject, res Resource, act Action, env Environment) error {
    if sub.UserID == res.OwnerID {
        return nil
    }

    if res.Status == "DRAFT" {
        return apperror.ErrDraftMode
    }

    if res.GeoLimitCode != "" && res.GeoLimitCode != sub.CurrentGeo {
        return apperror.ErrGeoBlocked
    }

    if res.ReqGroupID != 0 && !contains(sub.GroupIDs, res.ReqGroupID) {
        return apperror.ErrGroupDenied
    }

    if act == ActionView && res.ReqPoints > 0 && sub.Points < res.ReqPoints {
        return apperror.ErrInsufficientFund
    }

    return nil
}
4. 实现 ABAC 中间件
internal/middleware/abac.go

中间件负责：

1. 从 JWT Context 获取 user_id
2. 从 Redis/MySQL 获取用户积分、圈子、当前状态
3. 从 Redis/MySQL 获取资源权限配置
4. 组装 Subject / Resource / Environment / Action
5. 调用 ABAC Engine
6. 失败则返回统一错误响应
7. 成功则 c.Next()

架构设计中明确要求在 Gin Middleware 中接入 ABAC 权限校验，并返回精准错误码。

八、阶段 7：积分经济与 Kafka 异步结算
1. 定义 EconomyEvent
internal/domain/economy/event.go
type EconomyEvent struct {
    EventID     string `json:"event_id"`
    UserID      int64  `json:"user_id,string"`
    ResourceID  int64  `json:"resource_id,string"`
    ActionType  string `json:"action_type"`
    PointsDelta int64  `json:"points_delta,string"`
    Timestamp   int64  `json:"timestamp"`
}

常见 ActionType：

VIEW_DEDUCT
PUBLISH_DEDUCT
SHARE_REWARD
INVITE_REWARD
CONTENT_INCOME
2. API 层只负责投递事件

例如用户查看付费作品：

GET /api/v1/posts/:post_id

流程：

JWT 校验
Redis 限流
ABAC 校验
返回作品数据
投递 VIEW_DEDUCT 事件到 Kafka

注意：ABAC 里只做“余额是否足够”的判断，真正扣费交给 Kafka 消费者处理。架构设计的核心链路也是先鉴权，再响应内容，随后异步投递计费事件，最后消费者更新 MySQL 和 Redis。

3. 实现 Kafka Producer
internal/kafka/economy_producer.go

职责：

func PublishEconomyEvent(ctx context.Context, event EconomyEvent) error

要求：

1. event_id 必须全局唯一
2. Kafka topic 固定为 economy_events
3. 失败时记录 trace_id、user_id、resource_id
4. 实现 Kafka Consumer
cmd/worker/main.go
internal/service/economy_consumer.go

消费流程：

1. 拉取 economy_events
2. 开启 MySQL 事务
3. 查询 points_ledger 是否存在 idempotent_key
4. SELECT points_balance FROM user_account WHERE id = ? FOR UPDATE
5. 计算新余额
6. 更新 user_account.points_balance
7. 插入 points_ledger
8. COMMIT
9. 删除或更新 Redis 用户积分缓存

积分系统必须保证“余额更新”和“流水记录”在同一个事务里完成，架构文档中也明确要求消费者处理时开启 MySQL 事务，同时更新用户积分余额和明细流水。

九、阶段 8：埋点、限流、缓存
1. 埋点接口

接口文档中已经定义了批量埋点接口：

POST /api/v1/tracking/events

请求体：

{
  "events": [
    {
      "event_id": "uuid-1234-5678",
      "event_type": "SHARE",
      "resource_id": "100456",
      "timestamp": 1718445817000
    }
  ]
}

该接口只需要返回成功投递消息队列，不需要返回实际业务数据。

后端步骤：

1. 校验 JWT
2. 校验 events 数量上限，例如最多 100 条
3. 校验 event_id 幂等格式
4. 补充 user_id、ip、device_id
5. 投递 tracking_events topic
6. 返回 code: 20000
2. Redis 限流

限流中间件建议先做简单版本：

key: rate:user:{user_id}:{route}
key: rate:ip:{ip}:{route}

第一版可以用固定窗口：

60 秒内最多 100 次

后面再升级为 Token Bucket。

架构设计中要求利用 Redis 基于 IP 或 UserID 做令牌桶限流，防止高频拉图和刷分享接口。

3. Redis 缓存

优先缓存这几类数据：

user:{id}:profile
user:{id}:points
user:{id}:groups
post:{id}:abac
post:{id}:detail
posts:public:page:{n}

缓存更新策略：

1. 作品更新后删除 post:{id}:abac 和 post:{id}:detail
2. 积分消费成功后删除 user:{id}:points
3. 用户加入圈子后删除 user:{id}:groups

不要用 Redis 做队列。架构文档已经明确：Redis 用于缓存和限流，队列职责交给 Kafka。

十、统一响应结构必须先做好

所有接口统一返回：

type Response[T any] struct {
    Code    int    `json:"code"`
    Msg     string `json:"msg"`
    Data    T      `json:"data"`
    TraceID string `json:"trace_id"`
}

接口文档要求成功和失败都采用统一 JSON 结构，包含 code、msg、data、trace_id，这样前端能统一解析，也方便用 trace_id 定位后端日志。

示例：

{
  "code": 40210,
  "msg": "您的光影分不足，解锁需 50.00 分",
  "data": {
    "required_points": "5000",
    "current_points": "2000"
  },
  "trace_id": "req_8a7b6c5d"
}
十一、推荐实际开发顺序清单

你可以严格按下面顺序写代码：

1. 搭建 docker-compose：MySQL、Redis、Kafka、Zookeeper
2. 初始化 Go 项目目录
3. 写 config.Load()
4. 写 MySQL / Redis / Kafka 初始化
5. 写统一 Response 和 trace_id middleware
6. 写 migration：user_account、posts_resource、points_ledger、user_groups、resource_allowlist
7. 写 UserRepository / UserService / AuthHandler
8. 实现注册、登录、JWT 中间件
9. 写 PostRepository / PostService / PostHandler
10. 实现创建草稿、编辑草稿、发布作品、公开作品列表
11. 写 ABAC domain model
12. 写 ABAC Engine 单元测试
13. 写 ABAC middleware
14. 把 GET /posts/:id 接入 ABAC
15. 写 EconomyEvent 结构体
16. 写 Kafka Producer
17. 在查看付费内容、发布作品、分享动作中投递 economy_events
18. 写 worker 消费 economy_events
19. 在 worker 中实现事务扣费、加分、流水、幂等
20. 写 tracking/events 批量上报接口
21. 写 Redis 限流中间件
22. 写 Redis 缓存：用户积分、用户圈子、作品权限配置
23. 和前端联调错误码、trace_id、int64 string 字段
24. 补充单元测试和接口测试
十二、最小可运行版本 MVP

第一版不要贪多，做到这个闭环即可：

用户注册登录
创建作品草稿
发布作品
查看作品详情
ABAC 判断：草稿、地域、圈子、积分
积分不足返回 40210
查看成功后投递 Kafka 扣费事件
worker 消费事件并写 points_ledger
前端埋点接口能批量接收并投递 Kafka