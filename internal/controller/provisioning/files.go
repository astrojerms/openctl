package provisioning

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

// Hold no-follow directory handles through each publication. Every managed
// directory (including root) is private; a renamed/symlinked ancestor cannot
// redirect a later open, rename or hard link outside the managed hierarchy.
func secureDirectory(root, path string, create bool) (*os.File, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) == string(filepath.Separator) {
		return nil, ErrInvalid
	}
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, ErrInvalid
	}
	fd, err := unix.Open(string(filepath.Separator), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	current := string(filepath.Separator)
	for part := range strings.SplitSeq(strings.TrimPrefix(path, string(filepath.Separator)), string(filepath.Separator)) {
		next, openErr := unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if errors.Is(openErr, unix.ENOENT) && create {
			if mkdirErr := unix.Mkdirat(fd, part, 0700); mkdirErr != nil && !errors.Is(mkdirErr, unix.EEXIST) {
				unix.Close(fd)
				return nil, mkdirErr
			}
			next, openErr = unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		}
		unix.Close(fd)
		if openErr != nil {
			if errors.Is(openErr, unix.ELOOP) || errors.Is(openErr, unix.ENOTDIR) {
				return nil, ErrConflict
			}
			return nil, openErr
		}
		fd = next
		current = filepath.Join(current, part)
		if current == root || strings.HasPrefix(current, root+string(filepath.Separator)) {
			var st unix.Stat_t
			if err := unix.Fstat(fd, &st); err != nil {
				unix.Close(fd)
				return nil, err
			}
			if st.Mode&0077 != 0 {
				unix.Close(fd)
				return nil, ErrConflict
			}
		}
	}
	return os.NewFile(uintptr(fd), path), nil
}
func privateDir(root, path string) error {
	dir, err := secureDirectory(root, path, true)
	if err != nil {
		return err
	}
	return dir.Close()
}
func makePrivateDir(root, path string) error {
	dir, err := secureDirectory(root, filepath.Dir(path), false)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := unix.Mkdirat(int(dir.Fd()), filepath.Base(path), 0700); err != nil {
		if errors.Is(err, unix.EEXIST) {
			return ErrConflict
		}
		return err
	}
	return dir.Sync()
}
func syncDir(root, path string) error {
	dir, err := secureDirectory(root, path, false)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
func writeExclusive(dir *os.File, name string, data []byte) error {
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), name)
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	return err
}
func exclusive(root, path string, data []byte) error {
	dir, err := secureDirectory(root, filepath.Dir(path), false)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := writeExclusive(dir, filepath.Base(path), data); err != nil {
		return err
	}
	return dir.Sync()
}
func readPrivate(dir *os.File, name string) ([]byte, error) {
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, unix.ELOOP) {
			return nil, ErrConflict
		}
		return nil, err
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 1<<20 {
		return nil, ErrConflict
	}
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 1<<20 {
		return nil, ErrConflict
	}
	return data, nil
}
func readRecord(root, path string, target any) error {
	dir, err := secureDirectory(root, filepath.Dir(path), false)
	if os.IsNotExist(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	data, err := readPrivate(dir, filepath.Base(path))
	if os.IsNotExist(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
func writeRecord(root, path string, value any, replace bool) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if !replace {
		return exclusive(root, path, data)
	}
	dir, err := secureDirectory(root, filepath.Dir(path), false)
	if err != nil {
		return err
	}
	defer dir.Close()
	temp := ".record-" + uuid.NewString()
	defer func() { _ = unix.Unlinkat(int(dir.Fd()), temp, 0) }()
	if err := writeExclusive(dir, temp, data); err != nil {
		return err
	}
	if err := unix.Renameat(int(dir.Fd()), temp, int(dir.Fd()), filepath.Base(path)); err != nil {
		return err
	}
	return dir.Sync()
}
func privateEntries(root, path string) ([]os.DirEntry, error) {
	dir, err := secureDirectory(root, path, false)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return dir.ReadDir(-1)
}
func publishTrust(root, path string, content []byte, recoverable bool) error {
	dir, err := secureDirectory(root, filepath.Dir(path), false)
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(path)
	existing, err := readPrivate(dir, name)
	if err == nil {
		if !recoverable || !bytes.Equal(existing, content) {
			return ErrConflict
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return err
	}
	temp := ".trust-" + uuid.NewString()
	defer func() { _ = unix.Unlinkat(int(dir.Fd()), temp, 0) }()
	if err := writeExclusive(dir, temp, content); err != nil {
		return err
	}
	if err := unix.Linkat(int(dir.Fd()), temp, int(dir.Fd()), name, 0); err != nil {
		return err
	}
	return dir.Sync()
}
