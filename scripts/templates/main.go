// Run from the Simple root: go run ./scripts/templates bbs > bbs.zip
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "admin" && os.Args[1] != "bbs" {
		log.Fatal("用法: go run ./scripts/templates admin|bbs")
	}
	if err := pack(os.Args[1], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func pack(template string, out io.Writer) error {
	paths := []string{
		".agents", ".air.toml", ".dockerignore", ".env.example", ".gitattributes", ".gitignore", "AGENTS.md", "LICENSE",
		"Dockerfile", "compose.yaml", "deploy/laravel-app.service", "go.mod", "go.sum", "main.go", "package.json", "package-lock.json", "pnpm-lock.yaml",
		"admin/src/main.ts", "admin/src/reverb.ts", "admin/tsconfig.json", "admin/vite.config.ts",
		"public/.gitkeep", "resources/resources.go", "resources/views/app.html",
		"storage/app/private/.gitignore", "storage/app/public/.gitignore", "storage/framework/sessions/.gitignore", "storage/logs/.gitignore",
	}
	if template == "bbs" {
		paths = append(paths, "actions", "admin/src/views", "bootstrap", "commands", "database", "events", "handlers",
			"jobs", "lang", "listeners", "mini", "mobile", "models", "notifications", "resources/js", "resources/views/forum.html",
			"routes", "services", "tests", "public/favicon.ico", "public/pwa", "public/sw.js")
	} else {
		paths = append(paths, "database/schema/schema.go", "tests/tests.go", "scripts/templates/admin")
	}

	// 本地联调也包含尚未提交的源码，沿用各目录的 Git 忽略规则。
	args := append([]string{"ls-files", "-zco", "--exclude-standard", "--"}, paths...)
	cmd := exec.Command("git", args...)
	cmd.Stderr = os.Stderr
	files, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("读取 Simple 文件清单: %w", err)
	}
	archive := zip.NewWriter(out)
	for file := range strings.SplitSeq(strings.TrimSuffix(string(files), "\x00"), "\x00") {
		info, err := os.Lstat(file)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("模板只支持普通文件: %s", file)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		name := file
		if stub, ok := strings.CutPrefix(file, "scripts/templates/admin/"); ok {
			name = strings.TrimSuffix(stub, ".stub")
		}
		if file == "package.json" {
			var pkg map[string]any
			if err := json.Unmarshal(data, &pkg); err != nil {
				return err
			}
			scripts, _ := pkg["scripts"].(map[string]any)
			delete(scripts, "docs:sync")
			if template == "admin" {
				for _, key := range []string{"wechat:dev", "wechat:build", "wechat:check", "mobile:dev", "mobile:build", "ios", "android", "build:ios", "build:android", "build:apk", "build:ipa"} {
					delete(scripts, key)
				}
			}
			data, err = json.MarshalIndent(pkg, "", "  ")
			if err != nil {
				return err
			}
			data = append(data, '\n')
		}
		if template == "admin" {
			switch file {
			case "admin/src/main.ts":
				data = bytes.ReplaceAll(data, []byte("import { community } from './views/bbs/locale'\n"), nil)
				data = bytes.ReplaceAll(data, []byte("  messages: { en: community },\n"), nil)
			case "admin/vite.config.ts":
				data = bytes.ReplaceAll(data, []byte(", 'resources/js/main.ts', 'resources/js/style.css'"), nil)
			case ".env.example":
				data = bytes.ReplaceAll(data, []byte("DEMO_USER_PASSWORD=\n"), nil)
				data = bytes.ReplaceAll(data, []byte("\n# 社区 App 下载与推送\nBBS_IOS_URL=\nBBS_ANDROID_URL=\nGORUSH_URL=\nGORUSH_TOKEN=\n"), nil)
			}
		}
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(info.Mode())
		entry, err := archive.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := entry.Write(data); err != nil {
			return err
		}
	}
	return archive.Close()
}
