package adinfo

type FillAdInfoParam struct {
	weekday              int64
	crowdMap             map[string]struct{}
	contextTopics        []int64
	userDMPAppCategories []int64
	userDMPAppPkgs       []string
	userDMPAgeScope      int64
}
