package client

import (
	"crypto/md5"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	"log"
	"reflect"
	"sort"
	"time"
)

type BaseClientConf struct {
	BaseUrl     string
	AccessToken string
	DeviceId    string
	AppKey      string
	MerchantId  string
	UserId      string
	AppVersion  string
	Secret      string
	AppId       string
}

type BaseSdkConf struct {
	Proxy      string
	Debug      bool
	Log        bool
	ClientConf *BaseClientConf
}

type BaseSdk struct {
	Conf   *BaseSdkConf
	client *resty.Client
}

func NewSdk(cfg *BaseSdkConf) *BaseSdk {
	client := resty.New().
		SetContentLength(true).
		SetBaseURL(cfg.ClientConf.BaseUrl).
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
		cfg.ClientConf = &BaseClientConf{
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

	return &BaseSdk{
		client: client,
		Conf:   cfg,
	}
}

func (s *BaseSdk) makeHeaders(version string, queryParams map[string]interface{}) map[string]string {
	requestId, _ := uuid.NewUUID()

	nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))
	ts := time.Now().UnixMilli()
	//nonce := "4CB0EA572D26CE2C016C5EA8F72D8F24"
	// sign = ed6dd0e4e9559cb260acaac2201a0628

	ymt := "format=json&network=wifi&client=mac&os=iOS13.1&machineName=iPhoneProMax&requestid=%s&language=zh_CN&yid=9adb0d6a-797f-43b1-8646-22b0c28a8af8&mchId=%s"
	//"format=json&accesstoken=&userid=%s&network=wifi&client=mac&os=macOS%2012.6.0&machineName=MacBookPro18%2C2&
	ymt = fmt.Sprintf(ymt, requestId, s.Conf.ClientConf.MerchantId)
	ymt = "format=json&accesstoken=%s&userid=%s&network=wifi&client=mac&os=MacOS2015.5.0&machineName=MacBookPro18C3&requestid=%s&idfa=333cd50dcffe7a83972fa886b49c625b&imei=333cd50dcffe7a83972fa886b49c625b&language=zh_CN&yid=cb22b6da-6978-4869-8b86-0b4da038a709&mchId=%s&sid=619302384"
	ymt = fmt.Sprintf(ymt, s.Conf.ClientConf.AccessToken, s.Conf.ClientConf.UserId, requestId, s.Conf.ClientConf.MerchantId)

	headers := map[string]string{
		"referer":         "https://servicewechat.com/wx5bbe304d120bc668/128/page-frame.html",
		"nonce":           nonce,
		"accept":          "*/*",
		"accept-encoding": "gzip, deflate, br",
		"accept-language": "zh-CN,zh;q=0.9",
		"accept-version":  version,
		"app-key":         s.Conf.ClientConf.AppKey,
		"app-version":     s.Conf.ClientConf.AppVersion,
		"cookieid":        s.Conf.ClientConf.DeviceId,
		"deviceid":        s.Conf.ClientConf.DeviceId,
		"timestamp":       fmt.Sprintf("%d", ts),
		"user-agent":      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1",
		"ymt-pars":        ymt,
		"lang":            "zh_CN",
	}

	if queryParams == nil {
		queryParams = map[string]interface{}{}
	}

	allParams := map[string]string{}
	for k, v := range queryParams {
		re := reflect.TypeOf(v)
		switch re.Kind() {
		case reflect.Slice:
			fallthrough
		case reflect.Array:
			vv := reflect.ValueOf(v)
			l := vv.Len()
			for i := 0; i < l; i++ {
				allParams[fmt.Sprintf("%s[%d]", k, i)] = cast.ToString(vv.Index(i).Interface())
			}
		default:
			allParams[k] = cast.ToString(v)
		}
	}

	//allParams["AccessToken"] = ""
	//allParams["UserId"] = ""
	//allParams["Token"] = ""
	allParams["DeviceId"] = s.Conf.ClientConf.DeviceId

	allParams["app-key"] = s.Conf.ClientConf.AppKey
	allParams["app-version"] = s.Conf.ClientConf.AppVersion
	allParams["accept-version"] = version
	allParams["nonce"] = nonce
	allParams["deviceid"] = s.Conf.ClientConf.DeviceId

	filterParams := map[string]string{}
	var filterKeys []string

	for k, v := range allParams {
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

	sign := fmt.Sprintf("%x", md5.Sum([]byte(s.Conf.ClientConf.Secret+signStr+s.Conf.ClientConf.Secret)))
	headers["sign"] = sign

	if s.Conf.Debug {
		log.Printf("signStr: %s%s%s", s.Conf.ClientConf.Secret, signStr, s.Conf.ClientConf.Secret)
		log.Printf("sign:%s", sign)
	}
	//log.Printf("%+v", headers)

	return headers

}

func (s *BaseSdk) Get(uri string, params map[string]interface{}, resp interface{}, version string) error {
	params["DeviceId"] = s.Conf.ClientConf.DeviceId

	queryParams := map[string]string{}
	for k, v := range params {
		queryParams[k] = cast.ToString(v)
	}
	_, err := s.client.R().
		SetHeaders(s.makeHeaders(version, params)).
		SetQueryParams(queryParams).
		SetResult(resp).
		Get(uri)
	return err
}

func (s *BaseSdk) Post(uri string, params map[string]interface{}, resp interface{}, version string) error {
	_, err := s.client.R().
		SetHeaders(s.makeHeaders(version, params)).
		SetQueryParams(map[string]string{"DeviceId": s.Conf.ClientConf.DeviceId}).
		SetBody(params).SetResult(resp).Post(uri)
	return err
}
