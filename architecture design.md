
---

### 一、 整体系统架构设计 (System Architecture)

我们将系统划分为清晰的分层架构，确保前端交互、权限网关、业务逻辑与数据存储解耦。

#### 1. 前端表现层 (Client Layer)

* **技术栈:** TypeScript + React
* **职责:** 负责摄影作品的高清渲染、UI 状态管理。封装统一的 HTTP Client 请求，并集成埋点 SDK，将用户的“浏览、点赞、转发”等动作批量上报给后端。

#### 2. 流量接入与网关层 (API Gateway)

* **技术栈:** Go + Gin + Redis
* **职责:**
* **限流卫士:** 利用 Redis 实现基于 IP 或 UserID 的 Token Bucket（令牌桶）算法，防止恶意脚本刷接口（如高频拉取图片或疯狂点击转发）。
* **统一鉴权:** 解析 JWT Token，识别用户身份。



#### 3. 核心微服务层 (Business Services - Go 实现)

* **ABAC 权限引擎服务:** 每次资源访问前，拉取用户属性和资源属性，进行动态规则计算。
* **内容管理服务 (Content Service):** 负责摄影作品的 CRUD 操作、草稿状态管理、地理位置围栏设置。
* **虚拟经济系统 (Economy Service):** 负责积分余额校验、账单流水生成。

#### 4. 异步处理层 (Asynchronous Layer)

* **技术栈:** Kafka
* **职责:** 充当“缓冲池”。前端上报的高频行为动作（如转发加分、浏览扣分）不直接操作数据库，而是作为消息投递到 Kafka 的不同 Topic 中。Go 后端启动专门的 Goroutine 作为消费者，平滑地处理这些结算任务，保护数据库。

#### 5. 数据持久与缓存层 (Data & Cache Layer)

* **技术栈:** MySQL + Redis
* **职责:**
* **MySQL:** 作为核心业务的 Source of Truth（单一事实来源）。存储关系严密的数据，如用户表、作品表、积分流水表。
* **Redis:** 缓存高频热点数据（如大 V 摄影师的首页公开作品列表、用户当前最新积分余额），极大降低 MySQL 读压力。**注意：Redis 严格用于缓存和限流，队列职责完全交由 Kafka 负责。**



#### 6. 基础设施 (Infrastructure)

* **技术栈:** Docker + Docker Compose
* **职责:** 容器化部署。将 Go 编译后的二进制文件、React 静态资源 (Nginx)、MySQL、Redis、Kafka 统一编排，保证开发、测试和生产环境的高度一致性。

---

### 二、 技术路线方案 (Technical Roadmap)

为了保证项目顺利落地，建议采用敏捷迭代的四个阶段进行开发：

#### 第一阶段：基建与核心数据建模 (Foundation & Data Design)

1. **环境搭建:** 编写 `docker-compose.yml`，一键拉起 MySQL, Redis, Kafka, Zookeeper 等中间件。
2. **关系型数据库设计:** 在 MySQL 中精心设计主键（建议使用 Snowflake 算法生成的全局唯一 `BIGINT`，而非自增ID，便于后续分库分表），并合理区分 `CHAR`（定长状态码）与 `VARCHAR`（变长文本，如作品描述、图片URL）的使用场景。
3. **工程脚手架:** 初始化 React + TS 前端工程；搭建 Go + Gin 后端目录结构（推荐采用 DDD 领域驱动或标准的 Controller-Service-Repository 分层）。

#### 第二阶段：内容流转与静态鉴权 (Content & JWT Auth)

1. **用户模块:** 实现基于 JWT 的注册、登录。
2. **内容流转:** 实现摄影作品的上传、草稿保存、发布。
3. **Redis 缓存:** 引入 Redis 对已发布的公开摄影作品列表进行缓存。

#### 第三阶段：ABAC 引擎与虚拟经济网关 (The Core Complexity)

1. **拦截器开发:** 在 Gin 框架中编写 Middleware，接入 ABAC 权限校验逻辑。拦截非法访问并返回我们在上一环节定义的精准业务错误码（如 `403 GEO_BLOCKED`）。
2. **Kafka 生产者:** 在网关处，将合法的计费动作（扣除发布费、转发奖励）组装成 JSON 消息发送至 Kafka。
3. **限流防护:** 在 Gin 中间件中集成 Redis 限流器。

