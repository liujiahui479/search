package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func FindClassInTOMLFiles(appName string) (map[string]struct{}, error) {
	rootDir := fmt.Sprintf("auto_config/%s", appName)
	classMap := make(map[string]struct{})
	re := regexp.MustCompile(`^\s*class\s*=\s*"([^"]+)"\s*$`)
	yamlRe := regexp.MustCompile(`^\s*driver\s*:\s*["']?([^'"\s]+)["']?\s*$`)
	println("开始扫描目录:", rootDir)

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("access path %s: %w", path, err)
		}

		if !d.IsDir() {

			file, err := os.Open(path)
			if err != nil {
				fmt.Printf("无法打开文件: %s\n", path)
				return nil
			}
			defer file.Close()

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				if match := re.FindStringSubmatch(scanner.Text()); len(match) > 1 {
					classMap[match[1]] = struct{}{}
				}
				if match := yamlRe.FindStringSubmatch(scanner.Text()); len(match) > 1 {
					classMap[match[1]] = struct{}{}
				}
			}
		}
		return nil
	})

	return classMap, err
}
