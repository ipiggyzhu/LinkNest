SQLC := docker run --rm -v $(CURDIR):/src -w /src sqlc/sqlc:1.27.0

.PHONY: build web install-cli release test generate lint check-generated

# linknest-node 内嵌 sing-box，需要这些构建标签才包含 QUIC（Hysteria2 / TUIC）、Reality 和 ACME
NODE_TAGS := with_quic,with_utls,with_acme

build: web
	go build -tags embedweb -o bin/linknest-server ./server/cmd/linknest-server
	go build -tags $(NODE_TAGS) -o bin/linknest-node ./node/cmd/linknest-node
	go build -o bin/linknest ./cli/cmd/linknest

# 安装 CLI 到 $(GOBIN)（默认 ~/go/bin），并建短别名 lnest
install-cli:
	set -e; \
	if [ -n "$(GOBIN)" ]; then export GOBIN="$(GOBIN)"; fi; \
	go install ./cli/cmd/linknest; \
	install_dir="$$(go env GOBIN)"; \
	if [ -z "$$install_dir" ]; then \
		install_dir="$$(go env GOPATH)"; \
		case "$$install_dir" in *:*) install_dir="$${install_dir%%:*}";; esac; \
		install_dir="$$install_dir/bin"; \
	fi; \
	ln -sf linknest "$$install_dir/lnest"

# 准备 GitHub Release 附件到 dist/：make release VERSION=v0.1.0（正式发布推 tag，由 .github/workflows/release.yml 完成）
release:
	scripts/release.sh $(or $(VERSION),$(error 用法：make release VERSION=v0.1.0))

# 构建两个前端，供 -tags embedweb 的服务端构建嵌入
web:
	cd web && pnpm install --frozen-lockfile && pnpm build

# 集成测试需要 PostgreSQL：设置 LINKNEST_TEST_DATABASE_URL，或本机有 Docker（自动起 testcontainers）
test:
	go test -tags $(NODE_TAGS) ./...

# 改了 server/internal/store/queries 或 migrations 后重新生成查询代码
generate:
	$(SQLC) generate

lint:
	go vet -tags $(NODE_TAGS) ./...
	test -z "$$(gofmt -l server api node nodeapi cli web/*.go)"

check-generated: generate
	git diff --exit-code server/internal/store/db
