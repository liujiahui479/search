package ctxlog

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"

	baselog "git.in.zhihu.com/go/base/telemetry/log"
)

const ctxLogOutputDir = "ctxlog"

type CtxLogger struct {
	logicName         string
	config            *CtxLogConfig
	BeforeLogicCtxLog *LogicCtxLog
	AfterLogicCtxLog  *LogicCtxLog
	NeedLog           bool
}

func NewCtxLogger(logicName string, configJSON string) *CtxLogger {
	config, err := ParseConfig(configJSON)
	if err != nil {
		fmt.Printf("Failed to parse config: %v\n", err)
		return nil
	}
	needLog := slices.Contains(config.NeedLogLogics, logicName)

	return &CtxLogger{
		logicName: logicName,
		config:    config,
		NeedLog:   needLog,
	}
}

func (l *CtxLogger) CtxLogBefore(items []*model.FrameItem, ctx *model.FrameRequestContext, usr *model.FrameUser) {
	if !l.NeedLog {
		return
	}

	l.BeforeLogicCtxLog = l.buildLogicCtxLog(l.config, items, ctx, usr)
}

func (l *CtxLogger) CtxLogAfter(items []*model.FrameItem, ctx *model.FrameRequestContext, usr *model.FrameUser) {
	if !l.NeedLog {
		return
	}
	l.AfterLogicCtxLog = l.buildLogicCtxLog(l.config, items, ctx, usr)
	l.flush()
}

func (l *CtxLogger) flush() {
	if !l.NeedLog || l.BeforeLogicCtxLog == nil || l.AfterLogicCtxLog == nil {
		return
	}

	diffLog := l.calculateDifferences()
	diffLog.LogicExecStartTimestamp = l.BeforeLogicCtxLog.LogicExecStartTimestamp
	diffLog.LogicExecEndTimestamp = l.AfterLogicCtxLog.LogicExecEndTimestamp

	diffLog.ItemBeforeTotalNum = len(l.BeforeLogicCtxLog.ItemCtxLogs)
	diffLog.ItemAfterTotalNum = len(l.AfterLogicCtxLog.ItemCtxLogs)

	ctxLog := &CtxLog{
		ID: generateLogID(),
		LogicCtxLogs: map[string]*LogicCtxLog{
			l.logicName: diffLog,
		},
	}

	outputFile := fmt.Sprintf("%s/%s.json", ctxLogOutputDir, l.logicName)
	go l.writeLogToFile(ctxLog, outputFile)
}

func (l *CtxLogger) calculateDifferences() *LogicCtxLog {
	diffLog := &LogicCtxLog{}

	itemAddNum, itemRemoveNum, itemFieldChangedNum, itemCtxLogs := l.calculateItemDifferences()
	diffLog.ItemAddNum = itemAddNum
	diffLog.ItemRemoveNum = itemRemoveNum
	diffLog.ItemFieldChangedNum = itemFieldChangedNum
	diffLog.ItemCtxLogs = itemCtxLogs

	diffLog.UserCtxLog, diffLog.UserCtxLogEvent = l.calculateFieldsDifferences(l.BeforeLogicCtxLog.UserCtxLog, l.AfterLogicCtxLog.UserCtxLog)

	diffLog.RequestCtxLog, diffLog.RequestCtxLogEvent = l.calculateFieldsDifferences(l.BeforeLogicCtxLog.RequestCtxLog, l.AfterLogicCtxLog.RequestCtxLog)

	return diffLog
}

