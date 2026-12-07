package httpclient

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/YaooGo/common/config"
	"io"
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

	defaultTransport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}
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
	h.Lock()
	defer h.Unlock()
	u, err := url.Parse(h.Link)
	if err != nil {
		return h.Link
	}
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
	if v == nil {
		return ""
	}
	valueOf := reflect.ValueOf(v)
	if !valueOf.IsValid() || valueOf.Kind() == reflect.Map || valueOf.Kind() == reflect.Slice {
		return ""
	}
	return fmt.Sprint(valueOf.Interface())
}

func (h *HttpSend) Send(method string) (*http.Response, error) {
	h.RLock()
	link := h.Link
	sendType := strings.ToLower(h.SendType)
	timeout := h.Timeout
	body := h.Body
	headers := make(map[string]interface{}, len(h.Header))
	for k, v := range h.Header {
		headers[k] = v
	}
	h.RUnlock()

	var sendData string
	if len(body) > 0 {
		if sendType == SENDTYPE_JSON {
			sendBody, jsonErr := json.Marshal(body)
			if jsonErr != nil {
				return nil, jsonErr
			}
			sendData = string(sendBody)
		} else {
			formValues := url.Values{}
			for k, v := range body {
				switch v := v.(type) {
				case []int:
					for _, vv := range v {
						formValues.Add(k, ValueString(vv))
					}
				case []string:
					for _, vv := range v {
						formValues.Add(k, vv)
					}
				case []int64:
					for _, vv := range v {
						formValues.Add(k, ValueString(vv))
					}
				case []float64:
					for _, vv := range v {
						formValues.Add(k, ValueString(vv))
					}
				case []interface{}:
					for _, vv := range v {
						formValues.Add(k, ValueString(vv))
					}
				default:
					formValues.Add(k, ValueString(v))
				}
			}
			sendData = formValues.Encode()
		}
	}

	req, err := http.NewRequest(method, link, strings.NewReader(sendData))
	if err != nil {
		return nil, err
	}

	for k, v := range headers {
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

	//设置默认header-Content-Type
	if method == POST_METHOD || method == PUT_METHOD {
		if req.Header.Get("Content-Type") == "" {
			if sendType == SENDTYPE_JSON {
				req.Header.Set("Content-Type", "application/json; charset=utf-8")
			} else if sendType == SENDTYPE_FROM {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
		}
	}

	client := http.Client{
		Transport: defaultTransport,
		Timeout:   time.Duration(timeout) * time.Second,
	}
	return client.Do(req)
}

func (h *HttpSend) GetBody(resp *http.Response) ([]byte, error) {
	if resp == nil || resp.Body == nil {
		return nil, errors.New("empty http response")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("error httpclient code :%d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (h *HttpSend) GetHeader(resp *http.Response) map[string]string {
	if resp == nil {
		return map[string]string{}
	}
	var result = make(map[string]string, len(resp.Header))
	for k, v := range resp.Header {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}
