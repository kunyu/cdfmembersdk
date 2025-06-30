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

	res, err := sdk.ProductDetail("p5762743")
	log.Printf("%+v %+v", res, err)
	resp, err := sdk.GetPriceLow(&client.GetPriceLowReq{FuturePriceReqJson: res.Skus[0].FuturePriceReqJson})
	if err != nil {
		t.Error(err)
	} else {
		t.Log(resp)
	}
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

func TestSdk_GetPriceLow(t *testing.T) {
	sdk := NewSdk(cfg)
	resp, err := sdk.GetPriceLow(&client.GetPriceLowReq{
		FuturePriceReqJson: "5690EA2E09DBBDFFEE4AEE0D0FFD1349698752C35DEE6B7AFB8982802682D255E45C4A4E965CE33086EAA71FDF5ACBF47C58966A50C549227F59EC81F95B9AF7F86CD5B4E488902E7CDE990394CB8FB8AEB2C15846D472848FCD4DBB54A20D68D061BE5F1185A96375CCF9E156AA385BEE198148680EF52C0B0AB93762E193D67877C414F5E1915BFFA1CDC470E90FEA0567AC50394B6AD6210BF124FACD1959A51027D362CA6E5E6F4AC8C03547DD49B69A5C5E7D4C7BB973B8760D91715EFC4B2AE58F310136C42DB1D5CB296256033B74C043D1F9367BC34924402D41C70FAE77605A40D5EB77A64C6511186F1B3D6F38E5782E7870DB62AC2DB0B37381F6845CE29B4AAABCABB924D54126A62ED6FF9D24B8F78FBA317D4B87D13950CA8D3D5D8C0EFD82B142C6792BF8A24D83E8C86286468B56B2365FEE7C7B24EC031AA22C0F444305913E3429ADF70186542D8C4629F9FF666794E669B405A0932D7355D55532C1FBB9019E09B478D379EF77CF596F7C73F42DD14F69A2336F84E91C63561CA5ABF0F04525CA711CA84591365A02267FD7727CD322F680DC964EA1A1D0C3FB0D1CD920FE838075857284F7A2985B1C80378FB9B65F8944834FEAAB95B459E57AAA31D6BB7D199C398B8D2281",
	})
	if err != nil {
		t.Error(err.Error())
	} else {
		t.Log(resp)
	}
}
