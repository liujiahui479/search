package user

type PrivacyModel int64

const (
	PrivacyModelUnset  PrivacyModel = 0
	PrivacyModelBrowse PrivacyModel = 1
	PrivacyModelBasic  PrivacyModel = 2
	PrivacyModelFull   PrivacyModel = 3
)

type UserPrivacySettings struct {
	PrivacyModel               *PrivacyModel
	IsRecommendationAuthorized *bool
}
