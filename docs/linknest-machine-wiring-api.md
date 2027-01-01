# LinkNest 机器连线接口

本文给机器拓扑页面使用。前端只负责展示机器、拖动连线和呈现变更计划，端口选择、线路创建和转发规则由后端完成。

契约源文件是 `api/openapi.yaml`。前端需要更新 `web/packages/api/src/schema.d.ts` 时，在 `web` 目录运行 `pnpm gen:api`。`web/packages/api/src/types.ts` 中的 `Machine.roles` 类型已是 `front | landing` 数组。

## 自动发现已有手动链路

节点机器上报只读采集的转发证据后，运营端从 `GET /api/v1/discovered-links` 读取候选和 `unparsed_evidence`。候选带逐跳的机器、端口、目标和协议；`external_target`、`problem` 与 `conflicts` 可用于引导人工映射。无法解析的采集原文保留供人工核对。

```http
POST /api/v1/discovered-links/{candidate_id}:adopt
Idempotency-Key: discovered-adopt-preview-001
Content-Type: application/json

{"dry_run":true}
```

预演通过现有 change 框架；正式提交不带 `dry_run`。外部或未解析目标可显式提供 `landing_node_id`，并用 `target_host` / `target_port` 覆盖末跳；`entry_id` 指定现有自定义入口。认领只写 route、roles 与 `manual` forwards，不改机器规则、不向节点下发。若节点没有显式入口，后端会先登记与原隐式直连相同的直连入口，再创建停用 manual 入口，确保认领前后订阅逐字一致。重复认领返回 `already_adopted`。

认领后可显式托管化；前置与中间机器需配置可分配端口段：

```http
POST /api/v1/discovered-links/{candidate_id}:managed
Idempotency-Key: discovered-managed-001
Content-Type: application/json

{"dry_run":true}
```

先预演再以同一路径执行。计划避开已占用与保留端口，执行时建并行的新托管入口，再将订阅切到新入口。旧 manual 登记保留并停用，不停止或删除旧机器规则。执行结果的 `rollback` 提供停用托管入口、重新启用 manual 入口的 API 说明；旧转发规则是否停由运营者决定。重复调用返回 `already_managed`，不会重复创建入口。

`linknest-node` 默认启动即扫描、每 300 秒再扫描；设置其 `discovery_interval`（秒）可调整周期。系统范围包括本机地址、iptables nat、nftables、socat/gost/realm 进程参数及 realm、HAProxy、nginx stream 常见配置。证据经 token/password 脱敏后走现有 `POST /api/v1/node/report`，扫描失败不阻塞常规 report。

## 概念

- `front` 是客户端首先连接的前置机。它必须已接入 `linknest-node`，并配置好对外地址和可分配端口段。
- `landing` 是承载实际代理节点的机器。一个落地机器可以有一个或多个节点。
- 一台机器可以同时带 `front` 和 `landing` 标签。
- 一根前置到落地的连线创建一条单跳 route，并给选中的落地节点创建中转入口和转发规则。
- 默认连接落地机上当前所有节点。新节点不会自动加入，新增后再次调用连线接口即可补上。

## 读取机器图

请求 `GET /api/v1/machines`。响应 `items` 包含 `host`、`roles`、`nodes`、接入状态与机器网络信息。`roles` 可能为空，也可能同时含有 `front` 和 `landing`。未接入 `linknest-node`、但承载普通节点的机器也会出现。

请求 `GET /api/v1/routes` 或 `GET /api/v1/routes/{id}` 读取现有线路。用 `hops` 显示前置链路，用 `entries[].node_id` 配合机器的 `nodes[].id` 找到落地机。route 的入口状态与转发详情可用于显示运行状态。

## 设置机器标签

```http
PATCH /api/v1/machines/{machine}/roles
Authorization: Bearer <admin-token>
Idempotency-Key: <unique-key>
Content-Type: application/json

{
  "roles": ["front", "landing"]
}
```

`roles` 必须显式提供。允许值为 `front`、`landing`，传 `[]` 清除标签。此写操作支持 `dry_run` 和统一变更计划。例如先预演，再执行返回的 `change_id`：

```http
PATCH /api/v1/machines/front-la/roles
Idempotency-Key: role-preview-001

{"dry_run":true,"roles":["front"]}
```

```http
POST /api/v1/changes/{change_id}:apply
Idempotency-Key: role-apply-001
```

## 拖线连接

前端拖动时调用一次 `POST /api/v1/machine-links`。不传 `nodes` 时，后端会选取 `landing_machine` 上全部现有节点。指定 `nodes` 后，只连接列表里的节点 ID 或代号。

```http
POST /api/v1/machine-links
Authorization: Bearer <admin-token>
Idempotency-Key: link-front-la-home-001
Content-Type: application/json

{
  "front_machine": "front-la",
  "landing_machine": "home-01",
  "nodes": ["home-ss", "home-vless"],
  "name": "洛杉矶前置 → 家宽落地"
}
```

先用 `"dry_run": true` 请求预演。预演会列出线路、端口映射、将新增的入口数和受影响用户数。确认后用返回的 `change_id` 调用 `POST /api/v1/changes/{change_id}:apply`。常规变更会立即应用，超过系统影响阈值时会进入审批。计划已过期时接口返回 HTTP 409 和 `change_not_planned` 统一错误；计划状态会变为 `expired`，不会执行变更。

应用成功后 `result` 含 `route_id`、`route_code` 和 `entry_ids`。后端在一个事务里创建 route 和入口，前置机随后收到推送并应用转发。

重复提交相同 `front_machine` 与 `landing_machine` 时，会复用对应 route，只补建还没有该 route 入口的节点。全部节点已经连通时返回 `machine_link_exists`。想连接落地机上的新节点，再调用一次即可。

连接要求：

- 前置机带 `front` 标签且已接入 `linknest-node`。
- 落地机带 `landing` 标签，并且至少承载一个节点。
- 手选的节点必须属于指定落地机。
- 前置机和落地机不能是同一台机器。

## 断开连线

目前连线由 route 和其节点入口表示。逐个删除该落地机对应节点的入口，再在 route 不再有入口时删除 route。删除入口可能影响用户订阅，会按现有审批规则处理。

```http
DELETE /api/v1/nodes/{node_id}/entries/{entry_id}
Idempotency-Key: unlink-entry-001
```

确认 route 已无入口后：

```http
DELETE /api/v1/routes/{route_id}
Idempotency-Key: unlink-route-001
```

## 错误处理

错误使用统一 `{ "error": { "code", "message", "hint", "retryable" } }` 结构。连线页面需要重点处理 `front_role_required`、`landing_role_required`、`machine_not_enrolled`、`landing_has_no_nodes`、`node_not_on_landing_machine`、`port_exhausted`、`machine_link_exists` 和 `machine_link_race`。端口不足时提示先修改前置机的网络端口段。

产品名为 LinkNest（链巢）。项目命令、Go module path、容器名称、环境变量和部署目录统一使用 `linknest` 标识。
