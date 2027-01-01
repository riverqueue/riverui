package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGitHubCLI(t *testing.T) {
	t.Parallel()

	var got []string
	cli := gitHubCLI(func(ctx context.Context, args ...string) ([]byte, error) {
		got = args
		return []byte(`[[{"tag_name":"v2.0.0"}],[{"tag_name":"v1.0.0","draft":true,"assets":[{"name":"a.zip","state":"uploaded"}]}]]`), nil
	})

	releases, err := cli.listReleases(t.Context())
	require.NoError(t, err)
	require.Subset(t, got, []string{"--paginate", "--slurp"})
	require.Equal(t, []release{
		{TagName: "v2.0.0"},
		{Assets: []asset{{Name: "a.zip", State: "uploaded"}}, Draft: true, TagName: "v1.0.0"},
	}, releases)

	require.NoError(t, cli.createDraft(t.Context(), "v1.2.3"))
	require.Subset(t, got, []string{"--draft", "--generate-notes", "--verify-tag"})

	require.NoError(t, cli.upload(t.Context(), "v1.2.3", []string{"dir/a.zip"}))
	require.Equal(t, []string{"release", "upload", "v1.2.3", "--clobber", "dir/a.zip"}, got)
}

func TestPublicFlags(t *testing.T) {
	t.Parallel()

	for tag, want := range map[string][]string{
		"npm/v1.2.3-rc.1":   {"--draft=false", "--prerelease=true", "--latest=false"},
		"ruby/v1.2.3":       {"--draft=false", "--prerelease=false", "--latest=false"},
		"ruby/v1.2.3.rc.1":  {"--draft=false", "--prerelease=true", "--latest=false"},
		"rust/v1.2.3+build": {"--draft=false", "--prerelease=false", "--latest=false"},
		"v1.2.3":            {"--draft=false", "--prerelease=false"},
		"v1.2.3-rc.1":       {"--draft=false", "--prerelease=true"},
	} {
		require.Equal(t, want, publicFlags(tag), tag)
	}
}

