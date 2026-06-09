package httpclient

import (
	"encoding/json"
	"fmt"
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
