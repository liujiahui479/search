package tokendb

import "time"

const (
	minWeight          = 0.001
	maxWeight          = 1000
	minCost            = 0.001
	maxCost            = 1000
	maxSupportDuration = time.Hour * 24 * 7
)

const (
	defaultMapSize = 128
)

const (
	view5311ConfError = "%s.db.ray.%s.conf.%d.error.count"
)

const maxNo5311Duration = time.Hour * 24 * 7