func (l *CtxLogger) calculateItemDifferences() (int, int, int, []*Fields) {
	beforeItems := make(map[string]*Fields)
	afterItems := make(map[string]*Fields)

	if l.BeforeLogicCtxLog.ItemCtxLogs != nil {
		for _, item := range l.BeforeLogicCtxLog.ItemCtxLogs {
			beforeItems[item.Key] = item
		}
	}

	if l.AfterLogicCtxLog.ItemCtxLogs != nil {
		for _, item := range l.AfterLogicCtxLog.ItemCtxLogs {
			afterItems[item.Key] = item
		}
	}

	var resultItems []*Fields
	itemAddNum := 0
	itemRemoveNum := 0
	itemFieldChangedNum := 0

	for key, afterItem := range afterItems {
		if _, exists := beforeItems[key]; !exists {

			newItem := &Fields{
				RootAlias:    afterItem.RootAlias,
				Key:          afterItem.Key,
				Fields:       l.markFieldsAsNew(afterItem.Fields),
				CommonFields: l.markFieldsAsNew(afterItem.CommonFields),
				FieldsEvent:  ItemEventAdded,
			}
			resultItems = append(resultItems, newItem)
			itemAddNum++
		}
	}

	for key, beforeItem := range beforeItems {
		if _, exists := afterItems[key]; !exists {

			removedItem := &Fields{
				RootAlias:    beforeItem.RootAlias,
				Key:          beforeItem.Key,
				Fields:       l.markFieldsAsRemoved(beforeItem.Fields),
				CommonFields: l.markFieldsAsRemoved(beforeItem.CommonFields),
				FieldsEvent:  ItemEventRemoved,
			}
			resultItems = append(resultItems, removedItem)
			itemRemoveNum++
		}
	}

	for key, afterItem := range afterItems {
		if beforeItem, exists := beforeItems[key]; exists {

			changedFields, hasChanges := l.compareFields(beforeItem.Fields, afterItem.Fields)
			changedCommonFields, hasCommonChanges := l.compareFields(beforeItem.CommonFields, afterItem.CommonFields)

			event := ItemEventUnchanged
			if hasChanges || hasCommonChanges {
				event = ItemEventFieldChanged
				itemFieldChangedNum++
			}

			changedItem := &Fields{
				RootAlias:    afterItem.RootAlias,
				Key:          afterItem.Key,
				Fields:       changedFields,
				CommonFields: changedCommonFields,
				FieldsEvent:  event,
			}
			resultItems = append(resultItems, changedItem)
		}
	}

	return itemAddNum, itemRemoveNum, itemFieldChangedNum, resultItems
}

func (l *CtxLogger) calculateFieldsDifferences(beforeFields, afterFields *Fields) (*Fields, ItemEvent) {
	if beforeFields == nil && afterFields == nil {
		return nil, ItemEventUnchanged
	}

	if beforeFields == nil && afterFields != nil {

		return &Fields{
			RootAlias:    afterFields.RootAlias,
			Key:          afterFields.Key,
			Fields:       l.markFieldsAsNew(afterFields.Fields),
			CommonFields: l.markFieldsAsNew(afterFields.CommonFields),
			FieldsEvent:  ItemEventAdded,
		}, ItemEventAdded
	}

	if beforeFields != nil && afterFields == nil {

		return &Fields{
			RootAlias:    beforeFields.RootAlias,
			Key:          beforeFields.Key,
			Fields:       l.markFieldsAsRemoved(beforeFields.Fields),
			CommonFields: l.markFieldsAsRemoved(beforeFields.CommonFields),
			FieldsEvent:  ItemEventRemoved,
		}, ItemEventRemoved
	}

	changedFields, hasChanges := l.compareFields(beforeFields.Fields, afterFields.Fields)
	changedCommonFields, hasCommonChanges := l.compareFields(beforeFields.CommonFields, afterFields.CommonFields)

	event := ItemEventUnchanged
	if hasChanges || hasCommonChanges {
		event = ItemEventFieldChanged
	}

	return &Fields{
		RootAlias:    afterFields.RootAlias,
		Key:          afterFields.Key,
		Fields:       changedFields,
		CommonFields: changedCommonFields,
		FieldsEvent:  event,
	}, event
}

