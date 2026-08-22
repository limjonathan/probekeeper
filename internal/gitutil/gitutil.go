package gitutil

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Client struct {
	dir   string
	name  string
	email string
}

func New(dir string) *Client {
	return &Client{dir: dir, name: "probekeeper", email: "probekeeper@users.noreply.github.com"}
}

func (c *Client) WithAuthor(name, email string) *Client {
	return &Client{dir: c.dir, name: name, email: email}
}

func (c *Client) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...) //nolint:gosec // thin wrapper around git by design
	cmd.Dir = c.dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return msg, fmt.Errorf("git %s: %s", strings.Join(args[:min(len(args), 2)], " "), msg)
	}
	return strings.TrimSpace(stdout.String()), nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (c *Client) IsRepo() bool {
	_, err := c.run("rev-parse", "--is-inside-work-tree")
	return err == nil
}

func (c *Client) CurrentBranch() (string, error) {
	out, err := c.run("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return out, nil
}

func (c *Client) Add(paths ...string) error {
	args := append([]string{"add", "--"}, paths...)
	_, err := c.run(args...)
	return err
}

func (c *Client) HasStagedChanges() bool {
	_, err := c.run("diff", "--cached", "--quiet")
	return err != nil
}

func (c *Client) Commit(message string) (string, error) {
	if !c.HasStagedChanges() {
		return "", nil
	}
	args := []string{
		"-c", "user.name=" + c.name,
		"-c", "user.email=" + c.email,
		"commit", "-m", message,
	}
	if _, err := c.run(args...); err != nil {
		return "", err
	}
	return c.run("rev-parse", "--short", "HEAD")
}

func (c *Client) Push(remote string) error {
	branch, err := c.CurrentBranch()
	if err != nil {
		return fmt.Errorf("detecting branch: %w", err)
	}
	_, err = c.run("push", remote, "HEAD:"+branchToRef(branch))
	return err
}

func branchToRef(branch string) string {
	if branch == "HEAD" {
		return "HEAD"
	}
	return "refs/heads/" + branch
}
