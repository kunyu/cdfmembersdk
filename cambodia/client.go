package cambodia

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
)

type Sdk struct {
	*client.BaseSdk
}

func NewSdk(cfg *client.BaseSdkConf) *Sdk {
	cfg.ClientConf = &client.BaseClientConf{
		BaseUrl:    "https://web.cdfgkhm.com/api/",
		DeviceId:   "0c016b8f-a26a-ac00-a926-f32f3fefe87a",
		AppKey:     "h5sqBuyer_605717329",
		MerchantId: "605717329",
		AppVersion: "6.6.90",
		Secret:     "Y29tLnltYXRvdS50b255",
	}

	return &Sdk{
		client.NewSdk(cfg),
	}
}
