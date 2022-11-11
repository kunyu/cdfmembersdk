package cdfmembersdk

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"time"
)

const baseUrl = "https://m.cdfmembers.com/api/"
const deviceId = "477b1545-31d2-3483-649a-7eec0ae8508a"
const appKey = "h5sqBuyer_500024716"
const merchantId = "500024716"
const appVersion = "6.6.88"
const secret = "Y29tLnltYXRvdS50b255"
const appId = "71"

type SdkConf struct {
	Proxy string
	Debug bool
	Log   bool
}

func NewSdk(cfg *SdkConf) *Sdk {
	client := resty.New().
		SetContentLength(true).
		SetBaseURL(baseUrl).
		SetDebug(cfg.Debug).
		SetTimeout(5 * time.Second).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true}).
		SetRetryCount(1).
		SetRetryWaitTime(2 * time.Second).
		OnAfterResponse(func(client *resty.Client, response *resty.Response) error {
			if cfg.Log {
				reqLogger := logrus.Fields{
					"url":      response.Request.URL,
					"duration": response.Time().Seconds(),
					"method":   response.Request.Method,
					"status":   response.StatusCode(),
				}
				if response.Request.Method == "POST" {
					reqBody, _ := json.Marshal(response.Request.Body)
					reqLogger["requestBody"] = string(reqBody)
				}
				//reqLogger["requestHeaders"] = response.Request.Header
				//reqLogger["responseHeaders"] = response.Header()
				logrus.WithFields(reqLogger).Info()
			}
			if response.StatusCode() != 200 {
				return fmt.Errorf("http %d %s", response.StatusCode(), response.Status())
			}
			return nil
		})

	if cfg.Proxy != "" {
		client.SetProxy(cfg.Proxy)
	}
	return &Sdk{
		client: client,
	}
}

type Sdk struct {
	client *resty.Client
}

func (s *Sdk) Post(uri string, params interface{}, resp interface{}, version string) error {
	_, err := s.client.R().SetHeaders(makeHeaders(version)).
		SetBody(params).SetResult(resp).Post(uri)
	return err
}

func makeHeaders(version string) map[string]string {
	requestId, _ := uuid.NewUUID()

	//nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))

	ymt := "format=json&appid=%s&os=iOS&client=MacIntel&requestid=%s&idfa=616706fd-899f-4d17-93b2-11da9032aef2&imei=616706fd-899f-4d17-93b2-11da9032aef2&mchId=%s&language=zh_CN"
	ymt = fmt.Sprintf(ymt, appId, requestId, merchantId)

	headers := map[string]string{
		//"nonce":          nonce,
		"host":            "m.cdfmembers.com",
		"accept":          "application/json, text/plain, */*",
		"accept-encoding": "gzip, deflate, br",
		"accept-language": "zh-CN,zh;q=0.9",
		"accept-version":  version,
		"app-key":         appKey,
		"app-version":     appVersion,
		"cookieid":        deviceId,
		"deviceid":        deviceId,
		"origin":          "https://m.cdfmembers.com",
		"timestamp":       fmt.Sprintf("%d", time.Now().UnixMilli()),
		"user-agent":      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1",
		"ymt-pars":        ymt,
	}
	return headers
}

func (s *Sdk) Get(uri string, params map[string]string, resp interface{}, version string) error {
	_, err := s.client.R().SetHeaders(makeHeaders(version)).
		SetQueryParams(params).SetResult(resp).Get(uri)
	return err
}

func (s *Sdk) ProductDetail(productId string) (*ProductDetailResp, error) {
	req := map[string]string{
		"productid":      productId,
		"tradingspecial": "-1",
		"shareMchId":     merchantId,
	}

	resp := &ProductDetailResp{}

	err := s.Get("/prod/sqdetail", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductDesc(productId string) (*ProductDescResp, error) {
	req := map[string]string{
		"productid": productId,
	}

	resp := &ProductDescResp{}

	err := s.Get("/prod/sqproductdescextra", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductExtra(productId string, brandId string) (*ProductExtraResp, error) {
	req := map[string]string{
		"productId": productId,
		"brandId":   brandId,
	}

	resp := &ProductExtraResp{}

	err := s.Get("/prodextra/sqextrainfo", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) CategoryList() (*CategoryListResp, error) {
	req := map[string]string{
		"sellerId": merchantId,
	}

	resp := &CategoryListResp{}

	err := s.Get("/prod/shopcategorylist", req, resp, "3.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) SearchCategory(req SearchCategoryReq) (*SearchResp, error) {
	resp := &SearchResp{}

	err := s.Post("/nodesearch/sqsearch", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
