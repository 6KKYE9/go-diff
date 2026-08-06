// go-diff 是一个零依赖的逐行文本对比工具。
// 用法：
//   go run . <文件A> <文件B>          对比两个文件
//   go run . -a "行1\n行2" -b "行1\n行3"   直接传文本（换行用 \n）
// 输出以 + 表示只在 B 出现，- 表示只在 A 出现，空格表示共有。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	aFile := flag.String("a", "", "文本A（与 -b 配合；或作为第一个位置参数）")
	bFile := flag.String("b", "", "文本B")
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
	diff(aLines, bLines)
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

// diff 用标准的最长公共子序列（LCS）算法逐行对比。
func diff(a, b []string) {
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
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			fmt.Printf("  %s\n", a[i])
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			fmt.Printf("- %s\n", a[i])
			i++
		} else {
			fmt.Printf("+ %s\n", b[j])
			j++
		}
	}
	for ; i < n; i++ {
		fmt.Printf("- %s\n", a[i])
	}
	for ; j < m; j++ {
		fmt.Printf("+ %s\n", b[j])
	}
}
