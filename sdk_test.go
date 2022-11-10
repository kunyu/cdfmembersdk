package cdfmembersdk

import (
	"log"
	"testing"
)

var cfg = &SdkConf{
	Proxy: "",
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

func TestSdk_CategoryList(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.CategoryList()
	log.Printf("%+v %+v", res, err)
}

func TestSdk_SearchCategory(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.SearchCategory("4486", "4487", "4488", "72091", 1)

	log.Printf("%+v %+v", res, err)
}
