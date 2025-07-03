package client

type baseResp struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
}

type SearchCategoryReq struct {
	PageIndex int `json:"pageIndex"`
	//RefreshProduct         bool   `json:"refreshProduct"`
	CustomFirstCategoryId  int    `json:"customFirstCategoryId"`
	CustomSecondCategoryId int    `json:"customSecondCategoryId"`
	CustomThirdCategoryId  int    `json:"customThirdCategoryId"`
	PartId                 string `json:"partId"`
	ThirdCategoryList      []int  `json:"thirdCategoryList"`
	SortType               int    `json:"sortType"`
	SortMode               int    `json:"sortMode"`
	Keyword                string `json:"keyword"`
	BrandList              []int  `json:"brandList"`
}

type SearchResp struct {
	baseResp
	Count      int `json:"count"`
	FilterList struct {
		BrandList []struct {
			Id   int    `json:"id"`
			Name string `json:"name"`
		} `json:"brandList"`
		CategoryList []struct {
			Id              int    `json:"id"`
			Name            string `json:"name"`
			SubCategoryList []struct {
				Id   int    `json:"id"`
				Name string `json:"name"`
			} `json:"subCategoryList"`
		} `json:"categoryList"`
	} `json:"filterList"`
	SelectedList struct {
		BrandList    interface{} `json:"brandList"`
		CategoryList []int       `json:"categoryList"`
	} `json:"selectedList"`
	List []struct {
		//ProductId          string        `json:"productId"` 部分没有这个字段
		ActivityId         int           `json:"activityId"`
		ActivityStock      int           `json:"activityStock"`
		ActivityType       int           `json:"activityType"`
		ActivityStatus     int           `json:"activityStatus"`
		DiscountInfo       string        `json:"discountInfo,omitempty"`
		PromotionInfo      interface{}   `json:"promotionInfo"`
		Discount           float64       `json:"discount"`
		ActivityDiscount   interface{}   `json:"activityDiscount"`
		FlashDiscountType  *int          `json:"flashDiscountType"`
		PriceType          int           `json:"priceType"`
		Price              float64       `json:"price"`
		VipPrice           float64       `json:"vipPrice"`
		MemberLevel        interface{}   `json:"memberLevel"`
		MemberLevelPic     interface{}   `json:"memberLevelPic"`
		MemberGrade        interface{}   `json:"memberGrade"`
		OriginalPrice      float64       `json:"originalPrice"`
		DesignConfig       interface{}   `json:"designConfig"`
		Stock              int           `json:"stock"`
		ShowSaleOut        bool          `json:"showSaleOut"`
		Symbol             string        `json:"symbol"`
		CatalogCount       int           `json:"catalogCount"`
		Id                 string        `json:"id"`
		Name               string        `json:"name"`
		Pic                string        `json:"pic"`
		Domestic           bool          `json:"domestic"`
		HideBorder         bool          `json:"hideBorder"`
		ShipperId          int           `json:"shipperId"`
		NationType         int           `json:"nationType"`
		TariffType         int           `json:"tariffType"`
		ValidStart         string        `json:"validStart"`
		DataType           int           `json:"dataType"`
		GuessActivity      interface{}   `json:"guessActivity"`
		ImageWatermarkList []interface{} `json:"imageWatermarkList"`
		SpecialTagPic      string        `json:"specialTagPic"`
		ShowCollect        bool          `json:"showCollect"`
		Collect            bool          `json:"collect"`
		SpendBackCoupons   bool          `json:"spendBackCoupons"`
		BrandId            int           `json:"brandId"`
		MasterCategoryId   int           `json:"masterCategoryId"`
		CategoryId         int           `json:"categoryId"`
		ThirdCategoryId    int           `json:"thirdCategoryId"`
		BrandLogoUrl       string        `json:"brandLogoUrl"`
		TradeIsolation     bool          `json:"tradeIsolation"`
		MarketAmount       float64       `json:"marketAmount,omitempty"`
	} `json:"list"`
	SearchResult struct {
		PageIndex         interface{} `json:"pageIndex"`
		Type              int         `json:"type"`
		Desc              interface{} `json:"desc"`
		RecWords          interface{} `json:"recWords"`
		BrandIds          interface{} `json:"brandIds"`
		SecondCategoryIds interface{} `json:"secondCategoryIds"`
		ThirdCategoryIds  interface{} `json:"thirdCategoryIds"`
	} `json:"searchResult"`
	BrandInfoList interface{} `json:"brandInfoList"`
	ActivityInfo  interface{} `json:"activityInfo"`
}

