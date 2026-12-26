package adb

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DownloadPlatformTools downloads the official platform-tools archive from
// Google and extracts it below destRoot. It returns the adb path.
func DownloadPlatformTools(ctx context.Context, destRoot string, progress func(downloaded, total int64)) (string, error) {
	if err := os.MkdirAll(destRoot, 0o755); err != nil {
		return "", err
	}
	url := PlatformToolsURL()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载 adb 失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载 adb 失败：HTTP %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(destRoot, "platform-tools-*.zip")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	var reader io.Reader = resp.Body
	if progress != nil {
		reader = &progressReader{r: resp.Body, total: resp.ContentLength, fn: progress}
	}
	if _, err := io.Copy(tmp, reader); err != nil {
		tmp.Close()
		return "", fmt.Errorf("下载 adb 失败：%w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	zr, err := zip.OpenReader(tmpPath)
	if err != nil {
		return "", fmt.Errorf("解压 adb 失败：%w", err)
	}
	defer zr.Close()
	root, err := filepath.Abs(destRoot)
	if err != nil {
		return "", err
	}
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !strings.HasPrefix(f.Name, "platform-tools/") {
			continue
		}
		target := filepath.Join(root, name)
		rel, err := filepath.Rel(root, target)
		if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return "", fmt.Errorf("非法的压缩包路径：%s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(target, binaryName()) || strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if err := extractFile(f, target, mode); err != nil {
			return "", err
		}
	}
	adbPath := filepath.Join(root, "platform-tools", binaryName())
	if _, err := os.Stat(adbPath); err != nil {
		return "", fmt.Errorf("解压后未找到 adb：%w", err)
	}
	return adbPath, nil
}

func extractFile(f *zip.File, target string, mode os.FileMode) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, rc); err != nil {
		return err
	}
	return nil
}

type progressReader struct {
	r     io.Reader
	read  int64
	total int64
	fn    func(int64, int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.read += int64(n)
	if p.fn != nil {
		p.fn(p.read, p.total)
	}
	return n, err
}
