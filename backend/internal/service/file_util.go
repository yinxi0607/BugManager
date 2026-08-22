package service

import (
	"os"
)

// mkdirAll 创建目录
func mkdirAll(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

// writeFile 写入文件(0600 防止其他用户读取)
func writeFile(path string, content []byte) error {
	return os.WriteFile(path, content, 0o600)
}

// readFile 读取文件
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