type CategoryListResp struct {
	baseResp
	List []struct {
		CategoryId   int    `json:"categoryId"`
		CategoryName string `json:"categoryName"`
		IsBrand      int    `json:"isBrand"`
		PartId       int    `json:"partId,omitempty"`
		List         []struct {
			Name           string `json:"name,omitempty"`
			ShowRule       int    `json:"showRule,omitempty"`
			BrandLanguage  int    `json:"brandLanguage,omitempty"`
			AnchorNav      int    `json:"anchorNav,omitempty"`
			ShowBrandIcon  int    `json:"showBrandIcon,omitempty"`
			ShowPromotePic int    `json:"showPromotePic,omitempty"`
			List           []struct {
				Name     string `json:"name,omitempty"`
				Sort     int    `json:"sort,omitempty"`
				SortType int    `json:"sortType,omitempty"`
				List     []struct {
					BrandId     int     `json:"brandId"`
					FirstWord   *string `json:"firstWord"`
					BrandName   string  `json:"brandName"`
					BrandNameEn string  `json:"brandNameEn"`
					BrandNameCn string  `json:"brandNameCn"`
					Pic         string  `json:"pic"`
					Sort        *int    `json:"sort"`
				} `json:"list,omitempty"`
				Total        int    `json:"total,omitempty"`
				CategoryId   int    `json:"categoryId,omitempty"`
				CategoryName string `json:"categoryName,omitempty"`
				IsBrand      int    `json:"isBrand,omitempty"`
				Pic          string `json:"pic,omitempty"`
				Link         struct {
					LinkType     int         `json:"linkType"`
					LinkVal      interface{} `json:"linkVal,omitempty"`
					LinkValFixed []int       `json:"linkValFixed,omitempty"`
					LinkText     string      `json:"linkText,omitempty"`
					Desc         string      `json:"desc,omitempty"`
				} `json:"link,omitempty"`
				Custom bool `json:"custom,omitempty"`
			} `json:"list"`
			CategoryId   int    `json:"categoryId,omitempty"`
			CategoryName string `json:"categoryName,omitempty"`
			IsBrand      int    `json:"isBrand,omitempty"`
			Link         struct {
			} `json:"link,omitempty"`
			Custom bool `json:"custom,omitempty"`
		} `json:"list"`
		Link struct {
		} `json:"link"`
		Custom bool `json:"custom"`
		Banner struct {
			PicUrl   string      `json:"picUrl"`
			LinkType int         `json:"linkType"`
			LinkVal  interface{} `json:"linkVal"`
			LinkText string      `json:"linkText"`
			Desc     string      `json:"desc"`
		} `json:"banner,omitempty"`
	} `json:"list"`
	StyleType int  `json:"styleType"`
	PartId    int  `json:"partId"`
	ShowBrand bool `json:"showBrand"`
	AnchorNav int  `json:"anchorNav"`
	ShowLarge bool `json:"showLarge"`
}

