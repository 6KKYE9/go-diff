package main

import (
	"strings"
	"testing"
)

// render 把 DiffLine 切片渲染成 "  x / - x / + x" 形式，便于断言。
func render(lines []DiffLine) string {
	var sb strings.Builder
	for _, l := range lines {
		switch l.Kind {
		case 0:
			sb.WriteString("  ")
		case 1:
			sb.WriteString("- ")
		case 2:
			sb.WriteString("+ ")
		}
		sb.WriteString(l.Text)
		sb.WriteString("\n")
	}
	return sb.String()
}

// kinds 返回每行 Kind 的序列，验证"共有/删/增"结构。
func kinds(lines []DiffLine) []int {
	out := make([]int, len(lines))
	for i, l := range lines {
		out[i] = l.Kind
	}
	return out
}

func TestDiffIdentical(t *testing.T) {
	a := []string{"a", "b", "c"}
	got := diffLines(a, a)
	if len(got) != 3 {
		t.Fatalf("相同输入应全为共有行, got %d 行", len(got))
	}
	for _, l := range got {
		if l.Kind != 0 {
			t.Fatalf("相同输入不应有增减: %+v", got)
		}
	}
}

func TestDiffOneChangedLine(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := []string{"a", "x", "c"}
	got := diffLines(a, b)
	want := "  a\n- b\n+ x\n  c\n"
	if render(got) != want {
		t.Fatalf("diff 输出异常:\n%s\nwant:\n%s", render(got), want)
	}
}

func TestDiffAppendEnd(t *testing.T) {
	a := []string{"a", "b"}
	b := []string{"a", "b", "c"}
	got := diffLines(a, b)
	want := "  a\n  b\n+ c\n"
	if render(got) != want {
		t.Fatalf("末尾追加异常:\n%s", render(got))
	}
}

func TestDiffPrependStart(t *testing.T) {
	a := []string{"b", "c"}
	b := []string{"a", "b", "c"}
	got := diffLines(a, b)
	want := "+ a\n  b\n  c\n"
	if render(got) != want {
		t.Fatalf("开头插入异常:\n%s", render(got))
	}
}

func TestDiffFullyReplaced(t *testing.T) {
	a := []string{"x", "y", "z"}
	b := []string{"1", "2", "3"}
	got := diffLines(a, b)
	ks := kinds(got)
	// 应 3 删 3 增（无共有）
	if len(ks) != 6 {
		t.Fatalf("全替换应 6 行, got %d", len(ks))
	}
	for _, k := range ks {
		if k == 0 {
			t.Fatalf("全替换不应有共有行: %+v", got)
		}
	}
}

func TestDiffSubsequenceReorder(t *testing.T) {
	// 把中间一行挪到末尾，应识别为删+增而非整段替换。
	a := []string{"a", "b", "c", "d"}
	b := []string{"a", "c", "d", "b"}
	got := diffLines(a, b)
	// 期望只有 b 被"移动"：删 b(位置2) + 增 b(末尾)
	deletedB, addedB := 0, 0
	for _, l := range got {
		if l.Text == "b" {
			if l.Kind == 1 {
				deletedB++
			} else if l.Kind == 2 {
				addedB++
			}
		}
	}
	if deletedB != 1 || addedB != 1 {
		t.Fatalf("乱序应识别为 b 移动, got:\n%s", render(got))
	}
}

func TestDiffEmptyA(t *testing.T) {
	got := diffLines(nil, []string{"x", "y"})
	want := "+ x\n+ y\n"
	if render(got) != want {
		t.Fatalf("A 为空应全为新增:\n%s", render(got))
	}
}

func TestDiffEmptyBoth(t *testing.T) {
	got := diffLines(nil, nil)
	if len(got) != 0 {
		t.Fatalf("双空应无输出, got %d 行", len(got))
	}
}

func TestSplitLines(t *testing.T) {
	got := splitLines("a\\nb\\nc")
	want := []string{"a", "b", "c"}
	if len(got) != 3 {
		t.Fatalf("splitLines 应拆 3 行, got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitLines[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}
