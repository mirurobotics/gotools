package covgate

import (
	"fmt"
	"path"

	"github.com/mirurobotics/gotools/internal/services/gocover"
	"github.com/mirurobotics/gotools/internal/services/repoconfig"
)

func loadBasePolicy(opts Opts) (*basePolicy, error) {
	if opts.BaseRef == "" || len(opts.Policy.BelowMin) == 0 {
		return nil, nil
	}
	data, err := readAtRef(opts.BaseRef, repoconfig.FileName)
	if err != nil {
		return nil, err
	}
	cfg, err := repoconfig.Parse(opts.BaseRef+":"+repoconfig.FileName, data)
	if err != nil {
		return nil, err
	}
	return &basePolicy{ref: opts.BaseRef, policy: cfg.Coverage}, nil
}

type basePolicy struct {
	ref    string
	policy repoconfig.CoveragePolicy
}

func (b *basePolicy) rejectLowered(pkg string, current float64) error {
	required, err := b.findRequired(pkg)
	if err != nil {
		return err
	}
	if current < required {
		return fmt.Errorf(
			".covgate %v is below the %v required at %s", current, required, b.ref,
		)
	}
	return nil
}

func (b *basePolicy) findRequired(pkg string) (float64, error) {
	if _, ok := b.policy.Exempt[pkg]; ok {
		return 0, nil
	}
	covgateFile := path.Join(pkg, ".covgate")
	data, err := readAtRef(b.ref, covgateFile)
	if err != nil {
		return 0, err
	}
	if data == nil {
		return b.policy.Min, nil
	}
	percent, err := gocover.ParseThreshold(b.ref+":"+covgateFile, data)
	return min(percent, b.policy.Min), err
}

func readAtRef(ref, file string) ([]byte, error) {
	listed, err := gocover.ExecOutput(nil, "git", "ls-tree", "--name-only", ref, file)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s %s: %w", ref, file, err)
	}
	if listed == "" {
		return nil, nil
	}
	content, err := gocover.ExecOutput(nil, "git", "show", ref+":./"+file)
	if err != nil {
		return nil, fmt.Errorf("git show %s:./%s: %w", ref, file, err)
	}
	return []byte(content), nil
}
