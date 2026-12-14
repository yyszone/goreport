package main

import (
	"flag"
	"fmt"
	"os"

	"gouia-report/reportengine"
)

func main() {
	in := flag.String("in", "allure-results", "Allure 2 results directory")
	out := flag.String("out", "allure-report", "output report directory")
	flag.Parse()
	if err := reportengine.Generate(*in, *out); err != nil {
		fmt.Fprintln(os.Stderr, "报告生成失败：", err)
		os.Exit(1)
	}
	fmt.Printf("报告生成成功：%s/index.html\n", *out)
}
