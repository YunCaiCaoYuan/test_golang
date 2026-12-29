package nppa

import (
	"context"
	"encoding/hex"
	"fmt"
	"github.com/nsgo-dev/nsgo-game/pkg/online/antiaddiction/nppa"
	"net/http"
	"net/http/httptest"
	"time"
)

func ExampleClient_Check() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"OK","data":{"result":{"status":0,"pi":"pi-example-01"}}}`))
	}))
	defer srv.Close()

	keyHex := hex.EncodeToString([]byte{
		0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef,
		0xfe, 0xdc, 0xba, 0x98, 0x76, 0x54, 0x32, 0x10,
	})
	client, err := nppa.NewClient(nppa.Config{
		AppID:   "app-demo",
		BizID:   "1101999999",
		Key:     keyHex,
		BaseURL: srv.URL,
		Now:     func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := client.Check(context.Background(), "acct-1", "张三", "110105199001010010")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(res.Status == nppa.StatusVerified, res.PI)
	// Output:
	// true pi-example-01
}
