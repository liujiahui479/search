ALTER TABLE class_template
	ADD COLUMN shadow_branch VARCHAR(255) NOT NULL DEFAULT '' COMMENT '配置生成影子分支',
	ADD COLUMN shadow_commit_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '影子分支最近配置提交',
	ADD COLUMN shadow_conflict INT NOT NULL DEFAULT 0 COMMENT '影子分支合并是否冲突';
