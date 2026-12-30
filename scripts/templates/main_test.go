package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"testing"
)

func TestTemplates(t *testing.T) {
	t.Chdir("../..")
	for _, template := range []string{"admin", "bbs"} {
		t.Run(template, func(t *testing.T) {
			var buf bytes.Buffer
			if err := pack(template, &buf); err != nil {
				t.Fatal(err)
			}
			files, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range []string{
				".env.example", ".agents/skills/admin-crud/SKILL.md", "deploy/laravel-app.service",
				"go.mod", "package-lock.json", "pnpm-lock.yaml", "bootstrap/app.go", "database/migrations/migrations.go",
				"routes/admin.go", "routes/web.go",
			} {
				if _, err := fs.Stat(files, file); err != nil {
					t.Error(err)
				}
			}
			for _, file := range []string{
				".git", ".env", "deploy/tealisle.service", "docs", "scripts",
				"mini/node_modules", "mini/dist", "mini/.env", "mini/.env.local", "mini/.env.development", "mini/project.private.config.json",
				"mobile/.env", "mobile/.env.local", "mobile/build", "mobile/dist", "mobile/node_modules", "mobile/android/keystore.properties",
			} {
				if _, err := fs.Stat(files, file); err == nil {
					t.Errorf("unexpected template file %s", file)
				}
			}
			bbs := template == "bbs"
			for _, file := range []string{
				"mini/package.json", "mini/.env.example", "mini/src/app.ts", "resources/js/api/community.ts",
				"routes/api.go", "resources/views/forum.html", "public/sw.js", "mobile/.env.example",
				"mobile/android/gradlew", "mobile/android/keystore.properties.example", "mobile/build.mjs",
			} {
				if _, err := fs.Stat(files, file); (err == nil) != bbs {
					t.Errorf("unexpected selection for %s", file)
				}
			}
			for file, markers := range map[string][]string{
				"admin/src/main.ts":    {"community"},
				"admin/vite.config.ts": {"resources/js/main.ts"},
				"package.json":         {"wechat:build", "mobile:dev", "build:apk", "build:ipa"},
				".env.example":         {"GORUSH_URL"},
			} {
				data, err := fs.ReadFile(files, file)
				if err != nil || bytes.Contains(data, []byte("docs:sync")) {
					t.Errorf("invalid template content in %s (%v)", file, err)
				}
				for _, marker := range markers {
					if bytes.Contains(data, []byte(marker)) != bbs {
						t.Errorf("%s in %s: expected present=%t", marker, file, bbs)
					}
				}
			}
		})
	}
}
