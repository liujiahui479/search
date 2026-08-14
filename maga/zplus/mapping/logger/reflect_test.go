package logger

import (
	"fmt"
	"testing"

	"git.in.zhihu.com/ad-engine/turbo/reflect_log"
)

type User struct {
	Name    string
	Age     int
	CityMap map[string]string
}

func TestReflect(t *testing.T) {

	user := User{
		Name: "John Doe",
		Age:  30,
		CityMap: map[string]string{
			"life": "New York",
			"work": "Boston",
		},
	}

	userConfig := map[string]string{
		"city_life": "user.CityMap[\"life\"]",
		"city_work": "user.CityMap[\"work\"]",
		"ci":        "user.Age",
		"interest":  "ping pong",
	}

	userCache := reflect_log.NewReflectCache(&user)

	logMsg := make(map[string]string)
	userCache.BuildString(userConfig, logMsg)

	fmt.Println("Log Message:", logMsg)
}
