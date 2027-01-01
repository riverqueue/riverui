// Package main publishes the files in <dir> as the release of <tag>, in any
// language. It puts them on a draft GitHub release, sends the packages to
// River's publish Worker, and only then publishes the GitHub release, so that a
// public release can always be installed. Running it again adds what is missing
// and changes nothing else. <packages> has the globs of the files that go to
// the Worker, separated by spaces, and <others> those of files that are only for
// the GitHub release. A glob without a file stops the release, as does any other
// file. Usage:
//
//	go run main.go <tag> <dir> <packages> [<others>]
//
// Only a release workflow can run it: the Worker requires its identity token.
// The workflow checks out this file alone and downloads no modules or
// toolchain, so it can use only the standard library of the runner's own Go.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const workerURL = "https://publish.riverqueue.com"

// GitHub renames some other files, such as a..zip to a.zip.
var fileNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*$`)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Printf("::error::%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 3 && len(args) != 4 {
		return errors.New("usage, in a release workflow: go run main.go <tag> <dir> <packages> [<others>]")
	}
	// Within the job's 10 minutes, so that a stuck request ends with an error.
	ctx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	publisher := &publisher{
		commit:       os.Getenv("GITHUB_SHA"),
		gitHub:       gitHubCLI(runGitHubCLI),
		out:          os.Stdout,
		requestToken: os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN"),
		requestURL:   os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL"),
		retryDelay:   time.Second,
		workerURL:    workerURL,
	}
	return publisher.publish(ctx, args[0], args[1], strings.Fields(args[2]), strings.Fields(strings.Join(args[3:], " ")))
}

type asset struct {
	Name  string `json:"name"`
	State string `json:"state"` // "uploaded" once it is complete
}

type gitHub interface {
	commitTime(ctx context.Context, commit string) (string, error)
	createDraft(ctx context.Context, tag string) error
	download(ctx context.Context, tag string) (map[string][]byte, error)
	edit(ctx context.Context, tag string, flags []string) error
	listReleases(ctx context.Context) ([]release, error)
	upload(ctx context.Context, tag string, paths []string) error
}

// gitHubCLI runs `gh` with some arguments and returns its output.
type gitHubCLI func(ctx context.Context, args ...string) ([]byte, error)

func runGitHubCLI(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "gh", args...) //nolint:gosec,nolintlint // Gosec reports this only sometimes.
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("gh %s %s: %w", args[0], args[1], err)
	}
	return output, nil
}

func (gh gitHubCLI) commitTime(ctx context.Context, commit string) (string, error) {
	output, err := gh(ctx, "api", "repos/{owner}/{repo}/commits/"+commit, "--jq", ".commit.committer.date")
	return strings.TrimSpace(string(output)), err
}

func (gh gitHubCLI) createDraft(ctx context.Context, tag string) error {
	_, err := gh(ctx, "release", "create", tag, "--verify-tag", "--draft", "--title", tag, "--generate-notes")
	return err
}

func (gh gitHubCLI) download(ctx context.Context, tag string) (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "release-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if _, err := gh(ctx, "release", "download", tag, "--dir", dir); err != nil {
		return nil, err
	}
	return readFiles(dir)
}

func (gh gitHubCLI) edit(ctx context.Context, tag string, flags []string) error {
	_, err := gh(ctx, append([]string{"release", "edit", tag}, flags...)...)
	return err
}

// `gh release view` can report a failed lookup as "release not found", which
// would lead to a second draft, so this lists every release instead.
func (gh gitHubCLI) listReleases(ctx context.Context) ([]release, error) {
	output, err := gh(ctx, "api", "repos/{owner}/{repo}/releases?per_page=100", "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}
	var pages [][]release
	if err := json.Unmarshal(output, &pages); err != nil {
		return nil, fmt.Errorf("decode GitHub releases: %w", err)
	}
	return slices.Concat(pages...), nil
}

// With --clobber, because GitHub can hold part of a file from an interrupted run.
// A complete file is never uploaded again.
func (gh gitHubCLI) upload(ctx context.Context, tag string, paths []string) error {
	_, err := gh(ctx, append([]string{"release", "upload", tag, "--clobber"}, paths...)...)
	return err
}

type publisher struct {
	commit       string
	gitHub       gitHub
	out          io.Writer
	requestToken string // GitHub's credential for requesting an identity token
	requestURL   string // where to request it
	retryDelay   time.Duration
	workerURL    string
}

func (p *publisher) publish(ctx context.Context, tag, dir string, packages, others []string) error {
	built, err := readFiles(dir)
	if err != nil {
		return err
	}
	// The build runs other people's code, and the registry imports some languages'
	// packages from GitHub releases. One language's build must not add another's.
	unexpected := maps.Clone(built)
	for _, glob := range slices.Concat(packages, others) {
		names := matching(built, glob)
		if len(names) == 0 {
			return fmt.Errorf("no file matches %q", glob)
		}
		for _, name := range names {
			delete(unexpected, name)
		}
	}
	if len(unexpected) > 0 {
		return fmt.Errorf("the release has unexpected files: %q", slices.Sorted(maps.Keys(unexpected)))
	}

	releases, err := p.gitHub.listReleases(ctx)
	if err != nil {
		return err
	}
	releases = slices.DeleteFunc(releases, func(r release) bool { return r.TagName != tag })
	if len(releases) > 1 {
		return fmt.Errorf("%s has %d GitHub releases; delete the wrong ones", tag, len(releases))
	}
	if len(releases) == 0 {
		if err := p.gitHub.createDraft(ctx, tag); err != nil {
			return err
		}
		releases = []release{{Draft: true}}
	}

	var missing []string
	for name := range built {
		if !slices.Contains(releases[0].Assets, asset{Name: name, State: "uploaded"}) {
			missing = append(missing, filepath.Join(dir, name))
		}
	}
	if len(missing) > 0 {
		if !releases[0].Draft {
			return errors.New("the GitHub release is already public, but lacks files that were built")
		}
		if err := p.gitHub.upload(ctx, tag, missing); err != nil {
			return err
		}
	}

	released, err := p.gitHub.download(ctx, tag)
	if err != nil {
		return err
	}
	if !maps.EqualFunc(built, released, bytes.Equal) {
		return errors.New("the GitHub release's files are not the ones that were built")
	}

	if err := p.sendPackages(ctx, released, packages); err != nil {
		return err
	}
	if !releases[0].Draft {
		return nil
	}
	return p.gitHub.edit(ctx, tag, publicFlags(tag))
}

// identityToken returns a token that proves to the Worker which run this is.
func (p *publisher) identityToken(ctx context.Context) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.requestURL+"&audience="+workerURL, nil)
	if err != nil {
		return "", err
	}
	status, body, err := p.send(request, p.requestToken)
	if err != nil {
		return "", err
	}
	var token struct {
		Value string `json:"value"`
	}
	if status != http.StatusOK || json.Unmarshal(body, &token) != nil || token.Value == "" {
		return "", fmt.Errorf("GitHub gave no identity token (status %d)", status)
	}
	fmt.Fprintf(p.out, "::add-mask::%s\n", token.Value)
	return token.Value, nil
}

// send returns the response's status and body. After a timeout or a temporary
// failure it tries again, up to three times. Publishing twice is safe.
func (p *publisher) send(request *http.Request, token string) (int, []byte, error) {
	request.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{
		// A redirect must not look like an answer from the Worker.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       2 * time.Minute,
	}
	sendOnce := func() (int, []byte, error) {
		response, err := client.Do(request)
		if err != nil {
			return 0, nil, err
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		return response.StatusCode, body, err
	}
	for retries := 0; ; retries++ {
		status, body, err := sendOnce()
		var netErr net.Error
		isTemporary := errors.As(err, &netErr) && netErr.Timeout() ||
			slices.Contains([]int{408, 429, 500, 502, 503, 504}, status)
		if !isTemporary || retries == 3 {
			return status, body, err
		}
		time.Sleep(p.retryDelay << retries)
		if request.GetBody != nil {
			request.Body, _ = request.GetBody() // never fails for a buffer
		}
	}
}

func (p *publisher) sendPackages(ctx context.Context, files map[string][]byte, packages []string) error {
	commitTime, err := p.gitHub.commitTime(ctx, p.commit)
	if err != nil {
		return err
	}
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	if err := writer.WriteField("commitTime", commitTime); err != nil {
		return err
	}
	for _, glob := range packages {
		for _, name := range matching(files, glob) {
			part, err := writer.CreateFormFile(name, name)
			if err != nil {
				return err
			}
			if _, err := part.Write(files[name]); err != nil {
				return err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}

	token, err := p.identityToken(ctx)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.workerURL+"/v1/publish", &form)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	status, response, err := p.send(request, token)
	if err != nil {
		return err
	}
	fmt.Fprintf(p.out, "%s\n", response)
	var answer map[string]any
	if status != http.StatusOK || json.Unmarshal(response, &answer) != nil || answer == nil {
		return fmt.Errorf("the publish Worker did not accept the release (status %d)", status)
	}
	return nil
}

type release struct {
	Assets  []asset `json:"assets"`
	Draft   bool    `json:"draft"`
	TagName string  `json:"tag_name"`
}

// matching returns the sorted names of the files that match the glob.
func matching(files map[string][]byte, glob string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(name string) bool {
		isMatch, _ := path.Match(glob, name)
		return !isMatch
	})
}

// publicFlags returns the flags of `gh release edit` that make a draft public.
func publicFlags(tag string) []string {
	// v1.2.3-rc.1, or v1.2.3.rc.1 for Ruby, but not v1.2.3+build.
	version, _, _ := strings.Cut(path.Base(tag), "+")
	isPrerelease := strings.ContainsFunc(strings.TrimPrefix(version, "v"), func(char rune) bool {
		return char == '-' || unicode.IsLetter(char)
	})
	flags := []string{"--draft=false", fmt.Sprintf("--prerelease=%t", isPrerelease)}
	// Only Go's tags have no prefix, and only Go's release can be "Latest".
	if strings.Contains(tag, "/") {
		flags = append(flags, "--latest=false")
	}
	return flags
}

// readFiles refuses anything but plain files with harmless names, because the
// build runs other people's code.
func readFiles(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("the release has no files")
	}
	files := make(map[string][]byte)
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !fileNamePattern.MatchString(name) {
			return nil, fmt.Errorf("the release has an invalid file: %q", name)
		}
		if files[name], err = os.ReadFile(filepath.Join(dir, name)); err != nil { //nolint:gosec // Checked above.
			return nil, err
		}
	}
	return files, nil
}
