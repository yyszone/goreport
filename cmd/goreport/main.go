package main

import (
	"flag"
	"fmt"
	"os"

	"goreport/reportengine"
)

func main() {
	in := flag.String("in", "allure-results", "Allure 2 results directory")
	out := flag.String("out", "allure-report", "output report directory")
	version := flag.Bool("version", false, "print goreport build version")
	flag.Parse()
	if *version {
		fmt.Printf("goreport %s (%s, commit %s)\n", reportengine.Version, reportengine.BuildDate, valueOr(reportengine.GitCommit, "unknown"))
		return
	}
	if err := reportengine.Generate(*in, *out); err != nil {
		fmt.Fprintln(os.Stderr, "报告生成失败：", err)
		os.Exit(1)
	}
	fmt.Printf("报告生成成功：%s/index.html\n", *out)
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
