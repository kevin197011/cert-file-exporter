# SSL 测试证书说明

本目录包含用于测试 SSL 证书监控功能的示例证书。

## 证书列表

### 单域名证书

| 文件名 | 域名 | 有效期 | 用途 |
|--------|------|--------|------|
| `example.com.crt` | example.com | 365 天 | 正常有效期证书 |
| `test.example.com.pem` | test.example.com | 30 天 | 即将过期证书（30天） |
| `api.example.com.crt` | api.example.com | 7 天 | 紧急过期证书（7天） |
| `demo.example.com.cer` | demo.example.com | 730 天 | 长期有效证书（2年） |

### 泛域名证书（Wildcard）

| 文件名 | 域名 | 有效期 | 用途 |
|--------|------|--------|------|
| `wildcard.example.com.crt` | *.example.com | 365 天 | 泛域名证书（正常） |
| `star.api.example.com.pem` | *.api.example.com | 180 天 | 泛域名证书（6个月） |
| `wildcard.test.cer` | *.test | 60 天 | 泛域名证书（即将过期） |
| `star.demo.crt` | *.demo | 90 天 | 泛域名证书（3个月） |

## 测试场景

这些证书可以用来测试以下场景：

1. **正常监控** - `example.com.crt` 和 `demo.example.com.cer` 显示正常监控
2. **即将过期警告** - `test.example.com.pem` 和 `api.example.com.crt` 可用于测试过期告警
3. **不同文件格式** - 测试 `.crt`, `.pem`, `.cer` 格式的支持
4. **泛域名证书** - `wildcard.*` 和 `star.*` 证书用于测试通配符证书的监控

## 查看证书信息

```bash
# 查看证书详细信息
openssl x509 -in example.com.crt -noout -text

# 查看证书过期时间
openssl x509 -in example.com.crt -noout -dates
```

## 重新生成证书

如果需要重新生成证书，可以使用以下命令：

```bash
# 生成 365 天有效期的证书
openssl req -x509 -newkey rsa:2048 -keyout example.com.key -out example.com.crt -days 365 -nodes -subj "/CN=example.com/O=Test/C=US"

# 生成 30 天有效期的证书
openssl req -x509 -newkey rsa:2048 -keyout test.example.com.key -out test.example.com.pem -days 30 -nodes -subj "/CN=test.example.com/O=Test/C=US"

# 生成 7 天有效期的证书
openssl req -x509 -newkey rsa:2048 -keyout api.example.com.key -out api.example.com.crt -days 7 -nodes -subj "/CN=api.example.com/O=Test/C=US"

# 生成 730 天有效期的证书
openssl req -x509 -newkey rsa:2048 -keyout demo.example.com.key -out demo.example.com.cer -days 730 -nodes -subj "/CN=demo.example.com/O=Test/C=US"

# 生成泛域名证书（365天）
openssl req -x509 -newkey rsa:2048 -keyout wildcard.example.com.key -out wildcard.example.com.crt -days 365 -nodes -subj "/CN=*.example.com/O=Test/C=US"

# 生成泛域名证书（180天）
openssl req -x509 -newkey rsa:2048 -keyout star.api.example.com.key -out star.api.example.com.pem -days 180 -nodes -subj "/CN=*.api.example.com/O=Test/C=US"

# 生成泛域名证书（60天）
openssl req -x509 -newkey rsa:2048 -keyout wildcard.test.key -out wildcard.test.cer -days 60 -nodes -subj "/CN=*.test/O=Test/C=US"

# 生成泛域名证书（90天）
openssl req -x509 -newkey rsa:2048 -keyout star.demo.key -out star.demo.crt -days 90 -nodes -subj "/CN=*.demo/O=Test/C=US"
```

## 注意事项

- 这些是自签名测试证书，仅用于测试目的
- 证书的私钥文件（`.key`）已生成但未包含在监控范围内
- 实际生产环境应使用由 CA 签发的有效证书

