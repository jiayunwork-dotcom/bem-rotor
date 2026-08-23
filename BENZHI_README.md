# bem-rotor：水平轴风轮叶素动量（BEM）核算工具

bem-rotor 读入风轮算例 JSON（径向叶素、翼型 Cl/Cd 表与叶尖速比 λ），迭代轴向/切向诱导因子，叠加 Prandtl 叶尖损失与 Glauert 修正，输出各叶素攻角、dT、dQ 与全风轮 Cp（对照 Betz 极限 16/27）。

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
