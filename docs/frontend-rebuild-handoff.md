# LinkNest 前端重构交接

## 当前状态

LinkNest（链巢）的后端、CLI、节点程序、部署配置及接口契约已经统一命名。当前 `web/admin`、`web/portal` 页面保留为过渡版本，尚未完成从零重构。机器角色和拖线连线后端已具备，拓扑画布需要实现。

## 代码边界

- `web/admin` 承载运营后台，可以重新设计页面、路由、组件和样式。
- `web/portal` 承载用户门户，可以独立重构。
- `web/packages/api` 提供现有请求客户端和类型。接口契约源在 `api/openapi.yaml`，运行 `pnpm gen:api` 更新 `schema.d.ts`。
- `web/packages/ui` 是当前共享组件库，可以随新设计调整。
- `server/internal/api/routes.go` 定义实际路由。鉴权、审批、端口分配和配置落库由后端负责。
- 运行时命令为 `linknest`、`linknest-server`、`linknest-node`，CLI 短别名为 `lnest`。前端包名统一为 `@linknest/*`。

## 机器拓扑需求

1. 用 `GET /api/v1/machines` 显示机器卡片、角色、节点、接入和网络状态。
2. 角色包含 `front` 和 `landing`，一台机器可以同时拥有两个角色。
3. 通过 `PATCH /api/v1/machines/{id}/roles` 更新标签，空数组清除标签。
4. 前置机右侧拖出连线，对接另一台落地机时，调用 `POST /api/v1/machine-links` 预演。
5. 默认选择落地机当前全部节点，也可以提交 `nodes` 选择其中一部分。前置机与落地机的节点数量、协议无需相同。
6. 呈现后端返回的端口、步骤和影响范围，再执行返回的 `change_id`。端口和转发规则由后端生成。
7. 调用 `GET /api/v1/routes` 或线路详情恢复图中的连线。结合 `entries[].node_id` 与机器的 `nodes[].id` 确定落地机。
8. 根据入口 `available`、`reason` 以及转发 `status`、`error` 显示真实运行结果。配置提交成功后，节点端还需接收并应用。

详细请求、响应与断线操作见 [机器连线接口文档](linknest-machine-wiring-api.md)。

## 现有边界

- 快捷连线接口创建一条前置到落地的单跳线路。多级中转通过现有 `/api/v1/routes` 的有序 `hops` 配置，多次快捷连线不会自动串成多跳。
- 落地机的代理节点需提前存在，连线接口不会安装落地代理服务。
- 落地新增节点不会自动加入已有连线，再次调用接口可以补连。
- 断线通过删除节点入口及空线路完成，目前没有专用的机器断线接口。
- 当前没有保存画布坐标的专用后端接口。

## 鉴权与变更

后台保留 passkey 登录与审批流程。使用 `web/packages/api/src/client.ts` 时，请求会携带当前会话，写请求自动带幂等键。预演与应用的现有封装在 `web/admin/src/lib/change.ts`。

- 写请求先传 `dry_run` 为 `true` 取得变更计划。
- 确认后调用 `POST /api/v1/changes/{id}:apply`。
- `202` 且状态为 `pending_approval` 时进入审批流程。
- `409` 且状态为 `stale` 或 `expired` 时重新预演。
- 预演与应用使用各自的幂等键。同一次网络重试应沿用原请求键。

## 本地验证

项目指定 pnpm `10.32.1`，使用 `web/package.json` 和 lock 文件中的现有依赖。不要手动修改生成类型。

```sh
cd web
pnpm install --frozen-lockfile
pnpm gen:api
pnpm typecheck
pnpm build
cd ..
node --test
```

发布模式下两个前端嵌入服务端。Admin 可以挂在独立域名，也可以挂在服务端配置的隐藏路径，重构时需兼容两种部署方式，详见 [前端说明](web.md)。

## 新部署说明

LinkNest 默认部署在 `/opt/linknest`，节点配置在 `/etc/linknest-node/config.yaml`，CLI 配置在 `~/.config/linknest/config.yaml`。环境变量统一使用 `LINKNEST_` 前缀。

本次全量改名同时调整了内部通知、会话和加密派生标识，当前以新实例部署为目标。旧实例数据库和凭证的迁移尚未实现与验证，不应直接替换现有实例运行。
