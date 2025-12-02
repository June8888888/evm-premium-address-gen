// vanity_888888.go
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// 生成随机私钥字节
func randomPrivKeyBytes() ([]byte, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	return b, err
}

// 私钥 → 地址
func privKeyToAddressHex(privBytes []byte) (privHex string, addrHex string, err error) {
	privHex = hex.EncodeToString(privBytes)
	priv, err := crypto.ToECDSA(privBytes)
	if err != nil {
		return "", "", err
	}
	pub := crypto.FromECDSAPub(&priv.PublicKey)
	addr := crypto.Keccak256(pub[1:])[12:]
	addrHex = common.BytesToAddress(addr).Hex()
	return privHex, addrHex, nil
}

// 发送消息到 Telegram
func sendToTelegram(botToken, chatID, message string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	data := url.Values{}
	data.Set("chat_id", chatID)
	data.Set("text", message)
	data.Set("parse_mode", "HTML")

	// 配置代理
	proxyURL, err := url.Parse("http://localhost:7897")
	if err != nil {
		return fmt.Errorf("解析代理地址失败: %v", err)
	}

	// 创建带代理的 HTTP 客户端
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
		Timeout: 30 * time.Second,
	}

	resp, err := client.PostForm(apiURL, data)
	if err != nil {
		return fmt.Errorf("发送 Telegram 消息失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram API 返回错误状态码: %d", resp.StatusCode)
	}

	return nil
}

// 子线程 worker
func worker(ctx context.Context, target string, counter *uint64, found chan<- [2]string) {
	// 预计算比较字符串（避免重复计算）
	prefixStr := "0x" + target
	prefixLen := len(prefixStr)
	suffixLen := len(target)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			privBytes, err := randomPrivKeyBytes()
			if err != nil {
				continue
			}
			atomic.AddUint64(counter, 1)

			privHex, addrHex, err := privKeyToAddressHex(privBytes)
			if err != nil {
				continue
			}

			// 最高性能的字符串比较：同时检查开头和结尾，满足任一即可
			addrLen := len(addrHex)
			matched := (addrLen >= prefixLen && addrHex[:prefixLen] == prefixStr) ||
				(addrLen >= suffixLen && addrHex[addrLen-suffixLen:] == target) ||
				(strings.HasPrefix(addrHex, "0x8888") && strings.HasSuffix(addrHex, "8888"))

			if matched {
				found <- [2]string{privHex, addrHex}
				return
			}
		}
	}
}

func main() {
	threads := flag.Int("threads", 300, "并行线程数量（建议使用 CPU 核心数）")
	target := flag.String("target", "88888888", "地址需要匹配的十六进制字符串（不含 0x）")
	reportInterval := flag.Int("report", 20, "每隔 N 秒输出一次进度日志")
	flag.Parse()

	fmt.Printf("开始进行 EVM 靓号地址暴力搜索...\n")
	fmt.Printf("目标：地址以 \"0x%s\" 开头 或 \"%s\" 结尾（满足任一即可）\n", *target, *target)
	fmt.Printf("线程数：%d\n", *threads)
	fmt.Println("按 Ctrl+C 可随时停止\n")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 捕获 Ctrl+C
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Println("\n收到中断信号，正在停止所有线程...")
		//cancel()
	}()

	var counter uint64 = 0
	found := make(chan [2]string, 1)

	// 启动 worker
	for i := 0; i < *threads; i++ {
		go worker(ctx, *target, &counter, found)
	}

	// 进度日志
	ticker := time.NewTicker(time.Duration(*reportInterval) * time.Second)
	defer ticker.Stop()
	start := time.Now()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("程序已停止。")
			return

		case res := <-found:
			elapsed := time.Since(start)
			total := atomic.LoadUint64(&counter)
			fmt.Printf("\n================= 找到符合条件的地址！ =================\n")
			fmt.Printf("私钥（hex）：%s\n", res[0])
			fmt.Printf("地址：%s\n", res[1])
			fmt.Printf("总共尝试：%d 次\n", total)
			fmt.Printf("耗时：%s\n", elapsed)
			fmt.Printf("平均速度：%.2f 次/秒\n", float64(total)/elapsed.Seconds())
			fmt.Println("注意：请安全保存好私钥，不要泄露给任何第三方！")
			fmt.Println("=======================================================\n")

			// 发送到 Telegram
			botToken := "8245060731:AAEG-wDvTCbG7oNvS7-KcRopcyBJs89yGUI"
			chatID := "6897833300"
			message := fmt.Sprintf(
				"<b>🎉 找到靓号地址！</b>\n\n"+
					"<b>地址：</b><code>%s</code>\n"+
					"<b>私钥：</b><code>%s</code>\n\n"+
					"<b>统计：</b>\n"+
					"• 尝试次数：%d\n"+
					"• 耗时：%s\n"+
					"• 速度：%.2f 次/秒\n\n"+
					"⚠️ 请安全保存私钥！",
				res[1], res[0], total, elapsed, float64(total)/elapsed.Seconds(),
			)

			fmt.Println("正在发送到 Telegram...")
			if err := sendToTelegram(botToken, chatID, message); err != nil {
				fmt.Printf("❌ Telegram 发送失败: %v\n", err)
			} else {
				fmt.Println("✅ 已成功发送到 Telegram！")
			}

		case <-ticker.C:
			//total := atomic.LoadUint64(&counter)
			//elapsed := time.Since(start)
			//rate := float64(total) / elapsed.Seconds()
			//fmt.Printf("当前进度：尝试 %d 次，速度 %.2f 次/秒（时间 %s）\n",
			//	total, rate, time.Now().Format("15:04:05"))
		}
	}
}
