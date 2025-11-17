// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	sslDir = getEnv("SSL_DIR", "./ssl")
	port   = getEnv("PORT", ":8080")
)

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

var (
	// certExpiryDays 证书距离过期的天数 (-999表示检测失败)
	certExpiryDays = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cert_expiry_days",
			Help: "SSL certificate expiry days remaining (-999 indicates check failure)",
		},
		[]string{"domain"},
	)

	// certExpiryTimestamp 证书过期时间戳 (0表示检测失败)
	certExpiryTimestamp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cert_expiry_timestamp",
			Help: "SSL certificate expiry timestamp in Unix seconds (0 indicates check failure)",
		},
		[]string{"domain"},
	)

	// certCheckTimestamp 证书最后检查时间戳
	certCheckTimestamp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cert_check_timestamp",
			Help: "SSL certificate last check timestamp in Unix seconds",
		},
		[]string{"domain"},
	)

	// certCheckStatus 证书检查状态 (1=成功, 0=失败)
	certCheckStatus = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cert_check_status",
			Help: "SSL certificate check status (1=success, 0=failure)",
		},
		[]string{"domain"},
	)
)

func init() {
	prometheus.MustRegister(certExpiryDays)
	prometheus.MustRegister(certExpiryTimestamp)
	prometheus.MustRegister(certCheckTimestamp)
	prometheus.MustRegister(certCheckStatus)
}

// CertificateInfo 证书信息
type CertificateInfo struct {
	Domain          string
	ExpiryDays      float64
	ExpiryTimestamp float64
	CheckTimestamp  float64
	CheckStatus     float64
}

// parseCertificateFile 解析证书文件
func parseCertificateFile(filePath string) (*x509.Certificate, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 尝试解析 PEM 格式
	block, _ := pem.Decode(data)
	if block != nil {
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse PEM certificate: %w", err)
		}
		return cert, nil
	}

	// 尝试解析 DER 格式
	cert, err := x509.ParseCertificate(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate (tried PEM and DER): %w", err)
	}

	return cert, nil
}

// extractDomainFromCertificate 从证书中提取域名
func extractDomainFromCertificate(cert *x509.Certificate) string {
	// 优先使用 SAN (Subject Alternative Name) 中的 DNS 名称
	if len(cert.DNSNames) > 0 {
		// 返回第一个 DNS 名称（通常是主域名）
		return cert.DNSNames[0]
	}

	// 如果没有 SAN，使用 CN (Common Name)
	if cert.Subject.CommonName != "" {
		return cert.Subject.CommonName
	}

	// 如果都没有，返回空字符串（会在调用处使用文件名作为后备）
	return ""
}

// checkCertificate 检查证书并返回信息
func checkCertificate(filePath string) CertificateInfo {
	now := time.Now()
	checkTimestamp := float64(now.Unix())

	// 默认使用文件名作为后备域名
	fallbackDomain := extractDomainFromFilename(filePath)

	info := CertificateInfo{
		Domain:          fallbackDomain,
		ExpiryDays:      -999,
		ExpiryTimestamp: 0,
		CheckTimestamp:  checkTimestamp,
		CheckStatus:     0,
	}

	cert, err := parseCertificateFile(filePath)
	if err != nil {
		log.Printf("Error checking certificate %s: %v", filePath, err)
		return info
	}

	// 从证书中提取域名（优先使用证书中的信息）
	domain := extractDomainFromCertificate(cert)
	if domain == "" {
		domain = fallbackDomain
	}

	expiryTime := cert.NotAfter
	expiryTimestamp := float64(expiryTime.Unix())
	daysUntilExpiry := expiryTime.Sub(now).Hours() / 24
	// 天数取整数，向下取整（更安全，因为剩余时间更准确）
	daysUntilExpiry = math.Floor(daysUntilExpiry)

	info.Domain = domain
	info.ExpiryDays = daysUntilExpiry
	info.ExpiryTimestamp = expiryTimestamp
	info.CheckStatus = 1

	return info
}

// extractDomainFromFilename 从文件名提取域名（作为后备方案）
func extractDomainFromFilename(filePath string) string {
	baseName := filepath.Base(filePath)
	// 移除常见扩展名
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = strings.TrimSuffix(baseName, ext)
	}
	// 如果文件名包含点，可能是域名，否则使用文件名
	if strings.Contains(baseName, ".") {
		return baseName
	}
	return baseName
}

// scanSSLDirectory 扫描 SSL 目录并检查所有证书文件
func scanSSLDirectory() {
	// 支持的证书文件扩展名
	certExtensions := map[string]bool{
		".crt":  true,
		".pem":  true,
		".cer":  true,
		".cert": true,
	}

	err := filepath.WalkDir(sslDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("Error accessing path %s: %v", path, err)
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !certExtensions[ext] {
			return nil
		}

		info := checkCertificate(path)

		// 更新 Prometheus 指标
		certExpiryDays.WithLabelValues(info.Domain).Set(info.ExpiryDays)
		certExpiryTimestamp.WithLabelValues(info.Domain).Set(info.ExpiryTimestamp)
		certCheckTimestamp.WithLabelValues(info.Domain).Set(info.CheckTimestamp)
		certCheckStatus.WithLabelValues(info.Domain).Set(info.CheckStatus)

		log.Printf("Checked certificate: domain=%s, expiry_days=%.0f, status=%v",
			info.Domain, info.ExpiryDays, info.CheckStatus == 1)

		return nil
	})

	if err != nil {
		log.Printf("Error walking SSL directory: %v", err)
	}
}

// scheduleDailyCheck 安排每天凌晨3点执行证书检查
func scheduleDailyCheck() {
	// 计算到下一个凌晨3点的时间
	now := time.Now()
	nextCheck := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, now.Location())

	// 如果今天已经过了3点，则安排到明天3点
	if now.After(nextCheck) || now.Equal(nextCheck) {
		nextCheck = nextCheck.Add(24 * time.Hour)
	}

	duration := nextCheck.Sub(now)
	log.Printf("Next certificate check scheduled at: %s (in %v)", nextCheck.Format("2006-01-02 15:04:05"), duration)

	// 使用 time.AfterFunc 在指定时间后执行
	time.AfterFunc(duration, func() {
		scanSSLDirectory()

		// 之后每24小时执行一次
		ticker := time.NewTicker(24 * time.Hour)
		go func() {
			for range ticker.C {
				scanSSLDirectory()
			}
		}()
	})
}

func main() {
	// 检查 SSL 目录是否存在
	if _, err := os.Stat(sslDir); os.IsNotExist(err) {
		log.Fatalf("SSL directory %s does not exist", sslDir)
	}

	// 立即执行一次扫描
	log.Println("Performing initial certificate check...")
	scanSSLDirectory()

	// 启动定时任务，每天凌晨3点扫描一次
	scheduleDailyCheck()

	// 设置 Prometheus metrics 端点
	http.Handle("/metrics", promhttp.Handler())

	// 健康检查端点
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("Starting SSL certificate exporter on %s", port)
	log.Printf("SSL directory: %s", sslDir)
	log.Printf("Metrics endpoint: http://localhost%s/metrics", port)
	log.Printf("Certificate check schedule: daily at 03:00 AM")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
