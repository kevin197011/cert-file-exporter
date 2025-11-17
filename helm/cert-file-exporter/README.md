# cert-file-exporter Helm Chart

SSL 证书过期监控 Prometheus exporter 的 Kubernetes Helm Chart。

## 安装

```bash
# 使用默认配置安装
helm install cert-file-exporter ./helm/cert-file-exporter

# 使用自定义 values 文件安装
helm install cert-file-exporter ./helm/cert-file-exporter -f my-values.yaml

# 指定命名空间
helm install cert-file-exporter ./helm/cert-file-exporter -n monitoring
```

## 卸载

```bash
helm uninstall cert-file-exporter
```

## 配置

主要配置项在 `values.yaml` 中：

### SSL 证书目录配置

**注意：证书已打包到 Docker 镜像中，无需挂载。**

```yaml
ssl:
  dir: /app/ssl  # 容器内证书目录路径（证书已打包到镜像中）
```

### 启用 Prometheus ServiceMonitor

```yaml
serviceMonitor:
  enabled: true
  interval: 30s
  scrapeTimeout: 10s
```

## 示例

### 基本安装

```bash
helm install cert-file-exporter ./helm/cert-file-exporter
```

### 启用 ServiceMonitor

```bash
helm install cert-file-exporter ./helm/cert-file-exporter \
  --set serviceMonitor.enabled=true
```

## 访问指标

安装后，可以通过 Service 访问 metrics 端点：

```bash
# 端口转发
kubectl port-forward svc/cert-file-exporter 8080:8080

# 访问指标
curl http://localhost:8080/metrics
```

## 许可证

MIT License

Copyright (c) 2025 kk

