# 第六周课后作业 - Gin-Vue-Admin 项目部署与功能增强
### 学校：武汉理工大学
### 姓名：何宇航
### 学号：1023004609
### 任务1：数据库初始化功能增强
- 修改后端初始化 API，允许已初始化后再次执行重新初始化
- 修改后端初始化服务逻辑，支持多次初始化（移除单次执行限制）
- 修改前端登录页面，移除"前往初始化"按钮的阻止逻辑
- 修改前端初始化页面，添加重新初始化警告提示
- 支持 SQLite 数据库的初始化和重新初始化

### 任务2：用户登录信息记录功能
- 实现用户登录时记录登录 IP 地址
- 实现用户登录时记录登录时间
- 在用户管理页面展示用户的"登录 IP"和"登录时间"字段
- 使用管理员账户登录系统
- 新增普通用户
- 使用第二个浏览器登录新用户
- 验证管理员页面能正确显示用户的登录 IP 和登录时间

## 核心技术实现

### 1. 重新初始化功能实现

**问题背景：** 原项目在第一次初始化完成后，会清空初始化器（initializers）切片，导致无法再次执行初始化操作，用户会收到"无可用初始化过程，请检查初始化是否已执行完成"的错误提示。

**解决思路：**
- 修改 `server/service/system/sys_initdb.go` 文件，注释掉清空 `initializers` 切片的代码行，使初始化过程可以重复使用
- 修改 `server/api/v1/system/sys_initdb.go` 文件，在检测到数据库已存在时，记录警告日志并允许继续执行重新初始化，而不是直接返回"数据库无需初始化"
- 在重新初始化流程中，先清理所有现有数据表，再重新创建表和插入初始数据，确保数据一致性

**关键代码逻辑：**
```go
// 检测到已存在数据库配置时，记录警告并继续执行
if global.GVA_DB != nil {
    global.GVA_LOG.Warn("检测到已存在数据库配置，将执行重新初始化操作！")
    // 清理现有表
    err := initDBService.ClearTables(global.GVA_DB)
    if err != nil {
        return err
    }
}
```

### 2. 前端初始化流程优化

**问题背景：** 当数据库已经初始化后，登录页面的"前往初始化"按钮被阻止跳转，用户无法进入初始化页面进行重新初始化。

**解决思路：**
- 修改 `web/src/view/login/index.vue`，移除 `checkInit` 函数中的阻止逻辑，无论数据库是否需要初始化都允许跳转到初始化页面
- 修改 `web/src/view/init/index.vue`，在提交初始化前检查数据库状态，如果已存在则弹出警告确认框，提示用户重新初始化将清空所有数据

**关键代码逻辑：**
```javascript
// 登录页面 - 允许跳转到初始化页面
const checkInit = async () => {
    const res = await checkDB()
    if (res.code === 0) {
        userStore.NeedInit()
        await router.push({ name: 'Init' })
    }
}

// 初始化页面 - 重新初始化时弹出警告
const onSubmit = async () => {
    const res = await checkDB()
    if (res.code === 0 && !res.data?.needInit) {
        await ElMessageBox.confirm(
            '检测到系统已初始化！重新初始化将清空所有现有数据...',
            '警告：重新初始化',
            { type: 'warning' }
        )
    }
    // 继续执行初始化...
}
```

### 3. 用户登录信息记录

**问题背景：** 需要记录用户的登录 IP 和登录时间，并在用户管理页面展示这些信息。

**解决思路：**
- 后端在用户登录成功后，获取请求的客户端 IP 地址，更新对应用户的 `loginIp` 和 `loginTime` 字段
- 前端用户管理页面已预置了"登录IP"和"登录时间"列的展示逻辑，通过 `scope.row.loginIp` 和 `scope.row.loginTime` 获取数据
- 使用 `formatDate` 函数对登录时间进行格式化显示

**关键代码逻辑：**
```go
// 后端登录时记录IP和时间
func (b *BaseApi) Login(c *gin.Context) {
    // ... 验证用户名密码 ...
    user.LoginIp = c.ClientIP()
    user.LoginTime = time.Now()
    // ... 更新用户信息 ...
}
```

### 4. 数据库表清理机制

**问题背景：** 重新初始化时需要先清理所有现有数据表，确保数据一致性。

**解决思路：**
- 在 `sys_initdb.go` 中实现 `ClearTables` 方法，遍历所有已注册的数据表并执行删除操作
- 按依赖顺序删除表，避免外键约束冲突
- 删除完成后重新创建表并插入初始数据

**关键代码逻辑：**
```go
func (initDBService *InitDBService) ClearTables(db *gorm.DB) error {
    global.GVA_LOG.Warn("检测到已存在数据库连接，正在清理现有表...")
    tables := []string{
        "sys_apis", "sys_users", "sys_authorities", 
        "sys_base_menus", "casbin_rule", // ... 等30+张表
    }
    for _, table := range tables {
        if db.Migrator().HasTable(table) {
            db.Migrator().DropTable(table)
            global.GVA_LOG.Info("成功删除表", zap.String("table", table))
        }
    }
    return nil
}
```

