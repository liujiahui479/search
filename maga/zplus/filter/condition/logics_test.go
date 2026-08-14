package condition

import (
	"testing"
)

func Test_notChecker_NeedFilter(t *testing.T) {
	type fields struct {
		checker Checker
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name:   "not(true)",
			fields: fields{checker: True()},
			want:   false,
		}, {
			name:   "not(false)",
			fields: fields{checker: Not(True())},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Not(tt.fields.checker)
			if got := c.NeedFilter(nil, nil, nil); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_andChecker_NeedFilter(t *testing.T) {
	type fields struct {
		checkers []Checker
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name:   "and(true, true)",
			fields: fields{checkers: []Checker{True(), True()}},
			want:   true,
		}, {
			name:   "and(true, false)",
			fields: fields{checkers: []Checker{True(), Not(True())}},
			want:   false,
		}, {
			name:   "and(false, true)",
			fields: fields{checkers: []Checker{Not(True()), True()}},
			want:   false,
		}, {
			name:   "and(false, false)",
			fields: fields{checkers: []Checker{Not(True()), Not(True())}},
			want:   false,
		}, {
			name:   "and(true, true, true)",
			fields: fields{checkers: []Checker{True(), True(), True()}},
			want:   true,
		}, {
			name:   "and(true, true, false)",
			fields: fields{checkers: []Checker{True(), True(), Not(True())}},
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := And(tt.fields.checkers...)
			if got := c.NeedFilter(nil, nil, nil); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_orChecker_NeedFilter(t *testing.T) {
	type fields struct {
		checkers []Checker
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name:   "or(true, true)",
			fields: fields{checkers: []Checker{True(), True()}},
			want:   true,
		}, {
			name:   "or(true, false)",
			fields: fields{checkers: []Checker{True(), Not(True())}},
			want:   true,
		}, {
			name:   "or(false, true)",
			fields: fields{checkers: []Checker{Not(True()), True()}},
			want:   true,
		}, {
			name:   "or(false, false)",
			fields: fields{checkers: []Checker{Not(True()), Not(True())}},
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &orChecker{
				checkers: tt.fields.checkers,
			}
			if got := c.NeedFilter(nil, nil, nil); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_xorChecker_NeedFilter(t *testing.T) {
	type fields struct {
		a Checker
		b Checker
	}
	tests := []struct {
		name   string
		fields fields
		want   bool
	}{
		{
			name:   "xor(true, true)",
			fields: fields{a: True(), b: True()},
			want:   false,
		}, {
			name:   "xor(true, false)",
			fields: fields{a: True(), b: Not(True())},
			want:   true,
		}, {
			name:   "xor(false, true)",
			fields: fields{a: Not(True()), b: True()},
			want:   true,
		}, {
			name:   "xor(false, false)",
			fields: fields{a: Not(True()), b: Not(True())},
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &xorChecker{
				a: tt.fields.a,
				b: tt.fields.b,
			}
			if got := c.NeedFilter(nil, nil, nil); got != tt.want {
				t.Errorf("NeedFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}
