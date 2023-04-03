package cdfmembersdk

import (
	"log"
	"testing"
)

var cfg = &SdkConf{
	//Proxy: "",
	Debug: true,
	ClientConf: &ClientConf{
		AccessToken: "D4163A6867FF99F42B321AF53E7E50081CAA8ADEA9207E4D5544E94E07F11C914C534414BE1577CAF8D006F32010160E5A093D6F186B274D",
		DeviceId:    "e0fb85cb42040fb385d5db1ea81dab1b",
		AppKey:      "500024716",
		MerchantId:  "500024716",
		UserId:      "500116448",
		AppVersion:  "6.7.302",
		Secret:      "Y29tLnltYXRvdS50b255",
		AppId:       "71",
	},
}

func TestSdk_ProductDetail(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.ProductDetail("p15695809")
	log.Printf("%+v %+v", res, err)
}

func TestSdk_ProductDesc(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.ProductDesc("p15695809")
	log.Printf("%+v %+v", res, err)
}
func TestSdk_ProductExtra(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.ProductExtra("p15695809", "10085")
	log.Printf("%+v %+v", res, err)
}

func TestSdk_PromotionList(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.PromotionList("p15631528")
	log.Printf("%+v %+v", res, err)
}

func TestSdk_PromotionInfo(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.PromotionInfo("97090", 1)
	log.Printf("%+v %+v", res, err)
}

func TestSdk_CategoryList(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.CategoryList()
	log.Printf("%d %s %+v", res.List[0].CategoryId, res.List[0].CategoryName, err)
}

func TestSdk_SearchCategory(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.SearchCategory(SearchCategoryReq{
		PageIndex:              1,
		CustomFirstCategoryId:  4455,
		CustomSecondCategoryId: 4456,
		CustomThirdCategoryId:  4457,
		PartId:                 "72091",
	})

	log.Printf("%+v %+v", res, err)
}