func (l *CtxLogger) compareFields(beforeFields, afterFields []Field) ([]Field, bool) {
	beforeFieldMap := make(map[string]Field)
	afterFieldMap := make(map[string]Field)

	for _, field := range beforeFields {
		beforeFieldMap[field.Path] = field
	}

	for _, field := range afterFields {
		afterFieldMap[field.Path] = field
	}

	var resultFields []Field
	hasChanges := false

	for path, afterField := range afterFieldMap {
		if beforeField, exists := beforeFieldMap[path]; exists {

			event := FieldEventUnChanged
			oldValue := beforeField.Value
			if beforeField.Value != afterField.Value {
				event = FieldEventChanged
				hasChanges = true
			}

			resultField := Field{
				Name:        afterField.Name,
				Path:        afterField.Path,
				PackageType: afterField.PackageType,
				Type:        afterField.Type,
				Value:       afterField.Value,
				OldValue:    oldValue,
				Event:       event,
			}
			resultFields = append(resultFields, resultField)
		} else {

			resultField := Field{
				Name:        afterField.Name,
				Path:        afterField.Path,
				PackageType: afterField.PackageType,
				Type:        afterField.Type,
				Value:       afterField.Value,
				OldValue:    "",
				Event:       FieldEventChanged,
			}
			resultFields = append(resultFields, resultField)
			hasChanges = true
		}
	}

	for path, beforeField := range beforeFieldMap {
		if _, exists := afterFieldMap[path]; !exists {
			resultField := Field{
				Name:        beforeField.Name,
				Path:        beforeField.Path,
				PackageType: beforeField.PackageType,
				Type:        beforeField.Type,
				Value:       "",
				OldValue:    beforeField.Value,
				Event:       FieldEventChanged,
			}
			resultFields = append(resultFields, resultField)
			hasChanges = true
		}
	}

	return resultFields, hasChanges
}

func (l *CtxLogger) markFieldsAsNew(fields []Field) []Field {
	var result []Field
	for _, field := range fields {
		newField := Field{
			Name:        field.Name,
			Path:        field.Path,
			PackageType: field.PackageType,
			Type:        field.Type,
			Value:       field.Value,
			OldValue:    "",
			Event:       FieldEventChanged,
		}
		result = append(result, newField)
	}
	return result
}

func (l *CtxLogger) markFieldsAsRemoved(fields []Field) []Field {
	var result []Field
	for _, field := range fields {
		removedField := Field{
			Name:        field.Name,
			Path:        field.Path,
			PackageType: field.PackageType,
			Type:        field.Type,
			Value:       "",
			OldValue:    field.Value,
			Event:       FieldEventChanged,
		}
		result = append(result, removedField)
	}
	return result
}

func (l *CtxLogger) buildLogicCtxLog(config *CtxLogConfig, items []*model.FrameItem, ctx *model.FrameRequestContext, usr *model.FrameUser) *LogicCtxLog {
	logicLog := &LogicCtxLog{
		LogicExecStartTimestamp: time.Now().UnixMilli(),
		LogicExecEndTimestamp:   time.Now().UnixMilli(),
	}

	if config.ItemConfig != nil && items != nil {
		for _, itm := range items {
			bizItem := itm.GetBizItem().Pandora
			commonItem := itm.GetBizItem()

			key := fmt.Sprintf("%p", itm)

			itemLog := &Fields{
				RootAlias:    config.ItemConfig.RootAlias,
				Key:          key,
				Fields:       l.extractFields(bizItem, config.ItemConfig.Fields),
				CommonFields: l.extractFields(commonItem, config.ItemConfig.CommonFields),
			}
			logicLog.ItemCtxLogs = append(logicLog.ItemCtxLogs, itemLog)
		}
	}

	if config.UserConfig != nil && usr != nil {
		bizUser := usr.GetBizUser().Pandora
		commonUser := usr.GetBizUser()
		logicLog.UserCtxLog = &Fields{
			RootAlias:    config.UserConfig.RootAlias,
			Fields:       l.extractFields(bizUser, config.UserConfig.Fields),
			CommonFields: l.extractFields(commonUser, config.UserConfig.CommonFields),
		}
	}

	if config.ContextConfig != nil && ctx != nil {
		bizCtx := ctx.GetBizContext().Pandora
		commonCtx := ctx.GetBizContext()
		logicLog.RequestCtxLog = &Fields{
			RootAlias:    config.ContextConfig.RootAlias,
			Fields:       l.extractFields(bizCtx, config.ContextConfig.Fields),
			CommonFields: l.extractFields(commonCtx, config.ContextConfig.CommonFields),
		}
	}

	if usr != nil && logicLog.UserCtxLog != nil {
		zagUserFields := []Field{
			{
				Name:        "ZAGUserID",
				Path:        "ZAGUserID",
				PackageType: "int64",
				Type:        FieldTypeInt,
				Value:       fmt.Sprintf("%d", usr.MemberId()),
			},
			{
				Name:        "ZAGClientID",
				Path:        "ZAGClientID",
				PackageType: "string",
				Type:        FieldTypeString,
				Value:       usr.ClientId(),
			},
		}
		logicLog.UserCtxLog.Fields = append(logicLog.UserCtxLog.Fields, zagUserFields...)
	}

	return logicLog
}

