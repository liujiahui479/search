package table

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/tomlconfig"
	"sort"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type NodeGraph struct {
	ID          int64     `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	Name        string    `gorm:"type:varchar(50);default:'';not null;comment:'类别名称'" json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	EndLogic    string    `json:"end_logic"`
	Timeout     string    `json:"timeout"`
	Groups      Groups    `json:"groups"`
	Edges       Edges     `json:"edges"`
	AllNodes    *AllNodes `json:"all_nodes"`
}

type AllNodes struct {
	Nodes Nodes `json:"nodes"`
	Edges Edges `json:"edges"`
}

type Edge struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

type Node struct {
	ID          int64  `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	State       string `json:"state"`
	Strategy    string `json:"strategy"`
	CoordinateX int    `json:"coordinate_x"`
	CoordinateY int    `json:"coordinate_y"`
}
type Group struct {
	Name      string `json:"name"`
	Nodes     Nodes  `json:"nodes"`
	Edges     Edges  `json:"edges"`
	LastNodes Nodes  `json:"-"`
}

type QueryGroupParam struct {
	ConfigID     int64  `form:"configID"`
	BusinessName string `form:"businessName"`
	Group        *Group `form:"group"`
}

type GroupsParam struct {
	ConfigID     int64  `form:"configID"`
	BusinessName string `form:"businessName"`
	Groups       Groups `form:"groups"`
	Edges        Edges  `form:"edges"`
}

type Groups []*Group
type Edges []*Edge
type Nodes []*Node

func (e Nodes) findByName(name string) *Node {
	for _, n := range e {
		if n.Name == name {
			return n
		}
	}
	return nil
}

func (e Edges) findByFrom(nodeName string) Edges {
	var edges Edges
	for _, edge := range e {
		if edge.From == nodeName {
			edges = append(edges, edge)
		}
	}
	return edges
}

func (e Edges) findByTo(nodeName string) Edges {
	var edges Edges
	for _, edge := range e {
		if edge.To == nodeName {
			edges = append(edges, edge)
		}
	}
	return edges
}

func (receiver Groups) FindByName(name string) *Group {
	for _, item := range receiver {
		if item.Name == name {
			return item
		}
	}
	return nil
}

func NewNodeGraph() *NodeGraph {
	return &NodeGraph{
		AllNodes: &AllNodes{
			Nodes: make([]*Node, 0),
			Edges: make([]*Edge, 0),
		},
		Groups: make([]*Group, 0),
		Edges:  make([]*Edge, 0),
	}
}

func (r *NodeGraph) GenerateNodeGraph(stageFiles []*tomlconfig.LogicsFile, strategyFiles tomlconfig.StrategyFiles, entryFile tomlconfig.GraphFile) error {
	r.Name = entryFile.Graph.Name
	r.Version = entryFile.Graph.Version

	for _, stage := range stageFiles {
		group := r.getGroupByTomlStage(*stage)
		group.setGroupByStrategy(strategyFiles.FindStrategyByStage(stage.Name))
		r.Groups = append(r.Groups, group)

		r.AllNodes.Edges = append(r.AllNodes.Edges, group.Edges...)
		r.AllNodes.Nodes = append(r.AllNodes.Nodes, group.Nodes...)
	}

	var groups Groups = r.Groups
	for _, stage := range entryFile.Stages {
		for _, preStage := range stage.PreStages {
			currGroup := groups.FindByName(stage.Name)
			preGroup := groups.FindByName(preStage)
			if currGroup == nil || preGroup == nil {
				return fmt.Errorf("group %s not found", stage.Name)
			}
			groupEdge := &Edge{
				Name: fmt.Sprintf("%s-%s", preGroup.Name, currGroup.Name),
				From: preGroup.Name,
				To:   currGroup.Name,
			}
			r.Edges = append(r.Edges, groupEdge)

			for _, node := range currGroup.Nodes {
				for _, preLastNode := range preGroup.LastNodes {
					edge := &Edge{
						Name: fmt.Sprintf("%s-%s", preLastNode.Name, node.Name),
						From: preLastNode.Name,
						To:   node.Name,
					}
					r.AllNodes.Edges = append(r.AllNodes.Edges, edge)
				}
			}
		}
	}

	groupsAfterSort := make(Groups, 0)
	for _, stage := range entryFile.Stages {
		group := groups.FindByName(stage.Name)
		groupsAfterSort = append(groupsAfterSort, group)
	}
	r.Groups = groupsAfterSort
	r.CutEdge()
	return nil
}

func (r *NodeGraph) getGroupByTomlStage(stage tomlconfig.LogicsFile) *Group {

	var groupNodes Nodes
	for _, l := range stage.Logics {
		groupNodes = append(groupNodes, &Node{Name: l.Name})
	}

	dependedNodes := make(map[string]struct{})
	var group = &Group{Name: stage.Name}
	var edges []*Edge
	for _, tomlLogic := range stage.Logics {
		for _, preLogic := range tomlLogic.Depend.PreLogic {
			dependedNodes[preLogic] = struct{}{}
			var edge = &Edge{
				Name: fmt.Sprintf("%s-%s", preLogic, tomlLogic.Name),
				From: preLogic,
				To:   tomlLogic.Name,
			}
			edges = append(edges, edge)
		}
		group.Nodes = append(group.Nodes, &Node{Name: tomlLogic.Name})
	}

	var lastNodes []*Node
	for _, tomlLogic := range stage.Logics {
		if _, ok := dependedNodes[tomlLogic.Name]; !ok {
			lastNodes = append(lastNodes, &Node{Name: tomlLogic.Name})
		}
	}
	group.LastNodes = lastNodes
	group.Edges = edges
	return group
}

func (r *Group) setGroupByStrategy(logics []tomlconfig.StrategyLogic) error {
	fmt.Println("group_s:", r.Name, "len:", len(logics))
	if len(logics) == 0 {
		return nil
	}
	for _, logic := range logics {
		node := &Node{Name: logic.Name}
		r.Nodes = append(r.Nodes, node)

		for _, preLogic := range logic.Depend.PreLogic {
			edge := &Edge{Name: fmt.Sprintf("%s-%s", preLogic, logic.Name), From: preLogic, To: logic.Name}
			r.Edges = append(r.Edges, edge)
		}

		for _, postLogic := range logic.Depend.PostLogic {
			edge := &Edge{Name: fmt.Sprintf("%s-%s", logic.Name, postLogic), From: logic.Name, To: postLogic}
			r.Edges = append(r.Edges, edge)
		}
	}

	lastNodes := make([]*Node, 0)
	for _, node := range r.Nodes {
		if r.Edges.findByFrom(node.Name) == nil {
			lastNodes = append(lastNodes, node)
		}
	}
	r.LastNodes = lastNodes
	return nil
}

func (r *NodeGraph) CutEdge() {

	var dp = make(map[string]map[string]bool, len(r.AllNodes.Nodes))
	var newEdges []*Edge = make([]*Edge, 0, len(r.AllNodes.Edges))
	for _, edge := range r.AllNodes.Edges {
		if r.hasIndirectPath(edge.From, edge.To, edge.Name, r.AllNodes.Edges, dp) {
			continue
		}
		newEdges = append(newEdges, edge)
	}

	for _, group := range r.Groups {
		dp = make(map[string]map[string]bool, len(group.Nodes))
		groupEdges := make([]*Edge, 0, len(group.Edges))
		for _, edge := range group.Edges {
			if r.hasIndirectPath(edge.From, edge.To, edge.Name, group.Edges, dp) {
				continue
			}
			groupEdges = append(groupEdges, edge)
		}
		group.Edges = groupEdges
	}

	var newGroupEdges []*Edge = make([]*Edge, 0, len(r.Edges))
	dp = make(map[string]map[string]bool, len(r.Groups))
	for _, edge := range r.Edges {
		if r.hasIndirectPath(edge.From, edge.To, edge.Name, r.Edges, dp) {
			continue
		}
		newGroupEdges = append(newGroupEdges, edge)
	}

	r.AllNodes.Edges = newEdges
	r.Edges = newGroupEdges
}

func (r *NodeGraph) hasIndirectPath(source string, target string, exportEdge string, all []*Edge, dp map[string]map[string]bool) bool {
	if source == target {
		return true
	}
	dpTarget := target + exportEdge
	if memory, ok := dp[source][dpTarget]; ok {
		return memory
	}
	if dp[source] == nil {
		dp[source] = make(map[string]bool)
	}

	for _, edge := range all {

		if edge.Name == exportEdge {
			continue
		}
		if edge.From == source {
			if r.hasIndirectPath(edge.To, target, exportEdge, all, dp) {
				dp[source][dpTarget] = true
				return true
			}
		}
	}
	dp[source][dpTarget] = false
	return false
}

func (r *NodeGraph) SetNodeIDByTableLogics(tableLogics Logics) {
	for _, node := range r.AllNodes.Nodes {
		tableLogic := tableLogics.FindByName(node.Name)
		if tableLogic == nil {
			log.Errorf(context.Background(), "tableLogic %s not found", node.Name)
			continue
		}
		node.ID = tableLogic.ID
		node.Strategy = tableLogic.StrategyName
	}

	for _, g := range r.Groups {
		for _, n := range g.Nodes {
			tableLogic := tableLogics.FindByName(n.Name)
			if tableLogic == nil {
				log.Errorf(context.Background(), "tableLogic %s not found", n.Name)
				continue
			}
			n.ID = tableLogic.ID
			n.Strategy = tableLogic.StrategyName
		}
	}
}

func (r *NodeGraph) GenerateGraphFile() (error, *tomlconfig.GraphFile) {

	var graphFile = tomlconfig.GraphFile{
		BaseDir:     "logics",
		StrategyDir: "iterative",
		Graph: tomlconfig.TomlGraph{
			Version:  r.Version,
			Name:     r.Name,
			Business: r.Name,
		},
	}
	var stages Groups = r.Groups
	for _, g := range r.Groups {
		var zagStage = tomlconfig.TomlStage{Name: g.Name}

		dependGroups := make([]string, 0)
		for _, s := range r.Edges {
			if s.To != g.Name {
				continue
			}
			dependGroups = append(dependGroups, s.From)
		}

		for _, name := range dependGroups {
			s := stages.FindByName(name)
			if s == nil {
				return fmt.Errorf("stageConfig %v not found", name), nil
			}
			zagStage.PreStages = append(zagStage.PreStages, s.Name)
		}
		graphFile.Stages = append(graphFile.Stages, zagStage)
	}
	return nil, &graphFile
}

func (r *NodeGraph) GenerateLogicsFile(logics Logics, strategies Strategies) ([]*tomlconfig.LogicsFile, error) {

	var logicsFiles []*tomlconfig.LogicsFile
	for _, g := range r.Groups {
		logicsFile, err := generateLogicsFile(*g, logics)
		if err != nil {
			return nil, err
		}
		logicsFiles = append(logicsFiles, logicsFile)
	}

	return logicsFiles, nil
}

func (r *NodeGraph) GenerateStrategyFile(logics Logics, strategies Strategies, businessName string) ([]*tomlconfig.StrategyFile, error) {

	strategies = strategies.FindByBusinessName(businessName)
	logics = logics.FindByBusinessName(businessName)

	var strategyFiles []*tomlconfig.StrategyFile
	for _, s := range strategies {
		if s.State == StrategyStateOffline {
			continue
		}

		zagStrategyFile := &tomlconfig.StrategyFile{}

		for _, g := range s.GetExpGroups() {
			zagStrategy := tomlconfig.Strategy{
				Name: fmt.Sprintf("%s-%v", s.Name, g),
				AB: tomlconfig.AB{
					Domain:   s.ExpDomain,
					ExpParam: fmt.Sprintf("%s=%s", s.ExpName, g),
				},
			}
			for _, l := range logics.FindByStrategyGroup(s.Name, g) {
				var params param.Params = l.Params
				zagStrategyLogic := tomlconfig.StrategyLogic{
					Name:   l.Name,
					Stage:  l.Stage,
					Config: params.ToMap(),
					Class:  l.ClassName,
					Base:   l.ExpBase,
				}

				currGroup := r.Groups.FindByName(l.Stage)
				if currGroup == nil {
					return nil, fmt.Errorf("stage %v not found", l.Stage)
				}

				var dependLogics []*Logic
				for _, e := range currGroup.Edges {
					if e.To != l.Name {
						continue
					}
					node := currGroup.Nodes.findByName(e.From)
					if node == nil {
						return nil, fmt.Errorf("node %v not found", e.From)
					}
					logic := logics.FindByID(node.ID)
					if logic == nil {
						return nil, fmt.Errorf("logic %v not found ,name %s", node.ID, node.Name)
					}
					dependLogics = append(dependLogics, logic)
				}

				for _, l := range dependLogics {
					zagStrategyLogic.Depend.PreLogic = append(zagStrategyLogic.Depend.PreLogic, l.Name)
				}
				zagStrategy.Logics = append(zagStrategy.Logics, zagStrategyLogic)

			}
			zagStrategyFile.Strategys = append(zagStrategyFile.Strategys, zagStrategy)
		}
		strategyFiles = append(strategyFiles, zagStrategyFile)
	}
	return strategyFiles, nil
}

func generateLogicsFile(group Group, logics Logics) (*tomlconfig.LogicsFile, error) {

	var logicsFile = &tomlconfig.LogicsFile{Name: group.Name}

	for _, n := range group.Nodes {
		if n.Strategy != "" {
			continue
		}
		logic := logics.FindByID(n.ID)
		if logic == nil {
			return nil, fmt.Errorf("node %v not found,name %s", n.ID, n.Name)
		}
		var params param.Params = logic.Params
		var zagLogic = tomlconfig.Logic{
			Class:  logic.ClassName,
			Name:   logic.Name,
			Config: params.ToMap(),
		}

		var dependLogics []*Logic
		for _, e := range group.Edges {
			if e.To != n.Name {
				continue
			}
			node := group.Nodes.findByName(e.From)
			if node == nil {
				return nil, fmt.Errorf("node %v not found", e.From)
			}
			logic := logics.FindByID(node.ID)
			if logic == nil {
				return nil, fmt.Errorf("logic %v not found", node.ID)
			}
			dependLogics = append(dependLogics, logic)
		}

		for _, l := range dependLogics {
			zagLogic.Depend.PreLogic = append(zagLogic.Depend.PreLogic, l.Name)
		}

		if logic.LabDomain != "" && logic.LabActive {
			zagLogic.Control.AB = make(map[string]string)
			zagLogic.Control.AB["domain"] = logic.LabDomain
			zagLogic.Control.AB["expParam"] = logic.LabParam
			if logic.LabReverse == LabReverseActive {
				zagLogic.Control.AB["paramHit"] = "1"
			}
		}

		if logic.Exps != nil && len(logic.Exps) > 0 {
			var expConfigs = make(map[string]string)
			for _, exp := range logic.Exps {
				domainConfig := fmt.Sprintf("%s.exps", exp.LabDomain)
				if expConfigs[domainConfig] != "" {
					expConfigs[domainConfig] = fmt.Sprintf("%s,%s", expConfigs[domainConfig], exp.LabID)
				} else {
					expConfigs[domainConfig] = exp.LabID
				}
			}

			for k, v := range expConfigs {
				zagLogic.Config[k] = v
			}
		}

		if logic.ConditionEdge != nil && len(logic.ConditionEdge) > 0 {
			zagLogic.Control.SelectEdge = logic.ConditionEdge

			keys := make([]string, 0, len(logic.ConditionEdge))
			for k := range logic.ConditionEdge {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			for _, k := range keys {
				for _, l := range logic.ConditionEdge[k] {
					zagLogic.Depend.PostLogic = append(zagLogic.Depend.PostLogic, l)
				}
			}
		}

		logicsFile.Logics = append(logicsFile.Logics, zagLogic)
	}
	return logicsFile, nil
}

func (r *NodeGraph) UpdateAllNodes() {
	if r.AllNodes == nil {
		r.AllNodes = &AllNodes{}
	}
	r.AllNodes.Nodes = make(Nodes, 0)
	r.AllNodes.Edges = make(Edges, 0)

	for _, g := range r.Groups {

		lastNodes := make([]*Node, 0)
		for _, n := range g.Nodes {
			if g.Edges.findByFrom(n.Name) == nil {
				lastNodes = append(lastNodes, n)
			}
		}
		g.LastNodes = lastNodes

		for _, n := range g.Nodes {
			if e := g.Edges.findByFrom(n.Name); e == nil {
				g.LastNodes = append(g.LastNodes, n)
			}
			r.AllNodes.Nodes = append(r.AllNodes.Nodes, n)
		}
		r.AllNodes.Edges = append(r.AllNodes.Edges, g.Edges...)
	}

	for _, g := range r.Groups {
		for _, e := range r.Edges.findByTo(g.Name) {
			nodes := r.Groups.FindByName(e.From).LastNodes
			for _, lastNode := range nodes {
				for _, currNode := range g.Nodes {
					newEdge := &Edge{
						Name: fmt.Sprintf("%s-%s", lastNode.Name, currNode.Name),
						From: lastNode.Name,
						To:   currNode.Name,
					}
					r.AllNodes.Edges = append(r.AllNodes.Edges, newEdge)
				}
			}
		}
	}

	visitedEdges := make(map[string]bool)
	visitedNodes := make(map[string]bool)

	uniqueEdges := make(Edges, 0, 0)
	uniqueNodes := make(Nodes, 0, 0)
	for _, e := range r.AllNodes.Edges {
		if ok, _ := visitedEdges[e.Name]; ok {
			continue
		}
		uniqueEdges = append(uniqueEdges, e)
		visitedEdges[e.Name] = true
	}
	for _, n := range r.AllNodes.Nodes {
		if ok, _ := visitedNodes[n.Name]; ok {
			continue
		}
		uniqueNodes = append(uniqueNodes, n)
		visitedNodes[n.Name] = true
	}
	r.AllNodes.Edges = uniqueEdges
	r.AllNodes.Nodes = uniqueNodes
}

func (r *NodeGraph) NodeAddExp(name string, stage string, strategyName string) error {
	group := r.Groups.FindByName(stage)
	if group == nil {
		return fmt.Errorf("stage %s not found", stage)
	}
	node := group.Nodes.findByName(name)
	if node == nil {
		return fmt.Errorf("node %s not found", name)
	}
	node.Strategy = strategyName

	for _, n := range r.AllNodes.Nodes {
		if n.Name == name {
			n.Strategy = strategyName
		}
	}
	return nil
}

func (r *NodeGraph) PushNode(name string, stage string) error {
	group := r.Groups.FindByName(stage)
	if group == nil {
		return fmt.Errorf("stage %s not found", stage)
	}
	node := group.Nodes.findByName(name)
	if node == nil {
		return fmt.Errorf("node %s not found", name)
	}
	node.Strategy = ""

	for _, n := range r.AllNodes.Nodes {
		if n.Name == name {
			n.Strategy = ""
		}
	}

	return nil
}

func (r *NodeGraph) OfflineNode(name string, stage string) error {
	group := r.Groups.FindByName(stage)
	if group == nil {
		return fmt.Errorf("stage %s not found", stage)
	}
	node := group.Nodes.findByName(name)
	if node == nil {
		return fmt.Errorf("node %s not found", name)
	}

	newNodes := make(Nodes, 0, len(group.Nodes))
	for _, n := range group.Nodes {
		if n.Name == name {
			continue
		}
		newNodes = append(newNodes, n)
	}
	group.Nodes = newNodes

	fromEdges := group.Edges.findByTo(name)
	toEdges := group.Edges.findByFrom(name)

	needDeleteEdges := make(map[string]bool)
	needAddEdges := make(Edges, 0)

	for _, from := range fromEdges {
		for _, to := range toEdges {
			newEdge := &Edge{
				Name: fmt.Sprintf("%s-%s", from.From, to.To),
				From: from.From,
				To:   to.To,
			}
			needAddEdges = append(needAddEdges, newEdge)
		}

		needDeleteEdges[from.Name] = true
	}

	for _, to := range toEdges {
		needDeleteEdges[to.Name] = true
	}

	newEdges := needAddEdges
	for _, edge := range group.Edges {
		if needDeleteEdges[edge.Name] {
			fmt.Println("delete edge", edge.Name)
			continue
		}
		newEdges = append(newEdges, edge)
	}

	uniqueEdges := make(Edges, 0)
	visited := make(map[string]bool)
	for _, edge := range newEdges {
		if visited[edge.Name] {
			continue
		}
		visited[edge.Name] = true
		uniqueEdges = append(uniqueEdges, edge)
	}

	group.Edges = uniqueEdges

	return nil
}
