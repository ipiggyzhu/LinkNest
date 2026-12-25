# LinkNest（链巢）

用于个人二次开发的代理管理项目，包含服务端、节点程序、命令行工具和前端源码。

## 当前状态

当前只交付源码。前端正在独立重构，尚未合并完成。项目未发布正式版本，不提供已验收的一键安装包或镜像。

推送代码不会自动运行构建或发布。保留的 GitHub 工作流均需手动触发。

## 源码结构

| 目录 | 内容 |
| --- | --- |
| `server` | 后端服务、数据库结构与业务接口 |
| `node`、`nodeapi` | 节点程序和通信协议 |
| `cli` | 命令行工具 |
| `api` | OpenAPI 接口契约 |
| `web` | 前端及共享请求客户端源码 |
| `docs` | 接口说明与开发文档 |
| `deploy`、`scripts` | 部署与构建脚本源码，当前不自动执行 |

## 二次开发

Go 模块为 `github.com/ipiggyzhu/linknest`。命令名称为 `linknest`、`linknest-server` 和 `linknest-node`，环境变量使用 `LINKNEST_` 前缀。

后端支持机器的 `front`、`landing` 双角色标签及机器连线接口。前端拓扑画布由后续重构接入。

- [前端重构交接](docs/frontend-rebuild-handoff.md)
- [机器连线接口](docs/linknest-machine-wiring-api.md)
- [OpenAPI 契约](api/openapi.yaml)

本次改名以新实例为目标，旧数据库和凭证迁移尚未验证。

## 许可证

保留 [Apache-2.0](LICENSE) 开源许可证。
