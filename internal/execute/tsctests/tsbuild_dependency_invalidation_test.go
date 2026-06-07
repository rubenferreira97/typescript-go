package tsctests

import (
	"strings"
	"testing"
	"time"

	"github.com/microsoft/typescript-go/internal/execute"
	"github.com/microsoft/typescript-go/internal/execute/tsc"
	"gotest.tools/v3/assert"
)

const dependencyInvalidationProjectRoot = "/home/src/workspaces/project"

func dependencyInvalidationFiles(dependencyDir string) FileMap {
	return FileMap{
		dependencyInvalidationProjectRoot + "/tsconfig.json": `{
	"compilerOptions": {
		"composite": true,
		"declaration": true,
		"outDir": "dist",
		"strict": true
	},
	"files": ["src/index.ts"]
}`,
		dependencyInvalidationProjectRoot + "/src/index.ts": `import { myValue } from "my-dep";
const value: string = myValue;`,
		dependencyInvalidationProjectRoot + "/node_modules/" + dependencyDir + "/package.json": `{"name":"my-dep","types":"index.d.ts"}`,
		dependencyInvalidationProjectRoot + "/node_modules/" + dependencyDir + "/index.d.ts":   `export declare const myValue: string;`,
	}
}

func setFileMTimeNoError(t *testing.T, sys *TestSys, path string, mTime time.Time) {
	t.Helper()
	err := sys.fsFromFileMap().Chtimes(path, time.Time{}, mTime)
	assert.NilError(t, err)
}

func fileMTime(t *testing.T, sys *TestSys, path string) time.Time {
	t.Helper()
	stat := sys.FS().Stat(path)
	assert.Assert(t, stat != nil, "expected %s to exist", path)
	return stat.ModTime()
}

func TestBuildInvalidatesNodeModuleDependencyWithStaleMTime(t *testing.T) {
	t.Parallel()

	dependencyDir := "my-dep"
	dependencyDts := dependencyInvalidationProjectRoot + "/node_modules/" + dependencyDir + "/index.d.ts"
	dependencyPackageJson := dependencyInvalidationProjectRoot + "/node_modules/" + dependencyDir + "/package.json"
	buildInfo := dependencyInvalidationProjectRoot + "/dist/tsconfig.tsbuildinfo"
	sys := newTestSys(&tscInput{
		files: dependencyInvalidationFiles(dependencyDir),
		cwd:   dependencyInvalidationProjectRoot,
	}, false)

	initial := execute.CommandLine(sys, []string{"--build", "tsconfig.json"}, sys)
	assert.Equal(t, initial.Status, tsc.ExitStatusSuccess)
	buildInfoMTime := fileMTime(t, sys, buildInfo)

	sys.writeFileNoError(dependencyDts, `export declare const myValue: number;`)
	staleMTime := buildInfoMTime.Add(-time.Second)
	setFileMTimeNoError(t, sys, dependencyDts, staleMTime)
	setFileMTimeNoError(t, sys, dependencyPackageJson, staleMTime)

	sys.clearOutput()
	incremental := execute.CommandLine(sys, []string{"--build", "tsconfig.json"}, sys)
	assert.Assert(
		t,
		incremental.Status != tsc.ExitStatusSuccess,
		"expected stale-mtime dependency type change to invalidate build info; output:\n%s",
		sys.getOutput(false),
	)
}

func TestBuildWatchDetectsDependencyChangeWithDifferentCasing(t *testing.T) {
	t.Parallel()

	dependencyDir := "MY-DEP"
	dependencyDts := dependencyInvalidationProjectRoot + "/node_modules/" + dependencyDir + "/index.d.ts"
	sys := newTestSys(&tscInput{
		files:      dependencyInvalidationFiles(dependencyDir),
		cwd:        dependencyInvalidationProjectRoot,
		ignoreCase: true,
	}, false)

	result := execute.CommandLine(sys, []string{"--build", "--watch", "tsconfig.json"}, sys)
	assert.Equal(t, result.Status, tsc.ExitStatusSuccess)
	assert.Assert(t, result.Watcher != nil, "expected build watch command to return a watcher")

	sys.clearOutput()
	sys.writeFileNoError(dependencyDts, `export declare const myValue: number;`)
	result.Watcher.DoCycle()

	output := sys.getOutput(false)
	assert.Assert(
		t,
		strings.Contains(output, "TS2322"),
		"expected build watch to rebuild and report dependency type change; output:\n%s",
		output,
	)
}
