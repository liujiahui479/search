package api

import (
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (r *api) createStrategy(c *gin.Context) {
	var strategy table2.Strategy
	err := c.ShouldBindJSON(&strategy)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strategy.Name == "" || strategy.BusinessName == "" || strategy.ConfigID == 0 || strategy.ExpDomain == "" || strategy.ExpName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}
	strategy.State = table2.StrategyStateOnline

	var count int64
	r.db.Model(&table2.Strategy{}).Where("strategy_name = ? and config_id = ?", strategy.Name, strategy.ConfigID).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "this name already exist"})
		return
	}

	err = r.db.Create(&strategy).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "strategy create success"})
}

func (r *api) getStrategyList(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": " configID is required"})
		return
	}
	var strategies table2.Strategies
	err = r.db.Where("config_id = ?", query.ConfigID).Find(&strategies).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "strategy list get success", "data": strategies})
}

func (r *api) getExpGroupList(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}
	var strategy table2.Strategy
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).First(&strategy)
	if strategy.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}
	groups := strings.Split(strategy.ExpGroups, ";")
	c.JSON(http.StatusOK, gin.H{"message": "exp group list get success", "data": groups})
}

func (r *api) addExpGroup(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 || query.ExpGroup == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}

	var strategy table2.Strategy
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).First(&strategy)
	if strategy.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}

	var groups []string
	if strategy.ExpGroups != "" {
		splitGroups := strings.Split(strategy.ExpGroups, ";")
		for _, group := range splitGroups {
			if group != "" {
				groups = append(groups, group)
			}
		}
	}

	for _, group := range groups {
		if group == query.ExpGroup {
			c.JSON(http.StatusBadRequest, gin.H{"error": "exp group already exists"})
			return
		}
	}
	groups = append(groups, query.ExpGroup)

	sort.Strings(groups)
	strategy.ExpGroups = strings.Join(groups, ";")
	err = r.db.Model(&strategy).Where("id = ?", strategy.ID).Update("exp_groups", strategy.ExpGroups).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp group add success"})
}

func (r *api) addExpLogic(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 || query.ExpGroup == "" || query.LogicName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID and expGroup and expLogic is required"})
		return
	}
	var logic table2.Logic
	r.db.Where("business_name = ? and config_id = ? and resource_name = ?", query.BusinessName, query.ConfigID, query.LogicName).First(&logic)
	if logic.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "logic not found"})
		return
	}
	var graph table2.Graph
	r.db.Where("config_id = ? and business_name = ?", query.ConfigID, query.BusinessName).First(&graph)
	if graph.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "graph not found"})
		return
	}
	graph.Graph.NodeAddExp(logic.Name, logic.Stage, query.StrategyName)
	logic.ExpGroup = query.ExpGroup
	logic.StrategyName = query.StrategyName

	err = r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&logic).Where("id = ?", logic.ID).Select("exp_group", "strategy_name").Updates(logic).Error; err != nil {
			return err
		}
		if err := tx.Model(&graph).Where("id = ?", graph.ID).Updates(&graph).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp logic add success"})
}

func (r *api) getExpLogicList(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 || query.ExpGroup == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID and expGroup is required"})
		return
	}
	var logics table2.Logics
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ? and exp_group = ?", query.StrategyName, query.BusinessName, query.ConfigID, query.ExpGroup).Find(&logics)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp logic list get success", "data": logics})
}

func (r *api) addExpBase(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 || query.LogicName == "" || query.ExpGroup == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID and expLogic and expGroup is required"})
		return
	}
	var logic table2.Logic
	r.db.Where("business_name = ? and config_id = ? and resource_name = ?", query.BusinessName, query.ConfigID, query.LogicName).First(&logic)
	if logic.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "logic not found"})
		return
	}
	logic.ExpBase = query.ExpBaseLogicName
	err = r.db.Model(&logic).Where("id = ?", logic.ID).Update("exp_base", logic.ExpBase).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp base add success"})
}

func (r *api) getExpBaseList(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}

	var logics table2.Logics
	r.db.Where("business_name = ? and config_id = ? and strategy_name = ?", query.BusinessName, query.ConfigID, "").Find(&logics)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp base list get success", "data": logics})
}

func (r *api) deleteExpLogic(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 || query.LogicName == "" || query.ExpGroup == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID and expLogic and expGroup is required"})
		return
	}
	var logic table2.Logic
	r.db.Where("business_name = ? and config_id = ? and resource_name = ?", query.BusinessName, query.ConfigID, query.LogicName).First(&logic)
	if logic.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "logic not found"})
		return
	}
	logic.ExpGroup = ""
	logic.ExpBase = ""
	logic.StrategyName = ""
	err = r.db.Model(&logic).Where("id = ?", logic.ID).Select("exp_group", "exp_base", "strategy_name").Updates(logic).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "exp logic delete success"})
}

