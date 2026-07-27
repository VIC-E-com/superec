package superec

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func Read(reader io.Reader) (*Document, error) {
	if reader == nil {
		return nil, validationError(CodeJSON, "", "reader is required", nil)
	}
	data, err := io.ReadAll(io.LimitReader(reader, MaxDocumentBytes+1))
	if err != nil {
		return nil, validationError(CodeJSON, "", "read document", err)
	}
	if len(data) > MaxDocumentBytes {
		return nil, validationError(CodeSize, "", fmt.Sprintf("document exceeds %d-byte limit", MaxDocumentBytes), nil)
	}
	return Parse(data)
}

func ReadFile(filename string) (*Document, error) {
	return readFileWith(
		filename,
		os.Stat,
		func(name string) (io.ReadCloser, error) { return os.Open(name) },
	)
}

func readFileWith(
	filename string,
	stat func(string) (os.FileInfo, error),
	open func(string) (io.ReadCloser, error),
) (*Document, error) {
	info, err := stat(filename)
	if err != nil {
		return nil, fmt.Errorf("inspect SUPEREC file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("SUPEREC input must be a regular file")
	}
	if info.Size() > MaxDocumentBytes {
		return nil, validationError(CodeSize, "", fmt.Sprintf("document exceeds %d-byte limit", MaxDocumentBytes), nil)
	}
	file, err := open(filename)
	if err != nil {
		return nil, fmt.Errorf("open SUPEREC file: %w", err)
	}
	defer file.Close()
	return Read(file)
}
