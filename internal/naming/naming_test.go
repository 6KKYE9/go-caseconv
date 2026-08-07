package naming

import (
	"reflect"
	"testing"
)

func TestSplit(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"userName", []string{"user", "name"}},
		{"UserName", []string{"user", "name"}},
		{"user_name", []string{"user", "name"}},
		{"user-name", []string{"user", "name"}},
		{"user name", []string{"user", "name"}},
		{"USER_NAME", []string{"user", "name"}},
		{"user", []string{"user"}},
		{"", nil},
	}
	for _, c := range cases {
		if got := Split(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Split(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// 连续大写的缩写最容易拆错，单独测。
func TestSplitAcronym(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"HTTPServer", []string{"http", "server"}},
		{"parseJSON", []string{"parse", "json"}},
		{"JSONParser", []string{"json", "parser"}},
		{"myHTTPServer", []string{"my", "http", "server"}},
		{"ID", []string{"id"}},
	}
	for _, c := range cases {
		if got := Split(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Split(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// 数字后面跟大写也是新词边界，比如 utf8Decoder。
func TestSplitDigits(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"utf8Decoder", []string{"utf8", "decoder"}},
		{"base64Encode", []string{"base64", "encode"}},
		{"v2Api", []string{"v2", "api"}},
	}
	for _, c := range cases {
		if got := Split(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Split(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestStyles(t *testing.T) {
	in := "user_name_id"
	cases := map[string]string{
		"camel":     "userNameId",
		"pascal":    "UserNameId",
		"snake":     "user_name_id",
		"kebab":     "user-name-id",
		"screaming": "USER_NAME_ID",
	}
	for style, want := range cases {
		got, ok := Convert(in, style)
		if !ok {
			t.Fatalf("风格 %s 应该被识别", style)
		}
		if got != want {
			t.Errorf("%s: want %q, got %q", style, want, got)
		}
	}
}

func TestUnknownStyle(t *testing.T) {
	if _, ok := Convert("abc", "hungarian"); ok {
		t.Fatal("不认识的风格应返回 false")
	}
}

// 来回转换要稳定，不能转一圈变个样。
func TestRoundTrip(t *testing.T) {
	orig := "myHTTPServerV2"
	snake := Snake(orig)
	if Pascal(snake) != Pascal(orig) {
		t.Fatalf("转一圈不稳定: %q vs %q", Pascal(snake), Pascal(orig))
	}
}

func TestEmpty(t *testing.T) {
	if Camel("") != "" || Pascal("") != "" || Snake("") != "" {
		t.Fatal("空串应转出空串")
	}
}

// 分隔符连着来不该产生空词。
func TestMultipleSeparators(t *testing.T) {
	if got := Snake("user__name--id"); got != "user_name_id" {
		t.Fatalf("连续分隔符处理错了: %q", got)
	}
}

func TestConvertCaseInsensitiveStyle(t *testing.T) {
	if got, _ := Convert("a_b", "CAMEL"); got != "aB" {
		t.Fatalf("风格名应不分大小写，得到 %q", got)
	}
}