func TestPublisher(t *testing.T) {
	t.Parallel()

	const tag = "v1.2.3"

	type testBundle struct {
		dir      string
		gitHub   *fakeGitHub
		out      *bytes.Buffer
		packages []string
		publish  func() error
		worker   *fakeWorker
	}

	// Two packages and another file were built, and there is no release for the
	// tag yet.
	setup := func(t *testing.T) *testBundle {
		t.Helper()

		bundle := &testBundle{
			dir:      t.TempDir(),
			gitHub:   &fakeGitHub{files: map[string][]byte{}, releases: []release{{TagName: "v1.2.2"}}},
			out:      &bytes.Buffer{},
			packages: []string{"*.zip"},
			worker:   &fakeWorker{},
		}
		for _, name := range []string{"a.zip", "b.zip", "cli.gz"} {
			require.NoError(t, os.WriteFile(filepath.Join(bundle.dir, name), []byte("contents of "+name), 0o600))
		}
		server := httptest.NewServer(bundle.worker)
		t.Cleanup(server.Close)
		publisher := &publisher{
			commit:       "abc123",
			gitHub:       bundle.gitHub,
			out:          bundle.out,
			requestToken: "request-token",
			requestURL:   server.URL + "/token?v=1",
			workerURL:    server.URL,
		}
		bundle.publish = func() error {
			return publisher.publish(t.Context(), tag, bundle.dir, bundle.packages, []string{"*.gz"})
		}
		return bundle
	}

	requirePublic := func(t *testing.T, bundle *testBundle) {
		t.Helper()

		current := bundle.gitHub.releases[len(bundle.gitHub.releases)-1]
		require.Equal(t, tag, current.TagName)
		require.False(t, current.Draft)
		require.Len(t, bundle.gitHub.files, 3)
	}
	requireNotSent := func(t *testing.T, bundle *testBundle) {
		t.Helper()

		require.Empty(t, bundle.worker.releases)
		for _, release := range bundle.gitHub.releases {
			require.True(t, release.Draft || release.TagName != tag)
		}
	}

	t.Run("DifferentAsset", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.releases = []release{{Assets: []asset{{Name: "a.zip", State: "uploaded"}}, Draft: true, TagName: tag}}
		bundle.gitHub.files["a.zip"] = []byte("changed")

		err := bundle.publish()
		require.ErrorContains(t, err, "not the ones that were built")
		require.NotContains(t, err.Error()+bundle.out.String(), "changed")
		requireNotSent(t, bundle)
	})

	t.Run("ExtraAsset", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.files["extra.zip"] = []byte("extra")

		require.ErrorContains(t, bundle.publish(), "not the ones that were built")
		requireNotSent(t, bundle)
	})

	t.Run("FailureAfterWorkerAccepted", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.editErr = errors.New("edit failed")
		require.ErrorIs(t, bundle.publish(), bundle.gitHub.editErr)
		require.Len(t, bundle.worker.releases, 1)

		bundle.gitHub.editErr = nil
		require.NoError(t, bundle.publish())
		requirePublic(t, bundle)
	})

	t.Run("FirstRelease", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		require.NoError(t, bundle.publish())
		requirePublic(t, bundle)
		require.Equal(t, []map[string]string{{
			"a.zip":      "contents of a.zip",
			"b.zip":      "contents of b.zip",
			"commitTime": "2026-01-02T03:04:05Z",
		}}, bundle.worker.releases)
		require.Equal(t, "::add-mask::identity-token\n{\"message\":\"answer\"}\n", bundle.out.String())

		// Running it again changes nothing.
		bundle.gitHub.editErr = errors.New("already public")
		require.NoError(t, bundle.publish())

		// A public release never gets more files.
		require.NoError(t, os.WriteFile(filepath.Join(bundle.dir, "d.zip"), nil, 0o600))
		require.ErrorContains(t, bundle.publish(), "already public")
		require.Len(t, bundle.gitHub.files, 3)
		require.Len(t, bundle.worker.releases, 2)
	})

	t.Run("InterruptedUpload", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.uploadErr = errors.New("upload interrupted")
		require.ErrorIs(t, bundle.publish(), bundle.gitHub.uploadErr)
		require.Len(t, bundle.gitHub.releases[1].Assets, 2)
		requireNotSent(t, bundle)

		bundle.gitHub.uploadErr = nil
		require.NoError(t, bundle.publish())
		requirePublic(t, bundle)
	})

	t.Run("InvalidFile", func(t *testing.T) {
		t.Parallel()

		for _, name := range []string{"-a.zip", ".a.zip", "a b.zip", "a;b.zip", "a..zip", "a.zip.", "a\nb.zip", "link.zip"} {
			bundle := setup(t)
			if name == "link.zip" {
				require.NoError(t, os.Symlink(filepath.Join(bundle.dir, "a.zip"), filepath.Join(bundle.dir, name)))
			} else {
				require.NoError(t, os.WriteFile(filepath.Join(bundle.dir, name), nil, 0o600))
			}

			require.ErrorContains(t, bundle.publish(), "invalid file", name)
			require.Len(t, bundle.gitHub.releases, 1)
		}
	})

	t.Run("ListingFails", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.listErr = errors.New("HTTP 502")
		require.ErrorIs(t, bundle.publish(), bundle.gitHub.listErr)
		require.Len(t, bundle.gitHub.releases, 1)
	})

	t.Run("MissingFile", func(t *testing.T) {
		t.Parallel()

		for _, name := range []string{"b.zip", "cli.gz"} {
			bundle := setup(t)
			bundle.packages = []string{"a.zip", "b.zip"}
			require.NoError(t, os.Remove(filepath.Join(bundle.dir, name)))
			require.ErrorContains(t, bundle.publish(), "no file matches", name)
			require.Len(t, bundle.gitHub.releases, 1)
		}
	})

	t.Run("PreparedDraft", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.releases = append(bundle.gitHub.releases, release{Draft: true, TagName: tag})
		require.NoError(t, bundle.publish())
		requirePublic(t, bundle)
		require.Len(t, bundle.gitHub.releases, 2)
	})

	t.Run("RefusedByWorker", func(t *testing.T) {
		t.Parallel()

		// Neither a redirect nor an answer that isn't an object is an acceptance.
		for _, answer := range []workerAnswer{
			{http.StatusTemporaryRedirect, `{"message":"answer"}`},
			{http.StatusForbidden, `{"message":"answer"}`},
			{http.StatusOK, "null"},
			{http.StatusOK, "<html>"},
		} {
			bundle := setup(t)
			bundle.worker.answers = []workerAnswer{answer}
			err := bundle.publish()
			require.ErrorContains(t, err, "did not accept the release")
			require.NotContains(t, err.Error(), "identity-token")
			require.Contains(t, bundle.out.String(), answer.body)
			require.True(t, bundle.gitHub.releases[1].Draft)
			require.Len(t, bundle.worker.releases, 1)

			require.NoError(t, bundle.publish())
			requirePublic(t, bundle)
		}
	})

	t.Run("TemporaryFailure", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.worker.answers = []workerAnswer{{503, ""}, {429, ""}, {500, ""}}
		require.NoError(t, bundle.publish())
		requirePublic(t, bundle)
		require.Len(t, bundle.worker.releases, 4)
		require.Equal(t, bundle.worker.releases[0], bundle.worker.releases[3])
	})

	t.Run("TwoReleases", func(t *testing.T) {
		t.Parallel()

		bundle := setup(t)
		bundle.gitHub.releases = []release{{Draft: true, TagName: tag}, {Draft: true, TagName: tag}}
		require.ErrorContains(t, bundle.publish(), "2 GitHub releases")
		require.Empty(t, bundle.gitHub.files)
		requireNotSent(t, bundle)
	})

	t.Run("UnexpectedFile", func(t *testing.T) {
		t.Parallel()

		// The registry would import this from a public release.
		bundle := setup(t)
		require.NoError(t, os.WriteFile(filepath.Join(bundle.dir, "a-1.2.3.crate"), nil, 0o600))
		require.ErrorContains(t, bundle.publish(), `unexpected files: ["a-1.2.3.crate"]`)
		require.Len(t, bundle.gitHub.releases, 1)
	})
}