#### 第四阶段：异步结算与系统闭环 (Async Consumers & Closure)

1. **Kafka 消费者:** 在 Go 中利用 Goroutine 监听 Kafka 消息。
2. **事务处理:** 消费消息时，开启 MySQL 事务（Begin Transaction），同时更新用户积分余额表和生成一条明细流水记录，确保资金变动的 ACID 特性。
3. **前后端联调:** 前端根据精准的错误码渲染“充值”、“加入圈子”、“切换网络位置”等 UI 组件。

---

### 三、 核心链路 UML 设计 (UML Sequence Diagram)

这里我们使用标准的 Mermaid 语法来展示系统中**最复杂也最核心的“高频鉴权与积分扣减”业务流**。

```mermaid
sequenceDiagram
    autonumber
    participant Client as React前端 (Client)
    participant Gateway as Gin网关/限流 (API Gateway)
    participant ABAC as 权限引擎 (ABAC Service)
    participant Kafka as Kafka消息队列 (Topic: economy_events)
    participant Consumer as Go消费者 (Economy Consumer)
    participant Redis as Redis缓存 (Cache)
    participant MySQL as MySQL数据库 (DB)

    Client->>Gateway: 发起请求 (Action: View/Share, 附带JWT & Geo)
    
    %% 第一步：限流保护
    Gateway->>Redis: 校验 IP/UserID 限流规则
    alt 触发限流
        Redis-->>Gateway: 返回拒绝
        Gateway-->>Client: 429 Too Many Requests (请稍后再试)
    else 未触发限流
        Redis-->>Gateway: 允许放行
        
        %% 第二步：ABAC 权限校验
        Gateway->>ABAC: 传递 Subject(User), Object(Post), Env(Geo/Time)
        ABAC->>Redis: 获取作品权限配置规则 & 用户积分余额
        Redis-->>ABAC: 返回规则数据
        ABAC->>ABAC: 计算匹配规则 (匹配圈子、位置、积分门槛)
        
        alt 权限不足 / 余额不足
            ABAC-->>Gateway: 返回业务错误码 (如 ERR_402, ERR_403)
            Gateway-->>Client: 返回对应错误状态及提示
        else 鉴权通过
            ABAC-->>Gateway: 允许访问 (Auth OK)
            
            %% 第三步：响应内容并异步抛出计费事件
            Gateway-->>Client: 200 OK 返回摄影作品数据 / 执行成功
            
            %% 第四步：异步流转
            Gateway->>Kafka: 异步投递计费事件 (UserID, PostID, Action, Points)
        end
    end

    %% 第五步：消费者处理账单
    loop 异步消费后台运行
        Kafka-->>Consumer: 拉取计费事件消息
        Consumer->>MySQL: 开启事务 (BEGIN)
        Consumer->>MySQL: Insert 积分明细流水 (Points Record)
        Consumer->>MySQL: Update 用户表积分余额 (User Account)
        Consumer->>MySQL: 提交事务 (COMMIT)
        Consumer->>Redis: 删除或更新该用户的积分余额缓存
    end

```

---

---

### 一、 MySQL 核心底层表结构设计 (Core Schema)

在虚拟经济体系和高频鉴权中，数据库的设计必须兼顾扩展性和查询性能。这里我们采用全局唯一的 `BIGINT` (如雪花算法生成) 作为主键，方便后期分表。

#### 1. 用户与资产核心表 (`user_account`)

这张表不仅存储基本信息，最重要的是作为用户“积分资产”的主表。

```sql
CREATE TABLE `user_account` (
  `id` BIGINT NOT NULL COMMENT '全局唯一用户ID (Snowflake)',
  `username` VARCHAR(64) NOT NULL,
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:正常, 2:封禁',
  `points_balance` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '用户当前积分余额',
  `registered_geo` VARCHAR(32) DEFAULT NULL COMMENT '注册地 (如: CN-SH)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户核心资产表';

```

#### 2. 摄影作品与权限配置表 (`posts_resource`)

这张表承载了 ABAC 鉴权中的 **Resource（客体属性）**。创作者对作品的控制权（收费、地域限制、圈子限制）都落实在这个表里。

