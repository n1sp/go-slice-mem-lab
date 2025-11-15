package main

import (
	"fmt"
	"regexp"
	"runtime"
)

var digit = regexp.MustCompile("[0-9]+")
var sink []byte // グローバル変数に保持してGCされないようにする

// ランタイムのメモリ使用量を表示
func printMem(tag string) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("[%s] Alloc = %.2f MB\n", tag, float64(m.Alloc)/1024/1024)
}

func Bad() []byte {
	// 100MB の配列作成
	b := make([]byte, 100*1024*1024)
	// 配列の中央付近にターゲットを配置
	copy(b[50_000_000:], []byte("12345"))
	// マッチ部分の配列を返す（配列はすべてを参照している）
	return digit.Find(b)
}

func Good() []byte {
	// 100MB の配列作成
	b := make([]byte, 100*1024*1024)
	// 配列の中央付近にターゲットを配置
	copy(b[50_000_000:], []byte("12345"))
	// 必要最低限の配列を作成
	c := make([]byte, len(digit.Find(b)))
	// 必要最低限の配列にコピー
	copy(c, digit.Find(b))
	return c
}

// 検証
func main() {
	printMem("start")

	// sliceしたものをそのまま保持
	sink = Bad()
	printMem("after Bad")

	// 参照を解放してruntimeのメモリをリセット
	sink = nil
	runtime.GC()

	// sliceしたものを一度最低限容量の配列にコピーして保持
	sink = Good()
	printMem("after Good")
}
