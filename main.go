package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

func dotToAscii(dot string, fancy bool) (string, error) {
	dotURL := "https://dot-to-ascii.ggerganov.com/dot-to-ascii.php"
	boxart := 0
	if fancy {
		boxart = 1
	}

	params := url.Values{
		"boxart": {fmt.Sprintf("%d", boxart)},
		"src":    {dot},
	}

	// 拼接 GET 请求参数
	fullURL := dotURL + "?" + params.Encode()
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(fullURL)
	if err != nil {
		return "", fmt.Errorf("发送 GET 请求时出错: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("转换服务返回 HTTP %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应内容时出错: %v", err)
	}

	if len(respBody) == 0 {
		return "", fmt.Errorf("DOT 字符串格式不正确")
	}

	return string(respBody), nil
}

func main() {
	var (
		fancy = flag.Bool("fancy", false, "是否使用 boxart 字符")
		show  = flag.Bool("show", false, "是否打印读取的文件内容")
	)
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "用法: dot2ascii [--fancy] [--show] <dot文件路径>")
		fmt.Fprintln(flag.CommandLine.Output(), "  --fancy       可选，是否使用 boxart 字符（默认 false）")
		fmt.Fprintln(flag.CommandLine.Output(), "  --show        可选，是否打印读取的文件内容（默认 false）")
		fmt.Fprintln(flag.CommandLine.Output(), "  <dot文件路径> 必填，dot文件路径")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}

	filePath := flag.Arg(0)

	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取文件时出错: %v\n", err)
		os.Exit(1)
	}

	contentString := string(fileContent)
	if *show {
		fmt.Println("读取的文件内容:")
		fmt.Println(contentString)
	}

	asciiContent, err := dotToAscii(contentString, *fancy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "转换时出错: %v\n", err)
		os.Exit(1)
	}

	if *show {
		fmt.Println("转换后的 ASCII 内容:")
	}
	fmt.Println(asciiContent)
}
