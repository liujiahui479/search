package register

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const (
	injectTag   = "inject"
	optionTag   = "option"
	resourceTag = "resource"
	configTag   = "config"
)

var durationType = reflect.TypeOf(time.Duration(0))

func getConfigValue(config map[string]string, key string) (string, bool) {
	if value, ok := config[key]; ok {
		return value, true
	}
	newValue, ok := config[strings.ToLower(key)]
	return newValue, ok
}

func InjectResource(logic any, config map[string]string, registry *MetaRegistry) error {
	val := reflect.ValueOf(logic).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		structField := typ.Field(i)

		if err := processField(field, structField, config, registry); err != nil {
			return err
		}
	}
	return nil
}

func processField(field reflect.Value, structField reflect.StructField, config map[string]string, registry *MetaRegistry) error {

	tags := []struct {
		tagName  string
		required bool
	}{
		{injectTag, true},
		{optionTag, false},
		{resourceTag, true},
		{configTag, true},
	}

	for _, tag := range tags {
		if tagValue := structField.Tag.Get(tag.tagName); len(tagValue) != 0 {
			configValue, ok := getConfigValue(config, tagValue)
			if !ok {
				if tag.required {
					return fmt.Errorf("%s tag name %v not found", tag.tagName, tagValue)
				}
				continue
			}

			switch tag.tagName {
			case injectTag, optionTag:
				return processInjectOrOption(field, structField, configValue, registry)
			case resourceTag:
				return processResource(field, structField, configValue, registry)
			case configTag:
				return processConfig(field, structField, configValue)
			}
		}
	}
	return nil
}

func processInjectOrOption(field reflect.Value, structField reflect.StructField, configValue string, registry *MetaRegistry) error {

	hook, err := decodeHook(field.Type(), configValue, false)
	if err == nil {
		return setFieldValue(field, structField, hook)
	}

	return processResource(field, structField, configValue, registry)
}

func processResource(field reflect.Value, structField reflect.StructField, configValue string, registry *MetaRegistry) error {

	if strings.Contains(configValue, "{") || strings.Contains(configValue, "}") {
		return fmt.Errorf("json syntax err %s", structField.Tag.Get(resourceTag))
	}

	resource, err := registry.GetResource(configValue)
	if err != nil {
		return fmt.Errorf("struct feild: %v,get resource err: %v", structField.Name, err)
	}

	return setFieldValue(field, structField, resource)
}

func processConfig(field reflect.Value, structField reflect.StructField, configValue string) error {
	hook, err := decodeHook(field.Type(), configValue, true)
	if err != nil {
		return err
	}
	return setFieldValue(field, structField, hook)
}

func setFieldValue(field reflect.Value, structField reflect.StructField, value any) (err error) {

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered while setting field %s: %v", structField.Name, r)
		}
	}()

	if !field.CanSet() {
		return fmt.Errorf("field %s can not be set", structField.Name)
	}

	if value == nil {
		kind := field.Kind()
		switch kind {
		case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
			field.Set(reflect.Zero(field.Type()))
			return nil
		default:

			return fmt.Errorf("can not set nil to non-pointer field %s of type %s", structField.Name, field.Type())
		}
	}

	val := reflect.ValueOf(value)

	if !val.Type().AssignableTo(field.Type()) {
		return fmt.Errorf("type mismatch for field %s: expected %s, but got %s", structField.Name, field.Type(), val.Type())
	}

	field.Set(val)
	return nil
}

func decodeHook(dst reflect.Type, data string, processAll bool) (any, error) {

	if dst == durationType {
		return time.ParseDuration(data)
	}

	switch dst.Kind() {
	case reflect.Bool:
		return strconv.ParseBool(data)
	case reflect.Int:
		return strconv.Atoi(data)
	case reflect.String:
		return data, nil
	case reflect.Int64:
		return strconv.ParseInt(data, 10, 64)
	case reflect.Uint32:
		parseUint, err := strconv.ParseUint(data, 10, 32)
		if err != nil {
			return nil, err
		}
		return uint32(parseUint), nil
	case reflect.Int32:
		parseInt, err := strconv.ParseInt(data, 10, 32)
		if err != nil {
			return nil, err
		}
		return int32(parseInt), nil
	case reflect.Float64:
		return strconv.ParseFloat(data, 64)
	case reflect.Struct:
		return decodeJSON(dst, data)
	case reflect.Array, reflect.Map, reflect.Slice:
		return decodeJSON(dst, data)
	case reflect.Pointer:
		if processAll {
			return decodeJSON(dst, data)
		}
		fallthrough
	default:
		return data, fmt.Errorf("unknown type")
	}
}

func decodeJSON(dst reflect.Type, data string) (any, error) {
	i := reflect.New(dst).Interface()
	err := json.Unmarshal([]byte(data), i)
	if err != nil {
		return nil, err
	}
	return reflect.ValueOf(i).Elem().Interface(), nil
}
