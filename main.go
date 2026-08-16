// go-diff 是逐行文本对比工具。
// 用法：
//   go run . <文件A> <文件B>                对比两个文件
//   go run . -a "行1\n行2" -b "行1\n行3"    直接传文本（换行用 \n）
//   go run . -u -a ".." -b ".."             统一 diff 风格（带 ---/+++ 头）
//   go run . -i <文件A> <文件B>             忽略大小写
//   go run . -w <文件A> <文件B>             忽略行尾空白
// 输出以 + 表示只在 B 出现，- 表示只在 A 出现，空格表示共有。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// DiffLine 是 diff 结果的一行：Kind 为 0=共有 / 1=删除(A) / 2=新增(B)。
type DiffLine struct {
	Kind int
	Text string
}

func main() {
	aText := flag.String("a", "", "文本A（与 -b 配合；或作为第一个位置参数）")
	bText := flag.String("b", "", "文本B")
	unified := flag.Bool("u", false, "统一 diff 风格（带 ---/+++ 头）")
	ignoreCase := flag.Bool("i", false, "忽略大小写")
	ignoreWS := flag.Bool("w", false, "忽略行尾空白")
	flag.Parse()

	var eq func(string, string) bool
	switch {
	case *ignoreCase && *ignoreWS:
		eq = func(x, y string) bool { return norm(x) == norm(y) }
	case *ignoreCase:
		eq = func(x, y string) bool { return strings.EqualFold(x, y) }
	case *ignoreWS:
		eq = func(x, y string) bool { return strings.TrimRight(x, " \t") == strings.TrimRight(y, " \t") }
	default:
		eq = func(x, y string) bool { return x == y }
	}

	var aLines, bLines []string
	if *aText != "" || *bText != "" {
		aLines = splitLines(*aText)
		bLines = splitLines(*bText)
	} else if len(flag.Args()) >= 2 {
		aLines = readLines(flag.Arg(0))
		bLines = readLines(flag.Arg(1))
	} else {
		fmt.Println("用法: go-diff <文件A> <文件B>   或   go-diff -a \"..\" -b \"..\"")
		os.Exit(1)
	}
	lines := diffLines(aLines, bLines, eq)
	printDiff(lines, *unified)
}

// norm 用于同时忽略大小写与行首尾空白的比较。
// 前后空白都剥掉，否则 "  Hello  " 和 "hello" 会被判成不同。
func norm(s string) string {
	return strings.ToLower(strings.Trim(s, " \t"))
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// readLines 读整个文件并按行切分；用 ReadFile 而非 Scanner，避免超长行被 64KB 限制截断。
func readLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开失败: %v\n", err)
		os.Exit(1)
	}
	s := string(data)
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// diffLines 用标准的最长公共子序列（LCS）算法逐行对比，返回结构化结果。
// eq 决定两行是否视为相同（用于忽略大小写/空白）。
func diffLines(a, b []string, eq func(string, string) bool) []DiffLine {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if eq(a[i], b[j]) {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < n && j < m {
		if eq(a[i], b[j]) {
			out = append(out, DiffLine{0, a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			out = append(out, DiffLine{1, a[i]})
			i++
		} else {
			out = append(out, DiffLine{2, b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, DiffLine{1, a[i]})
	}
	for ; j < m; j++ {
		out = append(out, DiffLine{2, b[j]})
	}
	return out
}

// printDiff 把结构化结果打印出来；unified=true 时输出带 ---/+++ 头的统一风格。
func printDiff(lines []DiffLine, unified bool) {
	if unified {
		fmt.Println("--- a")
		fmt.Println("+++ b")
	}
	for _, l := range lines {
		switch l.Kind {
		case 0:
			fmt.Printf("  %s\n", l.Text)
		case 1:
			fmt.Printf("- %s\n", l.Text)
		case 2:
			fmt.Printf("+ %s\n", l.Text)
		}
	}
}
