package api

import (
	"context"
	"encoding/json"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"go/token"
	"go/types"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"github.com/gin-gonic/gin"
	"golang.org/x/tools/go/packages"
)

const (
	DefaultMaxDepth = 3
	DefaultTimeout  = 300
)

type ScanTarget struct {
	PackagePath string   `json:"packagePath"`
	StructName  string   `json:"structName"`
	Bussiness   []string `json:"bussiness"`
	Alias       string   `json:"alias"`
}

type StructInfo struct {
	Target      ScanTarget `json:"target"`
	FieldInfo   *FieldInfo `json:"fieldInfo"`
	PackageName string     `json:"packageName"`
	FullType    string     `json:"fullType"`
}

type FieldInfo struct {
	Name     string       `json:"name"`
	Type     string       `json:"type"`
	Tag      string       `json:"tag,omitempty"`
	Comment  string       `json:"comment,omitempty"`
	IsPtr    bool         `json:"isPtr"`
	IsSlice  bool         `json:"isSlice"`
	IsMap    bool         `json:"isMap"`
	KeyType  string       `json:"keyType,omitempty"`
	Children []*FieldInfo `json:"children,omitempty"`
	Package  string       `json:"package"`
	Position string       `json:"position,omitempty"`

	Truncated bool `json:"truncated,omitempty"`
}

type ContextMetaInfo struct {
	Structs      []*StructInfo `json:"structs"`
	Branch       string        `json:"branch"`
	Commit       string        `json:"commit"`
	Repository   string        `json:"repository"`
	Timestamp    time.Time     `json:"timestamp"`
	ModulePath   string        `json:"modulePath"`
	Dependencies []string      `json:"dependencies"`

	MaxDepth    int `json:"maxDepth"`
	ActualDepth int `json:"actualDepth"`
	TruncatedAt int `json:"truncatedAt,omitempty"`

	ScanTargets []ScanTarget `json:"scanTargets"`
}

type CodeAnalyzer struct {
	workDir    string
	packageCfg *packages.Config
	visited    sync.Map
	fset       *token.FileSet

	maxDepth     int
	currentDepth int

	packageCache map[string]*packages.Package
	typeCache    map[string]*FieldInfo
	mutex        sync.RWMutex

	stats struct {
		packageLoads      int64
		packageCacheHits  int64
		typeCacheHits     int64
		totalAnalysisTime time.Duration
	}
}

var defaultScanTargets = []ScanTarget{
	{
		PackagePath: "./maga/zplus/model/user",
		StructName:  "User",
		Alias:       "ZplusUser",
		Bussiness:   []string{"zplus-search", "zplus-feed"},
	},
	{
		PackagePath: "./maga/zplus/model/item",
		StructName:  "Item",
		Alias:       "ZplusItem",
		Bussiness:   []string{"zplus-search", "zplus-feed"},
	},
	{
		PackagePath: "./maga/zplus/model/context",
		StructName:  "Context",
		Alias:       "ZplusContext",
		Bussiness:   []string{"zplus-search", "zplus-feed"},
	},
	{
		PackagePath: "./maga/plutus/model/user",
		StructName:  "User",
		Alias:       "PlutusUser",
		Bussiness:   []string{"plutus-adserver"},
	},
	{
		PackagePath: "./maga/plutus/model/item",
		StructName:  "Item",
		Alias:       "PlutusItem",
		Bussiness:   []string{"plutus-adserver"},
	},
	{
		PackagePath: "./maga/plutus/model/context",
		StructName:  "Context",
		Alias:       "PlutusContext",
		Bussiness:   []string{"plutus-adserver"},
	},
	{
		PackagePath: "./maga/adx/model/item",
		StructName:  "Item",
		Alias:       "AdxItem",
		Bussiness:   []string{"adx"},
	},
	{
		PackagePath: "./maga/adx/model/context",
		StructName:  "Context",
		Alias:       "AdxContext",
		Bussiness:   []string{"adx"},
	},
	{
		PackagePath: "./maga/model/user",
		StructName:  "User",
		Alias:       "CommonUser",
	},
	{
		PackagePath: "./maga/model/item",
		StructName:  "Item",
		Alias:       "CommonItem",
	},
	{
		PackagePath: "./maga/model/context",
		StructName:  "Context",
		Alias:       "CommonContext",
	},
}

