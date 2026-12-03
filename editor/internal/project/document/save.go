package document

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/go-renderer/failure"
)

// Stamp is what a file was when read, to notice when it changes on disk afterwards.
type Stamp struct {
	Exists bool
	Hash   [sha256.Size]byte
}

// StampOf reads a file's stamp now; a missing file has an empty one.
func StampOf(project *project.Project, path string) (Stamp, error) {
	full, err := pathIn(project, path)
	if err != nil {
		return Stamp{}, err
	}
	content, err := os.ReadFile(full)
	if errors.Is(err, fs.ErrNotExist) {
		return Stamp{}, nil
	}
	if err != nil {
		return Stamp{}, failure.Wrap(NotSaved, path, err)
	}
	return Stamp{Exists: true, Hash: sha256.Sum256(content)}, nil
}

// Save writes a file whole, never half, keeping its permissions; the only write inside a
// repository. It refuses when the file changed since read, and returns the new stamp.
func Save(project *project.Project, path, content string, read Stamp) (Stamp, error) {
	full, err := pathIn(project, path)
	if err != nil {
		return Stamp{}, err
	}
	now, err := StampOf(project, path)
	if err != nil {
		return Stamp{}, err
	}
	if now != read {
		return Stamp{}, failure.Wrap(ChangedOnDisk, path, nil)
	}
	if err := writeWhole(full, []byte(content)); err != nil {
		return Stamp{}, failure.Wrap(NotSaved, path, err)
	}
	hash := sha256.Sum256([]byte(content))
	remember(filepath.Join(project.Path, filepath.FromSlash(path)), hash)
	return Stamp{Exists: true, Hash: hash}, nil
}

// saved are the files the person saved since start, by path, with their text's hash as fingerprints write it.
var saved = struct {
	sync.Mutex
	texts map[string]string
}{texts: map[string]string{}}

func remember(full string, hash [sha256.Size]byte) {
	saved.Lock()
	defer saved.Unlock()
	saved.texts[full] = hex.EncodeToString(hash[:12])
}

// SavedHere tells whether the reader saved a file with this text (a fingerprint's).
func SavedHere(full, text string) bool {
	saved.Lock()
	defer saved.Unlock()
	return saved.texts[full] == text
}

// writeWhole writes a file through a temporary one beside it, renamed over it, making its folder if gone.
func writeWhole(full string, content []byte) error {
	permissions := fs.FileMode(0o644)
	if info, err := os.Stat(full); err == nil {
		permissions = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil { // its folder may be gone with it
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(full), "."+filepath.Base(full)+".saving-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name()) // cleans up a failure; gone once renamed
	_, err = temporary.Write(content)
	if err == nil {
		err = temporary.Sync()
	}
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(temporary.Name(), permissions)
	}
	if err != nil {
		return err
	}
	return os.Rename(temporary.Name(), full)
}

// pathIn is a file's full path, refusing one that leads out of the project. Links are followed,
// so a save writes the target; a link to nothing is refused.
func pathIn(project *project.Project, path string) (string, error) {
	full := filepath.Join(project.Path, filepath.FromSlash(path))
	if filepath.IsAbs(path) || !inside(project.Path, full) {
		return "", failure.Wrap(OutsideTheProject, path, nil)
	}
	if isDanglingLink(full) {
		return "", failure.Wrap(DanglingLink, path, nil)
	}
	target, err := resolved(full)
	if err != nil {
		return "", failure.Wrap(OutsideTheProject, path, err)
	}
	if target == full {
		return full, nil
	}
	root, err := filepath.EvalSymlinks(project.Path)
	if err != nil || !inside(root, target) {
		return "", failure.Wrap(OutsideTheProject, path, err)
	}
	return target, nil
}

// resolved is a path with its links followed, its folders' alone for a file not written yet.
func resolved(full string) (string, error) {
	target, err := filepath.EvalSymlinks(full)
	if err == nil {
		return target, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	folder, err := resolved(filepath.Dir(full)) // ends at the file system's root, which exists
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, filepath.Base(full)), nil
}

func isDanglingLink(full string) bool {
	info, err := os.Lstat(full)
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return false
	}
	_, err = os.Stat(full)
	return errors.Is(err, fs.ErrNotExist)
}

func inside(folder, path string) bool {
	relative, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(relative)
}
