package hkbeauty

import (
	"fmt"
	"github.com/spf13/cast"
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
	"log"
)

func (s *Sdk) ProductDetail(productId string) (*client.ProductDetailResp, error) {
	req := map[string]interface{}{
		"productid":      productId,
		"tradingspecial": "-1",
		//"shareMchId":     s.conf.ClientConf.MerchantId,
	}

	resp := &client.ProductDetailResp{}

	err := s.Get("/prod/sqdetail", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductDesc(productId string) (*client.ProductDescResp, error) {
	req := map[string]interface{}{
		"productid": productId,
	}

	resp := &client.ProductDescResp{}

	err := s.Get("/prod/sqproductdescextra", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductExtra(productId string, brandId string) (*client.ProductExtraResp, error) {
	req := map[string]interface{}{
		"productId": productId,
		"brandId":   brandId,
	}

	resp := &client.ProductExtraResp{}

	err := s.Get("/prodextra/sqextrainfo", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) CategoryList() (*client.CategoryListResp, error) {
	req := map[string]interface{}{
		"sellerId": s.Conf.ClientConf.MerchantId,
	}

	resp := &client.CategoryListResp{}

	err := s.Get("/prod/shopcategorylist", req, resp, "3.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}

	for iLv1, lv1 := range resp.List {
		for iLv2, lv2 := range lv1.List {
			for iLv3, lv3 := range lv2.List {

				switch lv3.Link.LinkType {
				case 6: // category: []int
					resp.List[iLv1].List[iLv2].List[iLv3].Link.LinkValFixed = cast.ToIntSlice(resp.List[iLv1].List[iLv2].List[iLv3].Link.LinkVal)
					log.Printf("%+v", resp.List[iLv1].List[iLv2].List[iLv3].Link)
				case 5: // brand: int
					resp.List[iLv1].List[iLv2].List[iLv3].Link.LinkValFixed = []int{cast.ToInt(resp.List[iLv1].List[iLv2].List[iLv3].Link.LinkVal)}
					log.Printf("%+v", resp.List[iLv1].List[iLv2].List[iLv3].Link)
				}
			}
		}
	}

	return resp, err
}

func (s *Sdk) SearchCategory(req client.SearchCategoryReq) (*client.SearchResp, error) {
	resp := &client.SearchResp{}

	reqParams := map[string]interface{}{}
	reqParams["pageIndex"] = req.PageIndex
	reqParams["sortType"] = 1
	reqParams["partId"] = req.PartId
	if req.SortMode > 0 {
		reqParams["sortMode"] = req.SortMode
	}
	if req.Keyword != "" {
		reqParams["keyword"] = req.Keyword
	}

	reqParams["customFirstCategoryId"] = req.CustomFirstCategoryId
	reqParams["customSecondCategoryId"] = req.CustomSecondCategoryId
	reqParams["customThirdCategoryId"] = req.CustomThirdCategoryId

	err := s.Post("/nodesearch/sqsearch", reqParams, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) PromotionList(productId string) (*client.PromotionListResp, error) {
	req := map[string]interface{}{
		"productId": productId,
		"currency":  "HKD",
		//"notDemotion": false,
		"symbol": "HK$",
		//"effectActivityInfo": null,
		//"activityInfo": null,
		//"brandId": 10213,
		//"categoryId": 3022,
		//"masterCategoryId": 3004,
		//"thirdCategoryId": 1100,
		//"domestic": false,
		//"nationType": 1,
		//"tariffType": 1,
		//"tradingSpecial": 0
	}

	resp := &client.PromotionListResp{}

	err := s.Post("/prodpromo/getSellerInfo", req, resp, "1.0.0")

	if !resp.Success {
		return nil, fmt.Errorf("fail:%s", resp.Message)
	}
	return resp, err
}

func (s *Sdk) PromotionInfo(promotionId string, page int) (*client.PromotionInfoResp, error) {
	//https://m.cdfmembers.com/api/prod/shoppromotioninfo?pageIndex=1&promotionId=97090
	req := map[string]interface{}{
		"promotionId": promotionId,
		"pageIndex":   fmt.Sprintf("%d", page),
	}

	resp := &client.PromotionInfoResp{}

	err := s.Get("/prod/shoppromotioninfo", req, resp, "1.0.0")

	return resp, err
}