```sql
CREATE TABLE `posts_resource` (
  `id` BIGINT NOT NULL COMMENT '作品ID',
  `owner_id` BIGINT NOT NULL COMMENT '创作者ID',
  `status` VARCHAR(16) NOT NULL DEFAULT 'DRAFT' COMMENT '状态: DRAFT(草稿), PUBLISHED(已发布)',
  `content_url` VARCHAR(255) NOT NULL COMMENT '作品存储路径/OSS链接',
  -- 以下为 ABAC 核心控制属性 --
  `req_points` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '解锁需消耗积分',
  `req_group_id` BIGINT DEFAULT NULL COMMENT '仅限特定圈子ID可见 (NULL为不限)',
  `geo_limit_code` VARCHAR(32) DEFAULT NULL COMMENT '地域限制代码 (如仅限CN可见)',
  
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  INDEX `idx_owner` (`owner_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

```

#### 3. 积分流水与结算表 (`points_ledger`)

这是整个经济系统的心脏。**绝对不能**只改 `user_account` 的余额而不记流水。Kafka 消费者在处理扣费/加费时，必须在一个事务中同时写入此表并更新余额。

```sql
CREATE TABLE `points_ledger` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '发生变动的用户ID',
  `related_resource_id` BIGINT DEFAULT NULL COMMENT '关联的作品ID/行为ID',
  `action_type` VARCHAR(32) NOT NULL COMMENT '流水类型: VIEW_DEDUCT(浏览扣费), PUBLISH_DEDUCT(发布扣费), SHARE_REWARD(分享奖励)',
  `points_delta` DECIMAL(10,2) NOT NULL COMMENT '变动额度 (正负值)',
  `balance_after` DECIMAL(10,2) NOT NULL COMMENT '变动后的余额 (用于对账)',
  `idempotent_key` VARCHAR(64) NOT NULL COMMENT '幂等键 (防Kafka重复消费, 通常是MsgID)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_idempotent` (`idempotent_key`), -- 核心：防重复扣费
  INDEX `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

```

---

### 二、 Go 语言 ABAC 引擎代码架构 (Go Domain Models)

在 Go 后端中，我们需要将复杂的业务规则抽象为清晰的 Struct 结构体。你可以将这些代码放在 `domain/abac` 包下。

#### 1. 定义 ABAC 核心实体属性

```go
package abac

import "time"

// Subject 代表请求主体 (当前操作的用户)
type Subject struct {
	UserID       int64
	Points       float64   // 当前积分余额
	GroupIDs     []int64   // 所属的圈子列表
	CurrentGeo   string    // 当前请求解析出的地理位置
}

// Resource 代表被访问的客体 (摄影作品)
type Resource struct {
	ResourceID   int64
	OwnerID      int64
	Status       string    // "DRAFT" or "PUBLISHED"
	ReqPoints    float64   // 查看所需的积分
	ReqGroupID   int64     // 0 表示无圈子限制
	GeoLimitCode string    // "" 表示无地域限制
}

// Environment 代表环境上下文
type Environment struct {
	ReqIP    string
	ReqTime  time.Time
	DeviceID string
}

// Action 代表操作动作
type Action string

const (
	ActionView  Action = "VIEW"
	ActionEdit  Action = "EDIT"
	ActionShare Action = "SHARE"
)

```

#### 2. 定义自定义业务错误码 (承接前端需求 5)

正如之前设计的，我们需要向前端返回精准的错误原因。

```go
package errors

import "errors"

var (
	ErrGeoBlocked       = errors.New("ERR_403_GEO_BLOCKED")
	ErrTimeLocked       = errors.New("ERR_403_TIME_LOCKED")
	ErrInsufficientFund = errors.New("ERR_402_INSUFFICIENT_FUNDS")
	ErrGroupDenied      = errors.New("ERR_403_GROUP_DENIED")
	ErrDraftMode        = errors.New("ERR_403_DRAFT_MODE")
	ErrGenericForbidden = errors.New("ERR_403_FORBIDDEN")
)

```

#### 3. 策略验证引擎 (Policy Engine)

这是权限判断的大脑，它不与数据库直接交互，而是接收组装好的实体进行纯内存的高速运算。

