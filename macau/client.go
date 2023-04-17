package macau

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
)

type Sdk struct {
	*client.BaseSdk
}

func NewSdk(cfg *client.BaseSdkConf) *Sdk {
	cfg.ClientConf = &client.BaseClientConf{
		BaseUrl:    "https://api.cdfmembers.com/sqbuyer/api/",
		DeviceId:   "c1ac51aaec6fd808bb87810bc89f5647",
		AppKey:     "600667208",
		MerchantId: "600667208",
		AppVersion: "6.7.378",
		Secret:     "Y29tLnltYXRvdS50b255",
	}

	return &Sdk{
		client.NewSdk(cfg),
	}
}
