// go-dotenv 处理多个 .env 文件：可以比对差异，也可以合并。
// 合并默认"只补缺失"（不覆盖已有键），加 -overwrite 才让后面的文件覆盖前面的。
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// parseEnv 把 .env 文本解析成键值对。支持 # 注释、空行、
// 引号包裹的值（引号内不按分隔符拆），以及 export 前缀。
func parseEnv(text string) map[string]string {
	// Windows 编辑器常给文件加 UTF-8 BOM，去掉免得首行键名被污染成 ï»¿KEY
	text = strings.TrimPrefix(text, "\xef\xbb\xbf")
	out := map[string]string{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		line = strings.TrimSpace(line)
		i := strings.Index(line, "=")
		if i <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		val = strings.Trim(val, `"'`)
		out[key] = val
	}
	return out
}

// render 把键值对还原成 .env 文本，按键排序保证输出稳定。
func render(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, m[k])
	}
	return b.String()
}

// diff 找出两个文件的差异：只在 a、只在 b、两边都有的键但值不同。
func diff(a, b map[string]string) (onlyA, onlyB, changed []string) {
	for k, va := range a {
		if vb, ok := b[k]; !ok {
			onlyA = append(onlyA, k)
		} else if vb != va {
			changed = append(changed, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			onlyB = append(onlyB, k)
		}
	}
	sort.Strings(onlyA)
	sort.Strings(onlyB)
	sort.Strings(changed)
	return
}

// merge 把多个文件按顺序合并。overwrite 为 false 时只补缺失，
// 为 true 时后者覆盖前者。
func merge(files []string, overwrite bool) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for k, v := range parseEnv(string(data)) {
			if _, exists := out[k]; exists && !overwrite {
				continue
			}
			out[k] = v
		}
	}
	return out, nil
}

func usage() {
	fmt.Fprintln(os.Stderr, `用法: go-dotenv <子命令> [文件...]

子命令:
  diff <a> <b>        对比两个 .env，列出仅在 a、仅在 b、值不同的键
  merge <f1> <f2>...  合并多个 .env，-overwrite 让后面的覆盖前面的
  -o <文件>           合并结果写到文件，不写则打印`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	args := os.Args[2:]

	// 简单解析 -o 和 -overwrite 两个全局选项
	var outFile string
	var overwrite bool
	var files []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-o":
			i++
			if i < len(args) {
				outFile = args[i]
			}
		case "-overwrite":
			overwrite = true
		default:
			files = append(files, args[i])
		}
	}

	switch sub {
	case "diff":
		if len(files) != 2 {
			fmt.Fprintln(os.Stderr, "diff 需要两个文件")
			os.Exit(2)
		}
		a, err := os.ReadFile(files[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取失败:", err)
			os.Exit(1)
		}
		b, err := os.ReadFile(files[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取失败:", err)
			os.Exit(1)
		}
		ma, mb := parseEnv(string(a)), parseEnv(string(b))
		onlyA, onlyB, changed := diff(ma, mb)
		if len(onlyA)+len(onlyB)+len(changed) == 0 {
			fmt.Println("两个文件完全一致")
			return
		}
		for _, k := range onlyA {
			fmt.Printf("- %s=%s\n", k, ma[k])
		}
		for _, k := range onlyB {
			fmt.Printf("+ %s=%s\n", k, mb[k])
		}
		for _, k := range changed {
			fmt.Printf("~ %s: %s -> %s\n", k, ma[k], mb[k])
		}
	case "merge":
		if len(files) < 2 {
			fmt.Fprintln(os.Stderr, "merge 至少需要两个文件")
			os.Exit(2)
		}
		m, err := merge(files, overwrite)
		if err != nil {
			fmt.Fprintln(os.Stderr, "合并失败:", err)
			os.Exit(1)
		}
		doc := render(m)
		if outFile != "" {
			if err := os.WriteFile(outFile, []byte(doc), 0644); err != nil {
				fmt.Fprintln(os.Stderr, "写入失败:", err)
				os.Exit(1)
			}
			fmt.Printf("已合并 %d 个键到 %s\n", len(m), outFile)
		} else {
			fmt.Print(doc)
		}
	default:
		usage()
		os.Exit(2)
	}
}