func (r *api) generateCtxMeta(template table2.Template) error {
	branchName := template.BranchName
	commitID := template.CommitID

	gitToken := os.Getenv("TEST_GIT_TOKEN")
	if gitToken == "" {
		return fmt.Errorf("env variable TEST_GIT_TOKEN not set")
	}

	os.Setenv("GOPRIVATE", "git.in.zhihu.com")
	os.Setenv("GOPROXY", "https://goproxy.in.zhihu.com,https://goproxy.cn,https://goproxy.io")

	repositoryURL := fmt.Sprintf("https://oauth2:%s@git.in.zhihu.com/ad-engine/tower.git", gitToken)
	log.Warnf(context.Background(), "start generate CtxMeta, branch: %s", branchName)

	safeBranchName := strings.ReplaceAll(branchName, "/", "-")
	workDir, err := os.MkdirTemp("", fmt.Sprintf("tower-analysis-%s-", safeBranchName))
	if err != nil {
		return fmt.Errorf("create work dir err: %v", err)
	}
	defer os.RemoveAll(workDir)

	err = r.cloneRepository(repositoryURL, branchName, workDir)
	if err != nil {
		return fmt.Errorf("clone repository err: %v", err)
	}

	err = r.downloadDependencies(workDir)
	if err != nil {
		return fmt.Errorf("download dependencies err: %v", err)
	}

	maxDepth := getMaxDepthFromConfig()

	scanTargets := getScanTargetsFromConfig()

	analyzer := NewCodeAnalyzerWithDepth(workDir, maxDepth)
	contextMeta, err := analyzer.AnalyzeMultipleTargets(scanTargets)
	if err != nil {
		return fmt.Errorf("analyze targets err: %v", err)
	}

	contextMeta.Branch = branchName
	contextMeta.Commit = commitID
	contextMeta.Repository = repositoryURL
	contextMeta.Timestamp = time.Now()
	contextMeta.ScanTargets = scanTargets

	var classTamplates []*table2.Template

	err = r.db.Where("branch_name = ?", branchName).Find(&classTamplates).Error
	if err != nil {
		return fmt.Errorf("get classTamplates err: %v", err)
	}

	var bytes []byte
	if bytes, err = json.Marshal(contextMeta); err != nil {
		return fmt.Errorf("marshal contextMeta err: %v", err)
	}
	template.CtxMeta = string(bytes)
	template.BranchVersion++
	err = r.db.Save(template).Error
	if err != nil {
		return fmt.Errorf("save classTemplate err: %v", err)
	}

	log.Warnf(context.Background(), "successfully generated context meta ,branch: %s", branchName)
	return nil
}

func getScanTargetsFromConfig() []ScanTarget {

	if envTargets := os.Getenv("SCAN_TARGETS"); envTargets != "" {
		var targets []ScanTarget
		if err := json.Unmarshal([]byte(envTargets), &targets); err == nil && len(targets) > 0 {
			return targets
		}
	}

	return defaultScanTargets
}

func getMaxDepthFromConfig() int {

	if envDepth := os.Getenv("ANALYSIS_MAX_DEPTH"); envDepth != "" {
		if depth, err := strconv.Atoi(envDepth); err == nil && depth > 0 && depth <= 10 {
			return depth
		}
	}

	return DefaultMaxDepth
}

func (r *api) cloneRepository(repoURL, branch, workDir string) error {
	cmd := exec.Command("git", "clone", "-b", branch, "--depth", "1", repoURL, workDir)
	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %v, output: %s", err, output)
	}
	return nil
}

