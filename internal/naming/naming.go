package naming

import (
	"strings"
	"unicode"
)

// Split 把各种命名风格拆成小写词组。
// 这是所有转换的基础——先拆对了，拼成什么风格都容易。
func Split(s string) []string {
	var words []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = nil
		}
	}

	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r == '_' || r == '-' || r == ' ' || r == '.' || r == '/':
			flush()
		case unicode.IsUpper(r):
			// HTTPServer 要拆成 http + server：大写后面跟小写说明新词开始了
			if i > 0 && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1])) {
				flush()
			} else if i > 0 && i+1 < len(rs) && unicode.IsUpper(rs[i-1]) && unicode.IsLower(rs[i+1]) {
				flush()
			}
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return words
}

// Camel 小驼峰：userName
func Camel(s string) string {
	w := Split(s)
	if len(w) == 0 {
		return ""
	}
	out := w[0]
	for _, x := range w[1:] {
		out += title(x)
	}
	return out
}

// Pascal 大驼峰：UserName
func Pascal(s string) string {
	var b strings.Builder
	for _, x := range Split(s) {
		b.WriteString(title(x))
	}
	return b.String()
}

// Snake 下划线：user_name
func Snake(s string) string {
	return strings.Join(Split(s), "_")
}

// Kebab 短横线：user-name
func Kebab(s string) string {
	return strings.Join(Split(s), "-")
}

// Screaming 大写下划线：USER_NAME
func Screaming(s string) string {
	return strings.ToUpper(Snake(s))
}

// title 首字母大写。不用 strings.Title，那个已经废弃且对 unicode 处理有坑。
func title(s string) string {
	if s == "" {
		return ""
	}
	rs := []rune(s)
	rs[0] = unicode.ToUpper(rs[0])
	return string(rs)
}

// Convert 按风格名转换，风格名不认识就返回 false。
func Convert(s, style string) (string, bool) {
	switch strings.ToLower(style) {
	case "camel":
		return Camel(s), true
	case "pascal":
		return Pascal(s), true
	case "snake":
		return Snake(s), true
	case "kebab":
		return Kebab(s), true
	case "screaming", "const":
		return Screaming(s), true
	}
	return "", false
}
