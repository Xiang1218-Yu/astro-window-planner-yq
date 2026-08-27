# astro-window-planner-yq

基于 Go 实现的卫星姿态与观测窗口规划台 Web 项目，一款Web 应用，这是一个面向卫星任务规划师、姿态工程师和天文观测员的全栈专业项目，系统把目标天体坐标、轨道采样、四元数姿态、星敏感器标定、太阳/月球避让角、地平线约束、姿态机动时间和能源存储预算组合成可审查的观测窗口与版本化执行计划。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run ./cmd/server
go test ./...
```

## 前端标准命令

```bash
cd web
npm install
npm run build
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