func (r *api) downloadDependencies(workDir string) error {
	cmd := exec.Command("go", "mod", "download")
	cmd.Dir = workDir
	cmd.Env = os.Environ()

	gitToken := os.Getenv("TEST_GIT_TOKEN")
	url := fmt.Sprintf(`url.https://oauth2:%s@git.in.zhihu.com/.insteadOf`, gitToken)

	gitCmd := exec.Command("git", "config", "--global", "--add",
		url, "git@git.in.zhihu.com:")
	gitCmd.Env = os.Environ()
	gitCmd.Run()

	gitCmd = exec.Command("git", "config", "--global", "--add",
		url, "https://git.in.zhihu.com/")
	gitCmd.Env = os.Environ()
	gitCmd.Run()

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod download failed: %v, output: %s", err, output)
	}
	return nil
}

func NewCodeAnalyzer(workDir string) *CodeAnalyzer {
	return NewCodeAnalyzerWithDepth(workDir, DefaultMaxDepth)
}

func NewCodeAnalyzerWithDepth(workDir string, maxDepth int) *CodeAnalyzer {
	ca := &CodeAnalyzer{
		workDir: workDir,
		visited: sync.Map{},
		fset:    token.NewFileSet(),
		packageCfg: &packages.Config{
			Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
				packages.NeedImports | packages.NeedTypes | packages.NeedSyntax |
				packages.NeedTypesInfo | packages.NeedTypesSizes,
			Dir: workDir,
		},
		maxDepth:     maxDepth,
		currentDepth: 0,
		packageCache: make(map[string]*packages.Package),
		typeCache:    make(map[string]*FieldInfo),
		mutex:        sync.RWMutex{},
	}
	return ca
}

func (ca *CodeAnalyzer) AnalyzeMultipleTargets(targets []ScanTarget) (*ContextMetaInfo, error) {
	startTime := time.Now()
	defer func() {
		ca.stats.totalAnalysisTime = time.Since(startTime)

		fmt.Printf("分析性能统计:\n")
		fmt.Printf("  总耗时: %v\n", ca.stats.totalAnalysisTime)
		fmt.Printf("  包加载次数: %d\n", ca.stats.packageLoads)
		fmt.Printf("  包缓存命中次数: %d\n", ca.stats.packageCacheHits)
		fmt.Printf("  类型缓存命中次数: %d\n", ca.stats.typeCacheHits)
		if ca.stats.packageLoads > 0 {
			fmt.Printf("  包缓存命中率: %.2f%%\n", float64(ca.stats.packageCacheHits)/float64(ca.stats.packageLoads+ca.stats.packageCacheHits)*100)
		}
	}()

	structs := make([]*StructInfo, 0, len(targets))
	structChan := make(chan *StructInfo, len(targets))
	errorChan := make(chan error, len(targets))

	maxWorkers := min(len(targets), 10)
	workerPool := make(chan struct{}, maxWorkers)

	var wg sync.WaitGroup

	for _, target := range targets {
		wg.Add(1)
		go func(target ScanTarget) {
			defer wg.Done()
			workerPool <- struct{}{}
			defer func() { <-workerPool }()

			structInfo, err := ca.analyzeSingleTargetOptimized(target)
			if err != nil {

				fmt.Printf("Warning: failed to analyze target %s.%s: %v\n", target.PackagePath, target.StructName, err)
				errorChan <- err
				return
			}
			structChan <- structInfo
		}(target)
	}

	wg.Wait()
	close(structChan)
	close(errorChan)

	for structInfo := range structChan {
		structs = append(structs, structInfo)
	}

	if len(structs) == 0 {
		return nil, fmt.Errorf("no valid structs found from targets")
	}

	modulePath, dependencies, err := ca.getModuleInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get module info: %v", err)
	}

	return &ContextMetaInfo{
		Structs:      structs,
		ModulePath:   modulePath,
		Dependencies: dependencies,
		MaxDepth:     ca.maxDepth,
		ActualDepth:  ca.currentDepth,
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (ca *CodeAnalyzer) analyzeSingleTargetOptimized(target ScanTarget) (*StructInfo, error) {

	pkg, err := ca.loadPackageWithCache(target.PackagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load package %s: %v", target.PackagePath, err)
	}

	targetStruct := pkg.Types.Scope().Lookup(target.StructName)
	if targetStruct == nil {
		return nil, fmt.Errorf("%s struct not found in package %s", target.StructName, target.PackagePath)
	}

	fullTypeName := fmt.Sprintf("%s.%s", targetStruct.Pkg().Path(), targetStruct.Name())

	fieldInfo, err := ca.analyzeTypeWithDepth(targetStruct.Type(), targetStruct.Pkg().Path(), 0)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze %s struct: %v", target.StructName, err)
	}

	return &StructInfo{
		Target:      target,
		FieldInfo:   fieldInfo,
		PackageName: pkg.Name,
		FullType:    fullTypeName,
	}, nil
}

