package httpclient

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"gitlabee.4dogs.cn/common/config"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"
)

var (
	GET_METHOD    = "GET"
	POST_METHOD   = "POST"
	PUT_METHOD    = "PUT"
	SENDTYPE_FROM = "from"
	SENDTYPE_JSON = "json"
)

type HttpSend struct {
	Link     string
	SendType string
	Header   map[string]interface{}
	Body     map[string]interface{}
	Timeout  int
	sync.RWMutex
}

func NewHttpSend(serverName string, uri string) (*HttpSend, error) {
	var httpsend HttpSend
	hc, err := config.GetClintConfig(serverName)
	if err != nil {
		return &httpsend, err
	}
	httpsend.Link = hc.BaseUri + uri
	httpsend.SendType = SENDTYPE_JSON
	httpsend.Header = make(map[string]interface{}, 0)
	httpsend.Timeout = hc.Timeout
	return &httpsend, err
}

func NewHttpSendByHost(link string) *HttpSend {
	return &HttpSend{
		Link:     link,
		SendType: SENDTYPE_JSON,
		Header:   make(map[string]interface{}, 0),
		Timeout:  20,
	}
}

func (h *HttpSend) SetBody(body map[string]interface{}) {
	h.Lock()
	defer h.Unlock()
	h.Body = body
}
func (h *HttpSend) SetHeader(header map[string]interface{}) {
	h.Lock()
	defer h.Unlock()
	h.Header = header
}

func (h *HttpSend) SetTimeout(timeout int) {
	h.Lock()
	defer h.Unlock()
	h.Timeout = timeout
}

func (h *HttpSend) SetSendType(send_type string) {
	h.Lock()
	defer h.Unlock()
	h.SendType = send_type
}
func (h *HttpSend) Get() ([]byte, error) {
	resp, err := h.Send(GET_METHOD)
	if err != nil {
		return []byte{}, err
	}
	return h.GetBody(resp)
}
func (h *HttpSend) Post() ([]byte, error) {
	resp, err := h.Send(POST_METHOD)
	if err != nil {
		return []byte{}, err
	}
	return h.GetBody(resp)
}
func (h *HttpSend) Put() ([]byte, error) {
	resp, err := h.Send(PUT_METHOD)
	if err != nil {
		return []byte{}, err
	}
	return h.GetBody(resp)
}
func (h *HttpSend) GetUrlBuild(data map[string]interface{}) string {
	u, _ := url.Parse(h.Link)
	q := u.Query()
	for k, v := range data {
		switch v := v.(type) {
		case []int:
			for _, vv := range v {
				q.Add(k, ValueString(vv))
			}
		case []string:
			for _, vv := range v {
				q.Add(k, vv)
			}
		case []int64:
			for _, vv := range v {
				q.Add(k, ValueString(vv))
			}
		case []float64:
			for _, vv := range v {
				q.Add(k, ValueString(vv))
			}
		case []interface{}:
			for _, vv := range v {
				q.Add(k, ValueString(vv))
			}
		default:
			q.Set(k, ValueString(v))
		}
	}
	u.RawQuery = q.Encode()
	h.Link = u.String()
	return u.String()
}

func ValueString(v interface{}) string {
	valueOf := reflect.ValueOf(v)
	if valueOf.Kind() == reflect.Map || valueOf.Kind() == reflect.Slice {
		return ""
	}
	return fmt.Sprint(valueOf.Interface())
}

func (h *HttpSend) Send(method string) (*http.Response, error) {
	var (
		req       *http.Request
		resp      *http.Response
		client    http.Client
		send_data string
		err       error
	)
	if len(h.Body) > 0 {
		if strings.ToLower(h.SendType) == SENDTYPE_JSON {
			send_body, json_err := json.Marshal(h.Body)
			if json_err != nil {
				return nil, json_err
			}
			send_data = string(send_body)
		} else {
			send_body := http.Request{}
			send_body.ParseForm()
			for k, v := range h.Body {
				switch v := v.(type) {
				case []int:
					for _, vv := range v {
						send_body.Form.Add(k, ValueString(vv))
					}
				case []string:
					for _, vv := range v {
						send_body.Form.Add(k, vv)
					}
				case []int64:
					for _, vv := range v {
						send_body.Form.Add(k, ValueString(vv))
					}
				case []float64:
					for _, vv := range v {
						send_body.Form.Add(k, ValueString(vv))
					}
				case []interface{}:
					for _, vv := range v {
						send_body.Form.Add(k, ValueString(vv))
					}
				default:
					send_body.Form.Add(k, ValueString(v))
				}
			}
			send_data = send_body.Form.Encode()
		}
	}
	//忽略https的证书
	client.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			MinVersion:         1,
		},
	}
	req, err = http.NewRequest(method, h.Link, strings.NewReader(send_data))
	if err != nil {
		return nil, err
	}

	//设置默认header-Content-Type
	if method == POST_METHOD || method == PUT_METHOD {
		if h.Header["Content-Type"] == nil && strings.ToLower(h.SendType) == SENDTYPE_JSON {
			h.Header["Content-Type"] = "application/json; charset=utf-8"
		} else if h.Header["Content-Type"] == nil && strings.ToLower(h.SendType) == SENDTYPE_FROM {
			h.Header["Content-Type"] = "application/x-www-form-urlencoded"
		}
	}

	for k, v := range h.Header {
		if strings.ToLower(k) == "host" {
			req.Host = ValueString(v)
		} else {
			switch v := v.(type) {
			case []int:
				for _, vv := range v {
					req.Header.Add(k, ValueString(vv))
				}
			case []int64:
				for _, vv := range v {
					req.Header.Add(k, ValueString(vv))
				}
			case []string:
				for _, vv := range v {
					req.Header.Add(k, vv)
				}
			case []float64:
				for _, vv := range v {
					req.Header.Add(k, ValueString(vv))
				}
			case []interface{}:
				for _, vv := range v {
					req.Header.Add(k, ValueString(vv))
				}
			default:
				req.Header.Add(k, ValueString(v))
			}
		}
	}
	client.Timeout = time.Duration(h.Timeout) * time.Second
	resp, err = client.Do(req)
	return resp, err
}

func (h *HttpSend) GetBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		io.Copy(ioutil.Discard, resp.Body)
		return nil, errors.New(fmt.Sprintf("error httpclient code :%d", resp.StatusCode))
	}
	return ioutil.ReadAll(resp.Body)
}

func (h *HttpSend) GetHeader(resp *http.Response) map[string]string {
	var result = make(map[string]string, len(resp.Header))
	if len(resp.Header) > 0 {
		for k, v := range resp.Header {
			result[k] = v[0]
		}
	}
	return result

}
