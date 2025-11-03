package xfs

import (
	"bytes"
	"github.com/pkg/errors"
	"io/fs"
	"time"
)

type File struct {
	Path     string
	FileName string
	Content  *bytes.Buffer
	Time     time.Time
	Dir      bool
	Closed   bool
}

func (f *File) Read(p []byte) (int, error) {
	if f.Closed {
		return 0, errors.New("file closed")
	}
	read, err := f.Content.Read(p)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	return read, nil
}

func (f *File) Stat() (fs.FileInfo, error) {
	if f.Closed {
		return nil, errors.New("file closed")
	}
	return f, nil
}

func (f *File) Close() error {
	f.Closed = true
	return nil
}

func (f *File) Name() string {
	return f.FileName
}

func (f *File) Size() int64 {
	return int64(f.Content.Len())
}

func (f *File) Mode() fs.FileMode {
	return 0644
}

func (f *File) ModTime() time.Time {
	return f.Time
}

func (f *File) IsDir() bool {
	return f.Dir
}

func (f *File) Sys() interface{} {
	return nil
}
