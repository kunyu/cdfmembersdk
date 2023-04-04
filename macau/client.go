package macau

import (
	"crypto/md5"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/spf13/cast"
	"log"
	"reflect"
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
		SetTimeout(10 * time.Second)
	//SetRetryCount(2).
	//SetRetryWaitTime(5 * time.Second).
	//OnAfterResponse(func(client *resty.Client, response *resty.Response) error {
	//	if cfg.Log {
	//		reqLogger := logrus.Fields{
	//			"url":      response.Request.URL,
	//			"duration": response.Time().Seconds(),
	//			"method":   response.Request.Method,
	//			"status":   response.StatusCode(),
	//		}
	//		if response.Request.Method == "POST" {
	//			reqBody, _ := json.Marshal(response.Request.Body)
	//			reqLogger["requestBody"] = string(reqBody)
	//		}
	//		//reqLogger["requestHeaders"] = response.Request.Header
	//		//reqLogger["responseHeaders"] = response.Header()
	//		logrus.WithFields(reqLogger).Info()
	//	}
	//	return nil
	//})

	if cfg.Proxy != "" {
		client.SetProxy(cfg.Proxy)
	}
	if cfg.ClientConf == nil {
		cfg.ClientConf = &ClientConf{
			//AccessToken: "",
			DeviceId:   "c1ac51aaec6fd808bb87810bc89f5647",
			AppKey:     "600667208",
			MerchantId: "600667208",
			//UserId:     "500116448",
			AppVersion: "6.7.378",
			Secret:     "Y29tLnltYXRvdS50b255",
			//AppId:      "71",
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

func (s *Sdk) makeHeaders(version string, queryParams map[string]interface{}) map[string]string {
	requestId, _ := uuid.NewUUID()

	nonce := fmt.Sprintf("%x", md5.Sum([]byte(time.Now().Format(time.RFC3339))))
	ts := time.Now().UnixMilli()
	//nonce := "4CB0EA572D26CE2C016C5EA8F72D8F24"
	// sign = ed6dd0e4e9559cb260acaac2201a0628

	ymt := "format=json&network=wifi&client=mac&os=iOS13.1&machineName=iPhoneProMax&requestid=%s&language=zh_CN&yid=9adb0d6a-797f-43b1-8646-22b0c28a8af8&mchId=%s"
	//"format=json&accesstoken=&userid=%s&network=wifi&client=mac&os=macOS%2012.6.0&machineName=MacBookPro18%2C2&
	ymt = fmt.Sprintf(ymt, requestId, s.conf.ClientConf.MerchantId)

	headers := map[string]string{
		"referer":         "https://servicewechat.com/wx5bbe304d120bc668/128/page-frame.html",
		"nonce":           nonce,
		"accept":          "*/*",
		"accept-encoding": "gzip, deflate, br",
		"accept-language": "zh-CN,zh;q=0.9",
		"accept-version":  version,
		"app-key":         s.conf.ClientConf.AppKey,
		"app-version":     s.conf.ClientConf.AppVersion,
		"cookieid":        s.conf.ClientConf.DeviceId,
		"deviceid":        s.conf.ClientConf.DeviceId,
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
	allParams["DeviceId"] = s.conf.ClientConf.DeviceId

	allParams["app-key"] = s.conf.ClientConf.AppKey
	allParams["app-version"] = s.conf.ClientConf.AppVersion
	allParams["accept-version"] = version
	allParams["nonce"] = nonce
	allParams["deviceid"] = s.conf.ClientConf.DeviceId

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

	sign := fmt.Sprintf("%x", md5.Sum([]byte(s.conf.ClientConf.Secret+signStr+s.conf.ClientConf.Secret)))
	headers["sign"] = sign

	if s.conf.Debug {
		log.Printf("signStr: %s%s%s", s.conf.ClientConf.Secret, signStr, s.conf.ClientConf.Secret)
		log.Printf("sign:%s", sign)
	}
	//log.Printf("%+v", headers)

	return headers
}

func (s *Sdk) Get(uri string, params map[string]interface{}, resp interface{}, version string) error {
	params["DeviceId"] = s.conf.ClientConf.DeviceId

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

func (s *Sdk) Post(uri string, params map[string]interface{}, resp interface{}, version string) error {
	_, err := s.client.R().
		SetHeaders(s.makeHeaders(version, params)).
		SetQueryParams(map[string]string{"DeviceId": s.conf.ClientConf.DeviceId}).
		SetBody(params).SetResult(resp).Post(uri)
	return err
}
