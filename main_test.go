package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestBuildPlanJpegToJpg(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.jpeg", "b.jpeg", "c.png", "d.JPEG"} {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0644)
	}
	re := regexp.MustCompile(`^(.*)\.jpeg$`)
	plans, err := buildPlan(dir, re, "$1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	// a.jpeg、b.jpeg 应被改；c.png 不匹配；d.JPEG 大写不匹配
	if len(plans) != 2 {
		t.Fatalf("应计划 2 个改名，实际 %d: %+v", len(plans), plans)
	}
}

func TestBuildPlanCapturesPrefix(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"img_001.png", "img_002.png", "note.txt"} {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0644)
	}
	re := regexp.MustCompile(`^img_(\d+)\.(png)$`)
	plans, err := buildPlan(dir, re, "photo_$1.$2")
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("应计划 2 个，实际 %d", len(plans))
	}
	if plans[0].newName != "photo_001.png" {
		t.Errorf("新名应为 photo_001.png，实际 %q", plans[0].newName)
	}
}

func TestRenameActuallyMoves(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "a.jpeg")
	os.WriteFile(old, []byte("data"), 0644)
	re := regexp.MustCompile(`^(.*)\.jpeg$`)
	plans, _ := buildPlan(dir, re, "$1.jpg")
	if len(plans) != 1 {
		t.Fatalf("应计划 1 个，实际 %d", len(plans))
	}
	newPath := filepath.Join(dir, plans[0].newName)
	if err := os.Rename(plans[0].oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.jpg")); err != nil {
		t.Errorf("新文件 a.jpg 应存在: %v", err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("旧文件 a.jpeg 应已不存在")
	}
}
