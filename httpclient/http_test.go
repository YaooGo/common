package httpclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type Data struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data GetAlarmsListResponse `json:"data"`
}

type GetAlarmsListResponse struct {
	Total int64                        `json:"total"`
	List  []GetAlarmsListResponseItems `json:"list"`
}
type GetAlarmsListResponseItems struct {
	Id             int    `json:"id"`
	Uuid           string `json:"Uuid"`
	SrcIp          string `json:"srcIp"`
	SrcPort        int    `json:"srcPort"`
	DstIp          string `json:"dstIp"`
	DstPort        int    `json:"dstPort"`
	Category       string `json:"category"`
	ThreatSeverity string `json:"threatSeverity"`
	AlarmEndTime   string `json:"alarmEndTime"`
}

func GetTest() error {
	var params = map[string]interface{}{
		"srcIp":     "",
		"dstIp":     "",
		"category":  "",
		"startTime": "",
		"endTime":   "",
		"page":      1,
		"limit":     100,
	}
	h, _ := NewHttpSend("server_host", "/api/alarms/getlist")
	h.GetUrlBuild(params)
	res, err := h.Get()
	if err != nil {
		return err
	}
	data := Data{}
	if err := json.Unmarshal(res, &data); err != nil {
		return err
	}
	fmt.Println(data)
	return nil
}

func PostTest() error {
	h, _ := NewHttpSend("server_host", "/ssss")
	h.SetBody(map[string]interface{}{
		"id":          1,
		"ip":          "ip2",
		"port":        20022,
		"user":        "root1",
		"password":    "1111",
		"otherConfig": "",
	})
	res, err := h.Post()
	if err != nil {
		return err
	}
	data := Data{}
	if err := json.Unmarshal(res, &data); err != nil {
		return err
	}
	return nil
}

func SendTest() error {
	h, _ := NewHttpSend("server_host", "/ssss")
	h.SetBody(map[string]interface{}{
		"id":          1,
		"ip":          "ip2",
		"port":        20022,
		"user":        "root1",
		"password":    "1111",
		"otherConfig": "",
	})
	resp, err := h.Send(POST_METHOD)
	if err != nil {
		return err
	}
	fmt.Println(resp)
	return nil
}

func TestValueStringAndEdgeCases(t *testing.T) {
	if got := ValueString(nil); got != "" {
		t.Fatalf("expected empty string for nil, got %q", got)
	}
	if got := ValueString([]int{1, 2}); got != "" {
		t.Fatalf("expected empty string for slice, got %q", got)
	}
	if got := ValueString(42); got != "42" {
		t.Fatalf("expected 42, got %q", got)
	}

	h := NewHttpSendByHost("://bad-url")
	if got := h.GetUrlBuild(map[string]interface{}{"a": 1}); got != "://bad-url" {
		t.Fatalf("expected original bad url returned without panic, got %q", got)
	}
	if _, err := h.GetBody(nil); err == nil {
		t.Fatal("expected error for nil response")
	}
	if hdr := h.GetHeader(nil); len(hdr) != 0 {
		t.Fatalf("expected empty header map for nil response, got %v", hdr)
	}
}

func TestHttpSendConcurrentAndNilHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.Header.Get("Content-Type") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	h := NewHttpSendByHost(ts.URL)
	h.SetHeader(nil)
	h.SetBody(map[string]interface{}{"k": "v"})

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := h.Post()
			if err != nil {
				t.Errorf("Post failed: %v", err)
				return
			}
			if string(body) != `{"ok":true}` {
				t.Errorf("unexpected body: %s", string(body))
			}
		}()
	}
	wg.Wait()
}
