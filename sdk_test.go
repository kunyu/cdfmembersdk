package cdfmembersdk

import (
	"log"
	"testing"
)

var cfg = &SdkConf{
	//Proxy: "",
	//Debug: true,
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

func TestSdk_CategoryList(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.CategoryList()
	log.Printf("%d %s %+v", res.List[0].CategoryId, res.List[0].CategoryName, err)
}

func TestSdk_SearchCategory(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.SearchCategory(SearchCategoryReq{
		PageIndex:              1,
		RefreshProduct:         true,
		CustomFirstCategoryId:  3001,
		CustomSecondCategoryId: 3042,
		CustomThirdCategoryId:  3144,
		PartId:                 "72091",
	})

	log.Printf("%+v %+v", res, err)
}
