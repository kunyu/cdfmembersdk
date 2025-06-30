package qianhai

import (
	"fmt"
	"gitlab.makingdreams101.cn/common/cdfmembersdk/client"
)

func (s *Sdk) ProductDetail(productId string) (*client.ProductDetailResp, error) {
	req := map[string]interface{}{
		"productid":      productId,
		"tradingspecial": "-1",
		"shareMchId":     s.Conf.ClientConf.MerchantId,
		"AccessToken":    s.Conf.ClientConf.AccessToken,
		"UserId":         s.Conf.ClientConf.UserId,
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

func (s *Sdk) PromotionList(productId string) (*client.PromotionListResp, error) {
	req := map[string]interface{}{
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

	resp := &client.PromotionListResp{}

	err := s.Post("/prodpromo/getSellerInfo", req, resp, "1.0.0")

	if !resp.Success {
		return nil, fmt.Errorf("fail:%s", resp.Message)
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
	return resp, err
}

func (s *Sdk) SearchCategory(req client.SearchCategoryReq) (*client.SearchResp, error) {
	resp := &client.SearchResp{}

	reqParams := map[string]interface{}{}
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

func (s *Sdk) GetPriceLow(req *client.GetPriceLowReq) (*client.GetPriceLowResp, error) {
	resp := &client.GetPriceLowResp{}

	err := s.Post("/prodpromo/getCatalogFuturePrice", map[string]interface{}{
		"futurePriceReqJson": req.FuturePriceReqJson,
	}, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
