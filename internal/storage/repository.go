package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	configFile = "config.json"
	backupFile = "config.backup.json"
)

// Repository loads and saves Config as JSON in one directory.
type Repository struct {
	dir string
	log *slog.Logger
	mu  sync.Mutex
}

// NewRepository creates the directory if needed.
func NewRepository(dir string, log *slog.Logger) (*Repository, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Repository{dir: dir, log: log}, nil
}

// Dir returns the configuration directory.
func (r *Repository) Dir() string { return r.dir }

// Path returns the main config file path.
func (r *Repository) Path() string { return filepath.Join(r.dir, configFile) }

// LoadResult explains where the loaded config came from.
type LoadResult struct {
	Config *Config
	// Source is "file", "backup" or "defaults".
	Source string
	// Warning is set when the main file was unusable.
	Warning string
}

// Load reads the config, falling back to the backup and then to defaults.
// A corrupt main file is preserved next to the config for inspection.
func (r *Repository) Load(defaults func() *Config) LoadResult {
	r.mu.Lock()
	defer r.mu.Unlock()

	cfg, err := r.readFile(filepath.Join(r.dir, configFile))
	if err == nil {
		return LoadResult{Config: cfg, Source: "file"}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return LoadResult{Config: defaults(), Source: "defaults"}
	}
	warning := fmt.Sprintf("configuration was invalid (%v)", err)
	r.log.Warn("config invalid, trying backup", "err", err)
	corrupt := filepath.Join(r.dir, fmt.Sprintf("config.corrupt-%s.json", time.Now().Format("20060102-150405")))
	_ = os.Rename(filepath.Join(r.dir, configFile), corrupt)

	if b, berr := r.readFile(filepath.Join(r.dir, backupFile)); berr == nil {
		return LoadResult{Config: b, Source: "backup", Warning: warning + "; restored the last valid backup"}
	}
	return LoadResult{Config: defaults(), Source: "defaults", Warning: warning + "; restored defaults"}
}

func (r *Repository) readFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data, _, err = Migrate(data)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save validates and atomically writes cfg. The previous valid file becomes
// the backup.
func (r *Repository) Save(cfg *Config) error {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("refusing to save invalid config: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	main := filepath.Join(r.dir, configFile)
	if _, err := os.Stat(main); err == nil {
		if err := WriteFileAtomic(filepath.Join(r.dir, backupFile), mustRead(main)); err != nil {
			r.log.Warn("could not refresh config backup", "err", err)
		}
	}
	return WriteFileAtomic(main, data)
}

func mustRead(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

// WriteFileAtomic writes data to a temp file in the same directory, flushes it
// and renames it over path. On Windows os.Rename uses MoveFileEx with
// MOVEFILE_REPLACE_EXISTING, which replaces the target in one step.
func WriteFileAtomic(path string, data []byte) error {
	if len(data) == 0 {
		return errors.New("refusing to write empty file")
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() { _ = os.Remove(name) }
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	var rerr error
	// Antivirus or indexers can briefly hold the target open on Windows.
	for i := 0; i < 5; i++ {
		if rerr = os.Rename(name, path); rerr == nil {
			return nil
		}
		time.Sleep(time.Duration(20*(i+1)) * time.Millisecond)
	}
	cleanup()
	return rerr
}