func (ca *CodeAnalyzer) loadPackageWithCache(packagePath string) (*packages.Package, error) {
	ca.mutex.RLock()
	if pkg, exists := ca.packageCache[packagePath]; exists {
		ca.mutex.RUnlock()
		atomic.AddInt64(&ca.stats.packageCacheHits, 1)
		return pkg, nil
	}
	ca.mutex.RUnlock()

	atomic.AddInt64(&ca.stats.packageLoads, 1)
	pkgs, err := packages.Load(ca.packageCfg, packagePath)
	if err != nil {
		return nil, err
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages found at %s", packagePath)
	}

	pkg := pkgs[0]
	if len(pkg.Errors) > 0 {
		errMsgs := make([]string, len(pkg.Errors))
		for i, e := range pkg.Errors {
			errMsgs[i] = e.Error()
		}
		return nil, fmt.Errorf("package errors: %s", strings.Join(errMsgs, "; "))
	}

	ca.mutex.Lock()
	ca.packageCache[packagePath] = pkg
	ca.mutex.Unlock()

	return pkg, nil
}

func (ca *CodeAnalyzer) deepCopyFieldInfo(src *FieldInfo) *FieldInfo {
	if src == nil {
		return nil
	}

	dst := &FieldInfo{
		Name:      src.Name,
		Type:      src.Type,
		Tag:       src.Tag,
		Comment:   src.Comment,
		IsPtr:     src.IsPtr,
		IsSlice:   src.IsSlice,
		IsMap:     src.IsMap,
		KeyType:   src.KeyType,
		Package:   src.Package,
		Position:  src.Position,
		Truncated: src.Truncated,
	}

	if src.Children != nil {
		dst.Children = make([]*FieldInfo, len(src.Children))
		for i, child := range src.Children {
			dst.Children[i] = ca.deepCopyFieldInfo(child)
		}
	}

	return dst
}

func (ca *CodeAnalyzer) analyzeSingleTarget(target ScanTarget) (*StructInfo, error) {

	ca.visited = sync.Map{}
	ca.currentDepth = 0

	return ca.analyzeSingleTargetOptimized(target)
}

func (ca *CodeAnalyzer) AnalyzeUserContext() (*ContextMetaInfo, error) {

	userTarget := ScanTarget{
		PackagePath: "./zplus/model/user",
		StructName:  "User",
		Alias:       "User",
	}

	targets := []ScanTarget{userTarget}
	contextMeta, err := ca.AnalyzeMultipleTargets(targets)
	if err != nil {
		return nil, err
	}

	return contextMeta, nil
}

func (ca *CodeAnalyzer) analyzeType(typ interface{}, pkgPath string) (*FieldInfo, error) {
	return ca.analyzeTypeWithDepth(typ, pkgPath, 0)
}

