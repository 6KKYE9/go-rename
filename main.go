// go-rename 按正则批量重命名文件。把文件名里匹配 pattern 的部分，
// 用 replacement 替换（支持 $1 $2 这种捕获组）。默认只预览，加 -exec 才真改。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// plan 是一条重命名计划：旧路径和新文件名。
type plan struct {
	oldPath string
	newName string
}

// buildPlan 扫描目录，把每个匹配正则的文件算出新名字。
// 用替换表达式里的 $1 等捕获组，匹配不到的文件保持原名（等价于不动）。
func buildPlan(dir string, re *regexp.Regexp, replacement string) ([]plan, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var plans []plan
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !re.MatchString(name) {
			continue
		}
		newName := re.ReplaceAllString(name, replacement)
		if newName == name {
			continue
		}
		plans = append(plans, plan{oldPath: filepath.Join(dir, name), newName: newName})
	}
	return plans, nil
}

func main() {
	pattern := flag.String("p", "", "匹配文件名的正则表达式")
	replacement := flag.String("r", "", "替换成的样子，支持 $1 $2 捕获组")
	dir := flag.String("d", ".", "要扫描的目录，默认当前目录")
	dry := flag.Bool("dry", true, "只预览不真改；设 -dry=false 才执行")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: go-rename -p 正则 -r 替换 [-d 目录] [-dry=false]")
		fmt.Fprintln(os.Stderr, "  例: go-rename -p '^(.*)\\.jpeg$' -r '$1.jpg'")
	}
	flag.Parse()

	if *pattern == "" || *replacement == "" {
		flag.Usage()
		os.Exit(2)
	}
	re, err := regexp.Compile(*pattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, "正则编译失败:", err)
		os.Exit(1)
	}

	plans, err := buildPlan(*dir, re, *replacement)
	if err != nil {
		fmt.Fprintln(os.Stderr, "扫描失败:", err)
		os.Exit(1)
	}
	if len(plans) == 0 {
		fmt.Println("没有文件需要重命名")
		return
	}

	for _, p := range plans {
		oldName := filepath.Base(p.oldPath)
		if *dry {
			fmt.Printf("[预览] %s -> %s\n", oldName, p.newName)
		} else {
			newPath := filepath.Join(filepath.Dir(p.oldPath), p.newName)
			if err := os.Rename(p.oldPath, newPath); err != nil {
				fmt.Fprintf(os.Stderr, "改名失败 %s: %v\n", oldName, err)
				os.Exit(1)
			}
			fmt.Printf("[已改] %s -> %s\n", oldName, p.newName)
		}
	}
	if *dry {
		fmt.Printf("\n共 %d 个文件待改名，确认无误后加 -dry=false 执行\n", len(plans))
	}
}
