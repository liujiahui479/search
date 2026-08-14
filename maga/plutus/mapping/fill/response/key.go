package response

const ApolloParametersURL = "parameters_url"

func IsCanvasDeepURLVersion(version string) bool {
	return version == "7.33.2" || version == "7.33.1"
}

const adjsonBucket = "plutus-adserver-service.fill.%d.adjson.error.%s.count"
