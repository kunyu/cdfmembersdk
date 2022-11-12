package cdfmembersdk

import (
	"crypto/md5"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"log"
	"sort"
	"time"
)

const accessToken = "D4163A6867FF99F42B321AF53E7E50081CAA8ADEA9207E4D5544E94E07F11C914C534414BE1577CAF8D006F32010160E5A093D6F186B274D"
const baseUrl = "https://api.cdfmembers.com/sqbuyer/api/"
const deviceId = "e0fb85cb42040fb385d5db1ea81dab1b"
const appKey = "500024716"
const merchantId = "500024716"
const userId = "500116448"
const appVersion = "6.7.302"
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
		debug:  cfg.Debug,
	}
}

type Sdk struct {
	debug  bool
	client *resty.Client
}

func (s *Sdk) makeHeaders(version string, queryParams map[string]string) map[string]string {
	requestId, _ := uuid.NewUUID()

	nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))

	ymt := "format=json&appid=%s&os=iOS&userid=%s&client=MacIntel&requestid=%s&idfa=616706fd-899f-4d17-93b2-11da9032aef2&imei=616706fd-899f-4d17-93b2-11da9032aef2&mchId=%s&language=zh_CN&sid=500035150"
	//"format=json&accesstoken=&userid=%s&network=wifi&client=mac&os=macOS%2012.6.0&machineName=MacBookPro18%2C2&
	//requestid=b626fd6d-fa96-3995-4e80-9e3ae1d420d2&idfa=e0fb85cb42040fb385d5db1ea81dab1b&imei=e0fb85cb42040fb385d5db1ea81dab1b&
	//language=zh_CN&yid=a9d5c58d-57c6-430c-a051-bcc641d8aac2&mchId=500024716&sid=500035150"
	ymt = fmt.Sprintf(ymt, appId, userId, requestId, merchantId)

	headers := map[string]string{
		"referer":         "https://servicewechat.com/wx00bed543a3e9e5f7/225/page-frame.html",
		"nonce":           nonce,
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

	if queryParams == nil {
		queryParams = map[string]string{}
	}

	queryParams["AccessToken"] = accessToken
	queryParams["UserId"] = userId
	queryParams["DeviceId"] = deviceId

	queryParams["app-key"] = appKey
	queryParams["app-version"] = appVersion
	queryParams["accept-version"] = appVersion
	queryParams["nonce"] = nonce
	queryParams["deviceid"] = deviceId

	filterParams := map[string]string{}
	var filterKeys []string
	for k, v := range queryParams {
		if v != "" {
			filterParams[k] = v
			filterKeys = append(filterKeys, k)
		}
	}

	sort.Strings(filterKeys)
	signStr := ""
	for _, k := range filterKeys {
		signStr += k + filterParams[k]
	}

	sign := fmt.Sprintf("%x", md5.Sum([]byte(secret+signStr+secret)))
	headers["sign"] = sign

	if s.debug {
		log.Printf("sign params:%+v", queryParams)
		log.Printf("sign:%s", sign)
	}

	return headers
}

func (s *Sdk) Get(uri string, params map[string]string, resp interface{}, version string) error {
	_, err := s.client.R().SetHeaders(s.makeHeaders(version, params)).
		SetQueryParams(params).SetResult(resp).Get(uri)
	return err
}

func (s *Sdk) Post(uri string, params map[string]string, resp interface{}, version string) error {
	_, err := s.client.R().SetHeaders(s.makeHeaders(version, params)).
		SetBody(params).SetResult(resp).Post(uri)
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

	reqParams := map[string]string{}
	reqParams["pageIndex"] = fmt.Sprintf("%d", req.PageIndex)
	reqParams["refreshProduct"] = "true"
	reqParams["partId"] = req.PartId
	reqParams["customFirstCategoryId"] = fmt.Sprintf("%d", req.CustomFirstCategoryId)
	reqParams["customSecondCategoryId"] = fmt.Sprintf("%d", req.CustomSecondCategoryId)
	reqParams["customThirdCategoryId"] = fmt.Sprintf("%d", req.CustomThirdCategoryId)

	err := s.Post("/nodesearch/sqsearch", reqParams, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
