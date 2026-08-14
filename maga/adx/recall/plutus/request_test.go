package plutus

import (
	"testing"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

func TestBuildRequestHeaders(t *testing.T) {
	original := map[string]string{"existing": "value"}

	got := buildRequestHeaders(original, 123, 0, "")
	if got["existing"] != "value" || got["one_id"] != "123" {
		t.Fatalf("buildRequestHeaders() = %#v", got)
	}
	if _, exists := original["one_id"]; exists {
		t.Fatal("buildRequestHeaders() mutated original headers")
	}
}

func TestBuildRequestHeadersWithoutOneID(t *testing.T) {
	got := buildRequestHeaders(nil, 0, 0, "")
	if _, exists := got["one_id"]; exists {
		t.Fatalf("one_id should be absent: %#v", got)
	}
}

func TestBuildRequestHeadersMSDKOneID(t *testing.T) {
	original := map[string]string{
		"device_source":      "oneid",
		"device_source_type": "oaid_md5",
		"oaid_md5":           "device-id",
		"existing":           "value",
	}

	got := buildRequestHeaders(original, 123, modelZone.AdZoneMobileQaAcross, "1")
	if got["device_source"] != "" || got["oaid_md5"] != "" || got["one_id"] != "123" || got["existing"] != "value" {
		t.Fatalf("buildRequestHeaders() = %#v", got)
	}
	if original["device_source"] != "oneid" || original["oaid_md5"] != "device-id" {
		t.Fatalf("buildRequestHeaders() mutated original headers: %#v", original)
	}
}

func TestBuildRequestHeadersMSDKWithoutDeviceSourceType(t *testing.T) {
	got := buildRequestHeaders(
		map[string]string{"device_source": "oneid"},
		0,
		modelZone.AdZoneMobileQaAcross,
		"1",
	)
	if got["device_source"] != "" {
		t.Fatalf("device_source = %q, want empty", got["device_source"])
	}
	if _, exists := got[""]; exists {
		t.Fatalf("empty header key should not be added: %#v", got)
	}
}
