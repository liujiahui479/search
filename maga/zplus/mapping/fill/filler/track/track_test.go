package track

import (
	"fmt"
	"strings"
	"testing"
)

func TestTruncateSegQuery(t *testing.T) {
	generator := NewGenerator(nil, nil, nil, nil)
	fmt.Println(strings.Join(generator.truncateSegQuery([]string{"2024", "OPPO耳机", "蓝牙耳机推荐", "蓝牙耳机推荐有哪些呢好用的蓝牙耳机特别好的蓝牙耳机"}), ","))
	fmt.Println(strings.Join(generator.truncateSegQuery([]string{"2024", "OPPO耳机", "蓝牙耳机推荐", "耳", "有哪些呢好用的蓝牙耳机特别好的蓝牙耳机"}), ","))
}
