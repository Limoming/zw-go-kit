package xfs

import (
	"bytes"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xutil"
	werrors "github.com/pkg/errors"
	"io"
	"io/fs"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

type CustomFS struct {
	files map[string]*File
}

func NewCustomFS() *CustomFS {
	return &CustomFS{files: make(map[string]*File)}
}

func InitAndReplace(root, old, new string) (*CustomFS, error) {
	customFS := NewCustomFS()
	err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative := strings.Replace(path, root, "", 1)
		p := strings.ReplaceAll(relative, old, new)
		n := strings.ReplaceAll(info.Name(), old, new)
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return nil
			}
			customFS.files[p] = &File{
				Path:     p,
				FileName: n,
				Content:  nil,
				Time:     info.ModTime(),
				Dir:      true,
				Closed:   false,
			}
			return nil
		}
		if skip(path) {
			return nil
		}
		open, err := os.Open(path)
		if err != nil {
			return werrors.WithStack(err)
		}
		all, err := io.ReadAll(open)
		if err != nil {
			return werrors.WithStack(err)
		}
		content := xutil.ReplaceContent(string(all), old, new)
		customFS.files[p] = &File{
			Path:     p,
			FileName: n,
			Content:  bytes.NewBufferString(content),
			Time:     info.ModTime(),
			Dir:      false,
			Closed:   false,
		}
		return nil
	})
	if err != nil {
		return nil, werrors.WithStack(err)
	}
	return customFS, nil

}

func InitAndReplaceV2(root, oldProjectName, newProjectName, oldPackageName, newPackageName string) (*CustomFS, error) {
	customFS := NewCustomFS()
	err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative := strings.Replace(path, root, "", 1)
		p := relative
		n := info.Name()
		if !strings.Contains(relative, "production.yml") {
			p = strings.ReplaceAll(relative, oldPackageName, newPackageName)
			p = strings.ReplaceAll(p, oldProjectName, newProjectName)
			n = strings.ReplaceAll(info.Name(), oldPackageName, newPackageName)
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return nil
			}
			customFS.files[p] = &File{
				Path:     p,
				FileName: n,
				Content:  nil,
				Time:     info.ModTime(),
				Dir:      true,
				Closed:   false,
			}
			return nil
		}
		if skip(path) {
			return nil
		}
		open, err := os.Open(path)
		if err != nil {
			return werrors.WithStack(err)
		}
		all, err := io.ReadAll(open)
		if err != nil {
			return werrors.WithStack(err)
		}
		content := string(all)
		if !strings.Contains(relative, "production.yml") {
			content = xutil.ReplaceContent(content, oldPackageName, newPackageName)
			content = xutil.ReplaceContent(content, oldProjectName, newProjectName)
		}
		customFS.files[p] = &File{
			Path:     p,
			FileName: n,
			Content:  bytes.NewBufferString(content),
			Time:     info.ModTime(),
			Dir:      false,
			Closed:   false,
		}
		return nil
	})
	if err != nil {
		return nil, werrors.WithStack(err)
	}
	return customFS, nil
}

func skip(path string) bool {
	if strings.Contains(path, ".cmdb.yaml") {
		return false
	}
	if strings.Contains(path, ".gitignore") {
		return false
	}
	if strings.Contains(path, "workflows") {
		return false
	}
	splits := strings.Split(path, "/")
	for _, v := range splits {
		if strings.HasPrefix(v, ".") {
			return true
		}
	}
	return false
}

func (f *CustomFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{
			Op:   "open",
			Path: name,
			Err:  fs.ErrInvalid,
		}
	}
	file, ok := f.files[name]
	if !ok {
		return nil, &fs.PathError{
			Op:   "open",
			Path: name,
			Err:  fs.ErrNotExist,
		}
	}
	return file, nil
}

func (f *CustomFS) Create(root string) error {
	for relative, file := range f.files {
		t := fmt.Sprintf("%s%s", root, relative)
		if file.Dir {
			err := os.MkdirAll(t, 0777)
			if err != nil {
				return werrors.WithStack(err)
			}
		}
	}

	for relative, file := range f.files {
		t := fmt.Sprintf("%s%s", root, relative)
		if !file.Dir {
			err := ioutil.WriteFile(t, file.Content.Bytes(), file.Mode())
			if err != nil {
				return werrors.WithStack(err)
			}
		}
	}

	return nil
}