func (ca *CodeAnalyzer) analyzeTypeWithDepth(typ interface{}, pkgPath string, depth int) (*FieldInfo, error) {

	if depth > ca.currentDepth {
		ca.currentDepth = depth
	}

	switch t := typ.(type) {
	case *types.Named:
		typeName := fmt.Sprintf("%s.%s", t.Obj().Pkg().Path(), t.Obj().Name())

		if depth == 0 {
			ca.mutex.RLock()
			if cached, exists := ca.typeCache[typeName]; exists {
				ca.mutex.RUnlock()
				atomic.AddInt64(&ca.stats.typeCacheHits, 1)
				return ca.deepCopyFieldInfo(cached), nil
			}
			ca.mutex.RUnlock()
		}

		field := &FieldInfo{
			Name:     t.Obj().Name(),
			Type:     typeName,
			Package:  t.Obj().Pkg().Path(),
			Children: make([]*FieldInfo, 0),
		}

		if pos := t.Obj().Pos(); pos.IsValid() {
			position := ca.fset.Position(pos)
			field.Position = fmt.Sprintf("%s:%d:%d", position.Filename, position.Line, position.Column)
		}

		underlying := t.Underlying()
		if structType, ok := underlying.(*types.Struct); ok {

			if depth >= ca.maxDepth {

				field.Truncated = true
			} else {

				if _, exists := ca.visited.Load(typeName); exists {

					field.Truncated = true
				} else {

					ca.visited.Store(typeName, true)
					err := ca.analyzeStructWithDepth(structType, field, depth+1)
					if err != nil {
						return nil, err
					}

					ca.visited.Delete(typeName)
				}
			}
		} else {

			ca.visited.Store(typeName, true)
		}

		if depth == 0 && !field.Truncated {
			ca.mutex.Lock()
			ca.typeCache[typeName] = ca.deepCopyFieldInfo(field)
			ca.mutex.Unlock()
		}

		return field, nil

	case *types.Pointer:

		elemField, err := ca.analyzeTypeWithDepth(t.Elem(), pkgPath, depth)
		if err != nil {
			return nil, err
		}
		elemField.IsPtr = true
		return elemField, nil

	case *types.Slice:

		elemField, err := ca.analyzeTypeWithDepth(t.Elem(), pkgPath, depth)
		if err != nil {
			return nil, err
		}
		elemField.IsSlice = true
		return elemField, nil

	case *types.Map:

		valueField, err := ca.analyzeTypeWithDepth(t.Elem(), pkgPath, depth)
		if err != nil {
			return nil, err
		}
		valueField.IsMap = true
		valueField.KeyType = t.Key().String()
		return valueField, nil

	case *types.Basic:

		return &FieldInfo{
			Name:    t.Name(),
			Type:    t.String(),
			Package: pkgPath,
		}, nil

	case *types.Interface:

		return &FieldInfo{
			Name:    "interface{}",
			Type:    t.String(),
			Package: pkgPath,
		}, nil

	default:
		return &FieldInfo{
			Name:    "unknown",
			Type:    fmt.Sprintf("%T", t),
			Package: pkgPath,
		}, nil
	}
}

func (ca *CodeAnalyzer) analyzeStruct(structType *types.Struct, parentField *FieldInfo) error {
	return ca.analyzeStructWithDepth(structType, parentField, 0)
}

func (ca *CodeAnalyzer) analyzeStructWithDepth(structType *types.Struct, parentField *FieldInfo, depth int) error {
	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		tag := ""
		comment := ""

		if structType.Tag(i) != "" {
			tag = structType.Tag(i)
		}

		fieldInfo, err := ca.analyzeTypeWithDepth(field.Type(), field.Pkg().Path(), depth)
		if err != nil {
			return err
		}

		fieldInfo.Name = field.Name()
		fieldInfo.Tag = tag
		fieldInfo.Comment = comment

		if pos := field.Pos(); pos.IsValid() {
			position := ca.fset.Position(pos)
			fieldInfo.Position = fmt.Sprintf("%s:%d:%d", position.Filename, position.Line, position.Column)
		}

		parentField.Children = append(parentField.Children, fieldInfo)
	}

	return nil
}