type ProductDetailResp struct {
	baseResp
	ActivityInfo struct {
		Price                  []float64   `json:"price"`
		FlashDiscountType      int         `json:"flashDiscountType"`
		Discount               []float64   `json:"discount"`
		CouponUseType          int         `json:"couponUseType"`
		PromotionUseType       int         `json:"promotionUseType"`
		UseType                interface{} `json:"useType"`
		Remind                 int         `json:"remind"`
		EndTime                int         `json:"endTime"`
		ShipDays               int         `json:"shipDays"`
		Design                 interface{} `json:"design"`
		Notice                 interface{} `json:"notice"`
		CanOriginalPriceBuy    bool        `json:"canOriginalPriceBuy"`
		ConditionType          int         `json:"conditionType"`
		ShowInbuyWatermark     bool        `json:"showInbuyWatermark"`
		LotteryState           int         `json:"lotteryState"`
		Description            []string    `json:"description"`
		State                  int         `json:"state"`
		ActivityUrl            string      `json:"activityUrl"`
		JoinDesc               interface{} `json:"joinDesc"`
		IntroUrl               interface{} `json:"introUrl"`
		RemainTime             int         `json:"remainTime"`
		RemainTimeDesc         string      `json:"remainTimeDesc"`
		RemainTimeTitle        string      `json:"remainTimeTitle"`
		SpecialRemainTimeTitle string      `json:"specialRemainTimeTitle"`
		Great                  bool        `json:"great"`
		EarnestDesc            interface{} `json:"earnestDesc"`
		FinalPayDesc           interface{} `json:"finalPayDesc"`
		EarnestCountDesc       interface{} `json:"earnestCountDesc"`
		Type                   int         `json:"type"`
		CountDown              bool        `json:"countDown"`
		ActivityId             int         `json:"activityId"`
		StockType              interface{} `json:"stockType"`
		IsSpecial              bool        `json:"isSpecial"`
	} `json:"activityInfo"`
	Skus []struct {
		SubsidyPrice         float64     `json:"subsidyPrice"`
		VipPrice             float64     `json:"vipPrice"`
		FuturePriceReqJson   string      `json:"futurePriceReqJson"`
		SkuId                string      `json:"skuId"`
		StockStatus          int         `json:"stockStatus"`
		EffectivePeriod      interface{} `json:"effectivePeriod"`
		Attr                 interface{} `json:"attr"`
		InActivity           int         `json:"inActivity"`
		ActivityPrice        float64     `json:"activityPrice"`
		SubsidyExchangePrice float64     `json:"subsidyExchangePrice"`
		VipExchangePrice     float64     `json:"vipExchangePrice"`
		CustomLimitedDesc    interface{} `json:"customLimitedDesc"`
		Default              bool        `json:"default"`
		Id                   string      `json:"id"`
		Properties           []struct {
			Key         string `json:"key"`
			Value       string `json:"value"`
			Pic         string `json:"pic"`
			OriginalPic string `json:"originalPic"`
			Type        int    `json:"type"`
			IsRecommend bool   `json:"isRecommend"`
		} `json:"properties"`
		Stock                int         `json:"stock"`
		StockDesc            string      `json:"stockDesc"`
		Price                float64     `json:"price"`
		Type                 int         `json:"type"`
		Original             float64     `json:"original"`
		PreSaleDesc          string      `json:"preSaleDesc"`
		LimitedNumber        int         `json:"limitedNumber"`
		DeliveryType         int         `json:"deliveryType"`
		InstalmentsInfo      interface{} `json:"instalmentsInfo"`
		InstalmentsList      interface{} `json:"instalmentsList"`
		JoinPlatformDiscount bool        `json:"joinPlatformDiscount"`
		Earnest              int         `json:"earnest"`
		EarnestPromotions    int         `json:"earnestPromotions"`
		IsDefault            bool        `json:"isDefault"`
		RebateAmount         float64     `json:"rebateAmount"`
		ExchangePrice        float64     `json:"exchangePrice"`
		Pic                  interface{} `json:"pic"`
		OriginalPic          interface{} `json:"originalPic"`
		LimitNum             int         `json:"limitNum"`
		IsPreSale            bool        `json:"isPreSale"`
	} `json:"skus"`
	GroupInfo                  interface{} `json:"groupInfo"`
	RootUserId                 int         `json:"rootUserId"`
	NewCusActivityInfo         interface{} `json:"newCusActivityInfo"`
	VipActivityInfo            interface{} `json:"vipActivityInfo"`
	EffectActivityInfo         interface{} `json:"effectActivityInfo"`
	MinOrderNum                int         `json:"minOrderNum"`
	MarketAmount               interface{} `json:"marketAmount"`
	MarketAmountTitle          interface{} `json:"marketAmountTitle"`
	ServiceFee                 interface{} `json:"serviceFee"`
	SubTitle                   string      `json:"subTitle"`
	TravelerProduct            bool        `json:"travelerProduct"`
	PointsTitle                interface{} `json:"pointsTitle"`
	NotInvolvedPointsDeduction int         `json:"notInvolvedPointsDeduction"`
	NotInvolvedPointsPresented int         `json:"notInvolvedPointsPresented"`
	WarehouseName              string      `json:"warehouseName"`
	StockStatus                int         `json:"stockStatus"`
	DeliveryTypeDesc           string      `json:"deliveryTypeDesc"`
	ShowSaleOut                bool        `json:"showSaleOut"`
	EffectivePeriod            interface{} `json:"effectivePeriod"`
	Attr                       interface{} `json:"attr"`
	AreaDiscountInfo           interface{} `json:"areaDiscountInfo"`
	Domestic                   bool        `json:"domestic"`
	NationType                 int         `json:"nationType"`
	HideBorder                 bool        `json:"hideBorder"`
	ImageWatermarkList         interface{} `json:"imageWatermarkList"`
	TagList                    interface{} `json:"tagList"`
	MemberGrade                interface{} `json:"memberGrade"`
	HideShare                  bool        `json:"hideShare"`
	SaleChannel                int         `json:"saleChannel"`
	ShopDetailDto              interface{} `json:"shopDetailDto"`
	VipNotCanBuyGroup          struct {
		InGroup            bool        `json:"inGroup"`
		GroupStatus        int         `json:"groupStatus"`
		NextCanBuyVipLevel interface{} `json:"nextCanBuyVipLevel"`
		NextCanBuyVipName  interface{} `json:"nextCanBuyVipName"`
		NextCanBuyDesc     interface{} `json:"nextCanBuyDesc"`
		Vip                bool        `json:"vip"`
		IsVip              bool        `json:"isVip"`
	} `json:"vipNotCanBuyGroup"`
	InQualificationsGroup bool        `json:"inQualificationsGroup"`
	TradingSpecial        int         `json:"tradingSpecial"`
	SpecialContentList    interface{} `json:"specialContentList"`
	ShipperId             int         `json:"shipperId"`
	Id                    string      `json:"id"`
	Title                 string      `json:"title"`
	Description           string      `json:"description"`
	Pics                  []string    `json:"pics"`
	PutawayTime           int64       `json:"putawayTime"`
	ExpireTime            int64       `json:"expireTime"`
	State                 int         `json:"state"`
	ProductType           int         `json:"productType"`
	TariffType            int         `json:"tariffType"`
	DeliveryType          int         `json:"deliveryType"`
	RefundType            int         `json:"refundType"`
	SellerId              int         `json:"sellerId"`
	Price                 struct {
		PriceDiscount                  float64       `json:"priceDiscount"`
		PriceDiscountType              int           `json:"priceDiscountType"`
		SubsidyExchangePrice           []interface{} `json:"subsidyExchangePrice"`
		VipExchangePrice               []interface{} `json:"vipExchangePrice"`
		LowestVipLevelMinPrice         []interface{} `json:"lowestVipLevelMinPrice"`
		LowestVipLevelMinExchangePrice []interface{} `json:"lowestVipLevelMinExchangePrice"`
		VipActivityId                  int           `json:"vipActivityId"`
		EffectActivityId               int           `json:"effectActivityId"`
		Original                       []float64     `json:"original"`
		Interval                       []float64     `json:"interval"`
		SubsidyPrice                   []float64     `json:"subsidyPrice"`
		VipPrice                       []float64     `json:"vipPrice"`
		Type                           int           `json:"type"`
		Earnest                        int           `json:"earnest"`
		EarnestPromotions              int           `json:"earnestPromotions"`
		Symbol                         string        `json:"symbol"`
		Exchange                       []float64     `json:"exchange"`
		Foreign                        bool          `json:"foreign"`
		KoreaDutyFree                  bool          `json:"koreaDutyFree"`
		OriginalSymbol                 string        `json:"originalSymbol"`
		OriginalExchange               []float64     `json:"originalExchange"`
		OriginalForeign                bool          `json:"originalForeign"`
		Discount                       []float64     `json:"discount"`
		Duty                           []float64     `json:"duty"`
		DutyExchange                   []float64     `json:"dutyExchange"`
		Currency                       string        `json:"currency"`
		DutyFreeDesc                   string        `json:"dutyFreeDesc"`
	} `json:"price"`
	Stock                 int         `json:"stock"`
	LimitedNumber         int         `json:"limitedNumber"`
	Comments              interface{} `json:"comments"`
	QaCommentInfo         interface{} `json:"qaCommentInfo"`
	PayMode               int         `json:"payMode"`
	CanAddShoppingCart    bool        `json:"canAddShoppingCart"`
	CanPreAddShoppingCart bool        `json:"canPreAddShoppingCart"`
	PicList               []struct {
		Original string `json:"original"`
		Small    string `json:"small"`
	} `json:"picList"`
	HasMoreDesc        bool          `json:"hasMoreDesc"`
	FreightDesc        string        `json:"freightDesc"`
	CouponUseLimitType int           `json:"couponUseLimitType"`
	BrandId            int           `json:"brandId"`
	Intro              string        `json:"intro"`
	StockDesc          string        `json:"stockDesc"`
	LoginShowPrice     bool          `json:"loginShowPrice"`
	SizePicList        []interface{} `json:"sizePicList"`
	DeliveryList       []struct {
		DeliveryType        int         `json:"deliveryType"`
		TransitTime         interface{} `json:"transitTime"`
		FreightDesc         string      `json:"freightDesc"`
		TransitTimeDesc     interface{} `json:"transitTimeDesc"`
		PackageDeliveryType int         `json:"packageDeliveryType"`
		IsRecommend         bool        `json:"isRecommend"`
	} `json:"deliveryList"`
	DispatchFrom         string      `json:"dispatchFrom"`
	PreSaleNotice        string      `json:"preSaleNotice"`
	VideoInfo            interface{} `json:"videoInfo"`
	InstalmentsInfo      interface{} `json:"instalmentsInfo"`
	InstalmentsList      interface{} `json:"instalmentsList"`
	InstalmentsNotice    interface{} `json:"instalmentsNotice"`
	CoinTimes            int         `json:"coinTimes"`
	PlatformDiscountInfo interface{} `json:"platformDiscountInfo"`
	CouponDiscountInfo   interface{} `json:"couponDiscountInfo"`
	PId                  int         `json:"pId"`
	MasterCategoryId     int         `json:"masterCategoryId"`
	CategoryId           int         `json:"categoryId"`
	ThirdCategoryId      int         `json:"thirdCategoryId"`
	RebateLabel          interface{} `json:"rebateLabel"`
	FlagshipInfo         interface{} `json:"flagshipInfo"`
	RecomReason          interface{} `json:"recomReason"`
	Popularize           bool        `json:"popularize"`
	DeliveryPattern      struct {
		ExpressDelivery bool `json:"expressDelivery"`
		CollectionGoods bool `json:"collectionGoods"`
	} `json:"deliveryPattern"`
	IsReplay         bool   `json:"isReplay"`
	IsNoReasonReturn bool   `json:"isNoReasonReturn"`
	IsPspProduct     bool   `json:"isPspProduct"`
	Src              string `json:"____src"`
	SellerInfo       struct {
		Avatar       string `json:"avatar"`
		Id           int    `json:"id"`
		Name         string `json:"name"`
		Flag         string `json:"flag"`
		CountryName  string `json:"countryName"`
		Status       int    `json:"status"`
		ExchangeDesc string `json:"exchangeDesc"`
	} `json:"sellerInfo"`
}

