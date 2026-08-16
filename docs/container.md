# 容器部署

项目固定使用仓库内的 `Dockerfile` 构建，`benzhi.Dockerfile` 与其内容一致。

```bash
./build_docker.sh hwj-gowork-0018:amd64 linux/amd64
./build_docker.sh hwj-gowork-0018:arm64 linux/arm64
docker run --rm --network none hwj-gowork-0018:amd64 go test ./...
```

容器内使用 `GOTOOLCHAIN=local`，项目无第三方依赖，可在无网络运行时完成测试、静态检查和构建。