func (ca *CodeAnalyzer) getModuleInfo() (string, []string, error) {
	goModPath := filepath.Join(ca.workDir, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read go.mod: %v", err)
	}

	lines := strings.Split(string(content), "\n")
	var modulePath string
	var dependencies []string
	var inRequireBlock bool

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "module ") {
			modulePath = strings.TrimSpace(strings.TrimPrefix(line, "module"))
		} else if strings.HasPrefix(line, "require (") {
			inRequireBlock = true
		} else if inRequireBlock && line == ")" {
			inRequireBlock = false
		} else if inRequireBlock || strings.HasPrefix(line, "require ") {

			if strings.HasPrefix(line, "require ") {
				line = strings.TrimPrefix(line, "require ")
			}

			parts := strings.Fields(line)
			if len(parts) >= 2 && !strings.HasPrefix(parts[0], "//") {
				dependencies = append(dependencies, parts[0])
			}
		}
	}

	return modulePath, dependencies, nil
}

func (r *api) getCtxMeta(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var config table2.Config
	err = r.db.Where("id = ?", req.ConfigID).First(&config).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get config: %v", err)))
		return
	}

	var classTemplate table2.Template
	err = r.db.Where("branch_name = ?", config.ClassBranch).First(&classTemplate).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get class template: %v", err)))
		return
	}

	var app table2.App
	err = r.db.Where("id = ?", config.AppID).First(&app).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get app: %v", err)))
		return
	}
	if classTemplate.CtxMeta == "" {
		c.JSON(http.StatusNotAcceptable, r.createResponseWithErr(fmt.Errorf("分支: %v 上下文扫描还未就绪...", config.ClassBranch)))
		return
	}

	var ctxMeta ContextMetaInfo
	err = json.Unmarshal([]byte(classTemplate.CtxMeta), &ctxMeta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal context meta: %v", err)))
		return
	}

	var newStructs []*StructInfo
	for _, structInfo := range ctxMeta.Structs {
		if slices.Contains(structInfo.Target.Bussiness, app.Name) {
			newStructs = append(newStructs, structInfo)
		}

		if len(structInfo.Target.Bussiness) == 0 {
			newStructs = append(newStructs, structInfo)
		}
	}
	ctxMeta.Structs = newStructs

	c.JSON(http.StatusOK, r.createResponseWithPayload(ctxMeta))
}

type CollectedField struct {
	FeildName string `json:"feildName"`
	Root      string `json:"structAlias"`
	FeildType string `json:"fieldType"`
	FieldPath string `json:"fieldPath"`
}

type CollectedLogic struct {
	BusinessName string `json:"businessName"`
	GroupName    string `json:"groupName"`
	LogicName    string `json:"logicName"`
	LogicID      int64  `json:"logicId"`
}

type CollectedCtxMeta struct {
	ID              string           `json:"id"`
	ConfigID        string           `json:"configID"`
	CollectedFields []CollectedField `json:"collectedFields"`
	CollectedLogics []CollectedLogic `json:"collectedLogics"`
}

func (r *api) getCollectedCtxMeta(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var testTask table2.TestTask
	err = r.db.Where("config_id = ?", req.ConfigID).First(&testTask).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get template: %v", err)))
		return
	}

	var collectedCtxMeta CollectedCtxMeta
	if testTask.CollectedCtx == "" {
		collectedCtxMeta = CollectedCtxMeta{
			ID:              testTask.ID,
			CollectedFields: []CollectedField{},
			CollectedLogics: []CollectedLogic{},
		}
	} else {
		err = json.Unmarshal([]byte(testTask.CollectedCtx), &collectedCtxMeta)
		if err != nil {
			c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal collected context meta: %v", err)))
			return
		}
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(collectedCtxMeta))

}

