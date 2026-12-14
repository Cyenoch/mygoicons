package maint

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

// VerifyLucide reproduces the offline snapshot from its locked upstream archive.
func (u *Updater) VerifyLucide(ctx context.Context) error {
	lock, err := u.load()
	if err != nil {
		return err
	}
	if _, err := Catalog(u.Root, nil); err != nil {
		return err
	}
	for _, c := range lock.Collections {
		if c.Prefix != "lucide" {
			continue
		}
		data, archiveSHA, err := u.fetchMetadata(ctx, c.Metadata.Commit, c.License.Notices[0].SHA256)
		if err != nil {
			return err
		}
		if archiveSHA != c.Metadata.ArchiveSHA256 || digest(data) != c.Metadata.SHA256 {
			return fmt.Errorf("Lucide %s: archive SHA-256 %s or metadata SHA-256 %s differs from lock", c.Metadata.Commit, archiveSHA, digest(data))
		}
		return nil
	}
	return fmt.Errorf("missing Lucide collection")
}

func (u *Updater) fetchMetadata(ctx context.Context, commit, licenseSHA string) ([]byte, string, error) {
	archive, err := u.get(ctx, u.Codeload+"/lucide-icons/lucide/tar.gz/"+commit, maxDownload)
	if err != nil {
		return nil, "", err
	}
	data, err := extractMetadata(archive, commit, licenseSHA)
	return data, digest(archive), err
}

func (u *Updater) noticeCommit(ctx context.Context, repo string, modified int64) (string, error) {
	endpoint := u.GitHub + "/repos/" + repo + "/commits"
	type revision struct{ SHA string }
	var commit revision
	if repo == "lucide-icons/lucide" {
		if modified <= 0 {
			return "", fmt.Errorf("lucide: missing lastModified")
		}
		until := time.Unix(modified, 0).UTC().Format(time.RFC3339)
		data, err := u.get(ctx, endpoint+"?per_page=1&until="+url.QueryEscape(until), maxMetadata)
		if err != nil {
			return "", err
		}
		var results []revision
		if err := json.Unmarshal(data, &results); err != nil {
			return "", err
		}
		if len(results) != 1 {
			return "", fmt.Errorf("no Lucide commit for %s", until)
		}
		commit = results[0]
	} else {
		data, err := u.get(ctx, endpoint+"/HEAD", maxMetadata)
		if err != nil {
			return "", err
		}
		if err := json.Unmarshal(data, &commit); err != nil {
			return "", err
		}
	}
	if !revisionPattern.MatchString(commit.SHA) {
		return "", fmt.Errorf("invalid %s commit", repo)
	}
	return commit.SHA, nil
}

// Read only the two flat metadata directories and the pinned license. Archive
// entry names never become local paths.
func extractMetadata(archive []byte, commit, licenseSHA string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	limited := &io.LimitedReader{R: gz, N: maxExpanded + 1}
	tr := tar.NewReader(limited)
	s := metadataSnapshot{Commit: commit, Icons: map[string]metadata{}, Groups: map[string][]string{}}
	seen := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeXGlobalHeader && h.PAXRecords["comment"] == commit {
			continue
		}
		name, ok := strings.CutPrefix(h.Name, "lucide-"+commit+"/")
		if !ok {
			return nil, fmt.Errorf("archive entry %q differs from Lucide commit %s", h.Name, commit)
		}
		dir, file, _ := strings.Cut(name, "/")
		id, jsonFile := strings.CutSuffix(file, ".json")
		if name != "LICENSE" && (!jsonFile || dir != "icons" && dir != "groups") {
			continue
		}
		if seen[name] || h.Typeflag != tar.TypeReg || h.Size > 1<<20 || name != "LICENSE" && !prefixPattern.MatchString(id) {
			return nil, fmt.Errorf("invalid or duplicate Lucide entry %q", name)
		}
		seen[name] = true
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		if name == "LICENSE" {
			if digest(data) != licenseSHA {
				return nil, fmt.Errorf("Lucide metadata license differs from pinned notice")
			}
			continue
		}
		var m metadata
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if dir == "groups" {
			if m.Categories != nil {
				return nil, fmt.Errorf("%s: categories forbidden in groups", name)
			}
			s.Groups[id] = m.Tags
		} else {
			s.Icons[id] = m
		}
	}
	if _, err := io.Copy(io.Discard, limited); err != nil {
		return nil, err
	}
	if limited.N <= 0 || !seen["LICENSE"] || len(s.Icons) == 0 {
		return nil, fmt.Errorf("incomplete or excessive Lucide archive")
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	if len(data) > maxMetadata {
		return nil, fmt.Errorf("Lucide metadata exceeds limit")
	}
	return append(data, '\n'), nil
}