```go
package abac

import "your_project/domain/errors"

// Engine 定义了鉴权引擎的接口规范
type Engine interface {
	CheckPermission(sub Subject, res Resource, act Action, env Environment) error
}

type abacEngineImpl struct{}

func NewABACEngine() Engine {
	return &abacEngineImpl{}
}

// CheckPermission 实现动态规则计算
func (e *abacEngineImpl) CheckPermission(sub Subject, res Resource, act Action, env Environment) error {
	// 1. 所有者具备最高权限 (草稿可编辑)
	if sub.UserID == res.OwnerID {
		return nil
	}

	// 2. 如果是草稿且非作者访问，直接拦截
	if res.Status == "DRAFT" {
		return errors.ErrDraftMode
	}

	// 3. 校验地域限制 (Geo Fencing)
	if res.GeoLimitCode != "" && sub.CurrentGeo != res.GeoLimitCode {
		return errors.ErrGeoBlocked
	}

	// 4. 校验圈子限制
	if res.ReqGroupID != 0 && !contains(sub.GroupIDs, res.ReqGroupID) {
		return errors.ErrGroupDenied
	}

	// 5. 校验行为与积分门槛
	if act == ActionView && res.ReqPoints > 0 {
		if sub.Points < res.ReqPoints {
			return errors.ErrInsufficientFund
		}
		// 注意：这里只做余额【校验】，真正的【扣费】是放行后异步交给 Kafka 处理的
	}

	// 默认放行
	return nil
}

// 辅助函数
func contains(slice []int64, item int64) bool {
	for _, a := range slice {
		if a == item {
			return true
		}
	}
	return false
}

```

---


---

### 三、 Gin 框架：ABAC 权限拦截中间件 (Middleware)

在 Gin 中，中间件（Middleware）是处理鉴权的最佳位置。它的核心思想是：在请求到达具体的 Controller 之前，先将请求“拦截”下来，组装好主体、客体和环境属性，丢给我们在上一节写好的 `Engine` 进行计算。

```go
package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"your_project/domain/abac"
	"your_project/domain/errors"
)

// ABACAuthMiddleware 是核心的动态权限拦截器
// resourceFetcher 是一个根据资源ID从 Redis/MySQL 拉取资源属性的函数类型
func ABACAuthMiddleware(engine abac.Engine, action abac.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取当前用户 (通常在更早的 JWT 中间件中已经解析并挂载到 c.Keys 中)
		userID := c.GetInt64("userID")
		userPoints := c.GetFloat64("userPoints")
		userGroups := c.GetInt64Slice("userGroups") // 从缓存获取用户所属圈子

		// 2. 组装 Subject (主体)
		subject := abac.Subject{
			UserID:     userID,
			Points:     userPoints,
			GroupIDs:   userGroups,
			CurrentGeo: c.GetHeader("X-User-Geo"), // 假设网关层解析IP后注入了此Header
		}

		// 3. 获取并组装 Resource (客体)
		resourceID := c.Param("post_id") // 假设路由为 /api/posts/:post_id
		
		// FIXME: 实际业务中应从 Redis 拉取资源元数据，避免每次鉴权打穿数据库
		// resourceData := resourceFetcher(resourceID) 
		resource := abac.Resource{
			ResourceID:   1001, // 伪代码：解析自 resourceID
			OwnerID:      999,  // 伪代码：从缓存拉取
			Status:       "PUBLISHED",
			ReqPoints:    5.0,  // 查看该图集需要 5 积分
			ReqGroupID:   0,    // 不限圈子
			GeoLimitCode: "",   // 无地域限制
		}

		// 4. 组装 Environment (环境)
		env := abac.Environment{
			ReqIP:    c.ClientIP(),
			ReqTime:  time.Now(),
			DeviceID: c.GetHeader("X-Device-ID"),
		}

		// 5. 调用权限引擎进行校验
		err := engine.CheckPermission(subject, resource, action, env)
		
		if err != nil {
			// 6. 拦截并返回精准的业务错误码给前端
			handleABACError(c, err)
			return
		}

		// 7. 鉴权通过，将 resource 信息挂载到上下文，避免 Controller 重复查库
		c.Set("resource_info", resource)
		c.Next() // 放行，进入下一个 Handler (Controller)
	}
}

// 错误处理映射器
func handleABACError(c *gin.Context, err error) {
	c.Abort() // 终止后续请求

	switch err {
	case errors.ErrGeoBlocked:
		c.JSON(http.StatusForbidden, gin.H{"code": 4031, "msg": "该作品仅限特定地区查看", "action": "SHOW_GEO_MODAL"})
	case errors.ErrInsufficientFund:
		c.JSON(http.StatusPaymentRequired, gin.H{"code": 4021, "msg": "积分不足，请充值", "action": "SHOW_RECHARGE_MODAL"})
	case errors.ErrGroupDenied:
		c.JSON(http.StatusForbidden, gin.H{"code": 4032, "msg": "您未加入该圈子", "action": "SHOW_JOIN_GROUP"})
	default:
		c.JSON(http.StatusForbidden, gin.H{"code": 4030, "msg": "访问被拒绝"})
	}
}

```

