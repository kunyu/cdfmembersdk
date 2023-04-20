package cambodia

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
		"shareMchId":     s.Conf.ClientConf.MerchantId,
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
	reqParams["pageIndex"] = fmt.Sprintf("%d", req.PageIndex)
	reqParams["refreshProduct"] = "true"
	reqParams["partId"] = req.PartId
	reqParams["customFirstCategoryId"] = fmt.Sprintf("%d", req.CustomFirstCategoryId)
	reqParams["customSecondCategoryId"] = fmt.Sprintf("%d", req.CustomSecondCategoryId)
	reqParams["customThirdCategoryId"] = fmt.Sprintf("%d", req.CustomThirdCategoryId)
	if len(req.BrandList) > 0 {
		reqParams["brandList"] = req.BrandList
	}
	err := s.Post("/nodesearch/sqsearch", reqParams, resp, "1.0.0")

	if resp.Status != 0 {
		return nil, fmt.Errorf("fail:%s", resp.Msg)
	}
	return resp, err
}