type ProductDescResp struct {
	baseResp
	ModuleList []struct {
		Title            string         `json:"title"`
		SubTitle         interface{}    `json:"subTitle"`
		ModuleType       int            `json:"moduleType"`
		Text             string         `json:"text"`
		PicList          []string       `json:"picList"`
		PropertyList     []PropertyInfo `json:"propertyList"`
		MixedContentList interface{}    `json:"mixedContentList"`
	} `json:"moduleList"`
	Src string `json:"____src"`
}

type PropertyInfo struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ProductExtraResp struct {
	baseResp
	List []struct {
		Id                        string      `json:"id"`
		State                     int         `json:"state"`
		DeliveryType              int         `json:"deliveryType"`
		PriceType                 int         `json:"priceType"`
		MarketPrice               int         `json:"marketPrice"`
		Stock                     int         `json:"stock"`
		Pic                       string      `json:"pic"`
		ProductType               int         `json:"productType"`
		TariffType                int         `json:"tariffType"`
		SellerInfo                interface{} `json:"sellerInfo"`
		Version                   string      `json:"version"`
		CoinTimes                 interface{} `json:"coinTimes"`
		RebateAmount              int         `json:"rebateAmount"`
		InstalmentTag             interface{} `json:"instalmentTag"`
		ExchangePrice             int         `json:"exchangePrice"`
		Symbol                    string      `json:"symbol"`
		Foreign                   bool        `json:"foreign"`
		DiscountInfo              string      `json:"discountInfo"`
		PromotionInfo             interface{} `json:"promotionInfo"`
		MarketAmount              *int        `json:"marketAmount"`
		MarketAmountTitle         *string     `json:"marketAmountTitle"`
		MarketPriceSymbol         interface{} `json:"marketPriceSymbol"`
		StockStatus               int         `json:"stockStatus"`
		ShowSaleOut               bool        `json:"showSaleOut"`
		ActivityType              int         `json:"activityType"`
		ActivityStatus            int         `json:"activityStatus"`
		ActivityStock             *int        `json:"activityStock"`
		OriginalPrice             int         `json:"originalPrice"`
		VipPrice                  int         `json:"vipPrice"`
		MemberLevel               interface{} `json:"memberLevel"`
		MemberLevelPic            interface{} `json:"memberLevelPic"`
		MemberGrade               interface{} `json:"memberGrade"`
		DesignConfig              interface{} `json:"designConfig"`
		SellerId                  int         `json:"sellerId"`
		Domestic                  bool        `json:"domestic"`
		NationType                int         `json:"nationType"`
		ShipperId                 int         `json:"shipperId"`
		HideBorder                bool        `json:"hideBorder"`
		ImageWatermarkList        interface{} `json:"imageWatermarkList"`
		SpecialTagPic             string      `json:"specialTagPic"`
		CanNotAddShoppingCart     bool        `json:"canNotAddShoppingCart"`
		CanNotAddShoppingCartDesc interface{} `json:"canNotAddShoppingCartDesc"`
		SpendBackCoupons          bool        `json:"spendBackCoupons"`
		BrandId                   int         `json:"brandId"`
		MasterCategoryId          int         `json:"masterCategoryId"`
		CategoryId                int         `json:"categoryId"`
		ThirdCategoryId           int         `json:"thirdCategoryId"`
		ActivityDiscount          interface{} `json:"activityDiscount"`
		Name                      string      `json:"name"`
		Price                     int         `json:"price"`
		IsPreSale                 bool        `json:"isPreSale"`
		IsPspProduct              bool        `json:"isPspProduct"`
	} `json:"list"`
	Count     int `json:"count"`
	BrandInfo struct {
		Id          int         `json:"id"`
		Name        string      `json:"name"`
		Pic         string      `json:"pic"`
		Desc        interface{} `json:"desc"`
		SubjectType int         `json:"subjectType"`
		PageId      int         `json:"pageId"`
	} `json:"brandInfo"`
	Evaluations struct {
		Evaluation int           `json:"evaluation"`
		FilterList []interface{} `json:"filterList"`
		Total      int           `json:"total"`
		List       []interface{} `json:"list"`
	} `json:"evaluations"`
}