**如何使用该中间件？**
在路由注册时，像这样挂载：

```go
// 查看高清原图接口，需要进行 VIEW 鉴权
posts.GET("/:post_id/highres", middleware.ABACAuthMiddleware(engine, abac.ActionView), handler.GetHighResImage)

```

---

### 四、 Kafka 消费者与强一致性事务 (Async Billing Consumer)

当用户通过了上面的中间件，成功看了高清图或者发布了作品，系统就需要进行**扣分**了。如果是前端传来的别人转发作品的打点，系统就需要给创作者**加分**。

这段逻辑的挑战在于：**不能重复扣费，且流水和余额必须同时更新。**

#### 1. 消息结构体定义 (Message Payload)

```go
type EconomyEvent struct {
	EventID       string  `json:"event_id"` // 全局唯一的 UUID，作为数据库的幂等键
	UserID        int64   `json:"user_id"`
	ResourceID    int64   `json:"resource_id"`
	ActionType    string  `json:"action_type"` // "VIEW_DEDUCT", "SHARE_REWARD"
	PointsDelta   float64 `json:"points_delta"` // 变动值，扣分为负，奖励为正
	Timestamp     int64   `json:"timestamp"`
}

```

#### 2. 消费者事务处理逻辑 (Go database/sql 伪代码)

我们假设你使用的是标准库 `database/sql` 或者 GORM。这里展示最核心的**事务与防重放（幂等性）机制**。

```go
package consumer

import (
	"database/sql"
	"log"
)

// ProcessEconomyEvent 是 Kafka 消费者拿到消息后调用的处理函数
func ProcessEconomyEvent(db *sql.DB, event EconomyEvent) error {
	// 1. 开启数据库事务
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// 确保发生 Panic 或错误时回滚
	defer tx.Rollback()

	// 2. 防重放校验 (基于唯一索引 uk_idempotent)
	// 如果由于 Kafka 重试导致同一条 EventID 被消费两次，这里会因为唯一索引冲突而报错，直接抛弃即可
	var exists int
	err = tx.QueryRow("SELECT 1 FROM points_ledger WHERE idempotent_key = ?", event.EventID).Scan(&exists)
	if err == nil {
		log.Printf("消息 %s 已被消费，触发幂等跳过", event.EventID)
		return nil // 已处理过，安全退出
	}

	// 3. 锁定并获取用户当前余额 (Pessimistic Lock: FOR UPDATE)
	// 这非常关键！在高并发下，防止多个并发请求读取到相同的旧余额
	var currentBalance float64
	err = tx.QueryRow("SELECT points_balance FROM user_account WHERE id = ? FOR UPDATE", event.UserID).Scan(&currentBalance)
	if err != nil {
		return err // 用户不存在或其他DB错误
	}

	// 4. 计算新余额并判断是否透支
	newBalance := currentBalance + event.PointsDelta
	if newBalance < 0 {
		log.Printf("用户 %d 积分透支，拒绝扣费", event.UserID)
		return nil // 视业务逻辑而定，可以报警，但不能扣成负数
	}

	// 5. 更新用户账户余额
	_, err = tx.Exec("UPDATE user_account SET points_balance = ? WHERE id = ?", newBalance, event.UserID)
	if err != nil {
		return err
	}

	// 6. 插入流水记录
	_, err = tx.Exec(`
		INSERT INTO points_ledger 
		(user_id, related_resource_id, action_type, points_delta, balance_after, idempotent_key) 
		VALUES (?, ?, ?, ?, ?, ?)`,
		event.UserID, event.ResourceID, event.ActionType, event.PointsDelta, newBalance, event.EventID,
	)
	if err != nil {S
		return err
	}

	// 7. 提交事务 (COMMIT)
	if err = tx.Commit(); err != nil {
		return err
	}

	// 8. 事务成功后，异步删除或更新 Redis 中的该用户余额缓存
	// redisClient.Del(ctx, fmt.Sprintf("user:%d:points", event.UserID))

	return nil
}

```

---
