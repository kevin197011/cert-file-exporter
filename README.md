# SSL Certificate Exporter

一个用于监控 SSL 证书过期时间的 Prometheus exporter，使用 Go 实现。

## 功能特性

- 自动扫描 `ssl/` 目录下的证书文件
- 支持多种证书格式（PEM、DER、.crt、.pem、.cer、.cert）
- 暴露 Prometheus 指标用于监控
- 定时检查证书状态（每天凌晨3点自动检测）

## 暴露的指标

- `cert_expiry_days{domain="example.com"}` - SSL证书距离过期的天数 (-999表示检测失败)
- `cert_expiry_timestamp{domain="example.com"}` - SSL证书过期时间戳 (0表示检测失败)
- `cert_check_timestamp{domain="example.com"}` - SSL证书最后检查时间戳
- `cert_check_status{domain="example.com"}` - SSL证书检查状态 (1=成功, 0=失败)

## 安装和运行

### 前置要求

- Go 1.24 或更高版本

### 构建

```bash
go mod download
go build -o cert-file-exporter main.go
```

### 运行

1. 将 SSL 证书文件放置在 `ssl/` 目录下
2. 运行程序：

```bash
./cert-file-exporter
```

程序默认监听 `:8080` 端口。

### 访问指标

- Metrics 端点: http://localhost:8080/metrics
- 健康检查: http://localhost:8080/health

## 配置

可以通过环境变量配置：

- `SSL_DIR`: SSL 证书目录路径（默认: `./ssl`）
- `PORT`: 监听端口（默认: `:8080`）

## 使用示例

### Prometheus 配置

在 `prometheus.yml` 中添加：

```yaml
scrape_configs:
  - job_name: 'ssl-cert-exporter'
    static_configs:
      - targets: ['localhost:8080']
```

### Grafana 查询示例

查询即将在 30 天内过期的证书：

```promql
cert_expiry_days < 30 and cert_expiry_days > 0
```

查询检查失败的证书：

```promql
cert_check_status == 0
```

## 证书文件命名

建议使用域名作为文件名，例如：
- `example.com.crt`
- `subdomain.example.com.pem`

程序会自动从证书的 CN 或 SAN 字段提取域名作为 `domain` 标签。泛域名证书会显示为 `*.example.com` 格式。

## Docker 部署

### 构建镜像

```bash
docker build -t cert-file-exporter:latest .
```

### 运行容器

```bash
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/ssl:/app/ssl:ro \
  -e SSL_DIR=/app/ssl \
  cert-file-exporter:latest
```

### 使用 Docker Compose

```bash
docker-compose up -d
```

查看日志：

```bash
docker-compose logs -f
```

## Kubernetes 部署

### 使用 Helm Chart

```bash
# 安装（证书已打包到镜像中，无需额外配置）
helm install cert-file-exporter ./helm/cert-file-exporter

# 查看状态
helm status cert-file-exporter

# 卸载
helm uninstall cert-file-exporter
```

更多 Helm 配置选项请参考 [helm/cert-file-exporter/README.md](./helm/cert-file-exporter/README.md)

### 使用 kubectl

```bash
# 构建并推送镜像到 registry
docker build -t your-registry/cert-file-exporter:latest .
docker push your-registry/cert-file-exporter:latest

# 部署（需要先修改 deployment.yaml 中的镜像地址）
kubectl apply -f helm/cert-file-exporter/templates/
```

## 许可证

MIT License

Copyright (c) 2025 kk

