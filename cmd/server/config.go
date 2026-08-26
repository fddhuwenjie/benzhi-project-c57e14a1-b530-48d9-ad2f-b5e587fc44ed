package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	addr      string
	dataDir   string
	selfCheck bool
	timeout   time.Duration
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("声契库", flag.ContinueOnError)
	var c config
	fs.StringVar(&c.addr, "addr", "", "监听地址")
	fs.StringVar(&c.dataDir, "data-dir", "./data", "数据目录")
	fs.BoolVar(&c.selfCheck, "self-check", false, "运行真实 HTTP 全流程自检后退出")
	fs.DurationVar(&c.timeout, "self-check-timeout", 20*time.Second, "自检超时")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if c.addr == "" {
		c.addr = "127.0.0.1:19081"
		if port := os.Getenv("PORT"); port != "" {
			n, err := strconv.Atoi(port)
			if err != nil || n < 1 || n > 65535 {
				return c, errors.New("PORT 必须是 1 到 65535 的端口号")
			}
			c.addr = fmt.Sprintf("127.0.0.1:%d", n)
		}
	}
	host, port, err := net.SplitHostPort(c.addr)
	if err != nil || port == "" {
		return c, errors.New("-addr 必须是 host:port")
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil || !ip.IsLoopback() {
		return c, errors.New("声契库只允许绑定回环地址")
	}
	return c, nil
}
