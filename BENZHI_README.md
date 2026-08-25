# bem-rotor — Go 水平轴风轮叶素动量（BEM）Web 核算服务与 CLI 工具（Prandtl 叶尖损失 + Glauert 修正）
bem-rotor 是一个纯 Go 标准库实现的风力机叶素动量理论求解器，通过 HTTP JSON API（POST /api/bem）或命令行读入风轮算例 JSON，迭代轴向/切向诱导因子并输出各叶素攻角、推力、扭矩与全风轮功率系数 Cp，内置交互式 Web 控制台。

## 构建 / 运行 / 测试

```text
go build ./...
go run . -solve example/three-blade.json
go test ./...
```

其他子命令与 Web 控制台见项目 `README.md`：`-stations`、`-csv`、`-trace`、`-derive`、`-check`、`-http :8080`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
