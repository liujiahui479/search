package apollo

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
)

const (
	ZPlusAlgRoute = "zplus-alg-route"
	Application   = "application"
	SSPConfig     = "ssp_config"
)

func Monitoring[T any](namespace, key string, parseFunc parseFunc[T], pointer **T) error {
	if pointer == nil {
		return errors.New("pointer is nil")
	}
	config.SubscribeToNamespaces(context.Background(), namespace)
	value := config.GetStringByNamespace(namespace, key, "")

	v, err := parseFunc(value)
	if err != nil {
		return err
	}

	*pointer = &v

	config.MonitorNamespace(namespace, newCallbackFunc[T](key, parseFunc, pointer))

	return nil
}

func newCallbackFunc[T any](key string, parseFunc parseFunc[T], pointer **T) func(string, config.ChangeType, *config.Change) {
	return func(changedKey string, changeType config.ChangeType, change *config.Change) {

		if changedKey != key {
			return
		}

		if changeType != config.MODIFY {
			return
		}

		if change.NewValue == change.OldValue {
			return
		}

		v, err := parseFunc(change.NewValue)
		if err != nil {

			log.Errorf(context.Background(), "parse value: %v", err)
			return
		}

		*pointer = &v
	}
}

func ParseInt64Set(str string) (map[int64]struct{}, error) {

	var ss []int64
	err := json.Unmarshal([]byte(str), &ss)
	resultSet := make(map[int64]struct{}, len(ss))
	if err != nil {
		return resultSet, err
	}
	for _, elem := range ss {
		resultSet[elem] = struct{}{}
	}
	return resultSet, nil
}
