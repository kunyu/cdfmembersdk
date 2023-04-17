package hkbeauty

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
)

type Sdk struct {
	*client.BaseSdk
}

func NewSdk(cfg *client.BaseSdkConf) *Sdk {
	cfg.ClientConf = &client.BaseClientConf{
		BaseUrl:    "https://api.cdfmembers.com/sqbuyer/api/",
		DeviceId:   "54d0e4222979d93eb25b08487e92ddff",
		AppKey:     "604158472",
		MerchantId: "604163145",
		AppVersion: "6.7.378",
		Secret:     "Y29tLnltYXRvdS50b255",
	}

	return &Sdk{
		client.NewSdk(cfg),
	}
}
