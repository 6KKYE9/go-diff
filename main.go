// go-diff 是逐行文本对比工具。
// 用法：
//   go run . <文件A> <文件B>          对比两个文件
//   go run . -a "行1\n行2" -b "行1\n行3"   直接传文本（换行用 \n）
//   go run . -u -a ".." -b ".."        统一 diff 风格（带 ---/+++ 头）
// 输出以 + 表示只在 B 出现，- 表示只在 A 出现，空格表示共有。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// DiffLine 是 diff 结果的一行：Kind 为 " "(共有)/"-"(仅A)/"+"（仅B）。
type DiffLine struct {
	Kind int // 0=共有, 1=删除(A), 2=新增(B)
	Text string
}

func main() {
	aFile := flag.String("a", "", "文本A（与 -b 配合；或作为第一个位置参数）")
	bFile := flag.String("b", "", "文本B")
	unified := flag.Bool("u", false, "统一 diff 风格（带 ---/+++ 头）")
	flag.Parse()

	var aLines, bLines []string
	if *aFile != "" || *bFile != "" {
		aLines = splitLines(*aFile)
		bLines = splitLines(*bFile)
	} else if len(flag.Args()) >= 2 {
		aLines = readLines(flag.Arg(0))
		bLines = readLines(flag.Arg(1))
	} else {
		fmt.Println("用法: go-diff <文件A> <文件B>   或   go-diff -a \"..\" -b \"..\"")
		os.Exit(1)
	}
	lines := diffLines(aLines, bLines)
	printDiff(lines, *unified)
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

func readLines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开失败: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

// diffLines 用标准的最长公共子序列（LCS）算法逐行对比，返回结构化结果。
// 返回切片顺序即展示顺序：共有行标 Kind=0，仅 A 出现标 Kind=1，仅 B 出现标 Kind=2。
func diffLines(a, b []string) []DiffLine {
	n, m := len(a), len(b)
	// dp[i][j] = LCS(a[i:], b[j:])
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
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
		if a[i] == b[j] {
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
