package internals

import (
	"context"
	"os"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

func (r *GoFSRoot) Lookup(ctx context.Context, name string, out *fuse.EntryOut) (*fs.Inode, syscall.Errno) {
	p, err := ResolvePath(r.State, name)
	if err != nil {
		return nil, syscall.ENOENT 
	}

	st := syscall.Stat_t{}
	if err := syscall.Lstat(p, &st); err != nil {
		return nil, fs.ToErrno(err)
	}

	out.Attr.FromStat(&st)
	
	node := &GoFSFile{ResolvedPath: p}
	attr := fs.StableAttr{Mode: uint32(st.Mode), Ino: st.Ino}
	
	return r.NewInode(ctx, node, attr), 0
}

func (r *GoFSRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	st := syscall.Stat_t{}
	if err := syscall.Lstat(r.State.UpperDir, &st); err != nil {
		return fs.ToErrno(err)
	}
	out.Attr.FromStat(&st)
	return 0
}

func (r *GoFSRoot) Readdir(ctx context.Context) (fs.DirStream, syscall.Errno) {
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

func (f *GoFSFile) Open(ctx context.Context, flags uint32) (fh fs.FileHandle, fuseFlags uint32, errno syscall.Errno) {
	// this is replaced with actual implementation
	// For now, we open the file in read-only mode to test 
	// fd, err := syscall.Open(f.ResolvedPath, int(flags), 0)
	// if err != nil {
	// 	return nil, 0, fs.ToErrno(err)
	// }
	isWrite := (flags & uint32(os.O_WRONLY|os.O_RDWR)) != 0

	isLower := strings.HasPrefix(f.ResolvedPath, f.State.LowerDir)

	if isWrite && isLower {
		// Trigger Copy-on-Write! [cite: 69-70]
		relPath, _ := filepath.Rel(f.State.LowerDir, f.ResolvedPath)
		err := CopyToUpper(f.State, relPath)
		if err != nil {
			return nil, 0, fs.ToErrno(err)
		}
		// Update the path to the new upper version
		f.ResolvedPath = filepath.Join(f.State.UpperDir, relPath)
	}

	fd, err := syscall.Open(f.ResolvedPath, int(flags), 0)
	if err != nil {
		return nil, 0, fs.ToErrno(err)
	}

	return fs.NewLoopbackFile(fd), 0, 0
}




