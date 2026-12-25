package covgate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"
)

// Opts holds the options for the covgate service.
type Opts struct {
	Packages           string
	SrcPrefix          string
	TestDir            string
	Policy             repoconfig.CoveragePolicy
	BaseRef            string
	TightnessEnabled   bool
	TightnessTolerance float64
	Out                io.Writer
}

// Run checks per-package coverage against thresholds.
func Run(opts Opts) error {
	job := runner{
		goModule:           gocover.GoModule,
		goListPackages:     gocover.GoListPackages,
		goListTestPackages: gocover.GoListTestPackages,
		measure:            gocover.Measure,
		runTests:           gocover.RunTests,
		table:              table(),
	}
	return job.run(opts)
}

type workItem struct {
	pkg      string
	testOnly bool
}

type discovery struct {
	module string
	items  []workItem
}

type runner struct {
	goModule           func() (string, error)
	goListPackages     func(string) ([]string, error)
	goListTestPackages func(string) ([]string, error)
	measure            func(pkg string, testPaths []string) (gocover.Measurement, error)
	runTests           func(paths []string) ([]byte, error)
	table              gocover.Table
}

func (r *runner) run(opts Opts) error {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	out := opts.Out

	_, _ = fmt.Fprintf(
		out, "Checking per-package coverage "+
			"(default minimum: %.1f%%)...\n\n",
		opts.Policy.Min,
	)

	if err := validateListedPackages(opts.Policy); err != nil {
		return err
	}
	base, err := loadBasePolicy(opts)
	if err != nil {
		return err
	}
	found, err := r.discover(opts)
	if err != nil {
		return err
	}

	r.table.WriteHeader(out, len(found.items))

	ctx := checkPackageCtx{
		module:             found.module,
		srcPrefix:          opts.SrcPrefix,
		testDir:            opts.TestDir,
		policy:             opts.Policy,
		base:               base,
		tightnessEnabled:   opts.TightnessEnabled,
		tightnessTolerance: opts.TightnessTolerance,
	}

	start := time.Now()
	results := r.runPackages(found.items, ctx, out)
	wallTime := time.Since(start)
	return r.printResults(out, results, wallTime)
}

func (r *runner) discover(opts Opts) (discovery, error) {
	module, err := r.goModule()
	if err != nil {
		return discovery{}, err
	}

	pkgs, err := r.goListPackages(opts.Packages)
	if err != nil {
		return discovery{}, err
	}

	orphans, err := r.findOrphanTests(pkgs, module, opts)
	if err != nil {
		return discovery{}, err
	}

	return discovery{module: module, items: buildWorkItems(pkgs, orphans)}, nil
}

func (r *runner) findOrphanTests(
	pkgs []string, module string, opts Opts,
) ([]string, error) {
	if opts.TestDir == "" {
		return nil, nil
	}
	testDir := filepath.ToSlash(filepath.Clean(opts.TestDir))
	claimed := claimedTestDirs(pkgs, module, testDir, opts.SrcPrefix)
	testPkgs, err := r.goListTestPackages("./" + testDir + "/...")
	if err != nil {
		return nil, err
	}
	orphans := make([]string, 0, len(testPkgs))
	for _, testPkg := range testPkgs {
		if _, ok := claimed[gocover.RelPkg(testPkg, module)]; ok {
			continue
		}
		orphans = append(orphans, testPkg)
	}
	return orphans, nil
}

func (r *runner) runPackages(
	items []workItem, ctx checkPackageCtx, out io.Writer,
) []checkResult {
	run := func(i int) checkResult {
		var res checkResult
		if items[i].testOnly {
			res = r.checkTestOnly(items[i].pkg, ctx)
		} else {
			res = r.checkPackage(items[i].pkg, ctx)
		}
		return res
	}
	row := func(res checkResult) string { return res.output }
	return gocover.RunEach(out, len(items), run, row)
}

func buildWorkItems(pkgs, orphans []string) []workItem {
	items := make([]workItem, 0, len(pkgs)+len(orphans))
	for _, pkg := range pkgs {
		if slices.Contains(orphans, pkg) {
			continue
		}
		items = append(items, workItem{pkg: pkg, testOnly: false})
	}
	for _, orphan := range orphans {
		items = append(items, workItem{pkg: orphan, testOnly: true})
	}
	return items
}

func claimedTestDirs(
	pkgs []string, module, testDir, srcPrefix string,
) map[string]struct{} {
	claimed := make(map[string]struct{}, len(pkgs))
	if srcPrefix == "" {
		return claimed
	}
	for _, pkg := range pkgs {
		relPkg := gocover.RelPkg(pkg, module)
		testSub := strings.TrimPrefix(relPkg, srcPrefix+"/")
		if testSub == relPkg {
			continue
		}
		claimed[testDir+"/"+testSub] = struct{}{}
	}
	return claimed
}