// fakeGitHub keeps its releases in memory. Only the last one can change, and
// only it has files.
type fakeGitHub struct {
	editErr   error
	files     map[string][]byte
	listErr   error
	releases  []release
	uploadErr error // after one file, and part of another
}

func (f *fakeGitHub) commitTime(ctx context.Context, commit string) (string, error) {
	return map[string]string{"abc123": "2026-01-02T03:04:05Z"}[commit], nil
}

func (f *fakeGitHub) createDraft(ctx context.Context, tag string) error {
	f.releases = append(f.releases, release{Draft: true, TagName: tag})
	return nil
}

// last returns the last release, which must be the one for the tag.
func (f *fakeGitHub) last(tag string) *release {
	current := &f.releases[len(f.releases)-1]
	if current.TagName != tag {
		panic("no release for " + tag)
	}
	return current
}

func (f *fakeGitHub) download(ctx context.Context, tag string) (map[string][]byte, error) {
	f.last(tag)
	return maps.Clone(f.files), nil
}

func (f *fakeGitHub) edit(ctx context.Context, tag string, flags []string) error {
	if f.editErr == nil {
		f.last(tag).Draft = !slices.Contains(flags, "--draft=false")
	}
	return f.editErr
}

func (f *fakeGitHub) listReleases(ctx context.Context) ([]release, error) {
	return slices.Clone(f.releases), f.listErr
}

func (f *fakeGitHub) upload(ctx context.Context, tag string, paths []string) error {
	current := f.last(tag)
	for i, path := range paths {
		name := filepath.Base(path)
		if slices.Contains(current.Assets, asset{Name: name, State: "uploaded"}) {
			return errors.New("a complete file must not be replaced")
		}
		current.Assets = slices.DeleteFunc(current.Assets, func(a asset) bool { return a.Name == name })
		if f.uploadErr != nil && i == 1 {
			current.Assets = append(current.Assets, asset{Name: name, State: "starter"})
			return f.uploadErr
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		current.Assets = append(current.Assets, asset{Name: name, State: "uploaded"})
		f.files[name] = contents
	}
	return nil
}

// fakeWorker is the publish Worker, and GitHub's endpoint for identity tokens.
type fakeWorker struct {
	answers  []workerAnswer      // to the next requests, before it accepts one
	releases []map[string]string // the fields and files of each request
}

type workerAnswer struct {
	status int
	body   string
}

func (f *fakeWorker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Header.Get("Authorization") + " " + r.Method + " " + r.URL.String() {
	case "Bearer request-token GET /token?v=1&audience=https://publish.riverqueue.com":
		_, _ = io.WriteString(w, `{"value":"identity-token"}`)
	case "Bearer identity-token POST /v1/publish":
		form := map[string]string{"commitTime": r.FormValue("commitTime")}
		for name := range r.MultipartForm.File {
			file, _, _ := r.FormFile(name)
			contents, _ := io.ReadAll(file)
			form[name] = string(contents)
		}
		f.releases = append(f.releases, form)
		answer := workerAnswer{http.StatusOK, `{"message":"answer"}`}
		if len(f.answers) > 0 {
			answer, f.answers = f.answers[0], f.answers[1:]
			w.Header().Set("Location", "/elsewhere")
		}
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	default:
		http.Error(w, "unexpected request", http.StatusUnauthorized)
	}
}
