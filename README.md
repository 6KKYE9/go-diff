# go-diff

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

逐行对比两段文本，输出哪些行只在 A、哪些只在 B。

```bash
# 对比两个文件
go run . a.txt b.txt

# 直接传文本（换行用 \n 表示）
go run . -a "line1\nline2" -b "line1\nline3"

# 统一 diff 风格（带 ---/+++ 头，更接近系统 diff 工具）
go run . -u -a "a\nb" -b "a\nx"

# 忽略大小写 / 忽略行尾空白
go run . -i a.txt b.txt
go run . -w a.txt b.txt
```

输出里 `-` 是只在 A 出现的行，`+` 是只在 B 出现的行，空格开头的是两边都有。

```
$ go run . -a "a\nb\nc" -b "a\nx\nc"
  a
- b
+ x
  c
```

算法用标准的最长公共子序列（LCS），因此行被移动（而非整段替换）时，会准确识别为「删除旧位置 + 新增新位置」，输出更可读。

`-i` 忽略大小写、`-w` 忽略行尾空白，比对前先归一化再算差异；两者可叠加。读文件用 `os.ReadFile` 整体读取，超长行不会被截断。
