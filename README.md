# ETF 指数估值中心

基于 [蛋卷基金 · 指数估值中心](https://danjuanfunds.com/djmodule/value-center) 的二次创作：用 **分区看板 + 百分位刻度尺 + 可排序表格** 更直观地查看指数估值。

> **不使用 Docker**：前端已内嵌进 Go 二进制，服务器只需一个可执行文件 + 数据目录。

## 前端功能（方便查看）

- **分区看板**：低估 / 适中 / 高估三栏对照，适合快速扫机会
- **市场分布条**：一眼看当前低估占比，点击可筛选
- **卡片视图**：PE / PB 百分位刻度 + 30% / 70% 参考线
- **表格视图**：支持按 PE%、PB%、股息率等列排序，带迷你进度条
- 类型筛选、关键词搜索、详情侧栏
- **默认隐藏名单（服务端）**：`data/hidden_index_codes.txt` 每行一个指数代码（`#` 为注释），在 `GET /api/indices` 层过滤，与浏览器无关
- **显示偏好（浏览器）**：「显示设置」里勾选结果仅存 localStorage，在接口返回的列表上再隐藏

## 前置：Task

推荐使用 [Task](https://taskfile.dev/) 管理常用命令（需先安装 `task`）：

```bash
task --list          # 查看所有任务
task run             # 本地开发运行
task sync            # 命令行同步（每自然日最多一次）
task sync:force        # 强制再次全量同步
task build           # 编译到 bin/
task build:all       # 多平台发布包到 dist/
task check           # go vet + 前端 JS 检查
task clean           # 清理构建产物与本地库
```

## 本地开发

```bash
task run   # 启动后自动打开 http://localhost:8087
# 或: go run ./cmd/server
```

## 构建二进制

```bash
task build:dist              # 当前系统 -> dist/
task build:linux-amd64       # 服务器常用
task build:all               # linux/darwin amd64+arm64
```

产物示例：`dist/etf-value-center-linux-amd64`

（仍可使用 `scripts/build.sh`，与 Task 等价。）

## 服务器二进制部署（无 Docker）

以 Linux 为例：

```bash
# 1) 上传二进制到服务器
scp dist/etf-value-center-linux-amd64 user@server:/opt/etf-value-center/etf-value-center

# 2) 初始化目录
ssh user@server 'sudo mkdir -p /opt/etf-value-center/data && sudo chmod +x /opt/etf-value-center/etf-value-center'

# 3) 前台试跑
ssh user@server '/opt/etf-value-center/etf-value-center -addr :8087'
```

### systemd 常驻（推荐）

```bash
sudo useradd --system --no-create-home etf || true
sudo mkdir -p /opt/etf-value-center/data
sudo cp dist/etf-value-center-linux-amd64 /opt/etf-value-center/etf-value-center
sudo cp deploy/etf-value-center.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now etf-value-center
sudo systemctl status etf-value-center
```

## 运行参数

```bash
./etf-value-center \
  -addr :8087 \
  -db /opt/etf-value-center/data/etf_value_center.db \
  -hidden-codes /opt/etf-value-center/data/hidden_index_codes.txt \
  -tz Asia/Shanghai \
  -public-url https://etf.fittools.cc \
  -email-config ~/.email
```

### 邮件订阅（~/.email）

服务器用户家目录放置 `~/.email`（JSON），示例：

```json
{
  "password": "授权码",
  "smtp_host": "smtp.126.com",
  "smtp_port": 25,
  "from": "merge_gpx@126.com"
}
```

用户在前端提交邮箱 → 收到验证链接 → 验证成功后每周五 9:00 收到处于近 10 年 PE 历史最低 5% 区间的指数列表。

- 首次启动会自动同步一次数据
- 内置定时任务：每天 **08:00** 自动刷新；每周五 **09:00** 向已验证订阅邮箱发送「历史最低 5% 区间」定投参考（由进程内 cron 执行，无需系统 crontab）

## API

- `GET /api/health`
- `GET /api/meta`
- `GET /api/summary`
- `GET /api/indices?eva=&category=&q=`
- `GET /api/indices/{code}`
- `POST /api/subscribe` — 请求验证邮件（body: `{"email":"..."}`）
- `GET /api/subscribe/status?email=...` — 查询邮箱订阅状态（`none` / `pending` / `verified`）
- `POST /api/subscribe/unsubscribe` — 退订（body: `{"token":"..."}` 立即退订；或 `{"email":"..."}` 向已订阅邮箱发送退订确认信）
- `GET /subscribe/verify?token=...` — 邮箱验证落地页
- `GET /subscribe/unsubscribe?token=...` — 退订

## 免责声明

数据来自第三方公开接口，仅供研究与学习，不构成任何投资建议。
