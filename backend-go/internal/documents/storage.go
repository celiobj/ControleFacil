package documents

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type Storage struct {
	root string
}

func NewStorage(directory string) (*Storage, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, errors.New("upload directory must be configured")
	}
	root, err := filepath.Abs(directory)
	if err != nil {
		return nil, fmt.Errorf("resolve upload directory: %w", err)
	}
	return &Storage{root: root}, nil
}

func (s *Storage) Save(relativePath string, source io.Reader, maxSize int64) (int64, error) {
	name, err := safeRelativePath(relativePath)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(s.root, 0o700); err != nil {
		return 0, fmt.Errorf("create upload root: %w", err)
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return 0, fmt.Errorf("open upload root: %w", err)
	}
	defer root.Close()

	if err := mkdirAllWithinRoot(root, filepath.Dir(name)); err != nil {
		return 0, fmt.Errorf("create document directory: %w", err)
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, fmt.Errorf("create uploaded file: %w", err)
	}

	written, copyErr := io.Copy(file, io.LimitReader(source, maxSize+1))
	closeErr := file.Close()
	if written >= maxSize {
		cleanupErr := root.Remove(name)
		return 0, errors.Join(ErrFileTooLarge, cleanupError(cleanupErr))
	}
	if copyErr != nil || closeErr != nil {
		cleanupErr := root.Remove(name)
		return 0, errors.Join(
			wrapFileWriteError(copyErr, closeErr),
			cleanupError(cleanupErr),
		)
	}
	return written, nil
}

func (s *Storage) Open(relativePath string) (*os.File, error) {
	name, err := safeRelativePath(relativePath)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, fmt.Errorf("open upload root: %w", err)
	}
	defer root.Close()

	file, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open stored document: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("inspect stored document: %w", err)
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("%w: document is not a regular file", ErrInvalidPath)
	}
	return file, nil
}

func (s *Storage) Remove(relativePath string) error {
	name, err := safeRelativePath(relativePath)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open upload root: %w", err)
	}
	defer root.Close()

	if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stored document: %w", err)
	}
	return nil
}

func mkdirAllWithinRoot(root *os.Root, directory string) error {
	directory = filepath.Clean(directory)
	if directory == "." {
		return nil
	}
	current := ""
	for _, segment := range strings.Split(directory, string(os.PathSeparator)) {
		if segment == "" || segment == "." {
			continue
		}
		current = filepath.Join(current, segment)
		err := root.Mkdir(current, 0o700)
		if err == nil {
			continue
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		info, statErr := root.Stat(current)
		if statErr != nil {
			return statErr
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", current)
		}
	}
	return nil
}

func safeRelativePath(value string) (string, error) {
	if value == "" || strings.ContainsRune(value, 0) {
		return "", ErrInvalidPath
	}
	value = strings.ReplaceAll(value, "\\", "/")
	if path.IsAbs(value) || hasWindowsVolume(value) {
		return "", ErrInvalidPath
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", ErrInvalidPath
	}
	return filepath.FromSlash(cleaned), nil
}

func hasWindowsVolume(value string) bool {
	return len(value) >= 2 &&
		((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')) &&
		value[1] == ':'
}

func cleanupError(err error) error {
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("remove incomplete upload: %w", err)
}

func wrapFileWriteError(copyErr, closeErr error) error {
	if copyErr != nil && closeErr != nil {
		return errors.Join(
			fmt.Errorf("write uploaded file: %w", copyErr),
			fmt.Errorf("close uploaded file: %w", closeErr),
		)
	}
	if copyErr != nil {
		return fmt.Errorf("write uploaded file: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close uploaded file: %w", closeErr)
	}
	return nil
}