func (l *CtxLogger) extractFields(obj interface{}, fieldConfigs []Field) []Field {
	var fields []Field

	for _, fieldConfig := range fieldConfigs {
		field := Field{
			Name:        fieldConfig.Name,
			Path:        fieldConfig.Path,
			PackageType: fieldConfig.PackageType,
			Type:        fieldConfig.Type,
		}

		value := l.extractFieldValue(obj, fieldConfig.Path)
		field.Value = l.formatValue(value, fieldConfig.Type)

		fields = append(fields, field)
	}

	return fields
}

func (l *CtxLogger) extractFieldValue(obj interface{}, path string) interface{} {
	if obj == nil {
		return nil
	}

	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	parts := strings.Split(path, ".")
	current := v

	for _, part := range parts {
		if !current.IsValid() {
			return nil
		}

		switch current.Kind() {
		case reflect.Struct:

			field := current.FieldByName(part)
			if !field.IsValid() {
				return nil
			}
			current = field
		case reflect.Ptr:
			if current.IsNil() {
				return nil
			}
			current = current.Elem()

			field := current.FieldByName(part)
			if !field.IsValid() {
				return nil
			}
			current = field
		default:
			return nil
		}
	}

	if !current.IsValid() || !current.CanInterface() {
		return nil
	}

	result := current.Interface()
	return result
}

func (l *CtxLogger) formatValue(value interface{}, fieldType FieldType) string {
	if value == nil {
		return ""
	}

	switch fieldType {
	case FieldTypeString:
		return fmt.Sprintf("%v", value)
	case FieldTypeInt:
		return fmt.Sprintf("%v", value)
	case FieldTypeFloat:
		return fmt.Sprintf("%v", value)
	case FieldTypeBool:
		return fmt.Sprintf("%v", value)
	case FieldTypeObject:

		if data, err := json.Marshal(value); err == nil {
			return string(data)
		}
		return fmt.Sprintf("%v", value)
	default:
		return fmt.Sprintf("%v", value)
	}
}

func (l *CtxLogger) writeLogToFile(log *CtxLog, outputFile string) {

	if err := os.MkdirAll(filepath.Dir(outputFile), 0755); err != nil {
		baselog.Errorf(context.Background(), "Failed to create output directory: %v\n", err)
		return
	}

	data, err := json.Marshal(log)
	if err != nil {
		baselog.Errorf(context.Background(), "Failed to marshal log: %v\n", err)
		return
	}

	file, err := os.OpenFile(outputFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		baselog.Errorf(context.Background(), "Failed to open file: %v\n", err)
		return
	}
	defer file.Close()

	if _, err := file.Write(append(data, '\n')); err != nil {
		baselog.Errorf(context.Background(), "Failed to write to file: %v\n", err)
	}
}

func generateLogID() string {
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), time.Now().Unix())
}
