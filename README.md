# Text Media Server

一个基于 gnet 的高性能 RTMP 媒体服务器。

## 安装依赖

在项目根目录下运行：

```bash
go mod tidy
```

这将自动下载并安装所有必需的依赖包。

## 运行项目

### 方式一：直接运行

```bash
go run main.go --port 9000 --multicore=true
```

### 方式二：先构建再运行

```bash
# 构建可执行文件
go build -o text-media-server main.go

# 运行可执行文件
./text-media-server --port 1935 --multicore=true
```

## 参数说明

- `--port`: 指定服务器监听端口（默认：1935，RTMP 标准端口）
- `--multicore`: 是否启用多核模式（默认：false）

## 示例

```bash
# 在端口 1935 上运行，启用多核模式（RTMP 标准端口）
go run main.go --port 1935 --multicore=true

# 在端口 1936 上运行，单核模式
go run main.go --port 1936
```