func (r *api) updateCollectedFeilds(c *gin.Context) {
	var collectedCtxMeta CollectedCtxMeta
	err := c.ShouldBindJSON(&collectedCtxMeta)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var testTask table2.TestTask
	err = r.db.Where("config_id = ?", collectedCtxMeta.ConfigID).First(&testTask).Omit("ctx_meta").Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get test task: %v", err)))
		return
	}

	collectedMeta, err := json.Marshal(collectedCtxMeta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal collected context meta: %v", err)))
		return
	}

	var originalCollectedMeta CollectedCtxMeta
	if testTask.CollectedCtx == "" {
		originalCollectedMeta = CollectedCtxMeta{
			ID:              testTask.ID,
			CollectedFields: []CollectedField{},
			CollectedLogics: []CollectedLogic{},
		}
	} else {
		err = json.Unmarshal([]byte(testTask.CollectedCtx), &originalCollectedMeta)
		if err != nil {
			c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal collected context meta: %v", err)))
			return
		}
	}

	originalCollectedMeta.CollectedFields = collectedCtxMeta.CollectedFields

	collectedMeta, err = json.Marshal(originalCollectedMeta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal collected context meta: %v", err)))
		return
	}

	testTask.CollectedCtx = string(collectedMeta)
	err = r.db.Model(&testTask).Update("collected_ctx", testTask.CollectedCtx).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to save template: %v", err)))
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload("success"))
}

func (r *api) updateCollectedLogic(c *gin.Context) {
	var collectedCtxMeta CollectedCtxMeta
	err := c.ShouldBindJSON(&collectedCtxMeta)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var testTask table2.TestTask
	err = r.db.Where("config_id = ?", collectedCtxMeta.ConfigID).First(&testTask).Omit("ctx_meta").Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get template: %v", err)))
		return
	}

	collectedMeta, err := json.Marshal(collectedCtxMeta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal collected context meta: %v", err)))
		return
	}

	var originalCollectedMeta CollectedCtxMeta
	if testTask.CollectedCtx == "" {
		originalCollectedMeta = CollectedCtxMeta{
			ID:              testTask.ID,
			CollectedFields: []CollectedField{},
			CollectedLogics: []CollectedLogic{},
		}
	} else {
		err = json.Unmarshal([]byte(testTask.CollectedCtx), &originalCollectedMeta)
		if err != nil {
			c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal collected context meta: %v", err)))
			return
		}
	}

	originalCollectedMeta.CollectedLogics = collectedCtxMeta.CollectedLogics

	collectedMeta, err = json.Marshal(originalCollectedMeta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to marshal collected context meta: %v", err)))
		return
	}

	testTask.CollectedCtx = string(collectedMeta)
	err = r.db.Model(&testTask).Update("collected_ctx", testTask.CollectedCtx).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to save template: %v", err)))
		return
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload("success"))
}

func convertCollectMeta(collectedMeta CollectedCtxMeta) ctxlog.CtxLogConfig {

	var needLogics []string
	for _, l := range collectedMeta.CollectedLogics {
		needLogics = append(needLogics, l.LogicName)
	}

	var itemCtxLog *ctxlog.Fields = &ctxlog.Fields{}
	var contextCtxLog *ctxlog.Fields = &ctxlog.Fields{}
	var userCtxLog *ctxlog.Fields = &ctxlog.Fields{}

	for _, field := range collectedMeta.CollectedFields {
		if strings.Contains(field.Root, "Item") {
			add2Fields(field, itemCtxLog)
		} else if strings.Contains(field.Root, "Context") {
			add2Fields(field, contextCtxLog)
		} else if strings.Contains(field.Root, "User") {
			add2Fields(field, userCtxLog)
		}
	}
	return ctxlog.CtxLogConfig{
		NeedLogLogics: needLogics,
		ItemConfig:    itemCtxLog,
		ContextConfig: contextCtxLog,
		UserConfig:    userCtxLog,
	}

}

func add2Fields(collectedField CollectedField, fields *ctxlog.Fields) {
	var field ctxlog.Field = ctxlog.Field{
		Name: collectedField.FieldPath,
		Path: collectedField.FieldPath,
		Type: convertType(collectedField.FeildType),
	}

	if strings.Contains(collectedField.Root, "Common") {
		fields.CommonFields = append(fields.CommonFields, field)
	} else {
		fields.Fields = append(fields.Fields, field)
	}
}

