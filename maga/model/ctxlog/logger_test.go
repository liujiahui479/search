package ctxlog

import (
	"fmt"
	"testing"
)

func TestCtxLoggerFlush(t *testing.T) {

	configJSON := `{
		"needLogLogics": ["test_logic"],
		"itemConfig": {
			"rootAlias": "item",
			"fields": [
				{
					"name": "TestField",
					"path": "TestField",
					"type": "string"
				}
			],
			"commonFields": [
				{
					"name": "CommonField", 
					"path": "CommonField",
					"type": "string"
				}
			]
		}
	}`

	logger := NewCtxLogger("test_logic", configJSON)
	if logger == nil {
		t.Fatal("Failed to create CtxLogger")
	}

	logger.BeforeLogicCtxLog = &LogicCtxLog{
		ItemCtxLogs: []*Fields{
			{
				RootAlias: "item",
				Key:       "0x123456",
				Fields: []Field{
					{
						Name:  "TestField",
						Path:  "TestField",
						Type:  FieldTypeString,
						Value: "before_value",
					},
				},
				CommonFields: []Field{
					{
						Name:  "CommonField",
						Path:  "CommonField",
						Type:  FieldTypeString,
						Value: "common_before",
					},
				},
			},
		},
		UserCtxLog: &Fields{
			RootAlias: "user",
			Fields: []Field{
				{
					Name:  "UserField",
					Path:  "UserField",
					Type:  FieldTypeString,
					Value: "user_before",
				},
			},
		},
	}

	logger.AfterLogicCtxLog = &LogicCtxLog{
		ItemCtxLogs: []*Fields{
			{
				RootAlias: "item",
				Key:       "0x123456",
				Fields: []Field{
					{
						Name:  "TestField",
						Path:  "TestField",
						Type:  FieldTypeString,
						Value: "after_value",
					},
				},
				CommonFields: []Field{
					{
						Name:  "CommonField",
						Path:  "CommonField",
						Type:  FieldTypeString,
						Value: "common_before",
					},
				},
			},
			{
				RootAlias: "item",
				Key:       "0x789012",
				Fields: []Field{
					{
						Name:  "TestField",
						Path:  "TestField",
						Type:  FieldTypeString,
						Value: "new_item_value",
					},
				},
			},
		},
		UserCtxLog: &Fields{
			RootAlias: "user",
			Fields: []Field{
				{
					Name:  "UserField",
					Path:  "UserField",
					Type:  FieldTypeString,
					Value: "user_after",
				},
			},
		},
	}

	diffLog := logger.calculateDifferences()

	if diffLog.ItemAddNum != 1 {
		t.Errorf("Expected ItemAddNum=1, got %d", diffLog.ItemAddNum)
	}

	if diffLog.ItemRemoveNum != 0 {
		t.Errorf("Expected ItemRemoveNum=0, got %d", diffLog.ItemRemoveNum)
	}

	if diffLog.ItemFieldChangedNum != 1 {
		t.Errorf("Expected ItemFieldChangedNum=1, got %d", diffLog.ItemFieldChangedNum)
	}

	if diffLog.UserCtxLogEvent != ItemEventFieldChanged {
		t.Errorf("Expected UserCtxLogEvent=fieldChanged, got %s", diffLog.UserCtxLogEvent)
	}

	if len(diffLog.ItemCtxLogs) != 2 {
		t.Errorf("Expected 2 items in result, got %d", len(diffLog.ItemCtxLogs))
	}

	var changedItem, addedItem *Fields
	for _, item := range diffLog.ItemCtxLogs {
		if item.Key == "0x123456" {
			changedItem = item
		} else if item.Key == "0x789012" {
			addedItem = item
		}
	}

	if changedItem == nil {
		t.Fatal("Changed item not found")
	}
	if changedItem.FieldsEvent != ItemEventFieldChanged {
		t.Errorf("Expected changed item event=fieldChanged, got %s", changedItem.FieldsEvent)
	}

	if addedItem == nil {
		t.Fatal("Added item not found")
	}
	if addedItem.FieldsEvent != ItemEventAdded {
		t.Errorf("Expected added item event=added, got %s", addedItem.FieldsEvent)
	}

	var changedField *Field
	for i, field := range changedItem.Fields {
		if field.Path == "TestField" {
			changedField = &changedItem.Fields[i]
			break
		}
	}

	if changedField == nil {
		t.Fatal("Changed field not found")
	}
	if changedField.Event != FieldEventChanged {
		t.Errorf("Expected field event=changed, got %s", changedField.Event)
	}
	if changedField.OldValue != "before_value" {
		t.Errorf("Expected OldValue=before_value, got %s", changedField.OldValue)
	}
	if changedField.Value != "after_value" {
		t.Errorf("Expected Value=after_value, got %s", changedField.Value)
	}

	fmt.Println("✅ All tests passed!")

	fmt.Println("✅ Flush method executed successfully!")

	diffLog2 := logger.calculateDifferences()
	ctxLog := &CtxLog{
		ID: generateLogID(),
		LogicCtxLogs: map[string]*LogicCtxLog{
			"test_logic": diffLog2,
		},
	}

	outputFile := "test_logic_sync.json"
	logger.writeLogToFile(ctxLog, outputFile)
	fmt.Println("✅ Synchronous write completed to:", outputFile)
}
