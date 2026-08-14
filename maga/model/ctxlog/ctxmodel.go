package ctxlog

type CtxLog struct {
	ID           string
	LogicCtxLogs map[string]*LogicCtxLog
}

type LogicCtxLog struct {
	ItemCtxLogs         []*Fields
	UserCtxLog          *Fields
	RequestCtxLog       *Fields
	ItemBeforeTotalNum  int
	ItemAfterTotalNum   int
	ItemAddNum          int
	ItemRemoveNum       int
	ItemFieldChangedNum int

	RequestCtxLogEvent ItemEvent
	UserCtxLogEvent    ItemEvent

	LogicExecStartTimestamp int64
	LogicExecEndTimestamp   int64
	ExecIndex               int64
}

type Fields struct {
	RootAlias    string
	Key          string
	Fields       []Field
	CommonFields []Field
	FieldsEvent  ItemEvent
}

type Field struct {
	Name        string
	Path        string
	PackageType string
	Type        FieldType
	Value       string
	OldValue    string
	Event       FieldEvent
}

type FieldType string

const (
	FieldTypeString FieldType = "string"
	FieldTypeInt    FieldType = "int"
	FieldTypeFloat  FieldType = "float"
	FieldTypeBool   FieldType = "bool"
	FieldTypeObject FieldType = "object"
)

type CtxLogConfig struct {
	NeedLogLogics []string
	ItemConfig    *Fields
	UserConfig    *Fields
	ContextConfig *Fields
}

type FieldEvent string

const (
	FieldEventChanged   FieldEvent = "changed"
	FieldEventUnChanged FieldEvent = "unchanged"
)

type ItemEvent string

const (
	ItemEventFieldChanged ItemEvent = "fieldChanged"
	ItemEventAdded        ItemEvent = "added"
	ItemEventRemoved      ItemEvent = "removed"
	ItemEventUnchanged    ItemEvent = "unchanged"
)
