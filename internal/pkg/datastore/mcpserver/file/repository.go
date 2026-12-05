// Package file reads the McpServer registrations from a folder of YAML or
// JSON files, in the shape of the CRD, for running without Kubernetes. It
// validates what it reads and keeps the status in memory, so gw-mcp needs
// no controller.
package file

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xgodev/boost/model/errors"
	"github.com/xgodev/boost/wrapper/log"
	"go.uber.org/fx"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"

	"github.com/xgodev/mcp-gateway/internal/pkg/datastore/mcpserver/manifest"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/validator"
)

// generation is the one generation a registration read from a file has: the
// status is computed on every load, so it is always current.
const generation = 1

type repository struct {
	dir       string
	validator validator.Service

	mu    sync.RWMutex
	items []*entity.McpServer
	stamp string

	changes chan struct{}
}

// New provides the file-backed repository. It reads the folder before the
// app starts (an unreadable folder or a malformed file fails the start) and
// then checks it every Reload; a malformed file on a later check is logged
// and the previous registrations are kept.
// @Provide(index=0)
func New(lc fx.Lifecycle, v validator.Service, o *Options) (mcpserver.Repository, error) {
	r := newRepository(o.Dir, v)
	if err := r.load(context.Background()); err != nil {
		return nil, err
	}
	reload := o.Reload
	if reload <= 0 {
		reload = 5 * time.Second
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				r.watch(ctx, reload)
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			cancel()
			<-done
			return nil
		},
	})
	return r, nil
}

func newRepository(dir string, v validator.Service) *repository {
	return &repository{dir: dir, validator: v, changes: make(chan struct{}, 1)}
}

func (r *repository) List(context.Context) ([]*entity.McpServer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*entity.McpServer, 0, len(r.items))
	for _, it := range r.items {
		c := *it
		out = append(out, &c)
	}
	return out, nil
}

func (r *repository) UpdateStatus(_ context.Context, bs *entity.McpServer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.Key() == bs.Key() {
			it.Status = bs.Status
			return nil
		}
	}
	return errors.NotFoundf("mcpserver %s", bs.Key())
}

func (r *repository) Changes() <-chan struct{} { return r.changes }

// watch reloads the folder whenever its files change, until ctx ends.
func (r *repository) watch(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.reload(ctx); err != nil {
				log.FromContext(ctx).Errorf("reloading mcpservers from %s: %v", r.dir, err)
			}
		}
	}
}

// reload loads the folder when its stamp differs from the last load.
func (r *repository) reload(ctx context.Context) error {
	files, stamp, err := scan(r.dir)
	if err != nil {
		return err
	}
	r.mu.RLock()
	same := stamp == r.stamp
	r.mu.RUnlock()
	if same {
		return nil
	}
	return r.loadFiles(ctx, files, stamp)
}

func (r *repository) load(ctx context.Context) error {
	files, stamp, err := scan(r.dir)
	if err != nil {
		return err
	}
	return r.loadFiles(ctx, files, stamp)
}

func (r *repository) loadFiles(ctx context.Context, files []fileInfo, stamp string) error {
	var items []*entity.McpServer
	seen := map[string]string{}
	for _, f := range files {
		got, err := read(f)
		if err != nil {
			return err
		}
		for _, it := range got {
			if prev, ok := seen[it.Key()]; ok {
				return errors.NotValidf("mcpserver %s is in %s and in %s", it.Key(), prev, f.path)
			}
			seen[it.Key()] = f.path
			items = append(items, it)
		}
	}
	verdicts := r.validator.Validate(ctx, items)
	for _, it := range items {
		it.Status = verdicts[it.Key()]
	}

	r.mu.Lock()
	r.items = items
	r.stamp = stamp
	r.mu.Unlock()
	select {
	case r.changes <- struct{}{}:
	default:
	}
	return nil
}

type fileInfo struct {
	path    string
	modTime time.Time
	size    int64
}

// scan lists the registration files of dir, by name, and a stamp that
// changes when any of them is added, removed or written.
func scan(dir string) ([]fileInfo, string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, "", errors.Wrap(err, errors.Internalf("reading folder %s", dir))
	}
	var files []fileInfo
	var stamp strings.Builder
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !slices.Contains([]string{".yaml", ".yml", ".json"}, filepath.Ext(e.Name())) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		// Stat follows symlinks, as a ConfigMap mount uses them.
		st, err := os.Stat(path)
		if err != nil {
			return nil, "", errors.Wrap(err, errors.Internalf("reading file %s", path))
		}
		files = append(files, fileInfo{path: path, modTime: st.ModTime(), size: st.Size()})
		fmt.Fprintf(&stamp, "%s|%d|%d\n", path, st.ModTime().UnixNano(), st.Size())
	}
	return files, stamp.String(), nil
}

// read decodes every McpServer document of f; documents of another kind are
// skipped. The file's modification time is the registrations' age.
func read(f fileInfo) ([]*entity.McpServer, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		return nil, errors.Wrap(err, errors.Internalf("reading file %s", f.path))
	}
	dec := k8syaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)
	var out []*entity.McpServer
	for {
		var o manifest.Object
		err := dec.Decode(&o)
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, errors.Wrap(err, errors.NotValidf("decoding file %s", f.path))
		}
		if o.Kind != manifest.Kind {
			continue
		}
		if o.Name == "" {
			return nil, errors.NotValidf("a McpServer in %s has no metadata.name", f.path)
		}
		if o.Namespace == "" {
			o.Namespace = metav1.NamespaceDefault
		}
		o.Generation = generation
		o.CreationTimestamp = metav1.NewTime(f.modTime)
		o.Status = manifest.Status{}
		out = append(out, manifest.ToEntity(&o))
	}
}