func (r *api) offlineStrategy(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}

	var strategy table2.Strategy
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).First(&strategy)
	if strategy.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}
	strategy.State = table2.StrategyStateOffline

	var logics table2.Logics
	err = r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", strategy.Name, strategy.BusinessName, strategy.ConfigID).Find(&logics).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	graph := &table2.Graph{}
	r.db.Where("config_id = ? and business_name = ?", strategy.ConfigID, strategy.BusinessName).First(graph)
	if graph.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "graph not found"})
		return
	}

	for _, logic := range logics {
		err := graph.Graph.OfflineNode(logic.Name, logic.Stage)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		graph.Graph.UpdateAllNodes()
		graph.Graph.CutEdge()
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&strategy).Where("id = ?", strategy.ID).Update("state", table2.StrategyStateOffline).Error; err != nil {
			return err
		}
		if err := tx.Model(&graph).Where("id = ?", graph.ID).Updates(graph).Error; err != nil {
			return err
		}

		if err := tx.Where("strategy_name = ? and business_name = ? and config_id = ?", strategy.Name, strategy.BusinessName, strategy.ConfigID).Delete(&table2.Logic{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "strategy offline success"})
}

func (r *api) pushStrategy(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.StrategyName == "" || query.ExpGroup == "" || query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and group and configID is required"})
		return
	}
	var strategy table2.Strategy
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).First(&strategy)
	if strategy.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}

	var logics table2.Logics
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).Find(&logics)
	if len(logics) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "logics not found"})
		return
	}

	graph := &table2.Graph{}
	r.db.Where("config_id = ? and business_name = ?", query.ConfigID, query.BusinessName).First(graph)
	if graph.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "graph not found"})
		return
	}

	var targetLogics table2.Logics
	var offlineLogics table2.Logics

	for _, logic := range logics {
		if logic.ExpGroup == query.ExpGroup {
			targetLogics = append(targetLogics, logic)
		} else {
			offlineLogics = append(offlineLogics, logic)
		}
	}

	var otherStrategyLogics table2.Logics

	for _, logic := range targetLogics {

		graph.Graph.PushNode(logic.Name, logic.Stage)
		if logic.ExpBase != "" {
			var baseLogic table2.Logic
			r.db.Where("business_name = ? and config_id = ? and resource_name = ?", logic.BusinessName, logic.ConfigID, logic.ExpBase).First(&baseLogic)
			if baseLogic.ID == 0 {
				c.JSON(http.StatusNotFound, gin.H{"error": "base logic not found" + logic.ExpBase})
				return
			}

			var otherLogics table2.Logics
			r.db.Where("strategy_name != ? and business_name = ? and config_id = ? and exp_base = ?", logic.StrategyName, logic.BusinessName, logic.ConfigID, logic.ExpBase).Find(&otherLogics)

			for _, l := range otherLogics {
				l.ExpBase = logic.Name
				otherStrategyLogics = append(otherStrategyLogics, l)
			}

			offlineLogics = append(offlineLogics, &baseLogic)
		}

		logic.ExpBase = ""
		logic.ExpGroup = ""
		logic.StrategyName = ""
	}

	for _, logic := range offlineLogics {
		graph.Graph.OfflineNode(logic.Name, logic.Stage)
		graph.Graph.UpdateAllNodes()
		graph.Graph.CutEdge()
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Model(&strategy).Where("id = ?", strategy.ID).Update("state", table2.StrategyStatePushed).Error; err != nil {
			return err
		}

		if err := tx.Model(&graph).Where("id = ?", graph.ID).Updates(graph).Error; err != nil {
			return err
		}

		for _, logic := range offlineLogics {
			if err := tx.Where("id = ?", logic.ID).Delete(&table2.Logic{}).Error; err != nil {
				return err
			}
		}

		for _, logic := range targetLogics {
			if err := tx.Model(&logic).Where("id = ?", logic.ID).Select("exp_base", "exp_group", "strategy_name").Updates(logic).Error; err != nil {
				return err
			}
		}

		for _, logic := range otherStrategyLogics {
			if err := tx.Model(&logic).Where("id = ?", logic.ID).Select("exp_base").Updates(logic).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "strategy push success"})
}

func (r *api) deleteStrategy(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if query.StrategyName == "" || query.BusinessName == "" || query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategyName and businessName and configID is required"})
		return
	}

	var strategy table2.Strategy
	r.db.Where("strategy_name = ? and business_name = ? and config_id = ?", query.StrategyName, query.BusinessName, query.ConfigID).First(&strategy)
	if strategy.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Where("strategy_name = ? and business_name = ? and config_id = ?", strategy.Name, strategy.BusinessName, strategy.ConfigID).Delete(&table2.Logic{}).Error; err != nil {
			return err
		}

		if err := tx.Where("id = ?", strategy.ID).Delete(&table2.Strategy{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "strategy delete success"})
}
