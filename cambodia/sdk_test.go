package cambodia

import (
	"gitlab.makingdreams101.cn/common/cdfmembersdk/types"
	"log"
	"testing"
)

var cfg = &SdkConf{
	//Proxy: "",
	//Debug: true,
}

//	func TestSdk_ProductDetail(t *testing.T) {
//		sdk := NewSdk(cfg)
//
//		res, err := sdk.ProductDetail("p15671396")
//		if err != nil {
//			t.Error(err)
//		} else {
//			log.Printf("%+v", res)
//		}
//	}
//
//	func TestSdk_ProductDesc(t *testing.T) {
//		sdk := NewSdk(cfg)
//
//		res, err := sdk.ProductDesc("p15665721")
//		if err != nil {
//			t.Error(err)
//		} else {
//			log.Printf("%+v", res)
//		}
//	}
//
//	func TestSdk_ProductExtra(t *testing.T) {
//		sdk := NewSdk(cfg)
//
//		res, err := sdk.ProductExtra("p15665721", "10085")
//		if err != nil {
//			t.Error(err)
//		} else {
//			log.Printf("%+v", res)
//		}
//	}
//
//	func TestSdk_PromotionList(t *testing.T) {
//		sdk := NewSdk(cfg)
//
//		res, err := sdk.PromotionList("p15665721")
//		if err != nil {
//			t.Error(err)
//		} else {
//			log.Printf("%+v", res)
//		}
//	}
//
//	func TestSdk_PromotionInfo(t *testing.T) {
//		sdk := NewSdk(cfg)
//
//		res, err := sdk.PromotionInfo("97090", 1)
//		if err != nil {
//			t.Error(err)
//		} else {
//			log.Printf("%+v", res)
//		}
//	}
func TestSdk_CategoryList(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.CategoryList()
	if err != nil {
		t.Error(err)
	} else {
		log.Printf("%+v", res)
	}
}

func TestSdk_SearchCategory(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.SearchCategory(types.SearchCategoryReq{
		PageIndex:         1,
		ThirdCategoryList: []int{2243},
	})

	if err != nil {
		t.Error(err)
	} else {
		log.Printf("%+v", res)
	}

}
