package qianhai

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

type ClientConf struct {
	AccessToken string
	DeviceId    string
	AppKey      string
	MerchantId  string
	UserId      string
	AppVersion  string
	Secret      string
	AppId       string
}

const baseUrl = "https://api.cdfmembers.com/sqbuyer/api/"

type SdkConf struct {
	Proxy      string
	Debug      bool
	Log        bool
	ClientConf *ClientConf
}

func NewSdk(cfg *SdkConf) *Sdk {
	client := resty.New().
		SetContentLength(true).
		SetBaseURL(baseUrl).
		SetDebug(cfg.Debug).
		SetTimeout(10 * time.Second).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true}).
		SetRetryCount(2).
		SetRetryWaitTime(5 * time.Second).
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

	if cfg.ClientConf == nil {
		cfg.ClientConf = &ClientConf{
			AccessToken: "D4163A6867FF99F42B321AF53E7E50081CAA8ADEA9207E4D5544E94E07F11C914C534414BE1577CAF8D006F32010160E5A093D6F186B274D",
			DeviceId:    "e0fb85cb42040fb385d5db1ea81dab1b",
			AppKey:      "500024716",
			MerchantId:  "500024716",
			UserId:      "500116448",
			AppVersion:  "6.7.302",
			Secret:      "Y29tLnltYXRvdS50b255",
			AppId:       "71",
		}
	}

	return &Sdk{
		client: client,
		conf:   cfg,
	}
}

type Sdk struct {
	conf   *SdkConf
	client *resty.Client
}

func (s *Sdk) makeHeaders(version string, queryParams map[string]string) map[string]string {
	requestId, _ := uuid.NewUUID()

	nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))

	ymt := "format=json&appid=%s&os=iOS&userid=%s&client=MacIntel&requestid=%s&idfa=616706fd-899f-4d17-93b2-11da9032aef2&imei=616706fd-899f-4d17-93b2-11da9032aef2&mchId=%s&language=zh_CN&sid=500035150"
	//"format=json&accesstoken=&userid=%s&network=wifi&client=mac&os=macOS%2012.6.0&machineName=MacBookPro18%2C2&
	//requestid=b626fd6d-fa96-3995-4e80-9e3ae1d420d2&idfa=e0fb85cb42040fb385d5db1ea81dab1b&imei=e0fb85cb42040fb385d5db1ea81dab1b&
	//language=zh_CN&yid=a9d5c58d-57c6-430c-a051-bcc641d8aac2&mchId=500024716&sid=500035150"
	ymt = fmt.Sprintf(ymt, s.conf.ClientConf.AppId, s.conf.ClientConf.UserId, requestId, s.conf.ClientConf.MerchantId)

	headers := map[string]string{
		"referer":         "https://servicewechat.com/wx00bed543a3e9e5f7/225/page-frame.html",
		"nonce":           nonce,
		"accept":          "application/json, text/plain, */*",
		"accept-encoding": "gzip, deflate, br",
		"accept-language": "zh-CN,zh;q=0.9",
		"accept-version":  version,
		"app-key":         s.conf.ClientConf.AppKey,
		"app-version":     s.conf.ClientConf.AppVersion,
		"cookieid":        s.conf.ClientConf.DeviceId,
		"deviceid":        s.conf.ClientConf.DeviceId,
		"origin":          "https://m.cdfmembers.com",
		"timestamp":       fmt.Sprintf("%d", time.Now().UnixMilli()),
		"user-agent":      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1",
		"ymt-pars":        ymt,
	}

	if queryParams == nil {
		queryParams = map[string]string{}
	}

	queryParams["AccessToken"] = s.conf.ClientConf.AccessToken
	queryParams["UserId"] = s.conf.ClientConf.UserId
	queryParams["DeviceId"] = s.conf.ClientConf.DeviceId

	queryParams["app-key"] = s.conf.ClientConf.AppKey
	queryParams["app-version"] = s.conf.ClientConf.AppVersion
	queryParams["accept-version"] = s.conf.ClientConf.AppVersion
	queryParams["nonce"] = nonce
	queryParams["deviceid"] = s.conf.ClientConf.DeviceId

	filterParams := map[string]string{}
	var filterKeys []string
	for k, v := range queryParams {
		if v != "" && v != "0" {
			filterParams[k] = v
			filterKeys = append(filterKeys, k)
		}
	}

	sort.Strings(filterKeys)
	signStr := ""
	for _, k := range filterKeys {
		signStr += k + filterParams[k]
	}

	sign := fmt.Sprintf("%x", md5.Sum([]byte(s.conf.ClientConf.Secret+signStr+s.conf.ClientConf.Secret)))
	headers["sign"] = sign

	if s.conf.Debug {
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
