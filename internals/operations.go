package internals

import (
	"context"
	"os"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

func (r *UnionRoot) Lookup(ctx context.Context, name string, out *fuse.EntryOut) (*fs.Inode, syscall.Errno) {
	p, err := ResolvePath(r.State, name)
	if err != nil {
		return nil, syscall.ENOENT 
	}

	st := syscall.Stat_t{}
	if err := syscall.Lstat(p, &st); err != nil {
		return nil, fs.ToErrno(err)
	}

	out.Attr.FromStat(&st)

	
	attr := fs.StableAttr{
		Mode: uint32(st.Mode),
		Ino:  st.Ino,
	}
	
	return r.NewInode(ctx, &fs.MemRegularFile{}, attr), 0
}

func (r *UnionRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	st := syscall.Stat_t{}
	if err := syscall.Lstat(r.State.UpperDir, &st); err != nil {
		return fs.ToErrno(err)
	}
	out.Attr.FromStat(&st)
	return 0
}

func (r *UnionRoot) Readdir(ctx context.Context) (fs.DirStream, syscall.Errno) {
	entries := make(map[string]fuse.DirEntry)
	whiteouts := make(map[string]bool)

	upperFiles, err := os.ReadDir(r.State.UpperDir)
	if err == nil {
		for _, f := range upperFiles {
			name := f.Name()

			if strings.HasPrefix(name, ".wh.") {
				originalName := strings.TrimPrefix(name, ".wh.")
				whiteouts[originalName] = true
				continue 
			}

			// Add real files from upper
			info, _ := f.Info()
			st := info.Sys().(*syscall.Stat_t)
			entries[name] = fuse.DirEntry{
				Name: name,
				Mode: uint32(st.Mode),
				Ino:  st.Ino,
			}
		}
	}

	
	lowerFiles, err := os.ReadDir(r.State.LowerDir)
	if err == nil {
		for _, f := range lowerFiles {
			name := f.Name()
			if _, exists := entries[name]; exists {
				continue
			}
			if whiteouts[name] {
				continue
			}

			info, _ := f.Info()
			st := info.Sys().(*syscall.Stat_t)
			entries[name] = fuse.DirEntry{
				Name: name,
				Mode: uint32(st.Mode),
				Ino:  st.Ino,
			}
		}
	}

	
	var result []fuse.DirEntry
	for _, entry := range entries {
		result = append(result, entry)
	}

	return fs.NewListDirStream(result), 0
}