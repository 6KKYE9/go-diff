# go-diff

零依赖的逐行文本对比工具。

## 功能

- 对比两个文件，或直接在命令行传入两段文本
- 输出：`-` 只在 A 出现，`+` 只在 B 出现，空格表示共有

## 用法

```bash
# 对比两个文件
go run . a.txt b.txt

# 直接传文本（换行用 \n 表示）
go run . -a "line1\nline2" -b "line1\nline3"
```

## 示例

```
$ go run . -a "a\nb\nc" -b "a\nx\nc"
  a
- b
+ x
  c
```
