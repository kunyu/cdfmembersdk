package macau

import (
	"fmt"
	"github.com/spf13/cast"
	"gitlab.makingdreams101.cn/common/cdfmembersdk/types"
	"log"
)

func (s *Sdk) ProductDetail(productId string) (*types.ProductDetailResp, error) {
	req := map[string]string{
		"productid":      productId,
		"tradingspecial": "-1",
		"shareMchId":     s.conf.ClientConf.MerchantId,
	}

	resp := &types.ProductDetailResp{}

	err := s.Get("/prod/sqdetail", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductDesc(productId string) (*types.ProductDescResp, error) {
	req := map[string]string{
		"productid": productId,
	}

	resp := &types.ProductDescResp{}

	err := s.Get("/prod/sqproductdescextra", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) ProductExtra(productId string, brandId string) (*types.ProductExtraResp, error) {
	req := map[string]string{
		"productId": productId,
		"brandId":   brandId,
	}

	resp := &types.ProductExtraResp{}

	err := s.Get("/prodextra/sqextrainfo", req, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}

func (s *Sdk) PromotionInfo(promotionId string, page int) (*types.PromotionInfoResp, error) {
	//https://m.cdfmembers.com/api/prod/shoppromotioninfo?pageIndex=1&promotionId=97090
	req := map[string]string{
		"promotionId": promotionId,
		"pageIndex":   fmt.Sprintf("%d", page),
	}

	resp := &types.PromotionInfoResp{}

	err := s.Get("/prod/shoppromotioninfo", req, resp, "1.0.0")

	return resp, err
}

func (s *Sdk) PromotionList(productId string) (*types.PromotionListResp, error) {
	req := map[string]string{
		"productId": productId,
		"currency":  "CNY",
		//"notDemotion": false,
		"symbol": "¥",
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

	resp := &types.PromotionListResp{}

	err := s.Post("/prodpromo/getSellerInfo", req, resp, "1.0.0")

	if !resp.Success {
		return nil, fmt.Errorf("fail:%s", resp.Message)
	}
	return resp, err
}

func (s *Sdk) CategoryList() (*types.CategoryListResp, error) {
	req := map[string]string{
		"sellerId": s.conf.ClientConf.MerchantId,
	}

	resp := &types.CategoryListResp{}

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

func (s *Sdk) SearchCategory(req types.SearchCategoryReq) (*types.SearchResp, error) {
	resp := &types.SearchResp{}

	reqParams := map[string]string{}
	reqParams["pageIndex"] = fmt.Sprintf("%d", req.PageIndex)
	reqParams["refreshProduct"] = "true"
	reqParams["partId"] = req.PartId
	reqParams["customFirstCategoryId"] = fmt.Sprintf("%d", req.CustomFirstCategoryId)
	reqParams["customSecondCategoryId"] = fmt.Sprintf("%d", req.CustomSecondCategoryId)
	reqParams["customThirdCategoryId"] = fmt.Sprintf("%d", req.CustomThirdCategoryId)

	err := s.Post("/nodesearch/sqsearch", reqParams, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
