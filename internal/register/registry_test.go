package register

import (
	"strings"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
)

type testBaseResource struct {
	name string
}

type testResourceMeta struct {
	calls *int
}

func (m testResourceMeta) GenerateResource(name string, _ map[string]string) (any, error) {
	*m.calls++
	return &testBaseResource{name: name}, nil
}

type testKV struct {
	Base  *testBaseResource `inject:"base"`
	Value string            `inject:"value"`
}

func (k *testKV) InitKV(_ map[string]string) (any, error) {
	return k, nil
}

type cyclicKV struct {
	Dep *cyclicKV `inject:"dep"`
}

func (k *cyclicKV) InitKV(_ map[string]string) (any, error) {
	return k, nil
}

func newTestRegistry() *MetaRegistry {
	return &MetaRegistry{
		resourceOptions: make(map[string]resource.Option),
		kvOptions:       make(map[string]resource.KVOption),
		loadingResource: make(map[string]struct{}),
		resourcePool:    make(map[string]any),
		classTable:      NewBaseClassTable(),
	}
}

func TestRegistryResourceLazyLoadsKVDependencies(t *testing.T) {
	registry := newTestRegistry()
	resourceCalls := 0

	if err := registry.classTable.AddResourceMeta("base-driver", testResourceMeta{calls: &resourceCalls}); err != nil {
		t.Fatal(err)
	}
	if err := registry.classTable.AddKVMeta("kv-driver", &testKV{}); err != nil {
		t.Fatal(err)
	}

	config := &service.Option{
		Resource: resource.PoolOption{
			CommonResource: []resource.Option{
				{Name: "base-resource", Driver: "base-driver"},
			},
			KVResource: []resource.KVOption{
				{
					Name:   "lazy-kv",
					Driver: "kv-driver",
					BizConfig: map[string]string{
						"base":  "base-resource",
						"value": "ready",
					},
				},
			},
		},
	}

	if err := registry.RegistryResource(config); err != nil {
		t.Fatal(err)
	}
	if resourceCalls != 0 {
		t.Fatalf("resource initialized during registration, calls=%d", resourceCalls)
	}

	res, err := registry.GetResource("lazy-kv")
	if err != nil {
		t.Fatal(err)
	}
	kv, ok := res.(*testKV)
	if !ok {
		t.Fatalf("resource type = %T, want *testKV", res)
	}
	if kv.Base == nil || kv.Base.name != "base-resource" {
		t.Fatalf("base dependency was not injected: %+v", kv.Base)
	}
	if kv.Value != "ready" {
		t.Fatalf("value = %q, want ready", kv.Value)
	}
	if resourceCalls != 1 {
		t.Fatalf("resource calls = %d, want 1", resourceCalls)
	}

	if _, err := registry.GetResource("lazy-kv"); err != nil {
		t.Fatal(err)
	}
	if resourceCalls != 1 {
		t.Fatalf("cached resource loaded again, calls=%d", resourceCalls)
	}
}

func TestRegistryResourceDetectsCircularDependency(t *testing.T) {
	registry := newTestRegistry()
	if err := registry.classTable.AddKVMeta("cyclic-driver", &cyclicKV{}); err != nil {
		t.Fatal(err)
	}

	config := &service.Option{
		Resource: resource.PoolOption{
			KVResource: []resource.KVOption{
				{Name: "a", Driver: "cyclic-driver", BizConfig: map[string]string{"dep": "b"}},
				{Name: "b", Driver: "cyclic-driver", BizConfig: map[string]string{"dep": "a"}},
			},
		},
	}

	if err := registry.RegistryResource(config); err != nil {
		t.Fatal(err)
	}

	_, err := registry.GetResource("a")
	if err == nil || !strings.Contains(err.Error(), "circular resource dependency detected") {
		t.Fatalf("err = %v, want circular dependency error", err)
	}
}

func TestRegistryResourceDetectsNameConflict(t *testing.T) {
	registry := newTestRegistry()
	config := &service.Option{
		Resource: resource.PoolOption{
			CommonResource: []resource.Option{{Name: "same", Driver: "base-driver"}},
			KVResource:     []resource.KVOption{{Name: "same", Driver: "kv-driver"}},
		},
	}

	err := registry.RegistryResource(config)
	if err == nil || !strings.Contains(err.Error(), "resource name conflict:same") {
		t.Fatalf("err = %v, want resource name conflict", err)
	}
}