func convertType(collectedField string) ctxlog.FieldType {

	if strings.Contains(collectedField, "string") {
		return ctxlog.FieldTypeString
	}
	if strings.Contains(collectedField, "int") {
		return ctxlog.FieldTypeInt
	}
	if strings.Contains(collectedField, "float") {
		return ctxlog.FieldTypeFloat
	}
	if strings.Contains(collectedField, "bool") {
		return ctxlog.FieldTypeBool
	}
	return ctxlog.FieldTypeObject
}

func (r *api) getLogicCtxLogListByCaseID(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.Where("id = ?", req.UseCaseID).First(&useCase).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get use case: %v", err)))
		return
	}

	var ctxLog ctxlog.CtxLog
	err = json.Unmarshal([]byte(useCase.CtxLog), &ctxLog)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal ctx log: %v", err)))
		return
	}

	var logicCtxLogsList []*ctxlog.LogicCtxLog
	for _, logic := range ctxLog.LogicCtxLogs {
		logic.ItemCtxLogs = nil
		logic.RequestCtxLog = nil
		logic.UserCtxLog = nil
		logicCtxLogsList = append(logicCtxLogsList, logic)
	}

	var timestamps []int64
	for _, logic := range logicCtxLogsList {
		timestamps = append(timestamps, logic.LogicExecStartTimestamp)
	}

	timestampMap := make(map[int64]struct{})
	for _, ts := range timestamps {
		timestampMap[ts] = struct{}{}
	}
	var uniqueTimestamps []int64
	for ts := range timestampMap {
		uniqueTimestamps = append(uniqueTimestamps, ts)
	}
	sort.Slice(uniqueTimestamps, func(i, j int) bool {
		return uniqueTimestamps[i] < uniqueTimestamps[j]
	})

	timestampToIndex := make(map[int64]int)
	for idx, ts := range uniqueTimestamps {
		timestampToIndex[ts] = idx
	}

	for _, logic := range logicCtxLogsList {
		if idx, ok := timestampToIndex[logic.LogicExecStartTimestamp]; ok {
			logic.ExecIndex = int64(idx) + 1
		} else {
			logic.ExecIndex = -1
		}
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(ctxLog))
}

func (r *api) getLogicCtxLogByCaseID(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var useCase table2.UseCase
	err = r.db.Where("id = ?", req.UseCaseID).First(&useCase).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to get use case: %v", err)))
		return
	}

	var ctxLog ctxlog.CtxLog
	err = json.Unmarshal([]byte(useCase.CtxLog), &ctxLog)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(fmt.Errorf("failed to unmarshal ctx log: %v", err)))
		return
	}

	logicCtxLog := ctxLog.LogicCtxLogs[req.LogicName]

	c.JSON(http.StatusOK, r.createResponseWithPayload(logicCtxLog))
}

func TestPerformanceOptimization(workDir string, targets []ScanTarget, maxDepth int) {
	fmt.Println("=== 性能优化测试 ===")

	fmt.Println("\n1. 优化版本分析:")
	analyzer := NewCodeAnalyzerWithDepth(workDir, maxDepth)

	startTime := time.Now()
	contextMeta, err := analyzer.AnalyzeMultipleTargets(targets)
	optimizedDuration := time.Since(startTime)

	if err != nil {
		fmt.Printf("优化版本分析失败: %v\n", err)
		return
	}

	fmt.Printf("优化版本完成时间: %v\n", optimizedDuration)
	fmt.Printf("分析的结构体数量: %d\n", len(contextMeta.Structs))

	fmt.Printf("包缓存效率: %.2f%%\n",
		float64(analyzer.stats.packageCacheHits)/float64(analyzer.stats.packageLoads+analyzer.stats.packageCacheHits)*100)

	if analyzer.stats.typeCacheHits > 0 {
		fmt.Printf("类型缓存命中: %d 次\n", analyzer.stats.typeCacheHits)
	}
}
