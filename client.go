package cdfmembersdk

import (
	"crypto/md5"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"time"
)

const baseUrl = "https://m.cdfmembers.com/api/"
const deviceId = "e0fb85cb42040fb385d5db1ea81dab1b"
const appKey = "h5sqBuyer_500024716"
const merchantId = "500024716"
const appVersion = "6.6.88"
const secret = "Y29tLnltYXRvdS50b255"
const appId = "71"

type SdkConf struct {
	Proxy string
	Debug bool
}

func NewSdk(cfg *SdkConf) *Sdk {
	client := resty.New().SetBaseURL(baseUrl).SetDebug(cfg.Debug)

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

func (s *Sdk) request(uri string, requestType string, params map[string]string, resp interface{}) error {
	requestId, _ := uuid.NewUUID()

	nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))

	ymt := "format=json&appid=%s&os=iOS&client=MacIntel&requestid=%s&idfa=616706fd-899f-4d17-93b2-11da9032aef2&imei=616706fd-899f-4d17-93b2-11da9032aef2&mchId=%s&language=zh_CN"

	ymt = fmt.Sprintf(ymt, appKey, appId, requestId, merchantId)

	headers := map[string]string{
		"nonce":          nonce,
		"deviceid":       deviceId,
		"app-key":        appKey,
		"cookieid":       deviceId,
		"accept-version": "1.0.0",
		"timestamp":      fmt.Sprintf("%d", time.Now().UnixMicro()),
		"app-version":    appVersion,
		"referer":        "https://m.cdfmembers.com/",
		"User-Agent":     "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1",
		"ymt-pars":       ymt,
	}

	//params["app-key"] = appKey
	//params["app-version"] = appVersion
	//params["accept-version"] = appVersion
	//params["nonce"] = nonce
	//params["deviceid"] = deviceId
	//
	//filterParams := map[string]string{}
	//var filterKeys []string
	//for k, v := range params {
	//	if v != "" {
	//		filterParams[k] = v
	//		filterKeys = append(filterKeys, k)
	//	}
	//}
	//
	//sort.Strings(filterKeys)
	//signStr := ""
	//for _, k := range filterKeys {
	//	signStr += k + filterParams[k]
	//}
	//
	//sign := fmt.Sprintf("%x", md5.Sum([]byte(secret+signStr+secret)))
	//headers["sign"] = sign

	//log.Printf("%+v", headers)

	if requestType == "get" {
		_, err := s.client.R().SetHeaders(headers).SetQueryParams(params).SetResult(resp).Get(uri)
		return err
	}

	_, err := s.client.R().SetHeaders(headers).SetBody(params).SetResult(resp).Post(uri)
	return err
}

func (s *Sdk) ProductDetail(productId string) (*ProductDetailResp, error) {
	req := map[string]string{
		"productid":      productId,
		"tradingspecial": "-1",
		"shareMchId":     merchantId,
	}

	resp := &ProductDetailResp{}

	err := s.request("/prod/sqdetail", "get", req, resp)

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

	err := s.request("/prod/sqproductdescextra", "get", req, resp)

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

	err := s.request("/prodextra/sqextrainfo", "get", req, resp)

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

	err := s.request("/prod/shopcategorylist", "get", req, resp)

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) SearchCategory(categoryIdLv1 string, categoryIdLv2 string, categoryIdLv3 string, partId string, page int) (*SearchResp, error) {
	req := map[string]string{
		"sellerId":               merchantId,
		"customFirstCategoryId":  categoryIdLv1,
		"customSecondCategoryId": categoryIdLv2,
		"customThirdCategoryId":  categoryIdLv3,
		"pageIndex":              fmt.Sprintf("%d", page),
		"partId":                 partId,
		"refreshProduct":         "true",
	}

	resp := &SearchResp{}

	err := s.request("/nodesearch/sqsearch", "post", req, resp)

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
