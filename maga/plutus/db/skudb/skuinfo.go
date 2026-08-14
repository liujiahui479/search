package skudb

type SkuInfo struct {
	ID                     string `json:"sku"`
	CommodityLibray        int64  `json:"commodity_library"`
	CategoryName           string `json:"category"`
	CategoryID             int64  `json:"category_id"`
	SubCategoryName        string `json:"sub_category"`
	SubCategoryID          int64  `json:"sub_category_id"`
	ThirdCategoryName      string `json:"third_category"`
	ThirdCategoryID        int64  `json:"third_category_id"`
	BrandName              string `json:"brand_name"`
	H5SkuURL               string `json:"h5_sku_url"`
	HuimaiH5URL            string `json:"huimai_h5_url"`
	Reh5SkuURL             string `json:"reh5_sku_url"`
	MobileThirdCategoryURL string `json:"mobile_third_category_url"`
	DeepLinkSku            string `json:"deeplink_sku_url"`
	HuimaiDeepLink         string `json:"huimai_deeplink"`
	ReDeepLink             string `json:"redeeplink_sku_url"`
	LargeImg               string `json:"large_img"`
	ImgIndex1              string `json:"img_index1"`
	ImgIndex2              string `json:"img_index2"`
	ImgIndex3              string `json:"img_index3"`
	Status                 int64  `json:"status"`
	Version                int64  `json:"msg_version"`
	ThirdCategoryURL       string `json:"third_category_url"`
}
