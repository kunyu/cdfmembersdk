package cambodia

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

	res, err := sdk.ProductDetail("p15786333")
	if err != nil {
		t.Error(err)
	} else {
		log.Printf("%+v", res)
	}
}

func TestSdk_ProductDesc(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.ProductDesc("p15786333")
	if err != nil {
		t.Error(err)
	} else {
		log.Printf("%+v", res)
	}
}

func TestSdk_ProductExtra(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.ProductExtra("p15786333", "10123")
	if err != nil {
		t.Error(err)
	} else {
		log.Printf("%+v", res)
	}
}

//
//func TestSdk_PromotionList(t *testing.T) {
//	sdk := NewSdk(cfg)
//
//	res, err := sdk.PromotionList("p15665721")
//	if err != nil {
//		t.Error(err)
//	} else {
//		log.Printf("%+v", res)
//	}
//}
//
//func TestSdk_PromotionInfo(t *testing.T) {
//	sdk := NewSdk(cfg)
//
//	res, err := sdk.PromotionInfo("97090", 1)
//	if err != nil {
//		t.Error(err)
//	} else {
//		log.Printf("%+v", res)
//	}
//}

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

	res, err := sdk.SearchCategory(client.SearchCategoryReq{
		PageIndex:              1,
		PartId:                 "248748",
		CustomFirstCategoryId:  7264,
		CustomSecondCategoryId: 7265,
		CustomThirdCategoryId:  7266,
	})

	if err != nil {
		t.Error(err)
	} else {
		for _, li := range res.List {
			log.Println(li.Id, li.Name)
		}
	}

}

func TestSdk_SearchBrand(t *testing.T) {
	sdk := NewSdk(cfg)

	res, err := sdk.SearchCategory(client.SearchCategoryReq{
		PageIndex: 1,
		BrandList: []int{31421},
	})

	if err != nil {
		t.Error(err)
	} else {
		for _, li := range res.List {
			log.Println(li.Id, li.Name)
		}
	}

}
