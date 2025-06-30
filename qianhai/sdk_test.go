package qianhai

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
	"log"
	"testing"
)

var cfg = &client.BaseSdkConf{
	//Proxy: "",
	Debug: true,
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

	res, err := sdk.PromotionList("p15878357")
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

	res, err := sdk.SearchCategory(client.SearchCategoryReq{
		PageIndex:              1,
		CustomFirstCategoryId:  4455,
		CustomSecondCategoryId: 4456,
		CustomThirdCategoryId:  4457,
		PartId:                 "72091",
	})

	log.Printf("%+v %+v", res, err)
}
