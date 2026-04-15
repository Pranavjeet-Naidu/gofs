package internals

import (
	"context"
	"os"
	"strings"
	"syscall"

	"path/filepath"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

func isUnderDir(path, dir string) bool {
	cleanPath := filepath.Clean(path)
	cleanDir := filepath.Clean(dir)

	rel, err := filepath.Rel(cleanDir, cleanPath)
	if err != nil {
		return false
	}

	return rel == "." || (!strings.HasPrefix(rel, "..") && rel != "..")
}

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
	
	node := &GoFSFile{
		ResolvedPath: p,
		State: r.State,
	}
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

	isLower := isUnderDir(f.ResolvedPath, f.State.LowerDir)

	if isWrite && isLower {
		// Trigger Copy-on-Write! [cite: 69-70]
		relPath, err := filepath.Rel(filepath.Clean(f.State.LowerDir), filepath.Clean(f.ResolvedPath))
		if err != nil {
			return nil, 0, fs.ToErrno(err)
		}
		err = CopyToUpper(f.State, relPath)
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

func (f *GoFSFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	st := syscall.Stat_t{}
	if err := syscall.Lstat(f.ResolvedPath, &st); err != nil {
		return fs.ToErrno(err)
	}
	out.Attr.FromStat(&st)
	return 0
}

func (r *GoFSRoot) Unlink(ctx context.Context, name string) syscall.Errno {
	upperPath := filepath.Join(r.State.UpperDir, name)
	lowerPath := filepath.Join(r.State.LowerDir, name)

	if _, err := os.Stat(upperPath); err == nil {
		if err := os.Remove(upperPath); err != nil {
			return fs.ToErrno(err)
		}
	}

	if _, err := os.Stat(lowerPath); err == nil {
		whiteoutPath := filepath.Join(r.State.UpperDir, ".wh."+name)
		// Create an empty file as a marker 
		f, err := os.Create(whiteoutPath)
		if err != nil {
			return fs.ToErrno(err)
		}
		f.Close()
	}

	r.RmChild(name)
	return 0
}

// Rmdir handles directory deletion 
func (r *GoFSRoot) Rmdir(ctx context.Context, name string) syscall.Errno {
	upperPath := filepath.Join(r.State.UpperDir, name)
	lowerPath := filepath.Join(r.State.LowerDir, name)

	if _, err := os.Stat(upperPath); err == nil {
		if err := os.Remove(upperPath); err != nil {
			return fs.ToErrno(err)
		}
	}

	if _, err := os.Stat(lowerPath); err == nil {
		whiteoutPath := filepath.Join(r.State.UpperDir, ".wh."+name)
		if err := os.Mkdir(whiteoutPath, 0755); err != nil {
			return fs.ToErrno(err)
		}
	}

	return 0
}

func (r *GoFSRoot) Create(ctx context.Context, name string, flags uint32, mode uint32, out *fuse.EntryOut) (node *fs.Inode, fh fs.FileHandle, fuseFlags uint32, errno syscall.Errno) {
	// 1. Always create new files in the upper_dir
	path := filepath.Join(r.State.UpperDir, name)

	// 2. If a whiteout exists for this name, remove it first
	whiteoutPath := filepath.Join(r.State.UpperDir, ".wh."+name)
	os.Remove(whiteoutPath)

	// 3. Physically create the file
	fd, err := syscall.Open(path, int(flags)|os.O_CREATE, mode)
	if err != nil {
		return nil, nil, 0, fs.ToErrno(err)
	}

	// 4. Wrap it in our UnionFile struct so it has CoW/Read capabilities
	st := syscall.Stat_t{}
	syscall.Fstat(fd, &st)
	out.Attr.FromStat(&st)

	uFile := &GoFSFile{ResolvedPath: path, State: r.State}
	child := r.NewInode(ctx, uFile, fs.StableAttr{Mode: uint32(st.Mode), Ino: st.Ino})

	return child, fs.NewLoopbackFile(fd), 0, 0
}

func (r *GoFSRoot) Mkdir(ctx context.Context, name string, mode uint32, out *fuse.EntryOut) (*fs.Inode, syscall.Errno) {
	path := filepath.Join(r.State.UpperDir, name)

	whiteoutPath := filepath.Join(r.State.UpperDir, ".wh."+name)
	os.Remove(whiteoutPath)

	if err := os.Mkdir(path, os.FileMode(mode)); err != nil {
		return nil, fs.ToErrno(err)
	}

	st := syscall.Stat_t{}
	syscall.Lstat(path, &st)
	out.Attr.FromStat(&st)

	child := r.NewInode(ctx, &GoFSRoot{State: r.State}, fs.StableAttr{Mode: uint32(st.Mode), Ino: st.Ino})
	return child, 0
}
