package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// maxDatabase bounds what a damaged or hostile archive can unpack to.
const maxDatabase = 1 << 30

// pack makes a tar.gz of the files, so that any archive tool opens a backup.
func pack(files []string) ([]byte, error) {
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	t := tar.NewWriter(z)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		header := &tar.Header{Name: filepath.Base(file), Mode: 0o600, Size: int64(len(data))}
		if err := t.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := t.Write(data); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(t.Close(), z.Close()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// unpack writes the wanted files of an archive, given as name in the archive to path on disk. All
// of them have to be there. Other entries are ignored, so an archive cannot choose a path.
func unpack(archive []byte, wanted map[string]string) error {
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return fmt.Errorf("unpack the backup: %w", err)
	}
	t := tar.NewReader(z)
	found := 0
	for found < len(wanted) {
		header, err := t.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("the backup does not hold every database")
		}
		if err != nil {
			return fmt.Errorf("unpack the backup: %w", err)
		}
		target, ok := wanted[header.Name]
		if !ok {
			continue
		}
		if header.Size > maxDatabase {
			return errors.New("the backup is too large")
		}
		data, err := io.ReadAll(io.LimitReader(t, maxDatabase))
		if err != nil {
			return fmt.Errorf("unpack the backup: %w", err)
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return err
		}
		found++
	}
	return nil
}
