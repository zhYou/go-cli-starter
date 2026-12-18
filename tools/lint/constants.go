package main

const (
	testdataDirectory      = "testdata"
	lintProgram            = "golangci-lint"
	moduleFile             = "go.mod"
	allPackages            = "./..."
	runCommand             = "run"
	resolveRepositoryError = "解析仓库路径: %w"
	readPathError          = "读取 %s: %w"
)
