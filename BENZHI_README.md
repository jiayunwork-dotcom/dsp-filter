# dsp-filter — Go 数字滤波器设计与频率响应 HTTP/CLI 服务（FIR/IIR + 零极点）

设计 FIR 或 Butterworth IIR 低通滤波器，计算幅频/相频/群延时响应，并在单位圆上展示零极点与稳定性。提供 CLI（design/response/zplane）与 HTTP API（/health、/api/design、/api/response、/api/zplane、/api/apply）。

## 构建 / 运行 / 测试

```text
go build ./...
go run . serve -addr :8080
go run . design -kind fir -order 30 -cutoff 0.2 -window hamming
go run . response example/fir_hamming.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh dsp-filter linux/arm64
./build_benzhi_docker.sh dsp-filter linux/amd64
docker run -it dsp-filter:latest
```
