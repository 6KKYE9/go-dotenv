# go-dotenv

开发、测试、线上各有一份 .env，哪两个键对不上，靠肉眼比到眼花。

处理多个 `.env` 文件：比对差异，或者合并成一个。

零依赖，只用 Go 标准库。

## 用法

```
# 对比两个 .env，列出仅在 a、仅在 b、值不同的键
go-dotenv diff .env .env.sample

# 合并多个文件（默认只补缺失，不覆盖已有键）
go-dotenv merge .env.base .env.local -o .env.merged

# 后面的文件覆盖前面的
go-dotenv merge .env.base .env.local -overwrite
```

选项：
- `-o <文件>`：合并结果写到文件，不写则打印到标准输出
- `-overwrite`：合并时让后面的文件覆盖前面的同名键

## 说明

- 解析支持 `#` 注释、空行、`export` 前缀和引号包裹的值
- 合并默认是"只补缺失"语义，适合拿 `.env.sample` 当模板给 `.env` 填空，不会动你已设好的值
- 输出按 key 排序，方便 diff
