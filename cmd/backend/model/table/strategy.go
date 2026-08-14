package table

import (
	"sort"
	"strings"
	"time"
)

type Strategy struct {
	ID           int64
	Name         string `gorm:"type:varchar(200);column:strategy_name;not null;default:'';comment:'资源名称'"`
	ConfigID     int64
	BusinessName string
	ExpDomain    string
	ExpName      string
	Desc         string `gorm:"type:varchar(200);column:strategy_desc;not null;default:'';comment:'资源名称'"`
	ExpGroups    string
	State        int
	Owner        string    `gorm:"type:varchar(200);column:strategy_owner;not null;default:'';comment:'资源名称'"`
	CreatedAt    time.Time `gorm:"comment:'创建时间'"`
	UpdatedAt    time.Time `gorm:"comment:'更新时间'"`
}

const (
	StrategyStateOnline  = 1
	StrategyStateOffline = 2
	StrategyStatePushed  = 3
)

func (s Strategy) GetExpGroups() []string {
	groups := strings.Split(s.ExpGroups, ";")
	return groups
}

func (s *Strategy) AddExpGroup(group string) {
	originalGroup := s.GetExpGroups()
	for _, o := range originalGroup {
		if o == group {
			return
		}
	}
	originalGroup = append(originalGroup, group)
	sort.Slice(originalGroup, func(i, j int) bool {
		return originalGroup[i] < originalGroup[j]
	})
	s.ExpGroups = strings.Join(originalGroup, ";")
}

type Strategies []*Strategy

func (s *Strategies) FindByName(name string) *Strategy {
	for _, s := range *s {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func (s *Strategies) FindByBusinessName(businessName string) Strategies {
	var result Strategies
	for _, s := range *s {
		if s.BusinessName == businessName && s.State == StrategyStateOnline {
			result = append(result, s)
		}
	}
	return result
}

func (s *Strategies) FindSame(expName, expDomain string) *Strategy {
	for _, s := range *s {
		if s.ExpName == expName && s.ExpDomain == expDomain {
			return s
		}
	}
	return nil
}

func (*Strategy) TableName() string {
	return "strategy"
}

func (s *Strategies) OnlineStrategies(business string) Strategies {
	var result = make(Strategies, 0, 0)
	for _, strategy := range *s {
		if strategy.State == StrategyStateOnline && strategy.BusinessName == business {
			result = append(result, strategy)
		}
	}
	return result
}