type PromotionInfoResp struct {
	Id            int    `json:"id"`
	Tag           int    `json:"tag"`
	Title         string `json:"title"`
	RuleDesc      string `json:"ruleDesc"`
	BeginTime     int64  `json:"beginTime"`
	EndTime       int64  `json:"endTime"`
	BeginTimeDesc string `json:"beginTimeDesc"`
	EndTimeDesc   string `json:"endTimeDesc"`
	Symbol        string `json:"symbol"`
	BannerUrl     string `json:"bannerUrl"`
	BgColor       string `json:"bgColor"`
	TitleColor    string `json:"titleColor"`
	Timestamp     int    `json:"timestamp"`
	TimeLabel     string `json:"timeLabel"`
	PromotionName string `json:"promotionName"`
	State         int    `json:"state"`
	ProductList   []struct {
		ProductId        string  `json:"productId"`
		ActivityType     int     `json:"activityType"`
		DiscountInfo     string  `json:"discountInfo"`
		Discount         float64 `json:"discount"`
		PriceType        int     `json:"priceType"`
		Price            int     `json:"price"`
		OriginalPrice    int     `json:"originalPrice"`
		Stock            int     `json:"stock"`
		ShowSaleOut      bool    `json:"showSaleOut"`
		Symbol           string  `json:"symbol"`
		CatalogCount     int     `json:"catalogCount"`
		Id               string  `json:"id"`
		Name             string  `json:"name"`
		Pic              string  `json:"pic"`
		Domestic         bool    `json:"domestic"`
		HideBorder       bool    `json:"hideBorder"`
		ShipperId        int     `json:"shipperId"`
		NationType       int     `json:"nationType"`
		TariffType       int     `json:"tariffType"`
		ValidStart       string  `json:"validStart"`
		DataType         int     `json:"dataType"`
		ShowCollect      bool    `json:"showCollect"`
		Collect          bool    `json:"collect"`
		SpendBackCoupons bool    `json:"spendBackCoupons"`
		BrandId          int     `json:"brandId"`
		MasterCategoryId int     `json:"masterCategoryId"`
		CategoryId       int     `json:"categoryId"`
		ThirdCategoryId  int     `json:"thirdCategoryId"`
		BrandLogoUrl     string  `json:"brandLogoUrl"`
		TradeIsolation   bool    `json:"tradeIsolation"`
	} `json:"productList"`
	Explain bool `json:"explain"`
}

type PromotionListResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Id                   int           `json:"id"`
		ParentMchId          interface{}   `json:"parentMchId"`
		MasterChainShopId    int           `json:"masterChainShopId"`
		MultiShopType        int           `json:"multiShopType"`
		MultiShopMainId      int           `json:"multiShopMainId"`
		Name                 string        `json:"name"`
		Avatar               string        `json:"avatar"`
		CountryName          string        `json:"countryName"`
		Flag                 string        `json:"flag"`
		ShowSellerInfo       bool          `json:"showSellerInfo"`
		CustomerService      int           `json:"customerService"`
		CustomerServiceId    string        `json:"customerServiceId"`
		EeId                 interface{}   `json:"eeId"`
		ProductCount         interface{}   `json:"productCount"`
		UiLanguage           string        `json:"ui_language"`
		VipCustomText        interface{}   `json:"vipCustomText"`
		ShowVip              bool          `json:"showVip"`
		ShowBlodCoupon       int           `json:"showBlodCoupon"`
		BlodCouponDesc       interface{}   `json:"blodCouponDesc"`
		BlodCouponButtonDesc interface{}   `json:"blodCouponButtonDesc"`
		BlodCouponButtontype interface{}   `json:"blodCouponButtontype"`
		Demotion             bool          `json:"demotion"`
		Coupons              []interface{} `json:"coupons"`
		ExchangeInfo         []struct {
			Id             int    `json:"id"`
			ConditionType  int    `json:"conditionType"`
			DiscountCount  int    `json:"discountCount"`
			Name           string `json:"name"`
			Desc           string `json:"desc"`
			ActivityType   int    `json:"activityType"`
			ExchangeType   int    `json:"exchangeType"`
			DefaultChecked int    `json:"defaultChecked"`
		} `json:"exchangeInfo"`
		SaleActivity []struct {
			Id        int    `json:"id"`
			Tag       int    `json:"tag"`
			Title     string `json:"title"`
			IsExplain bool   `json:"isExplain"`
			BeginTime int64  `json:"beginTime"`
			EndTime   int64  `json:"endTime"`
			RuleDesc  string `json:"ruleDesc"`
			State     int    `json:"state"`
		} `json:"saleActivity"`
		PlatformSaleActivity []struct {
			Id                   int    `json:"id"`
			Tag                  int    `json:"tag"`
			Title                string `json:"title"`
			IsExplain            bool   `json:"isExplain"`
			BeginTime            int64  `json:"beginTime"`
			EndTime              int64  `json:"endTime"`
			RuleDesc             string `json:"ruleDesc"`
			State                int    `json:"state"`
			AddPlatformPromotion bool   `json:"addPlatformPromotion"`
			BuyerTitle           string `json:"buyerTitle"`
			Upcoming             bool   `json:"upcoming"`
			PromotionTimeDesc    string `json:"promotionTimeDesc"`
		} `json:"platformSaleActivity"`

		ProductFreeFreighList      []interface{} `json:"productFreeFreighList"`
		PartnerInfo                interface{}   `json:"partnerInfo"`
		EnvType                    int           `json:"envType"`
		MemberAlias                interface{}   `json:"memberAlias"`
		OpenSelfMember             bool          `json:"openSelfMember"`
		SpendBackCouponsActivityId int           `json:"spendBackCouponsActivityId"`
		SpendBackCouponsDesc       string        `json:"spendBackCouponsDesc"`
		SpendBackCouponsList       []string      `json:"spendBackCouponsList"`
	} `json:"data"`
	Success bool `json:"success"`
}

type GetPriceLowReq struct {
	FuturePriceReqJson string `json:"futurePriceReqJson"`
}

type GetPriceLowResp struct {
	baseResp
	Data struct {
		Price                     float64       `json:"price"`
		FuturePrice               float64       `json:"futurePrice"`
		BestPurchaseNum           int           `json:"bestPurchaseNum"`
		Currency                  string        `json:"currency"`
		Symbol                    string        `json:"symbol"`
		UnReceivedCouponBatchList []interface{} `json:"unReceivedCouponBatchList"`
		PromotionList             []struct {
			Name   string `json:"name"`
			Amount int    `json:"amount"`
			Rule   string `json:"rule"`
		} `json:"promotionList"`
	} `json:"data"`
}
