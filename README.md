# go-caseconv

配置文件 camelCase、代码 snake_case、URL 要 kebab-case，手动一个个改到眼花。

命名风格互转。驼峰、下划线、短横线之间换来换去，零依赖。

## 装

```
go build -o go-caseconv .
```

## 用

```
go-caseconv -to camel user_name          # userName
go-caseconv -to pascal user_name         # UserName
go-caseconv -to snake userName           # user_name
go-caseconv -to kebab UserName           # user-name
go-caseconv -to screaming userName       # USER_NAME

go-caseconv -all HTTPServer              # 五种风格全列出来
cat names.txt | go-caseconv -to kebab    # 管道批量转
```

## 支持的风格

| 名字 | 样子 |
|---|---|
| `camel` | `userName` |
| `pascal` | `UserName` |
| `snake` | `user_name` |
| `kebab` | `user-name` |
| `screaming`（或 `const`） | `USER_NAME` |

## 拆词规则

转换的关键在于先把原名拆成词。这几种情况都能拆对：

- `userName` → user + name
- `HTTPServer` → http + server（连续大写后跟小写，说明新词开始了）
- `parseJSON` → parse + json
- `utf8Decoder` → utf8 + decoder（数字后跟大写也是边界）
- `user__name--id` → user + name + id（连续分隔符不会产生空词）

分隔符认 `_`、`-`、空格、`.`、`/`。
