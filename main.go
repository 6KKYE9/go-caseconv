package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"go-caseconv/internal/naming"
)

func main() {
	style := flag.String("to", "snake", "目标风格: camel/pascal/snake/kebab/screaming")
	all := flag.Bool("all", false, "把所有风格都列出来")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		for _, a := range args {
			emit(a, *style, *all)
		}
		return
	}

	// 没给参数就从标准输入逐行读，方便管道用
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		emit(line, *style, *all)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "读输入失败:", err)
		os.Exit(1)
	}
}

func emit(s, style string, all bool) {
	if all {
		fmt.Printf("%-12s %s\n", "camel", naming.Camel(s))
		fmt.Printf("%-12s %s\n", "pascal", naming.Pascal(s))
		fmt.Printf("%-12s %s\n", "snake", naming.Snake(s))
		fmt.Printf("%-12s %s\n", "kebab", naming.Kebab(s))
		fmt.Printf("%-12s %s\n", "screaming", naming.Screaming(s))
		return
	}
	out, ok := naming.Convert(s, style)
	if !ok {
		fmt.Fprintf(os.Stderr, "不认识的风格: %s\n", style)
		os.Exit(1)
	}
	fmt.Println(out)
}

func usage() {
	fmt.Fprint(os.Stderr, `go-caseconv — 命名风格互转

用法:
  go-caseconv [选项] [名字...]      不给参数就读标准输入

选项:
  -to 风格    camel / pascal / snake / kebab / screaming，默认 snake
  -all        把所有风格都列出来

例子:
  go-caseconv -to camel user_name
  go-caseconv -all HTTPServer
  cat names.txt | go-caseconv -to kebab
`)
}
