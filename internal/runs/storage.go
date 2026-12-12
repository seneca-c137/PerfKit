package runs

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"perfkit/internal/collectors"
)

func save(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(path+".tmp", b, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

type Writer struct {
	dir  string
	file *os.File
	enc  *json.Encoder
}

func NewWriter(state string) (*Writer, error) {
	dir, err := os.MkdirTemp(filepath.Join(state, "runs"), time.Now().UTC().Format("20060102T150405Z-"))
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("run perfkit init first")
	}
	if err != nil {
		return nil, err
	}
	raw := filepath.Join(dir, "raw")
	if err = os.Mkdir(raw, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "samples.ndjson"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}

	return &Writer{dir: dir, file: f, enc: json.NewEncoder(f)}, nil
}

func (w *Writer) ID() string { return filepath.Base(w.dir) }

func (w *Writer) Append(attempt int, s collectors.Fields) error {
	if err := save(filepath.Join(w.dir, "raw", fmt.Sprintf("sample-%d.json", attempt)), s); err != nil {
		return err
	}
	return w.enc.Encode(s)
}

func (w *Writer) Close() error { return w.file.Close() }

func (w *Writer) Publish(r Result) error {
	dir := w.dir
	state := filepath.Dir(filepath.Dir(dir))
	var err error
	if err = save(filepath.Join(dir, "result.json"), r); err != nil {
		return err
	}
	link := filepath.Join(dir, "publish")
	if err = os.Symlink(dir, link); err != nil {
		return err
	}
	if err = os.Rename(link, filepath.Join(state, "latest")); err != nil {
		return err
	}
	return nil
}

func Load(path string) (Result, error) {
	var r Result
	b, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}

	if err = json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	if len(r.Samples) == 0 && !r.Interrupted {
		return r, fmt.Errorf("no samples in report")
	}
	if u, err := url.Parse(r.URL); err == nil {
		r.URL = collectors.Sanitized(u)
	} else {
		r.URL = "[invalid URL]"
	}
	return r, nil
}
