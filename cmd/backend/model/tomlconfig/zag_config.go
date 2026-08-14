package tomlconfig

type GraphFile struct {
	BaseDir     string      `toml:"baseDir"`
	StrategyDir string      `toml:"iterativeDir"`
	Graph       TomlGraph   `toml:"graph"`
	Stages      []TomlStage `toml:"stages"`
}

type TomlGraph struct {
	Business string `toml:"business"`
	Name     string `toml:"name"`
	Version  string `toml:"version"`
}

type TomlStage struct {
	Name      string   `toml:"name"`
	PreStages []string `toml:"preStages,omitempty"`
}

type TomlStages []TomlStage

func (receiver TomlStages) FindByName(name string) *TomlStage {
	for _, item := range receiver {
		if item.Name == name {
			return &item
		}
	}
	return nil
}

type LogicsFile struct {
	Name   string  `toml:"stage"`
	Logics []Logic `toml:"logics"`
}

type Logic struct {
	Class   string            `toml:"class"`
	Name    string            `toml:"name"`
	Config  map[string]string `toml:"config"`
	Depend  Depend            `toml:"depend"`
	Control Control           `toml:"control"`
}

type Control struct {
	SelectEdge map[string][]string `toml:"selectEdge"`
	AB         map[string]string   `toml:"enableAb"`
}

type Depend struct {
	PreLogic  []string `toml:"preLogic"`
	PostLogic []string `toml:"postLogic"`
}

type AB struct {
	Domain   string `toml:"domain"`
	ExpParam string `toml:"expParam"`
}

type StrategyFile struct {
	Strategys []Strategy `toml:"strategys"`
}

type Strategy struct {
	Name   string          `toml:"name"`
	AB     AB              `toml:"ab"`
	Logics []StrategyLogic `toml:"logics"`
}

type StrategyFiles []*StrategyFile

func (receiver StrategyFiles) FindStrategyByStage(stage string) []StrategyLogic {
	var logics []StrategyLogic
	for _, item := range receiver {
		for _, strategy := range item.Strategys {
			for _, logic := range strategy.Logics {
				if logic.Stage == stage {
					logics = append(logics, logic)
				}
			}
		}
	}
	return logics
}

type StrategyLogic struct {
	Stage  string            `toml:"stage"`
	Base   string            `toml:"base,omitempty"`
	Class  string            `toml:"class"`
	Name   string            `toml:"name"`
	Config map[string]string `toml:"config,omitempty"`
	Depend Depend            `toml:"depend,omitempty"`
}
