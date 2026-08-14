package main

import (
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/script/gencode/meta"
	"go/printer"
	"hash/crc32"
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/mod/modfile"
)

const (
	enginePath string = "git.in.zhihu.com/ad-engine/tower"
	magaPath   string = "git.in.zhihu.com/ad-engine/tower/maga"
)

const (
	resourceTarget = `/resource`
	serviceTarget  = `/service`
	logicTarget    = ``
	kvTarget       = ``
)

func main() {
	modulePath, err := getModulePath(magaPath)
	if err != nil {
		log.Fatalf("Failed to get maga module path: %v", err)
	}
	fmt.Printf("modulePath : %v \n\n", modulePath)

	magaName := "git.in.zhihu.com/ad-engine/tower/maga" + logicTarget

	fmt.Printf("magaName : %v \n\n", magaName)
	fmt.Printf("logicDir : %v \n\n", modulePath+logicTarget)
	fmt.Printf("serviceDir : %v \n\n", modulePath+serviceTarget)
	fmt.Printf("resourceDir : %v \n\n", modulePath+resourceTarget)

	projectRoot, err := getProjectRoot()
	if err != nil {
		log.Fatalf("Failed to get Project Root: %v", err)
	}
	fmt.Printf("projectRoot is %v \n\n", projectRoot)

	resourceMetas, err := collectLogicsMetas(modulePath+resourceTarget, resourceTarget, ScanFileWithResource, magaPath)
	if err != nil {
		log.Fatalf("Failed to collect res packages: %v", err)
	}

	serviceMetas, err := collectLogicsMetas(modulePath+serviceTarget, serviceTarget, ScanFileWithService, magaPath)
	if err != nil {
		log.Fatalf("Failed to collect service packages: %v", err)
	}

	logicMetas, err := collectLogicsMetas(modulePath+logicTarget, logicTarget, ScanFileWithLogic, magaPath)
	if err != nil {
		log.Fatalf("Failed to collect logic packages: %v", err)
	}

	kvMetas, err := collectLogicsMetas(modulePath+kvTarget, kvTarget, ScanFileWithKV, magaPath)
	if err != nil {
		log.Fatalf("Failed to collect kv packages: %v", err)
	}

	appName, appNameWithSnake := getConfig()

	classByApp, err := FindClassInTOMLFiles(appName)
	if err != nil {
		log.Fatalf("Failed to find class in toml files: %v", err)
	}

	metas := slices.Concat(logicMetas, resourceMetas, serviceMetas, kvMetas)
	pkgMetas := getPkgMeta(metas, classByApp)
	stmts := generateLogicFuncStatement(logicMetas, classByApp)
	stmts = append(stmts, generateResourceFuncStatement(resourceMetas, classByApp)...)
	stmts = append(stmts, generateServiceFuncStatement(serviceMetas, classByApp)...)
	stmts = append(stmts, generateKVFuncStatement(kvMetas, classByApp)...)

	file, fset := meta.GenerateASTFile(metas, pkgMetas, stmts, appNameWithSnake)
	outFile, err := os.Create(fmt.Sprintf(`auto_class_table/%s.class.calsstablegen.go`, appName))
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer outFile.Close()

	err = printer.Fprint(outFile, fset, file)
	if err != nil {
		log.Fatalf("Failed to print AST to file: %v", err)
	}

	fmt.Println("import_all.go generated successfully.")
}

func checkMeta(meta meta.Meta) bool {
	if meta.StructName == "" || meta.PkgName == "" {
		return false
	}
	if !unicode.IsUpper(rune(meta.StructName[0])) {
		return false
	}

	return true
}

func getPkgMeta(originalMetas []*meta.Meta, classByApp map[string]struct{}) []*meta.Meta {

	pkgMetas := make([]*meta.Meta, 0, len(originalMetas))
	var metas []*meta.Meta

	for _, m := range originalMetas {
		driver := fmt.Sprintf("%s.%s", m.PkgPath, m.StructName)
		_, driver, _ = strings.Cut(driver, "git.in.zhihu.com/")
		if _, ok := classByApp[driver]; !ok {
			continue
		}
		metas = append(metas, m)
	}

	sort.Slice(metas, func(i, j int) bool {
		return metas[i].PkgPath < metas[j].PkgPath
	})

	if len(metas) == 0 {
		return pkgMetas
	}
	pkgMetas = []*meta.Meta{metas[0]}

	for i := 1; i < len(metas); i++ {
		if metas[i].PkgPath != metas[i-1].PkgPath {
			pkgMetas = append(pkgMetas, metas[i])
		}
	}

	for _, m := range metas {
		m.PkgName = path.Base(m.PkgPath) + "_" + hashValue(m.PkgPath)
	}
	for _, m := range pkgMetas {
		m.PkgName = path.Base(m.PkgPath) + "_" + hashValue(m.PkgPath)
	}

	return pkgMetas
}

func hashValue(src string) string {
	hash := crc32.ChecksumIEEE([]byte(src))
	return strconv.Itoa(int(hash))
}

func collectLogicsMetas(absPath string, target string, scanFunc meta.Scan, modName string) ([]*meta.Meta, error) {

	dir := absPath

	var logicMetas []*meta.Meta

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return err
		}

		if !info.IsDir() || path == dir {
			return nil
		}

		files, err := ioutil.ReadDir(path)
		if err != nil {
			return err
		}

		for _, file := range files {

			if !strings.HasSuffix(file.Name(), ".go") {
				continue
			}

			logicMeta := scanFunc(path + "/" + file.Name())

			relDir, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}

			logicMeta.PkgName = relDir
			logicMeta.PkgPath = modName + target + "/" + relDir

			if checkMeta(logicMeta) {
				logicMetas = append(logicMetas, &logicMeta)
			}
		}

		return nil
	})

	return logicMetas, err
}

func setPkgName(metas []*meta.Meta) []*meta.Meta {
	pkgNameBase := "pkg"
	for i, meta := range metas {
		meta.PkgName = fmt.Sprintf("%s%d", pkgNameBase, i+1)
		meta.MetaName = path.Base(meta.PkgPath)
	}

	set := make(map[string]struct{})
	for _, meta := range metas {
		if _, ok := set[meta.MetaName]; ok {
			meta.MetaName = fmt.Sprintf("%s_%s", meta.MetaName, meta.StructName)
		}
		set[meta.MetaName] = struct{}{}
	}

	return metas
}

func getModulePath(moduleName string) (string, error) {
	goModBytes, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}

	goMod, err := modfile.Parse("go.mod", goModBytes, nil)
	if err != nil {
		return "", err
	}

	for _, r := range goMod.Require {
		if r.Mod.Path == moduleName {
			return moduleDir(r.Mod.Path, r.Mod.Version)
		}
	}

	return "", fmt.Errorf("module not found: %s", moduleName)
}

func getProjectRoot() (string, error) {

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println("Error:", err)
		return "", err
	}
	return wd, nil
}

func moduleDir(path, version string) (string, error) {
	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		gopath = filepath.Join(os.Getenv("HOME"), "go")
	}

	dependencyName := fmt.Sprintf("%s@%s", path, version)
	modulePath := filepath.Join(gopath, "pkg", "mod", dependencyName)
	return modulePath, nil
}

func getConfig() (string, string) {
	var appName string
	var packageName string
	if len(os.Args) > 2 {
		appName = os.Args[1]
		packageName = os.Args[2]
	}
	if packageName == "" {
		log.Fatalf("未指定包名")
	}
	if appName == "" {
		log.Fatalf("未指定appName")
	}

	return appName, packageName
}
