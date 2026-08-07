package main

import (
	"os"
	"reflect"
	"testing"
)

func TestParseEnv(t *testing.T) {
	text := `# 注释
export FOO=bar
BAZ="带空格的值"
QUX='单引号'
EMPTY=
`
	m := parseEnv(text)
	if m["FOO"] != "bar" {
		t.Errorf("FOO 应为 bar，实际 %q", m["FOO"])
	}
	if m["BAZ"] != "带空格的值" {
		t.Errorf("BAZ 引号应被去掉，实际 %q", m["BAZ"])
	}
	if m["QUX"] != "单引号" {
		t.Errorf("QUX 单引号应被去掉，实际 %q", m["QUX"])
	}
	if m["EMPTY"] != "" {
		t.Errorf("EMPTY 应为空，实际 %q", m["EMPTY"])
	}
	if _, ok := m["# 注释"]; ok {
		t.Errorf("注释行不应被解析成键")
	}
}

func TestDiff(t *testing.T) {
	a := parseEnv("X=1\nY=2\nZ=old")
	b := parseEnv("X=1\nY=99\nW=new")
	onlyA, onlyB, changed := diff(a, b)
	if !reflect.DeepEqual(onlyA, []string{"Z"}) {
		t.Errorf("onlyA 应为 [Z]，实际 %v", onlyA)
	}
	if !reflect.DeepEqual(onlyB, []string{"W"}) {
		t.Errorf("onlyB 应为 [W]，实际 %v", onlyB)
	}
	if !reflect.DeepEqual(changed, []string{"Y"}) {
		t.Errorf("changed 应为 [Y]，实际 %v", changed)
	}
}

func TestMergeNoOverwrite(t *testing.T) {
	// 只补缺失：base 里已有的 A 不被 later 覆盖
	files := []string{"_a.env", "_b.env"}
	os.WriteFile(files[0], []byte("A=base\nB=base\n"), 0644)
	os.WriteFile(files[1], []byte("A=later\nC=later\n"), 0644)
	defer os.Remove(files[0])
	defer os.Remove(files[1])

	m, err := merge(files, false)
	if err != nil {
		t.Fatalf("merge 失败: %v", err)
	}
	if m["A"] != "base" {
		t.Errorf("不覆盖模式下 A 应为 base，实际 %q", m["A"])
	}
	if m["B"] != "base" || m["C"] != "later" {
		t.Errorf("B/C 合并结果不对: %v", m)
	}
}

func TestMergeOverwrite(t *testing.T) {
	files := []string{"_a.env", "_b.env"}
	os.WriteFile(files[0], []byte("A=base\n"), 0644)
	os.WriteFile(files[1], []byte("A=later\n"), 0644)
	defer os.Remove(files[0])
	defer os.Remove(files[1])

	m, err := merge(files, true)
	if err != nil {
		t.Fatalf("merge 失败: %v", err)
	}
	if m["A"] != "later" {
		t.Errorf("覆盖模式下 A 应为 later，实际 %q", m["A"])
	}
}

func TestRenderSorted(t *testing.T) {
	m := map[string]string{"B": "2", "A": "1"}
	out := render(m)
	want := "A=1\nB=2\n"
	if out != want {
		t.Errorf("render 应排序，实际:\n%q", out)
	}
}

func TestParseEnvStripBOM(t *testing.T) {
	// 带 UTF-8 BOM 的 .env，首行键名不能被污染成 ï»¿A
	text := "\xef\xbb\xbfA=1\nB=2\n"
	m := parseEnv(text)
	if m["A"] != "1" {
		t.Errorf("带 BOM 时 A 应可取，实际 %v", m)
	}
	if _, ok := m["\xef\xbb\xbfA"]; ok {
		t.Errorf("不应出现带 BOM 前缀的键")
	}
}
