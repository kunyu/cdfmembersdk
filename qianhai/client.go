package qianhai

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
)

type Sdk struct {
	*client.BaseSdk
}

func NewSdk(cfg *client.BaseSdkConf) *Sdk {
	cfg.ClientConf = &client.BaseClientConf{
		BaseUrl:     "https://api.cdfmembers.com/sqbuyer/api/",
		AccessToken: "D4163A6867FF99F42B321AF53E7E50081CAA8ADEA9207E4D5544E94E07F11C914C534414BE1577CAF8D006F32010160E5A093D6F186B274D",
		DeviceId:    "e0fb85cb42040fb385d5db1ea81dab1b",
		AppKey:      "500024716",
		MerchantId:  "500024716",
		UserId:      "500116448",
		AppVersion:  "6.8.630",
		Secret:      "Y29tLnltYXRvdS50b255",
		AppId:       "71",
	}

	return &Sdk{
		client.NewSdk(cfg),
	}
}
