package cli

import "github.com/saitama/probekeeper/internal/gitutil"

func newGitClient(root string) *gitutil.Client {
	return gitutil.New(root)
}
